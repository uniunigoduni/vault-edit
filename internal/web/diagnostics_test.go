package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDiagnosticsRequiresLogin(t *testing.T) {
	mux := http.NewServeMux()
	api := &apiServer{login: &loginManager{sessions: map[string]time.Time{}}}
	api.mount(mux)
	req := httptest.NewRequest(http.MethodPost, "/api/diagnostics/events", strings.NewReader("{}"))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized { t.Fatalf("got status %d", rec.Code) }
}

func TestDiagnosticsAcceptsOnlyMetadata(t *testing.T) {
	login := &loginManager{sessions: map[string]time.Time{}}
	token, err := login.createSession()
	if err != nil { t.Fatal(err) }
	mux := http.NewServeMux()
	mux.HandleFunc("/api/diagnostics/events", (&apiServer{login: login}).requireLogin((&apiServer{login: login}).diagnosticEvents))
	valid := `{"sessionId":"session-1","events":[{"sessionId":"session-0","event":"draft.request.start","at":"2026-10-31T12.13.14.000Z","operationId":"op_1","revision":5,"pending":2,"bytes":1024}]}`
	for _, tc := range []struct{ body string; status int }{
		{valid, http.StatusOK},
		{`{"sessionId":"session-1","events":[{"event":"anything","content":"PRIVATE-NOTE"}]}`, http.StatusBadRequest},
		{`{"sessionId":"session-1","events":[{"event":"bad\nname"}]}`, http.StatusBadRequest},
		{`{"sessionId":"session-1","events":[]}`, http.StatusBadRequest},
		{strings.Repeat("x", diagnosticMaxRequest+1), http.StatusBadRequest},
	} {
		req := httptest.NewRequest(http.MethodPost, "/api/diagnostics/events", strings.NewReader(tc.body))
		req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != tc.status { t.Fatalf("status=%d want=%d body=%q", rec.Code, tc.status, rec.Body.String()) }
	}
}

func TestDiagnosticTraceCorrelatesRequest(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte("ok"))
	})
	server := traceHTTP(next)
	req := httptest.NewRequest(http.MethodGet, "/api/status?token=SECRET", nil)
	req.Header.Set("X-Vault-Request-ID", "client-request-1")
	req.Header.Set("X-Vault-Session-ID", "session-1")
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)
	if rec.Code != http.StatusAccepted || rec.Header().Get("X-Vault-Request-ID") != "client-request-1" {
		t.Fatalf("code=%d correlation=%s", rec.Code, rec.Header().Get("X-Vault-Request-ID"))
	}
}

