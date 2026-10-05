package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"

	"vaultedit/internal/config"
)

func TestParseCallbackURL(t *testing.T) {
	code, state, err := ParseCallbackURL("http://127.0.0.1:1234/oauth2callback?state=state-1&code=code-1")
	if err != nil {
		t.Fatalf("ParseCallbackURL returned error: %v", err)
	}
	if code != "code-1" || state != "state-1" {
		t.Fatalf("code=%q state=%q", code, state)
	}

	if _, _, err := ParseCallbackURL("http://127.0.0.1:1234/oauth2callback?state=state-1"); !errors.Is(err, ErrMissingOAuthCode) {
		t.Fatalf("missing code error=%v", err)
	}
	if _, _, err := ParseCallbackURL("http://127.0.0.1:1234/oauth2callback?code=code-1"); !errors.Is(err, ErrInvalidOAuthState) {
		t.Fatalf("missing state error=%v", err)
	}
}

func TestCompleteRejectsWithoutActiveSession(t *testing.T) {
	manager := New(testPaths(t, "http://example.test/token"))
	err := manager.Complete(context.Background(), "code-1", "state-1")
	if !errors.Is(err, ErrNoActiveSession) {
		t.Fatalf("Complete error=%v", err)
	}
}

func TestIsReauthRequired(t *testing.T) {
	if !IsReauthRequired(&oauth2.RetrieveError{ErrorCode: "invalid_grant", ErrorDescription: "Token has been expired or revoked."}) {
		t.Fatal("invalid_grant retrieve error was not treated as reauth-required")
	}
	if !IsReauthRequired(errors.New(`Get "https://example.test": oauth2: "invalid_grant" "Token has been expired or revoked."`)) {
		t.Fatal("invalid_grant string fallback was not treated as reauth-required")
	}
	if IsReauthRequired(&oauth2.RetrieveError{ErrorCode: "invalid_request"}) {
		t.Fatal("invalid_request was treated as reauth-required")
	}
	if IsReauthRequired(errors.New("unrelated")) {
		t.Fatal("unrelated error was treated as reauth-required")
	}
}

func TestCompleteRejectsStateMismatch(t *testing.T) {
	manager := New(testPaths(t, "http://example.test/token"))
	session, err := manager.Start(context.Background())
	if err != nil {
		t.Fatalf("Start returned error: %v", err)
	}
	defer stopSession(session)

	err = manager.Complete(context.Background(), "code-1", "wrong-state")
	if !errors.Is(err, ErrInvalidOAuthState) {
		t.Fatalf("Complete error=%v", err)
	}
}

func TestCompleteExchangesWithPKCEAndRejectsSecondComplete(t *testing.T) {
	var form url.Values
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/token" {
			t.Fatalf("unexpected token path: %s", r.URL.Path)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatalf("ParseForm returned error: %v", err)
		}
		form = r.PostForm
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"access-1","refresh_token":"refresh-1","token_type":"Bearer","expires_in":3600}`))
	}))
	defer tokenServer.Close()

	paths := testPaths(t, tokenServer.URL+"/token")
	manager := New(paths)
	session, err := manager.Start(context.Background())
	if err != nil {
		t.Fatalf("Start returned error: %v", err)
	}
	defer stopSession(session)

	authURL, err := url.Parse(session.URL)
	if err != nil {
		t.Fatalf("auth URL parse error: %v", err)
	}
	state := authURL.Query().Get("state")
	if state == "" {
		t.Fatal("auth URL did not include state")
	}
	if authURL.Query().Get("code_challenge") == "" {
		t.Fatal("auth URL did not include PKCE code_challenge")
	}
	if authURL.Query().Get("code_challenge_method") != "S256" {
		t.Fatalf("code_challenge_method=%q", authURL.Query().Get("code_challenge_method"))
	}

	if err := manager.Complete(context.Background(), "code-1", state); err != nil {
		t.Fatalf("Complete returned error: %v", err)
	}
	select {
	case err := <-session.Done():
		if err != nil {
			t.Fatalf("Done error=%v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("session did not finish")
	}

	if form.Get("code") != "code-1" {
		t.Fatalf("exchanged code=%q", form.Get("code"))
	}
	if form.Get("code_verifier") == "" {
		t.Fatal("token exchange did not include PKCE code_verifier")
	}
	if !strings.Contains(form.Get("redirect_uri"), "127.0.0.1") {
		t.Fatalf("redirect_uri=%q", form.Get("redirect_uri"))
	}

	tokenBytes, err := os.ReadFile(paths.TokenFile)
	if err != nil {
		t.Fatalf("token file was not written: %v", err)
	}
	if !strings.Contains(string(tokenBytes), "refresh-1") {
		t.Fatalf("token file did not contain refresh token: %s", tokenBytes)
	}

	if err := manager.Complete(context.Background(), "code-1", state); err == nil {
		t.Fatal("second Complete succeeded")
	}
}

func testPaths(t *testing.T, tokenURL string) config.Paths {
	t.Helper()
	root := t.TempDir()
	paths := config.PathsFromExecutable(filepath.Join(root, "vault-edit"))
	if err := paths.Ensure(); err != nil {
		t.Fatalf("Ensure returned error: %v", err)
	}
	client := map[string]any{
		"installed": map[string]any{
			"client_id":     "client-1",
			"client_secret": "secret-1",
			"auth_uri":      "http://example.test/auth",
			"token_uri":     tokenURL,
			"redirect_uris": []string{"http://localhost"},
		},
	}
	b, err := json.Marshal(client)
	if err != nil {
		t.Fatalf("Marshal client: %v", err)
	}
	if err := os.WriteFile(paths.OAuthClientFile, b, 0600); err != nil {
		t.Fatalf("write oauth client: %v", err)
	}
	return paths
}

func stopSession(session *Session) {
	if session == nil {
		return
	}
	session.finish(context.Canceled)
	if session.shutdown != nil {
		session.shutdown()
	}
}
