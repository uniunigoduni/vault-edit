package drive

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"vaultedit/internal/core"
)

// fakeChangeFeedClient implements Client + ChangeFeedClient for exhaustive state-transition
// and round-trip count testing.
type fakeChangeFeedClient struct {
	mu      sync.Mutex
	latency time.Duration

	items   map[string]core.FileMeta
	parents map[string]string
	content map[string]string
	changes []ChangeEvent

	pageSize         int
	minValidTokenIdx int

	startTokenErr   error
	listChangesErr  error
	listChildrenErr error
	updateErr       error

	startTokenCalls   atomic.Int64
	listChangesCalls  atomic.Int64
	listChildrenCalls atomic.Int64
	getMetadataCalls  atomic.Int64
	updateTextCalls   atomic.Int64
	createTextCalls   atomic.Int64
}

func newFakeChangeFeedClient(latency time.Duration) *fakeChangeFeedClient {
	return &fakeChangeFeedClient{
		latency: latency,
		items:   make(map[string]core.FileMeta),
		parents: make(map[string]string),
		content: make(map[string]string),
	}
}

func (f *fakeChangeFeedClient) sleep() {
	if f.latency > 0 {
		time.Sleep(f.latency)
	}
}

func (f *fakeChangeFeedClient) seedFolder(id, parentID, name string) core.FileMeta {
	f.mu.Lock()
	defer f.mu.Unlock()
	m := core.FileMeta{ID: id, Name: name, MimeType: core.FolderMimeType, ModifiedTime: "2026-12-01T00:00:00Z"}
	f.items[id] = m
	f.parents[id] = parentID
	return m
}

func (f *fakeChangeFeedClient) seedFile(id, parentID, name, body, modTime string) core.FileMeta {
	f.mu.Lock()
	defer f.mu.Unlock()
	m := core.FileMeta{ID: id, Name: name, MimeType: "text/markdown", ModifiedTime: modTime, Size: int64(len(body))}
	f.items[id] = m
	f.parents[id] = parentID
	f.content[id] = body
	return m
}

func (f *fakeChangeFeedClient) emitExternalChange(ev ChangeEvent) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if ev.Removed || ev.File == nil || ev.File.Trashed {
		delete(f.items, ev.FileID)
		delete(f.parents, ev.FileID)
	} else {
		f.items[ev.FileID] = *ev.File
		if len(ev.Parents) > 0 {
			f.parents[ev.FileID] = ev.Parents[0]
		}
	}
	f.changes = append(f.changes, ev)
}

func (f *fakeChangeFeedClient) GetStartPageToken(ctx context.Context) (string, error) {
	f.startTokenCalls.Add(1)
	f.sleep()
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.startTokenErr != nil {
		return "", f.startTokenErr
	}
	return strconv.Itoa(len(f.changes)), nil
}

func (f *fakeChangeFeedClient) ListChanges(ctx context.Context, pageToken string) (ChangePage, error) {
	f.listChangesCalls.Add(1)
	f.sleep()
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.listChangesErr != nil {
		return ChangePage{}, f.listChangesErr
	}
	idx, err := strconv.Atoi(pageToken)
	if err != nil || idx < f.minValidTokenIdx || idx > len(f.changes) {
		return ChangePage{}, ErrInvalidPageToken
	}
	end := len(f.changes)
	if f.pageSize > 0 && idx+f.pageSize < end {
		end = idx + f.pageSize
	}
	batch := append([]ChangeEvent(nil), f.changes[idx:end]...)
	if end < len(f.changes) {
		return ChangePage{Changes: batch, NextPageToken: strconv.Itoa(end)}, nil
	}
	return ChangePage{Changes: batch, NewStartPageToken: strconv.Itoa(end)}, nil
}

func (f *fakeChangeFeedClient) ListChildren(ctx context.Context, parentID string) ([]core.FileMeta, error) {
	f.listChildrenCalls.Add(1)
	f.sleep()
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.listChildrenErr != nil {
		return nil, f.listChildrenErr
	}
	out := make([]core.FileMeta, 0)
	for id, p := range f.parents {
		if p == parentID {
			if m, ok := f.items[id]; ok && !m.Trashed {
				out = append(out, m)
			}
		}
	}
	return out, nil
}

func (f *fakeChangeFeedClient) ListFolders(ctx context.Context, parentID string) ([]core.FileMeta, error) {
	kids, err := f.ListChildren(ctx, parentID)
	if err != nil {
		return nil, err
	}
	var out []core.FileMeta
	for _, k := range kids {
		if k.IsFolder() {
			out = append(out, k)
		}
	}
	return out, nil
}

