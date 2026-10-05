package drive

import (
	"context"
	"testing"

	"vaultedit/internal/core"
)

type fakeClient struct {
	children map[string][]core.FileMeta
	files    map[string]core.FileMeta
	content  map[string]string
	nextID   int
}

func newFake() *fakeClient {
	return &fakeClient{
		children: map[string][]core.FileMeta{"root": {}},
		files:    map[string]core.FileMeta{},
		content:  map[string]string{},
		nextID:   10,
	}
}

func (f *fakeClient) ListChildren(ctx context.Context, parentID string) ([]core.FileMeta, error) {
	return append([]core.FileMeta(nil), f.children[parentID]...), nil
}

func (f *fakeClient) ListFolders(ctx context.Context, parentID string) ([]core.FileMeta, error) {
	return nil, nil
}

func (f *fakeClient) GetMetadata(ctx context.Context, fileID string) (core.FileMeta, error) {
	meta, ok := f.files[fileID]
	if !ok {
		return core.FileMeta{}, ErrNotFound
	}
	return meta, nil
}

func (f *fakeClient) DownloadText(ctx context.Context, fileID string) (string, core.FileMeta, error) {
	meta, err := f.GetMetadata(ctx, fileID)
	return f.content[fileID], meta, err
}

func (f *fakeClient) CreateFolder(ctx context.Context, parentID, name string) (core.FileMeta, error) {
	f.nextID++
	meta := core.FileMeta{ID: "folder-" + name, Name: name, MimeType: core.FolderMimeType, ModifiedTime: "new"}
	f.files[meta.ID] = meta
	f.children[parentID] = append(f.children[parentID], meta)
	return meta, nil
}

func (f *fakeClient) CreateText(ctx context.Context, parentID, name, content string) (core.FileMeta, error) {
	f.nextID++
	meta := core.FileMeta{ID: "new-" + core.UniqueNumberedName("id.md", map[string]bool{}), Name: name, MimeType: "text/markdown", ModifiedTime: "new"}
	meta.ID = "id-" + name
	f.files[meta.ID] = meta
	f.content[meta.ID] = content
	f.children[parentID] = append(f.children[parentID], meta)
	return meta, nil
}

func (f *fakeClient) UpdateText(ctx context.Context, fileID, name, content string) (core.FileMeta, error) {
	meta, ok := f.files[fileID]
	if !ok {
		return core.FileMeta{}, ErrNotFound
	}
	meta.Name = name
	meta.ModifiedTime = "updated"
	f.files[fileID] = meta
	f.content[fileID] = content
	return meta, nil
}

func (f *fakeClient) MoveFolder(ctx context.Context, folderID, oldParentID, newParentID string) (core.FileMeta, error) {
	meta, ok := f.files[folderID]
	if !ok {
		return core.FileMeta{}, ErrNotFound
	}
	siblings := f.children[oldParentID]
	for i, sibling := range siblings {
		if sibling.ID == folderID {
			f.children[oldParentID] = append(siblings[:i], siblings[i+1:]...)
			break
		}
	}
	f.children[newParentID] = append(f.children[newParentID], meta)
	return meta, nil
}

func (f *fakeClient) add(parentID string, meta core.FileMeta, content string) {
	f.files[meta.ID] = meta
	f.content[meta.ID] = content
	f.children[parentID] = append(f.children[parentID], meta)
}

func TestSaveNewUsesNumberedNameOnCollision(t *testing.T) {
	client := newFake()
	client.add("root", core.FileMeta{ID: "1", Name: "note.md", ModifiedTime: "t1"}, "")
	result, err := SaveMarkdown(context.Background(), client, SaveRequest{
		ParentID: "root",
		Name:     "note",
		Content:  "body",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Name != "note (2).md" || !result.Conflict || !result.Created {
		t.Fatalf("result=%#v", result)
	}
}

func TestSaveExistingUpdatesWhenNoConflict(t *testing.T) {
	client := newFake()
	client.add("root", core.FileMeta{ID: "1", Name: "note.md", ModifiedTime: "t1"}, "old")
	result, err := SaveMarkdown(context.Background(), client, SaveRequest{
		ParentID: "root",
		Name:     "note.md",
		Content:  "new",
		Snapshot: &core.FileSnapshot{ID: "1", ParentID: "root", Name: "note.md", ModifiedTime: "t1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Conflict || result.Created || client.content["1"] != "new" {
		t.Fatalf("result=%#v content=%q", result, client.content["1"])
	}
}

func TestSaveExistingRemoteChangedCreatesNumberedCopy(t *testing.T) {
	client := newFake()
	client.add("root", core.FileMeta{ID: "1", Name: "note.md", ModifiedTime: "t2"}, "remote")
	result, err := SaveMarkdown(context.Background(), client, SaveRequest{
		ParentID: "root",
		Name:     "note.md",
		Content:  "local",
		Snapshot: &core.FileSnapshot{ID: "1", ParentID: "root", Name: "note.md", ModifiedTime: "t1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Name != "note (2).md" || !result.Conflict || !result.Created {
		t.Fatalf("result=%#v", result)
	}
}

func TestSaveExistingRemoteDeletedCreatesNumberedCopy(t *testing.T) {
	client := newFake()
	result, err := SaveMarkdown(context.Background(), client, SaveRequest{
		ParentID: "root",
		Name:     "note.md",
		Content:  "local",
		Snapshot: &core.FileSnapshot{ID: "missing", ParentID: "root", Name: "note.md", ModifiedTime: "t1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Name != "note (2).md" || !result.Conflict || !result.Created {
		t.Fatalf("result=%#v", result)
	}
}

func TestSaveExistingRenameCollisionCreatesNumberedCopy(t *testing.T) {
	client := newFake()
	client.add("root", core.FileMeta{ID: "1", Name: "old.md", ModifiedTime: "t1"}, "old")
	client.add("root", core.FileMeta{ID: "2", Name: "note.md", ModifiedTime: "t1"}, "other")
	result, err := SaveMarkdown(context.Background(), client, SaveRequest{
		ParentID: "root",
		Name:     "note.md",
		Content:  "local",
		Snapshot: &core.FileSnapshot{ID: "1", ParentID: "root", Name: "old.md", ModifiedTime: "t1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Name != "note (2).md" || !result.Conflict || !result.Created {
		t.Fatalf("result=%#v", result)
	}
}
