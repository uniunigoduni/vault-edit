package diary

import (
	"context"
	"fmt"
	"testing"
	"time"

	"vaultedit/internal/core"
	"vaultedit/internal/drive"
)

type fakeClient struct {
	children map[string][]core.FileMeta
	files    map[string]core.FileMeta
	content  map[string]string
	next     int
}

func newFakeClient() *fakeClient {
	return &fakeClient{
		children: map[string][]core.FileMeta{"root": {}},
		files:    map[string]core.FileMeta{},
		content:  map[string]string{},
	}
}

func (c *fakeClient) newID() string {
	c.next++
	return fmt.Sprintf("id-%d", c.next)
}

func (c *fakeClient) addFolder(parentID, name string) core.FileMeta {
	meta := core.FileMeta{ID: c.newID(), Name: name, MimeType: core.FolderMimeType, ModifiedTime: "t"}
	c.files[meta.ID] = meta
	c.children[meta.ID] = []core.FileMeta{}
	c.children[parentID] = append(c.children[parentID], meta)
	return meta
}

func (c *fakeClient) addFile(parentID, name, content string) core.FileMeta {
	meta := core.FileMeta{ID: c.newID(), Name: name, MimeType: "text/markdown", ModifiedTime: "t"}
	c.files[meta.ID] = meta
	c.content[meta.ID] = content
	c.children[parentID] = append(c.children[parentID], meta)
	return meta
}

func (c *fakeClient) ListChildren(ctx context.Context, parentID string) ([]core.FileMeta, error) {
	return append([]core.FileMeta(nil), c.children[parentID]...), nil
}

func (c *fakeClient) ListFolders(ctx context.Context, parentID string) ([]core.FileMeta, error) {
	var out []core.FileMeta
	for _, child := range c.children[parentID] {
		if child.IsFolder() {
			out = append(out, child)
		}
	}
	return out, nil
}

func (c *fakeClient) GetMetadata(ctx context.Context, fileID string) (core.FileMeta, error) {
	meta, ok := c.files[fileID]
	if !ok {
		return core.FileMeta{}, drive.ErrNotFound
	}
	return meta, nil
}

func (c *fakeClient) DownloadText(ctx context.Context, fileID string) (string, core.FileMeta, error) {
	meta, err := c.GetMetadata(ctx, fileID)
	return c.content[fileID], meta, err
}

func (c *fakeClient) CreateFolder(ctx context.Context, parentID, name string) (core.FileMeta, error) {
	return c.addFolder(parentID, name), nil
}

func (c *fakeClient) CreateText(ctx context.Context, parentID, name, content string) (core.FileMeta, error) {
	return c.addFile(parentID, name, content), nil
}

func (c *fakeClient) UpdateText(ctx context.Context, fileID, name, content string) (core.FileMeta, error) {
	meta, ok := c.files[fileID]
	if !ok {
		return core.FileMeta{}, drive.ErrNotFound
	}
	meta.Name = name
	c.files[fileID] = meta
	c.content[fileID] = content
	return meta, nil
}

func (c *fakeClient) MoveFolder(ctx context.Context, folderID, oldParentID, newParentID string) (core.FileMeta, error) {
	meta, ok := c.files[folderID]
	if !ok {
		return core.FileMeta{}, drive.ErrNotFound
	}
	siblings := c.children[oldParentID]
	for i, sibling := range siblings {
		if sibling.ID == folderID {
			c.children[oldParentID] = append(siblings[:i], siblings[i+1:]...)
			break
		}
	}
	c.children[newParentID] = append(c.children[newParentID], meta)
	return meta, nil
}

func TestEnsureTodayDiaryCreatesFolderChainAndFile(t *testing.T) {
	client := newFakeClient()
	created, file, parentID, err := EnsureTodayDiary(context.Background(), client, "root", Settings{})
	if err != nil {
		t.Fatal(err)
	}
	if !created {
		t.Fatal("expected created=true")
	}
	today := time.Now().Format("2006-01-02")
	if file.Name != today+".md" {
		t.Fatalf("file.Name=%q", file.Name)
	}
	rootChildren := client.children["root"]
	if len(rootChildren) != 1 || rootChildren[0].Name != DefaultRootFolder {
		t.Fatalf("expected single %q folder under root, got %#v", DefaultRootFolder, rootChildren)
	}
	monthFolder := client.children[rootChildren[0].ID]
	if len(monthFolder) != 1 || monthFolder[0].ID != parentID {
		t.Fatalf("expected parentID=%q to be the month folder, got %#v", parentID, monthFolder)
	}
}

func TestEnsureTodayDiarySkipsWhenAlreadyExists(t *testing.T) {
	client := newFakeClient()
	root := client.addFolder("root", DefaultRootFolder)
	month := client.addFolder(root.ID, time.Now().Format("2006-01"))
	today := time.Now().Format("2006-01-02")
	existing := client.addFile(month.ID, today+" 振り返り.md", "existing content")

	created, file, parentID, err := EnsureTodayDiary(context.Background(), client, "root", Settings{})
	if err != nil {
		t.Fatal(err)
	}
	if created {
		t.Fatal("expected created=false when a file for today already exists")
	}
	if file.ID != existing.ID {
		t.Fatalf("expected existing file to be returned, got %#v", file)
	}
	if parentID != month.ID {
		t.Fatalf("parentID=%q, want %q", parentID, month.ID)
	}
	if len(client.children[month.ID]) != 1 {
		t.Fatalf("expected no new file created, children=%#v", client.children[month.ID])
	}
}

