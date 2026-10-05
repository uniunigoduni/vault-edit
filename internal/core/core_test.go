package core

import "testing"

func TestBuildExplorerEntriesOrder(t *testing.T) {
	files := []FileMeta{
		{ID: "b-md", Name: "b.md", MimeType: "text/markdown"},
		{ID: "z", Name: "z.txt", MimeType: "text/plain"},
		{ID: "a-folder", Name: "A", MimeType: FolderMimeType},
		{ID: "a-md", Name: "a.md", MimeType: "text/markdown"},
		{ID: "b-folder", Name: "b", MimeType: FolderMimeType},
	}
	entries := BuildExplorerEntries(files, true)
	want := []EntryKind{EntryParent, EntryNewFolder, EntryFolder, EntryFolder, EntryNewMD, EntryMD, EntryMD, EntryOther}
	if len(entries) != len(want) {
		t.Fatalf("len(entries)=%d want %d", len(entries), len(want))
	}
	for i, kind := range want {
		if entries[i].Kind != kind {
			t.Fatalf("entries[%d].Kind=%s want %s", i, entries[i].Kind, kind)
		}
	}
	if entries[2].Name != "A" || entries[3].Name != "b" || entries[5].Name != "a.md" {
		t.Fatalf("unexpected ordering: %#v", entries)
	}
	if entries[1].Name != "このフォルダに子フォルダを新規作成" {
		t.Fatalf("new folder label=%q", entries[1].Name)
	}
	if entries[4].Name != "このフォルダにmdファイルを新規作成" {
		t.Fatalf("new md label=%q", entries[4].Name)
	}
}

func TestNewMDIndex(t *testing.T) {
	entries := BuildExplorerEntries(nil, false)
	if got := NewMDIndex(entries); got != 1 {
		t.Fatalf("NewMDIndex=%d want 1", got)
	}
}

func TestUniqueNumberedName(t *testing.T) {
	existing := map[string]bool{
		"note.md":     true,
		"note (2).md": true,
	}
	if got := UniqueNumberedName("note.md", existing); got != "note (3).md" {
		t.Fatalf("UniqueNumberedName=%q", got)
	}
	if got := UniqueNumberedName("free.md", existing); got != "free.md" {
		t.Fatalf("UniqueNumberedName free=%q", got)
	}
}

func TestValidMarkdownBaseName(t *testing.T) {
	valid := []string{"note", "note.md", "日本語メモ"}
	for _, name := range valid {
		if !ValidMarkdownBaseName(name) {
			t.Fatalf("%q should be valid", name)
		}
	}
	invalid := []string{"", "  ", "dir/note", `dir\note`, "bad\x01"}
	for _, name := range invalid {
		if ValidMarkdownBaseName(name) {
			t.Fatalf("%q should be invalid", name)
		}
	}
}

func TestEscapeDriveQueryValue(t *testing.T) {
	got := EscapeDriveQueryValue(`a'b\c`)
	want := `a\'b\\c`
	if got != want {
		t.Fatalf("EscapeDriveQueryValue=%q want %q", got, want)
	}
}

func TestHasRemoteConflict(t *testing.T) {
	snapshot := FileSnapshot{ID: "1", Name: "note.md", ModifiedTime: "t1"}
	if HasRemoteConflict(snapshot, FileMeta{ID: "1", Name: "note.md", ModifiedTime: "t1"}, nil) {
		t.Fatal("same metadata should not conflict")
	}
	if !HasRemoteConflict(snapshot, FileMeta{ID: "1", Name: "note.md", ModifiedTime: "t2"}, nil) {
		t.Fatal("changed modifiedTime should conflict")
	}
	if !HasRemoteConflict(snapshot, FileMeta{ID: "1", Name: "note.md", ModifiedTime: "t1", Trashed: true}, nil) {
		t.Fatal("trashed remote should conflict")
	}
	siblings := []FileMeta{{ID: "2", Name: "note.md"}}
	if !HasRemoteConflict(snapshot, FileMeta{ID: "1", Name: "note.md", ModifiedTime: "t1"}, siblings) {
		t.Fatal("same-name sibling should conflict")
	}
}
