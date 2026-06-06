package draft

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"vaultedit/internal/core"
)

func TestStoreSaveListAndDelete(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "drafts.json"))
	req := SaveRequest{
		ID:              "file:1",
		ParentID:        "root",
		Name:            "note.md",
		Content:         "new",
		OriginalName:    "note.md",
		OriginalContent: "old",
		Snapshot:        &core.FileSnapshot{ID: "1", ParentID: "root", Name: "note.md", ModifiedTime: "t1"},
	}
	if err := store.Save(req); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}
	drafts, err := store.List()
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if len(drafts) != 1 || drafts[0].ID != "file:1" || drafts[0].Snapshot == nil {
		t.Fatalf("drafts=%#v", drafts)
	}

	req.Content = "newer"
	if err := store.Save(req); err != nil {
		t.Fatalf("second Save returned error: %v", err)
	}
	draft, ok, err := store.Get("file:1")
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if !ok || draft.Content != "newer" {
		t.Fatalf("draft=%#v ok=%v", draft, ok)
	}

	if err := store.Delete("file:1"); err != nil {
		t.Fatalf("Delete returned error: %v", err)
	}
	drafts, err = store.List()
	if err != nil {
		t.Fatalf("List after delete returned error: %v", err)
	}
	if len(drafts) != 0 {
		t.Fatalf("drafts after delete=%#v", drafts)
	}
}

func TestStoreDeletesUnchangedDraft(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "drafts.json"))
	changed := SaveRequest{
		ID:              "new:1",
		ParentID:        "root",
		Name:            "note.md",
		Content:         "body",
		OriginalName:    "untitled.md",
		OriginalContent: "",
	}
	if err := store.Save(changed); err != nil {
		t.Fatalf("Save changed returned error: %v", err)
	}
	unchanged := changed
	unchanged.Name = "untitled.md"
	unchanged.Content = ""
	if err := store.Save(unchanged); err != nil {
		t.Fatalf("Save unchanged returned error: %v", err)
	}
	drafts, err := store.List()
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if len(drafts) != 0 {
		t.Fatalf("unchanged draft remained: %#v", drafts)
	}
}

func TestStoreNewAndExistingDrafts(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "drafts.json"))
	if err := store.Save(SaveRequest{ID: "new:1", ParentID: "root", Name: "new.md", Content: "body"}); err != nil {
		t.Fatalf("Save new returned error: %v", err)
	}
	if err := store.Save(SaveRequest{
		ID:              "file:1",
		ParentID:        "root",
		Name:            "old.md",
		Content:         "changed",
		OriginalName:    "old.md",
		OriginalContent: "old",
		Snapshot:        &core.FileSnapshot{ID: "1", ParentID: "root", Name: "old.md", ModifiedTime: "t1"},
	}); err != nil {
		t.Fatalf("Save existing returned error: %v", err)
	}
	drafts, err := store.List()
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if len(drafts) != 2 {
		t.Fatalf("drafts=%#v", drafts)
	}
}

func TestStoreBrokenJSONReturnsError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "drafts.json")
	if err := os.WriteFile(path, []byte("{"), 0600); err != nil {
		t.Fatalf("write broken json: %v", err)
	}
	store := NewStore(path)
	if _, err := store.List(); err == nil {
		t.Fatal("List succeeded for broken JSON")
	} else if errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected not-exist error: %v", err)
	}
}
