package diagnostics

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestDiagnosticsWritesPrivateJSONL(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix file permissions and open-file deletion semantics are not available on Windows")
	}
	dir := t.TempDir()
	logger, err := NewLogger(dir)
	if err != nil {
		t.Fatal(err)
	}
	logger.Info("diagnostics.test", "request_id", "req-1")
	path := filepath.Join(dir, "diagnostics", "events.jsonl")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "diagnostics.test") || !strings.Contains(string(body), "req-1") {
		t.Fatalf("missing structured event: %q", body)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("file mode=%o, want 600", info.Mode().Perm())
	}
}

func TestDiagnosticsRotatesOversizedLog(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix file permissions and open-file deletion semantics are not available on Windows")
	}
	dir := t.TempDir()
	writer := &rollingWriter{dir: dir}
	if err := writer.open(time.Now()); err != nil {
		t.Fatal(err)
	}
	_, err := writer.Write([]byte(strings.Repeat("x", maxFileSize+4)))
	if err != nil {
		t.Fatal(err)
	}
	_, err = writer.Write([]byte("next\n"))
	if err != nil {
		t.Fatal(err)
	}
	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) < 2 {
		t.Fatalf("expected rotation, found %d files", len(files))
	}
}
