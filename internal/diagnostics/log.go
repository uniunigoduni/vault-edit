package diagnostics

import (
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	maxFileSize  = 5 * 1024 * 1024
	maxFiles     = 14
	retainDays   = 7
)

// NewLogger mirrors structured events to stderr (captured by journald under systemd) and a bounded,
// owner-only JSONL file. Logging must not prevent vault-edit from starting.
func NewLogger(dataDir string) (*slog.Logger, error) {
	dir := filepath.Join(dataDir, "diagnostics")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	writer := &rollingWriter{dir: dir}
	if err := writer.open(time.Now()); err != nil {
		return nil, err
	}
	return slog.New(slog.NewJSONHandler(io.MultiWriter(os.Stderr, writer), &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})), nil
}

type rollingWriter struct {
	mu   sync.Mutex
	dir  string
	file *os.File
	day  string
	size int64
}

func (w *rollingWriter) open(now time.Time) error {
	w.day = now.Local().Format("20060102")
	path := filepath.Join(w.dir, "events.jsonl")
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0600)
	if err != nil {
		return err
	}
	w.file = f
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return err
	}
	w.size = info.Size()
	w.prune(now)
	return nil
}

func (w *rollingWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	now := time.Now()
	if w.file == nil {
		return 0, errors.New("diagnostics writer closed")
	}
	if now.Local().Format("20060102") != w.day || w.size+int64(len(p)) > maxFileSize {
		if err := w.rotate(now); err != nil {
			return 0, err
		}
	}
	n, err := w.file.Write(p)
	w.size += int64(n)
	return n, err
}

func (w *rollingWriter) rotate(now time.Time) error {
	_ = w.file.Close()
	old := filepath.Join(w.dir, "events.jsonl")
	newName := "events-" + w.day + "-" + time.Now().Format("150405.000000000") + ".jsonl"
	if err := os.Rename(old, filepath.Join(w.dir, newName)); err != nil && !os.IsNotExist(err) {
		return err
	}
	w.file = nil
	return w.open(now)
}

func (w *rollingWriter) prune(now time.Time) {
	entries, err := os.ReadDir(w.dir)
	if err != nil {
		return
	}
	type archived struct {
		name string
		mod  time.Time
	}
	var history []archived
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasPrefix(name, "events-") || !strings.HasSuffix(name, ".jsonl") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		path := filepath.Join(w.dir, name)
		if info.ModTime().Before(now.AddDate(0, 0, -retainDays)) {
			_ = os.Remove(path)
			continue
		}
		history = append(history, archived{name, info.ModTime()})
	}
	sort.Slice(history, func(i, j int) bool { return history[i].mod.After(history[j].mod) })
	if len(history) >= maxFiles {
		for _, entry := range history[maxFiles-1:] {
			_ = os.Remove(filepath.Join(w.dir, entry.name))
		}
	}
}
