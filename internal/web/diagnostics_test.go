package web

import (
	"archive/zip"
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"testing"
	"time"

	"vaultedit/internal/config"
	"vaultedit/internal/diagnostics"
	"vaultedit/internal/runtime"
)

func TestDiagnosticsRequiresLogin(t *testing.T) {
	mux := http.NewServeMux()
	api := &apiServer{login: &loginManager{sessions: map[string]time.Time{}}}
	api.mount(mux)
	req := httptest.NewRequest(http.MethodPost, "/api/diagnostics/events", strings.NewReader("{}"))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got status %d", rec.Code)
	}
}

func TestDiagnosticsAcceptsOnlyMetadata(t *testing.T) {
	login := &loginManager{sessions: map[string]time.Time{}}
	token, err := login.createSession()
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/diagnostics/events", (&apiServer{login: login}).requireLogin((&apiServer{login: login}).diagnosticEvents))
	valid := `{"sessionId":"session-1","events":[{"sessionId":"session-0","event":"draft.request.start","at":"2026-10-31T12.13.14.000Z","operationId":"op_1","revision":5,"pending":2,"bytes":1024}]}`
	for _, tc := range []struct {
		body   string
		status int
	}{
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
		if rec.Code != tc.status {
			t.Fatalf("status=%d want=%d body=%q", rec.Code, tc.status, rec.Body.String())
		}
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

func TestDiagnosticExportRequiresLogin(t *testing.T) {
	mux := http.NewServeMux()
	api := &apiServer{login: &loginManager{sessions: map[string]time.Time{}}}
	api.mount(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/diagnostics/export", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got status %d", rec.Code)
	}
}

func TestDiagnosticExportIncludesOnlyLogFiles(t *testing.T) {
	if goruntime.GOOS == "windows" {
		t.Skip("symlink creation requires elevated Windows permissions")
	}
	dir := t.TempDir()
	diagnosticsDir := filepath.Join(dir, "diagnostics")
	if err := os.MkdirAll(diagnosticsDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(diagnosticsDir, "events.jsonl"), []byte("{\"msg\":\"test-event\"}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(diagnosticsDir, "private-token.json"), []byte("DONOTEXPORT"), 0600); err != nil {
		t.Fatal(err)
	}
	// A symlink named like a log archive must not read files outside the directory.
	if err := os.Symlink(filepath.Join(diagnosticsDir, "private-token.json"), filepath.Join(diagnosticsDir, "events-20261031-161500.000000000.jsonl")); err != nil {
		t.Fatal(err)
	}
	login := &loginManager{sessions: map[string]time.Time{}}
	token, err := login.createSession()
	if err != nil {
		t.Fatal(err)
	}
	api := &apiServer{login: login, app: &runtime.App{Paths: config.Paths{DataDir: dir}}}
	mux := http.NewServeMux()
	api.mount(mux)
	req := httptest.NewRequest(http.MethodGet, "/api/diagnostics/export", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/zip" {
		t.Fatalf("status=%d contentType=%q body=%q", rec.Code, rec.Header().Get("Content-Type"), rec.Body.String())
	}
	archive, err := zip.NewReader(bytes.NewReader(rec.Body.Bytes()), int64(rec.Body.Len()))
	if err != nil {
		t.Fatal(err)
	}
	if len(archive.File) != 1 || archive.File[0].Name != "events.jsonl" {
		t.Fatalf("unexpected archive files: %#v", archive.File)
	}
	source, err := archive.File[0].Open()
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()
	data, err := io.ReadAll(source)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte("test-event")) || bytes.Contains(data, []byte("DONOTEXPORT")) {
		t.Fatalf("unexpected archive content: %q", data)
	}
}

func TestDiagnosticTraceQueryCorrelationDoesNotExposeQuery(t *testing.T) {
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))
	defer slog.SetDefault(old)

	handler := traceHTTP(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log := diagnostics.Logger(r.Context())
		log.Info("draft.store.test")
		w.WriteHeader(http.StatusNoContent)
	}))
	req := httptest.NewRequest(http.MethodPost, "/api/draft?diagOperationId=beacon-op-1&diagSessionId=tab-1&private=SECRET", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status=%d", rec.Code)
	}
	output := buf.String()
	if !strings.Contains(output, "\"operation_id\":\"beacon-op-1\"") ||
		!strings.Contains(output, "\"session_id\":\"tab-1\"") ||
		!strings.Contains(output, "draft.store.test") || strings.Contains(output, "SECRET") {
		t.Fatalf("unexpected trace log: %s", output)
	}
}