func (f *fakeChangeFeedClient) GetMetadata(ctx context.Context, fileID string) (core.FileMeta, error) {
	f.getMetadataCalls.Add(1)
	f.sleep()
	f.mu.Lock()
	defer f.mu.Unlock()
	m, ok := f.items[fileID]
	if !ok {
		return core.FileMeta{}, ErrNotFound
	}
	return m, nil
}

func (f *fakeChangeFeedClient) DownloadText(ctx context.Context, fileID string) (string, core.FileMeta, error) {
	m, err := f.GetMetadata(ctx, fileID)
	if err != nil {
		return "", core.FileMeta{}, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.content[fileID], m, nil
}

func (f *fakeChangeFeedClient) CreateFolder(ctx context.Context, parentID, name string) (core.FileMeta, error) {
	f.sleep()
	f.mu.Lock()
	defer f.mu.Unlock()
	id := fmt.Sprintf("fld-%d", len(f.items)+1)
	m := core.FileMeta{ID: id, Name: name, MimeType: core.FolderMimeType, ModifiedTime: "2026-12-08T00:00:00Z"}
	f.items[id] = m
	f.parents[id] = parentID
	f.changes = append(f.changes, ChangeEvent{FileID: id, File: &m, Parents: []string{parentID}})
	return m, nil
}

func (f *fakeChangeFeedClient) CreateText(ctx context.Context, parentID, name, content string) (core.FileMeta, error) {
	f.createTextCalls.Add(1)
	f.sleep()
	f.mu.Lock()
	defer f.mu.Unlock()
	id := fmt.Sprintf("file-%d", len(f.items)+1)
	m := core.FileMeta{ID: id, Name: name, MimeType: "text/markdown", ModifiedTime: "2026-12-08T00:00:01Z", Size: int64(len(content))}
	f.items[id] = m
	f.parents[id] = parentID
	f.content[id] = content
	f.changes = append(f.changes, ChangeEvent{FileID: id, File: &m, Parents: []string{parentID}})
	return m, nil
}

func (f *fakeChangeFeedClient) UpdateText(ctx context.Context, fileID, name, content string) (core.FileMeta, error) {
	f.updateTextCalls.Add(1)
	f.sleep()
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.updateErr != nil {
		return core.FileMeta{}, f.updateErr
	}
	m, ok := f.items[fileID]
	if !ok {
		return core.FileMeta{}, ErrNotFound
	}
	m.Name = name
	m.ModifiedTime = fmt.Sprintf("2026-12-08T00:00:%02dZ", f.updateTextCalls.Load()+1)
	m.Size = int64(len(content))
	f.items[fileID] = m
	f.content[fileID] = content
	f.changes = append(f.changes, ChangeEvent{FileID: fileID, File: &m, Parents: []string{f.parents[fileID]}})
	return m, nil
}

func (f *fakeChangeFeedClient) MoveFolder(ctx context.Context, folderID, oldParentID, newParentID string) (core.FileMeta, error) {
	f.sleep()
	f.mu.Lock()
	defer f.mu.Unlock()
	m, ok := f.items[folderID]
	if !ok {
		return core.FileMeta{}, ErrNotFound
	}
	f.parents[folderID] = newParentID
	f.changes = append(f.changes, ChangeEvent{FileID: folderID, File: &m, Parents: []string{newParentID}})
	return m, nil
}

func TestVaultIndexNeverHidesErrors(t *testing.T) {
	ctx := context.Background()
	fake := newFakeChangeFeedClient(0)
	fake.seedFile("f1", "root", "note.md", "hello", "t1")
	idx := NewVaultIndex(fake, "root")

	// 1. GetStartPageToken failure must fail loudly (not initialize).
	fake.startTokenErr = errors.New("oauth expired")
	if _, err := idx.ListChildren(ctx, "root"); err == nil {
		t.Fatal("expected error when GetStartPageToken fails")
	}
	fake.startTokenErr = nil

	// 2. Successful initial sync.
	kids, err := idx.ListChildren(ctx, "root")
	if err != nil || len(kids) != 1 {
		t.Fatalf("initial ListChildren err=%v kids=%v", err, kids)
	}

	// 3. Subsequent ListChanges failure MUST NOT return stale cached data.
	fake.listChangesErr = errors.New("503 drive unavailable")
	if _, err := idx.ListChildren(ctx, "root"); err == nil {
		t.Fatal("ListChildren hid ListChanges error behind stale cache")
	}
	if _, err := idx.CollectMarkdownUnder(ctx, "root"); err == nil {
		t.Fatal("CollectMarkdownUnder hid ListChanges error behind stale cache")
	}
	if _, _, _, err := idx.CheckSaveState(ctx, "f1", "root"); err == nil {
		t.Fatal("CheckSaveState hid ListChanges error behind stale cache")
	}
	fake.listChangesErr = nil
}

func TestVaultIndexExhaustiveStateTransitions(t *testing.T) {
	ctx := context.Background()
	fake := newFakeChangeFeedClient(0)
	fake.pageSize = 2 // force multi-page changes.list pagination
	fake.seedFolder("diary", "root", "diary")
	fake.seedFolder("m1", "diary", "2026-12")
	fake.seedFile("f1", "m1", "2026-12-07.md", "day7", "t1")
	fake.seedFolder("outside", "other-root", "outside")
	fake.seedFile("ext-sub-file", "outside-moved", "imported.md", "from-outside", "t1")

	idx := NewVaultIndex(fake, "root")
	entries, err := idx.CollectMarkdownUnder(ctx, "diary")
	if err != nil || len(entries) != 1 || entries[0].File.ID != "f1" {
		t.Fatalf("initial collect err=%v entries=%v", err, entries)
	}

	// External create + rename + noise outside vault + folder moved in from outside + file moved out + trashed
	f2 := core.FileMeta{ID: "f2", Name: "2026-12-08.md", MimeType: "text/markdown", ModifiedTime: "t2"}
	fake.emitExternalChange(ChangeEvent{FileID: "f2", File: &f2, Parents: []string{"m1"}})

	noise := core.FileMeta{ID: "noise", Name: "secret.md", MimeType: "text/markdown", ModifiedTime: "t2"}
	fake.emitExternalChange(ChangeEvent{FileID: "noise", File: &noise, Parents: []string{"outside"}})

	f1Renamed := core.FileMeta{ID: "f1", Name: "2026-12-07 (edited).md", MimeType: "text/markdown", ModifiedTime: "t3"}
	fake.emitExternalChange(ChangeEvent{FileID: "f1", File: &f1Renamed, Parents: []string{"m1"}})

	movedInFolder := core.FileMeta{ID: "outside-moved", Name: "2026-11", MimeType: core.FolderMimeType, ModifiedTime: "t4"}
	fake.emitExternalChange(ChangeEvent{FileID: "outside-moved", File: &movedInFolder, Parents: []string{"diary"}})

	entries, err = idx.CollectMarkdownUnder(ctx, "diary")
	if err != nil {
		t.Fatalf("after changes collect err=%v", err)
	}
	gotIDs := map[string]string{}
	for _, e := range entries {
		gotIDs[e.File.ID] = e.File.Name
	}
	if len(gotIDs) != 3 || gotIDs["f1"] != "2026-12-07 (edited).md" || gotIDs["f2"] != "2026-12-08.md" || gotIDs["ext-sub-file"] != "imported.md" {
		t.Fatalf("unexpected entries after transitions: %v", gotIDs)
	}
	if _, leaked := gotIDs["noise"]; leaked {
		t.Fatalf("outside-vault noise leaked into index: %v", gotIDs)
	}

	// Move f2 outside vault -> must disappear
	fake.emitExternalChange(ChangeEvent{FileID: "f2", File: &f2, Parents: []string{"outside"}})
	// Trash f1 -> must disappear
	f1Trashed := f1Renamed
	f1Trashed.Trashed = true
	fake.emitExternalChange(ChangeEvent{FileID: "f1", File: &f1Trashed, Parents: []string{"m1"}})

	entries, err = idx.CollectMarkdownUnder(ctx, "diary")
	if err != nil || len(entries) != 1 || entries[0].File.ID != "ext-sub-file" {
		t.Fatalf("after move-out & trash expected only ext-sub-file, got err=%v entries=%v", err, entries)
	}

	// Expired pageToken (410) -> must auto-rebuild and succeed
	fake.minValidTokenIdx = len(fake.changes) + 1
	f3 := core.FileMeta{ID: "f3", Name: "2026-12-09.md", MimeType: "text/markdown", ModifiedTime: "t5"}
	fake.emitExternalChange(ChangeEvent{FileID: "f3", File: &f3, Parents: []string{"m1"}})
	fake.minValidTokenIdx = len(fake.changes) // invalidate old token, keep new startToken valid
	entries, err = idx.CollectMarkdownUnder(ctx, "diary")
	if err != nil || len(entries) != 2 {
		t.Fatalf("after ErrInvalidPageToken rebuild expected 2 entries, got err=%v entries=%v", err, entries)
	}
}

func TestVaultIndexRoundTripReduction30Folders(t *testing.T) {
	ctx := context.Background()
	fake := newFakeChangeFeedClient(0)
	fake.seedFolder("diary", "root", "diary")
	for i := 1; i <= 30; i++ {
		fid := fmt.Sprintf("m-%02d", i)
		fake.seedFolder(fid, "diary", fmt.Sprintf("2025-%02d", i))
		fake.seedFile(fmt.Sprintf("note-%02d", i), fid, fmt.Sprintf("2025-01-%02d.md", (i%28)+1), "hello", "t1")
	}

	idx := NewVaultIndex(fake, "root")
	// Warm initial scan
	if err := idx.Sync(ctx); err != nil {
		t.Fatalf("initial sync: %v", err)
	}

	// Reset counters and verify steady-state diary list takes EXACTLY 1 Drive API call (changes.list)
	fake.listChildrenCalls.Store(0)
	fake.listChangesCalls.Store(0)
	fake.getMetadataCalls.Store(0)
	fake.updateTextCalls.Store(0)

	entries, err := idx.CollectMarkdownUnder(ctx, "diary")
	if err != nil || len(entries) != 30 {
		t.Fatalf("CollectMarkdownUnder err=%v len=%d", err, len(entries))
	}
	if got := fake.listChangesCalls.Load() + fake.listChildrenCalls.Load(); got != 1 {
		t.Fatalf("expected exactly 1 Drive API round-trip for 30-folder diary list, got %d (changes=%d, listChildren=%d)",
			got, fake.listChangesCalls.Load(), fake.listChildrenCalls.Load())
	}

	// Verify SaveMarkdown with VaultIndex takes EXACTLY 2 Drive API calls (1 changes.list + 1 UpdateText)
	// and detects remote conflict if another device edits the file.
	fake.listChangesCalls.Store(0)
	fake.listChildrenCalls.Store(0)
	fake.getMetadataCalls.Store(0)
	fake.updateTextCalls.Store(0)

	res, err := SaveMarkdown(ctx, fake, SaveRequest{
		ParentID: "m-01",
		Name:     "2025-01-02.md",
		Content:  "updated body",
		Snapshot: &core.FileSnapshot{ID: "note-01", ParentID: "m-01", Name: "2025-01-02.md", ModifiedTime: "t1"},
		Index:    idx,
	})
	if err != nil || res.Conflict {
		t.Fatalf("SaveMarkdown err=%v res=%#v", err, res)
	}
	totalSaveCalls := fake.listChangesCalls.Load() + fake.listChildrenCalls.Load() + fake.getMetadataCalls.Load() + fake.updateTextCalls.Load()
	if totalSaveCalls != 2 || fake.listChangesCalls.Load() != 1 || fake.updateTextCalls.Load() != 1 {
		t.Fatalf("expected 2 Drive calls (1 changes.list + 1 update), got total=%d changes=%d list=%d meta=%d update=%d",
			totalSaveCalls, fake.listChangesCalls.Load(), fake.listChildrenCalls.Load(), fake.getMetadataCalls.Load(), fake.updateTextCalls.Load())
	}

	// Simulate remote edit on note-01 -> SaveMarkdown with old snapshot MUST detect conflict and create numbered copy!
	remoteEdited := core.FileMeta{ID: "note-01", Name: "2025-01-02.md", MimeType: "text/markdown", ModifiedTime: "t-remote-edit"}
	fake.emitExternalChange(ChangeEvent{FileID: "note-01", File: &remoteEdited, Parents: []string{"m-01"}})

	conflictRes, err := SaveMarkdown(ctx, fake, SaveRequest{
		ParentID: "m-01",
		Name:     "2025-01-02.md",
		Content:  "my conflicting edit",
		Snapshot: &core.FileSnapshot{ID: "note-01", ParentID: "m-01", Name: "2025-01-02.md", ModifiedTime: res.File.ModifiedTime},
		Index:    idx,
	})
	if err != nil || !conflictRes.Conflict || !conflictRes.Created {
		t.Fatalf("expected conflict copy when remote edited, got err=%v res=%#v", err, conflictRes)
	}
}
