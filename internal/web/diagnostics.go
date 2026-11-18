package web

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"
)

var diagnosticToken = regexp.MustCompile("^[a-zA-Z0-9_.:-]{1,96}$")

// diagnosticsEvents receives metadata-only browser events.
func (a *apiServer) diagnosticsEvents(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	var batch struct {
		SessionID string           `json:"sessionId"`
		Events    []map[string]any `json:"events"`
	}
	if json.NewDecoder(r.Body).Decode(&batch) != nil ||
		!diagnosticToken.MatchString(batch.SessionID) || len(batch.Events) > 40 {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid diagnostic batch"))
		return
	}
	keys := map[string]bool{"operationId": true, "requestId": true, "revision": true, "pending": true, "queue": true, "elapsedMs": true, "lagMs": true, "bytes": true, "httpStatus": true, "errorName": true, "state": true, "category": true}
	for _, in := range batch.Events {
		event, ok := in["event"].(string)
		if !ok || !diagnosticToken.MatchString(event) {
			continue
		}
		out := map[string]any{"time": time.Now().Format(time.RFC3339Nano), "level": "INFO", "msg": "browser.event", "session_id": batch.SessionID, "event": event}
		for key, value := range in {
			if !keys[key] {
				continue
			}
			target := toSnakeCase(key)
			switch v := value.(type) {
			case string:
				if diagnosticToken.MatchString(v) {
					out[target] = v
				}
			case float64:
				if v >= 0 && v <= 1e9 {
					out[target] = v
				}
			}
		}
		if b, err := json.Marshal(out); err == nil {
			fmt.Println(string(b))
		}
	}
	writeJSON(w, map[string]bool{"ok": true})
}
func toSnakeCase(v string) string {
	var b strings.Builder
	for _, c := range v {
		if c >= 'A' && c <= 'Z' {
			b.WriteByte('_')
			c = c - 'A' + 'a'
		}
		b.WriteRune(c)
	}
	return b.String()
}

type apiResponseStatus struct {
	http.ResponseWriter
	status int
}

func (w *apiResponseStatus) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}
func (w *apiResponseStatus) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(b)
}
func instrumentAPIRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}
		id := r.Header.Get("X-Vault-Request-ID")
		if !diagnosticToken.MatchString(id) {
			var seed [12]byte
			_, _ = rand.Read(seed[:])
			id = hex.EncodeToString(seed[:])
		}
		session := r.Header.Get("X-Vault-Session-ID")
		if !diagnosticToken.MatchString(session) {
			session = ""
		}
		operation := r.Header.Get("X-Vault-Operation-ID")
		if !diagnosticToken.MatchString(operation) {
			operation = ""
		}
		emit := func(event string, status int, duration int64) {
			payload := map[string]any{"time": time.Now().Format(time.RFC3339Nano), "level": "INFO", "msg": event, "request_id": id, "session_id": session, "operation_id": operation, "method": r.Method, "route": r.URL.Path}
			if event == "http.request.finish" {
				payload["http_status"] = status
				payload["duration_ms"] = duration
			}
			if b, err := json.Marshal(payload); err == nil {
				fmt.Println(string(b))
			}
		}
		start := time.Now()
		emit("http.request.start", 0, 0)
		recorder := &apiResponseStatus{ResponseWriter: w}
		next.ServeHTTP(recorder, r)
		if recorder.status == 0 {
			recorder.status = http.StatusOK
		}
		emit("http.request.finish", recorder.status, time.Since(start).Milliseconds())
	})
}
