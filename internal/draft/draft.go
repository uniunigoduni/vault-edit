package draft

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"vaultedit/internal/diagnostics"

	"vaultedit/internal/core"
)

type Draft struct {
	ID              string             `json:"id"`
	ParentID        string             `json:"parentId"`
	Name            string             `json:"name"`
	Content         string             `json:"content"`
	OriginalName    string             `json:"originalName"`
	OriginalContent string             `json:"originalContent"`
	Snapshot        *core.FileSnapshot `json:"snapshot"`
	UpdatedAt       time.Time          `json:"updatedAt"`
}

type SaveRequest struct {
	ID              string             `json:"id"`
	ParentID        string             `json:"parentId"`
	Name            string             `json:"name"`
	Content         string             `json:"content"`
	OriginalName    string             `json:"originalName"`
	OriginalContent string             `json:"originalContent"`
	Snapshot        *core.FileSnapshot `json:"snapshot"`
}

type Store struct {
	path string
	mu   sync.Mutex
}

func NewStore(path string) *Store {
	return &Store{path: path}
}

func (s *Store) List() ([]Draft, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	drafts, err := s.load()
	if err != nil {
		return nil, err
	}
	if drafts == nil {
		return []Draft{}, nil
	}
	sort.SliceStable(drafts, func(i, j int) bool {
		return drafts[i].UpdatedAt.After(drafts[j].UpdatedAt)
	})
	return drafts, nil
}

func (s *Store) Get(id string) (Draft, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	drafts, err := s.load()
	if err != nil {
		return Draft{}, false, err
	}
	for _, d := range drafts {
		if d.ID == id {
			return d, true, nil
		}
	}
	return Draft{}, false, nil
}

func (s *Store) Save(req SaveRequest) error {
	return s.SaveWithContext(context.Background(), req)
}

func (s *Store) SaveWithContext(ctx context.Context, req SaveRequest) error {
	logger := diagnostics.Logger(ctx)
	started := time.Now()
	req.ID = strings.TrimSpace(req.ID)
	fingerprint := draftFingerprint(req.ID)
	logger.Info("draft.store.save.start", "draft_hash", fingerprint,
		"content_bytes", len(req.Content), "has_snapshot", req.Snapshot != nil)
	if req.ID == "" {
		return errors.New("draft id is required")
	}
	if !hasChanges(req) {
		logger.Info("draft.store.unchanged", "draft_hash", fingerprint)
		return s.DeleteWithContext(ctx, req.ID)
	}

	lockStart := time.Now()
	s.mu.Lock()
	logger.Info("draft.store.lock.acquired", "draft_hash", fingerprint, "wait_ms", time.Since(lockStart).Milliseconds())
	defer s.mu.Unlock()
	drafts, err := s.load()
	if err != nil {
		return err
	}
	next := Draft{
		ID:              req.ID,
		ParentID:        req.ParentID,
		Name:            req.Name,
		Content:         req.Content,
		OriginalName:    req.OriginalName,
		OriginalContent: req.OriginalContent,
		Snapshot:        req.Snapshot,
		UpdatedAt:       time.Now().UTC(),
	}
	replaced := false
	for i := range drafts {
		if drafts[i].ID == req.ID {
			drafts[i] = next
			replaced = true
			break
		}
	}
	if !replaced {
		drafts = append(drafts, next)
	}
	logger.Info("draft.store.disk.write.start", "draft_hash", fingerprint, "count", len(drafts))
	err = s.save(drafts)
	logger.Info("draft.store.save.finish", "draft_hash", fingerprint,
		"duration_ms", time.Since(started).Milliseconds(), "success", err == nil)
	return err
}

func (s *Store) Delete(id string) error {
	return s.DeleteWithContext(context.Background(), id)
}

func (s *Store) DeleteWithContext(ctx context.Context, id string) error {
	logger := diagnostics.Logger(ctx)
	started := time.Now()
	id = strings.TrimSpace(id)
	logger.Info("draft.store.delete.start", "draft_hash", draftFingerprint(id))
	if id == "" {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	drafts, err := s.load()
	if err != nil {
		return err
	}
	next := drafts[:0]
	for _, d := range drafts {
		if d.ID != id {
			next = append(next, d)
		}
	}
	if len(next) == 0 {
		if err := os.Remove(s.path); err != nil && !errors.Is(err, os.ErrNotExist) {
			logger.Warn("draft.store.delete.error", "draft_hash", draftFingerprint(id), "type", "disk_remove")
			return err
		}
		logger.Info("draft.store.delete.finish", "draft_hash", draftFingerprint(id),
			"duration_ms", time.Since(started).Milliseconds())
		return nil
	}
	err = s.save(next)
	logger.Info("draft.store.delete.finish", "draft_hash", draftFingerprint(id),
		"duration_ms", time.Since(started).Milliseconds(), "success", err == nil)
	return err
}

func hasChanges(req SaveRequest) bool {
	return req.Name != req.OriginalName || req.Content != req.OriginalContent
}

func (s *Store) load() ([]Draft, error) {
	b, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if len(strings.TrimSpace(string(b))) == 0 {
		return nil, nil
	}
	var drafts []Draft
	if err := json.Unmarshal(b, &drafts); err != nil {
		return nil, err
	}
	return drafts, nil
}

func (s *Store) save(drafts []Draft) error {
	b, err := json.MarshalIndent(drafts, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

// draftFingerprint correlates store operations without exposing Drive file IDs.
func draftFingerprint(id string) string {
	digest := sha256.Sum256([]byte(id))
	return hex.EncodeToString(digest[:8])
}
