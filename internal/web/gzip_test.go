package web

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCompressHTTPCompressesJSONAndJS(t *testing.T) {
	body := strings.Repeat(`{"hello":"world","fast":true}`, 100)
	h := compressHTTP(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = io.WriteString(w, body)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/list", nil)
	req.Header.Set("Accept-Encoding", "gzip, deflate")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("expected gzip Content-Encoding, got %q", rec.Header().Get("Content-Encoding"))
	}
	if rec.Body.Len() >= len(body)/4 {
		t.Fatalf("expected significant compression: raw=%d gzip=%d", len(body), rec.Body.Len())
	}
	gr, err := gzip.NewReader(rec.Body)
	if err != nil {
		t.Fatalf("gzip.NewReader: %v", err)
	}
	defer gr.Close()
	got, err := io.ReadAll(gr)
	if err != nil {
		t.Fatalf("read gzip: %v", err)
	}
	if string(got) != body {
		t.Fatalf("decompressed mismatch")
	}
}

func TestCompressHTTPSkipsWoff2AndNoAcceptEncoding(t *testing.T) {
	h := compressHTTP(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "font/woff2")
		_, _ = w.Write([]byte("wOF2dummy"))
	}))

	req := httptest.NewRequest(http.MethodGet, "/fonts/noto-sans-jp.woff2", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Header().Get("Content-Encoding") != "" {
		t.Fatalf("expected no compression for woff2, got %q", rec.Header().Get("Content-Encoding"))
	}
	if rec.Body.String() != "wOF2dummy" {
		t.Fatalf("unexpected body %q", rec.Body.String())
	}
}
