package web

import (
	"archive/zip"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"vaultedit/internal/diagnostics"
)

const (
	diagnosticMaxRequest = 64 * 1024
	diagnosticMaxBatch   = 80
)

var safeDiagnosticToken = regexp.MustCompile("^[A-Za-z0-9_.:-]{1,96}$")

func diagnosticID() string {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		return time.Now().UTC().Format("20060102150405.000000000")
	}
	return hex.EncodeToString(b[:])
}

func cleanDiagnosticToken(s string) string {
	if safeDiagnosticToken.MatchString(s) {
		return s
	}
	return ""
}

type loggedHTTPResponse struct {
	http.ResponseWriter
	status int
}

func (w *loggedHTTPResponse) WriteHeader(status int) {
	if w.status != 0 {
		return
	}
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *loggedHTTPResponse) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(p)
}

func (w *loggedHTTPResponse) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (w *loggedHTTPResponse) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// traceHTTP correlates requests sent by the browser with Go-side processing.
// It intentionally logs only an API route, never query parameters, credentials,
// document content, client IP addresses or request bodies.
func traceHTTP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}
		id := cleanDiagnosticToken(r.Header.Get("X-Vault-Request-ID"))
		if id == "" {
			id = diagnosticID()
		}
		session := cleanDiagnosticToken(r.Header.Get("X-Vault-Session-ID"))
		op := cleanDiagnosticToken(r.Header.Get("X-Vault-Operation-ID"))
		// sendBeacon cannot attach custom headers, so accept allow-listed query
		// correlation tokens for pagehide/visibility-change draft flushes.
		if op == "" {
			op = cleanDiagnosticToken(r.URL.Query().Get("diagOperationId"))
		}
		if session == "" {
			session = cleanDiagnosticToken(r.URL.Query().Get("diagSessionId"))
		}
		r = r.WithContext(diagnostics.WithTrace(r.Context(), diagnostics.Trace{
			RequestID: id, SessionID: session, OperationID: op,
		}))
		w.Header().Set("X-Vault-Request-ID", id)
		start := time.Now()
		route := r.URL.Path
		if !knownDiagnosticRoute(route) {
			route = "/api/unknown"
		}
		slog.Info("http.request.start", "request_id", id, "session_id", session, "operation_id", op,
			"method", r.Method, "route", route)
		rec := &loggedHTTPResponse{ResponseWriter: w}
		defer func() {
			status := rec.status
			if status == 0 {
				status = http.StatusOK
			}
			slog.Info("http.request.finish", "request_id", id, "session_id", session, "operation_id", op,
				"method", r.Method, "route", route, "http_status", status,
				"duration_ms", time.Since(start).Milliseconds())
		}()
		next.ServeHTTP(rec, r)
	})
}

type browserDiagnosticEvent struct {
	SessionID   string  `json:"sessionId"`
	Event       string  `json:"event"`
	At          string  `json:"at"`
	OperationID string  `json:"operationId"`
	RequestID   string  `json:"requestId"`
	Revision    int64   `json:"revision"`
	Pending     int64   `json:"pending"`
	Queue       int64   `json:"queue"`
	ElapsedMS   float64 `json:"elapsedMs"`
	LagMS       float64 `json:"lagMs"`
	Bytes       int64   `json:"bytes"`
	HTTPStatus  int     `json:"httpStatus"`
	ErrorName   string  `json:"errorName"`
	State       string  `json:"state"`
	Category    string  `json:"category"`
}

type browserDiagnosticBatch struct {
	SessionID string                   `json:"sessionId"`
	Events    []browserDiagnosticEvent `json:"events"`
}

