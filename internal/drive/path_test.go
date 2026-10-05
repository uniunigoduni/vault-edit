package drive

import (
	"context"
	"testing"

	"vaultedit/internal/core"
)

func TestResolveOrCreateFolderCreatesWhenMissing(t *testing.T) {
	client := newFake()
	meta, err := ResolveOrCreateFolder(context.Background(), client, "root", "diary")
	if err != nil {
		t.Fatal(err)
	}
	if meta.Name != "diary" || !meta.IsFolder() {
		t.Fatalf("meta=%#v", meta)
	}
	if len(client.children["root"]) != 1 {
		t.Fatalf("expected folder to be created once, children=%#v", client.children["root"])
	}
}

func TestResolveOrCreateFolderReturnsExisting(t *testing.T) {
	client := newFake()
	client.add("root", core.FileMeta{ID: "f1", Name: "diary", MimeType: core.FolderMimeType}, "")
	meta, err := ResolveOrCreateFolder(context.Background(), client, "root", "diary")
	if err != nil {
		t.Fatal(err)
	}
	if meta.ID != "f1" {
		t.Fatalf("expected existing folder to be reused, got %#v", meta)
	}
	if len(client.children["root"]) != 1 {
		t.Fatalf("expected no new folder created, children=%#v", client.children["root"])
	}
}

func TestResolvePathWalksSegments(t *testing.T) {
	client := newFake()
	client.add("root", core.FileMeta{ID: "templates", Name: "templates", MimeType: core.FolderMimeType}, "")
	client.add("templates", core.FileMeta{ID: "tpl1", Name: "diary-template.md", MimeType: "text/markdown"}, "template body")
	meta, err := ResolvePath(context.Background(), client, "root", "templates/diary-template.md")
	if err != nil {
		t.Fatal(err)
	}
	if meta.ID != "tpl1" {
		t.Fatalf("meta=%#v", meta)
	}
}

func TestResolvePathMissingSegmentReturnsNotFound(t *testing.T) {
	client := newFake()
	_, err := ResolvePath(context.Background(), client, "root", "templates/diary-template.md")
	if err != ErrNotFound {
		t.Fatalf("err=%v", err)
	}
}
