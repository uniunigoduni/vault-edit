package web

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"os"
	"strings"
	"sync"
	"time"

	"vaultedit/internal/config"
)

const sessionCookieName = "vault_edit_session"

type loginManager struct {
	paths    config.Paths
	password string

	mu       sync.Mutex
	sessions map[string]time.Time
}

func newLoginManager(paths config.Paths) (*loginManager, error) {
	password, err := loadOrCreatePassword(paths.WebPasswordFile)
	if err != nil {
		return nil, err
	}
	return &loginManager{
		paths:    paths,
		password: password,
		sessions: map[string]time.Time{},
	}, nil
}

func (l *loginManager) checkPassword(password string) bool {
	return subtle.ConstantTimeCompare([]byte(password), []byte(l.password)) == 1
}

func (l *loginManager) createSession() (string, error) {
	token, err := randomToken()
	if err != nil {
		return "", err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.sessions[token] = time.Now().Add(7 * 24 * time.Hour)
	return token, nil
}

func (l *loginManager) validSession(token string) bool {
	if token == "" {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	expires, ok := l.sessions[token]
	if !ok {
		return false
	}
	if time.Now().After(expires) {
		delete(l.sessions, token)
		return false
	}
	return true
}

func (l *loginManager) deleteSession(token string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.sessions, token)
}

func loadOrCreatePassword(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err == nil {
		password := strings.TrimSpace(string(b))
		if password != "" {
			return password, nil
		}
		return "", errors.New("web_password.txt が空です")
	}
	if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	password, err := randomToken()
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(path, []byte(password+"\n"), 0600); err != nil {
		return "", err
	}
	return password, nil
}

func randomToken() (string, error) {
	var b [24]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b[:]), nil
}
