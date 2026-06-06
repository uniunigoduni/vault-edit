package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"vaultedit/internal/auth"
	"vaultedit/internal/config"
	"vaultedit/internal/runtime"
)

func TestAuthCompleteRequiresLogin(t *testing.T) {
	mux := http.NewServeMux()
	api := &apiServer{login: &loginManager{sessions: map[string]time.Time{}}}
	api.mount(mux)

	req := httptest.NewRequest(http.MethodPost, "/api/auth/complete", strings.NewReader(`{}`))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d", rec.Code)
	}
}

func TestAuthCompleteRejectsBadCallbackURL(t *testing.T) {
	mux := http.NewServeMux()
	login := &loginManager{sessions: map[string]time.Time{}}
	token, err := login.createSession()
	if err != nil {
		t.Fatalf("createSession returned error: %v", err)
	}
	api := &apiServer{login: login}
	api.mount(mux)

	req := httptest.NewRequest(http.MethodPost, "/api/auth/complete", strings.NewReader(`{"callbackUrl":"http://127.0.0.1:1234/oauth2callback?state=state-1"}`))
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestAuthCompleteAcceptsPastedCallbackURL(t *testing.T) {
	var form url.Values
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatalf("ParseForm returned error: %v", err)
		}
		form = r.PostForm
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"access-1","refresh_token":"refresh-1","token_type":"Bearer","expires_in":3600}`))
	}))
	defer tokenServer.Close()

	paths := testWebPaths(t, tokenServer.URL)
	app := runtime.New(paths)
	session, err := app.Auth.Start(context.Background())
	if err != nil {
		t.Fatalf("Start returned error: %v", err)
	}
	defer stopAuthSession(t, app.Auth, session)
	authURL, err := url.Parse(session.URL)
	if err != nil {
		t.Fatalf("auth URL parse error: %v", err)
	}
	state := authURL.Query().Get("state")

	login := &loginManager{sessions: map[string]time.Time{}}
	webToken, err := login.createSession()
	if err != nil {
		t.Fatalf("createSession returned error: %v", err)
	}
	api := &apiServer{app: app, login: login}
	mux := http.NewServeMux()
	api.mount(mux)

	body := `{"callbackUrl":"http://127.0.0.1:1234/oauth2callback?state=` + state + `&code=code-1"}`
	req := httptest.NewRequest(http.MethodPost, "/api/auth/complete", strings.NewReader(body))
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: webToken})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if form.Get("code") != "code-1" {
		t.Fatalf("exchanged code=%q", form.Get("code"))
	}
	if form.Get("code_verifier") == "" {
		t.Fatal("token exchange did not include code_verifier")
	}
	if _, err := os.Stat(paths.TokenFile); err != nil {
		t.Fatalf("token file was not written: %v", err)
	}
}

func testWebPaths(t *testing.T, tokenURL string) config.Paths {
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

func stopAuthSession(t *testing.T, manager *auth.Manager, session *auth.Session) {
	t.Helper()
	select {
	case <-session.Done():
		return
	default:
	}
	authURL, err := url.Parse(session.URL)
	if err != nil {
		t.Fatalf("auth URL parse error during cleanup: %v", err)
	}
	if err := manager.Complete(context.Background(), "cleanup-code", authURL.Query().Get("state")); err != nil {
		t.Fatalf("auth cleanup failed: %v", err)
	}
	select {
	case <-session.Done():
	case <-time.After(time.Second):
		t.Fatal("auth session did not finish during cleanup")
	}
}
