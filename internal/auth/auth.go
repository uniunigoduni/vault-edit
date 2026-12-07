package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	gdrive "google.golang.org/api/drive/v3"

	"vaultedit/internal/config"
)

var (
	ErrMissingOAuthClient  = errors.New("oauth_client.json がありません")
	ErrNoActiveSession     = errors.New("OAuth認証が開始されていません")
	ErrOAuthCompleted      = errors.New("OAuth認証はすでに完了しています")
	ErrMissingOAuthCode    = errors.New("OAuth code が返されませんでした")
	ErrInvalidOAuthState   = errors.New("OAuth state が一致しません")
	ErrOAuthReauthRequired = errors.New("Google Drive のOAuth認証トークンが期限切れ、または取り消されています。OAuth認証をやり直してください。")
)

type Manager struct {
	paths  config.Paths
	mu     sync.Mutex
	active *Session
}

type Session struct {
	URL  string
	Port int

	state    string
	verifier string
	config   *oauth2.Config

	done     chan error
	once     sync.Once
	onDone   func()
	shutdown func()

	mu        sync.Mutex
	completed bool
}

func New(paths config.Paths) *Manager {
	return &Manager{paths: paths}
}

func (m *Manager) TokenExists() bool {
	return m.paths.TokenExists()
}

func (m *Manager) OAuthClientExists() bool {
	return m.paths.OAuthClientExists()
}

var sharedDriveHTTPClient = &http.Client{
	Transport: &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          32,
		MaxIdleConnsPerHost:   16,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	},
}

func (m *Manager) HTTPClient(ctx context.Context) (*http.Client, error) {
	cfg, err := m.oauthConfig("")
	if err != nil {
		return nil, err
	}
	token, err := m.loadToken()
	if err != nil {
		return nil, err
	}
	ctx = context.WithValue(ctx, oauth2.HTTPClient, sharedDriveHTTPClient)
	return cfg.Client(ctx, token), nil
}

func IsReauthRequired(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrOAuthReauthRequired) {
		return true
	}
	var retrieveErr *oauth2.RetrieveError
	if errors.As(err, &retrieveErr) {
		return retrieveErr.ErrorCode == "invalid_grant"
	}
	text := err.Error()
	return strings.Contains(text, `oauth2: "invalid_grant"`) ||
		(strings.Contains(text, "invalid_grant") && strings.Contains(text, "Token has been expired or revoked"))
}

func (m *Manager) Start(ctx context.Context) (*Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.active != nil {
		return m.active, nil
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	port := listener.Addr().(*net.TCPAddr).Port
	redirectURL := fmt.Sprintf("http://127.0.0.1:%d/oauth2callback", port)
	cfg, err := m.oauthConfig(redirectURL)
	if err != nil {
		_ = listener.Close()
		return nil, err
	}
	state, err := randomState()
	if err != nil {
		_ = listener.Close()
		return nil, err
	}
	verifier := oauth2.GenerateVerifier()

	session := &Session{
		URL: cfg.AuthCodeURL(
			state,
			oauth2.AccessTypeOffline,
			oauth2.ApprovalForce,
			oauth2.S256ChallengeOption(verifier),
		),
		Port:     port,
		state:    state,
		verifier: verifier,
		config:   cfg,
		done:     make(chan error, 1),
	}
	if err := os.WriteFile(m.paths.AuthURLFile, []byte(session.URL+"\n"), 0600); err != nil {
		_ = listener.Close()
		return nil, err
	}
	session.onDone = func() {
		m.mu.Lock()
		if m.active == session {
			m.active = nil
		}
		m.mu.Unlock()
	}

	server := &http.Server{}
	session.shutdown = func() {
		go func() {
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			_ = server.Shutdown(shutdownCtx)
		}()
	}
	server.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/oauth2callback" {
			http.NotFound(w, r)
			return
		}
		if err := m.Complete(context.Background(), r.URL.Query().Get("code"), r.URL.Query().Get("state")); err != nil {
			status := http.StatusInternalServerError
			switch {
			case errors.Is(err, ErrInvalidOAuthState), errors.Is(err, ErrMissingOAuthCode):
				status = http.StatusBadRequest
			case errors.Is(err, ErrNoActiveSession), errors.Is(err, ErrOAuthCompleted):
				status = http.StatusConflict
			}
			http.Error(w, err.Error(), status)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte("<!doctype html><meta charset=\"utf-8\"><title>vault-edit</title><p>vault-edit の認証が完了しました。このタブを閉じてCLIに戻ってください。</p>"))
	})

	go func() {
		if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			session.finish(err)
		}
	}()

	m.active = session

	return session, nil
}

func ParseCallbackURL(raw string) (code, state string, err error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", "", ErrMissingOAuthCode
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return "", "", err
	}
	values := parsed.Query()
	code = strings.TrimSpace(values.Get("code"))
	state = strings.TrimSpace(values.Get("state"))
	if code == "" {
		return "", "", ErrMissingOAuthCode
	}
	if state == "" {
		return "", "", ErrInvalidOAuthState
	}
	return code, state, nil
}

func (m *Manager) Complete(ctx context.Context, code, state string) error {
	code = strings.TrimSpace(code)
	state = strings.TrimSpace(state)
	if code == "" {
		return ErrMissingOAuthCode
	}

	m.mu.Lock()
	session := m.active
	m.mu.Unlock()
	if session == nil {
		return ErrNoActiveSession
	}
	if state != session.state {
		return ErrInvalidOAuthState
	}

	session.mu.Lock()
	if session.completed {
		session.mu.Unlock()
		return ErrOAuthCompleted
	}
	session.completed = true
	session.mu.Unlock()

	token, err := session.config.Exchange(ctx, code, oauth2.VerifierOption(session.verifier))
	if err != nil {
		session.finish(err)
		if session.shutdown != nil {
			session.shutdown()
		}
		return err
	}
	if err := m.saveToken(token); err != nil {
		session.finish(err)
		if session.shutdown != nil {
			session.shutdown()
		}
		return err
	}
	session.finish(nil)
	if session.shutdown != nil {
		session.shutdown()
	}
	return nil
}

func (s *Session) Done() <-chan error {
	return s.done
}

func (s *Session) finish(err error) {
	s.once.Do(func() {
		if s.onDone != nil {
			s.onDone()
		}
		s.done <- err
		close(s.done)
	})
}

func (m *Manager) oauthConfig(redirectURL string) (*oauth2.Config, error) {
	b, err := os.ReadFile(m.paths.OAuthClientFile)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrMissingOAuthClient
	}
	if err != nil {
		return nil, err
	}
	cfg, err := google.ConfigFromJSON(b, gdrive.DriveScope)
	if err != nil {
		return nil, err
	}
	if redirectURL != "" {
		cfg.RedirectURL = redirectURL
	}
	return cfg, nil
}

func (m *Manager) loadToken() (*oauth2.Token, error) {
	b, err := os.ReadFile(m.paths.TokenFile)
	if err != nil {
		return nil, err
	}
	var token oauth2.Token
	if err := json.Unmarshal(b, &token); err != nil {
		return nil, err
	}
	return &token, nil
}

func (m *Manager) saveToken(token *oauth2.Token) error {
	b, err := json.MarshalIndent(token, "", "  ")
	if err != nil {
		return err
	}
	tmp := m.paths.TokenFile + ".tmp"
	if err := os.WriteFile(tmp, b, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, m.paths.TokenFile)
}

func randomState() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}