func TestCreateManualDiaryAppendsSuffixWhenTodayExists(t *testing.T) {
	client := newFakeClient()
	root := client.addFolder("root", DefaultRootFolder)
	month := client.addFolder(root.ID, time.Now().Format("2006-01"))
	today := time.Now().Format("2006-01-02")
	client.addFile(month.ID, today+".md", "")

	file, parentID, err := CreateManualDiary(context.Background(), client, "root", Settings{})
	if err != nil {
		t.Fatal(err)
	}
	if file.Name != today+" (2).md" {
		t.Fatalf("file.Name=%q", file.Name)
	}
	if parentID != month.ID {
		t.Fatalf("parentID=%q, want %q", parentID, month.ID)
	}
}

func TestEnsureTodayDiaryAppliesTemplate(t *testing.T) {
	client := newFakeClient()
	templates := client.addFolder("root", "templates")
	client.addFile(templates.ID, "diary.md", "# Template body")

	_, file, _, err := EnsureTodayDiary(context.Background(), client, "root", Settings{TemplateFile: "templates/diary.md"})
	if err != nil {
		t.Fatal(err)
	}
	if client.content[file.ID] != "# Template body" {
		t.Fatalf("content=%q", client.content[file.ID])
	}
}

func TestArchiveOldYearFoldersMovesPastYearMonths(t *testing.T) {
	client := newFakeClient()
	root := client.addFolder("root", DefaultRootFolder)
	oldMonth := client.addFolder(root.ID, "2000-01")
	currentMonth := client.addFolder(root.ID, time.Now().Format("2006-01"))

	if err := ArchiveOldYearFolders(context.Background(), client, "root", Settings{}); err != nil {
		t.Fatal(err)
	}

	rootChildren := client.children[root.ID]
	for _, child := range rootChildren {
		if child.ID == oldMonth.ID {
			t.Fatalf("expected 2000-01 to be moved out of root, still present: %#v", rootChildren)
		}
	}
	found := false
	for _, child := range rootChildren {
		if child.Name == "2000" {
			yearChildren := client.children[child.ID]
			if len(yearChildren) != 1 || yearChildren[0].ID != oldMonth.ID {
				t.Fatalf("expected 2000-01 under 2000, got %#v", yearChildren)
			}
			found = true
		}
	}
	if !found {
		t.Fatalf("expected a 2000 year folder to be created, root children=%#v", rootChildren)
	}
	// The current month folder must be untouched.
	stillPresent := false
	for _, child := range client.children[root.ID] {
		if child.ID == currentMonth.ID {
			stillPresent = true
		}
	}
	if !stillPresent {
		t.Fatal("expected current month folder to remain directly under root")
	}
}

func TestListDiaryEntriesOrdersNewestFirstWithDayBoundary(t *testing.T) {
	client := newFakeClient()
	root := client.addFolder("root", DefaultRootFolder)
	month := client.addFolder(root.ID, "2026-01")
	client.addFile(month.ID, "2026-01-05.md", "")
	client.addFile(month.ID, "2026-01-05 続き.md", "")
	client.addFile(month.ID, "2026-01-03.md", "")

	entries, err := ListDiaryEntries(context.Background(), client, "root", Settings{})
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 {
		t.Fatalf("entries=%#v", entries)
	}
	if entries[0].Date != "2026-01-05" || entries[1].Date != "2026-01-05" || entries[2].Date != "2026-01-03" {
		t.Fatalf("expected newest-first ordering by date, got %#v", entries)
	}
	if entries[0].DayBoundary {
		t.Fatal("first same-day entry should not be a day boundary")
	}
	if !entries[1].DayBoundary {
		t.Fatal("last same-day entry should be a day boundary")
	}
	if !entries[2].DayBoundary {
		t.Fatal("last entry overall should be a day boundary")
	}
}

func TestListDiaryEntriesReturnsEmptyWhenRootMissing(t *testing.T) {
	client := newFakeClient()
	entries, err := ListDiaryEntries(context.Background(), client, "root", Settings{})
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("entries=%#v", entries)
	}
}

func TestValidSettingsKeepsVaultRootSentinel(t *testing.T) {
	settings := ValidSettings(Settings{RootFolder: VaultRootFolder})
	if settings.RootFolder != VaultRootFolder {
		t.Fatalf("RootFolder=%q, want %q", settings.RootFolder, VaultRootFolder)
	}
}

func TestEnsureTodayDiaryUsesVaultRootDirectly(t *testing.T) {
	client := newFakeClient()
	_, file, parentID, err := EnsureTodayDiary(context.Background(), client, "root", Settings{RootFolder: VaultRootFolder})
	if err != nil {
		t.Fatal(err)
	}
	today := time.Now().Format("2006-01-02")
	if file.Name != today+".md" {
		t.Fatalf("file.Name=%q", file.Name)
	}
	rootChildren := client.children["root"]
	monthName := time.Now().Format("2006-01")
	if len(rootChildren) != 1 || rootChildren[0].Name != monthName {
		t.Fatalf("expected the month folder directly under the vault root, got %#v", rootChildren)
	}
	if rootChildren[0].ID != parentID {
		t.Fatalf("parentID=%q, want %q", parentID, rootChildren[0].ID)
	}
}

func TestListDiaryEntriesFindsFilesUnderVaultRoot(t *testing.T) {
	client := newFakeClient()
	month := client.addFolder("root", "2026-01")
	client.addFile(month.ID, "2026-01-05.md", "")

	entries, err := ListDiaryEntries(context.Background(), client, "root", Settings{RootFolder: VaultRootFolder})
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Date != "2026-01-05" {
		t.Fatalf("entries=%#v", entries)
	}
}