func (a *apiServer) diagnosticEvents(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, diagnosticMaxRequest)
	defer r.Body.Close()
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var batch browserDiagnosticBatch
	if err := decoder.Decode(&batch); err != nil {
		writeError(w, http.StatusBadRequest, errors.New("invalid diagnostic payload"))
		return
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		writeError(w, http.StatusBadRequest, errors.New("unexpected trailing diagnostics"))
		return
	}
	session := cleanDiagnosticToken(batch.SessionID)
	if session == "" || len(batch.Events) == 0 || len(batch.Events) > diagnosticMaxBatch {
		writeError(w, http.StatusBadRequest, errors.New("invalid diagnostics batch"))
		return
	}
	for _, e := range batch.Events {
		if cleanDiagnosticToken(e.Event) == "" {
			writeError(w, http.StatusBadRequest, errors.New("invalid diagnostic event"))
			return
		}
	}
	for _, e := range batch.Events {
		// Only allow-listed token strings reach disk.
		eventSession := cleanDiagnosticToken(e.SessionID)
		if eventSession == "" {
			eventSession = session
		}
		slog.Info("browser.event",
			"session_id", eventSession,
			"event", e.Event,
			"client_at", cleanDiagnosticToken(e.At),
			"operation_id", cleanDiagnosticToken(e.OperationID),
			"request_id", cleanDiagnosticToken(e.RequestID),
			"revision", e.Revision,
			"pending", e.Pending,
			"queue", e.Queue,
			"elapsed_ms", e.ElapsedMS,
			"lag_ms", e.LagMS,
			"bytes", e.Bytes,
			"http_status", e.HTTPStatus,
			"error_name", cleanDiagnosticToken(e.ErrorName),
			"state", cleanDiagnosticToken(e.State),
			"category", cleanDiagnosticToken(e.Category))
	}
	writeJSON(w, map[string]bool{"ok": true})
}

// Only predefined API paths are logged to avoid recording user-supplied URLs.
func knownDiagnosticRoute(route string) bool {
	switch route {
	case "/api/status", "/api/login", "/api/logout", "/api/auth/start",
		"/api/auth/complete", "/api/vault/folders", "/api/vault/select", "/api/list",
		"/api/file", "/api/save", "/api/drafts", "/api/draft", "/api/draft/save",
		"/api/folder", "/api/diary/list", "/api/diary/create-today",
		"/api/diary/settings", "/api/diary/folders", "/api/diary/notice",
		"/api/diary/notice/dismiss", "/api/theme", "/api/font", "/api/language",
		"/api/reset", "/api/reset/oauth", "/api/reset/vault",
		"/api/system/cpu-temp", "/api/diagnostics/events", "/api/diagnostics/export":
		return true
	default:
		return false
	}
}

// diagnosticExport returns only allow-listed, locally generated metadata logs.
// Authentication is enforced by the route wrapper. Archive streaming avoids
// accumulating multiple megabytes of logs in memory.
func (a *apiServer) diagnosticExport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	dir := filepath.Join(a.app.Paths.DataDir, "diagnostics")
	entries, err := os.ReadDir(dir)
	if err != nil {
		writeError(w, http.StatusNotFound, fmt.Errorf("diagnostic logs not available"))
		return
	}
	var names []string
	for _, entry := range entries {
		name := entry.Name()
		if !entry.Type().IsRegular() {
			continue
		}
		if name == "events.jsonl" || archivedDiagnosticName.MatchString(name) {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		writeError(w, http.StatusNotFound, fmt.Errorf("diagnostic logs not available"))
		return
	}
	sort.Strings(names)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="vault-edit-server-diagnostics.zip"`)
	zw := zip.NewWriter(w)
	for _, name := range names {
		src, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			slog.Warn("diagnostics.export.file.error", "operation", "open")
			break
		}
		// Snapshot the size so a busy active log never makes the export endless.
		info, statErr := src.Stat()
		if statErr != nil {
			_ = src.Close()
			slog.Warn("diagnostics.export.file.error", "operation", "stat")
			break
		}
		dst, err := zw.Create(name)
		if err == nil {
			_, err = io.CopyN(dst, src, info.Size())
		}
		_ = src.Close()
		if err != nil {
			slog.Warn("diagnostics.export.file.error", "operation", "copy")
			break
		}
	}
	if err := zw.Close(); err != nil {
		slog.Warn("diagnostics.export.close.error")
	}
}

var archivedDiagnosticName = regexp.MustCompile(`^events-[0-9]{8}-[0-9]{6}\.[0-9]{9}\.jsonl$`)
