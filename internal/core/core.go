package core

import (
	"path/filepath"
	"sort"
	"strings"
)

const FolderMimeType = "application/vnd.google-apps.folder"

type FileMeta struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	MimeType     string `json:"mimeType"`
	ModifiedTime string `json:"modifiedTime"`
	MD5Checksum  string `json:"md5Checksum,omitempty"`
	Size         int64  `json:"size,omitempty"`
	Trashed      bool   `json:"trashed,omitempty"`
}

func (f FileMeta) IsFolder() bool {
	return f.MimeType == FolderMimeType
}

func (f FileMeta) IsMarkdown() bool {
	return strings.EqualFold(filepath.Ext(f.Name), ".md")
}

type EntryKind string

const (
	EntryParent    EntryKind = "parent"
	EntryFolder    EntryKind = "folder"
	EntryNewFolder EntryKind = "new-folder"
	EntryNewMD     EntryKind = "new-md"
	EntryMD        EntryKind = "md"
	EntryOther     EntryKind = "other"
)

type ExplorerEntry struct {
	Kind EntryKind `json:"kind"`
	File FileMeta  `json:"file,omitempty"`
	Name string    `json:"name"`
}

func BuildExplorerEntries(files []FileMeta, canGoParent bool) []ExplorerEntry {
	folders := make([]FileMeta, 0)
	mds := make([]FileMeta, 0)
	others := make([]FileMeta, 0)
	for _, file := range files {
		switch {
		case file.IsFolder():
			folders = append(folders, file)
		case file.IsMarkdown():
			mds = append(mds, file)
		default:
			others = append(others, file)
		}
	}
	sortByName(folders)
	sortByName(mds)
	sortByName(others)

	entries := make([]ExplorerEntry, 0, len(files)+2)
	if canGoParent {
		entries = append(entries, ExplorerEntry{Kind: EntryParent, Name: "親フォルダへ戻る"})
	}
	entries = append(entries, ExplorerEntry{Kind: EntryNewFolder, Name: "このフォルダに子フォルダを新規作成"})
	for _, file := range folders {
		entries = append(entries, ExplorerEntry{Kind: EntryFolder, Name: file.Name, File: file})
	}
	entries = append(entries, ExplorerEntry{Kind: EntryNewMD, Name: "このフォルダにmdファイルを新規作成"})
	for _, file := range mds {
		entries = append(entries, ExplorerEntry{Kind: EntryMD, Name: file.Name, File: file})
	}
	for _, file := range others {
		entries = append(entries, ExplorerEntry{Kind: EntryOther, Name: file.Name, File: file})
	}
	return entries
}

func NewMDIndex(entries []ExplorerEntry) int {
	for i, entry := range entries {
		if entry.Kind == EntryNewMD {
			return i
		}
	}
	return -1
}

func NormalizeMarkdownName(name string) string {
	name = strings.TrimSpace(name)
	name = strings.TrimSuffix(name, ".md")
	name = strings.TrimSuffix(name, ".MD")
	return name + ".md"
}

func ValidMarkdownBaseName(name string) bool {
	return validDriveName(name)
}

func ValidFolderName(name string) bool {
	return validDriveName(name)
}

func validDriveName(name string) bool {
	name = strings.TrimSpace(name)
	if name == "" {
		return false
	}
	if strings.ContainsAny(name, `/\`) {
		return false
	}
	for _, r := range name {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

func UniqueNumberedName(desired string, existingNames map[string]bool) string {
	if !existingNames[desired] {
		return desired
	}
	ext := filepath.Ext(desired)
	stem := strings.TrimSuffix(desired, ext)
	for n := 2; ; n++ {
		candidate := stem + " (" + itoa(n) + ")" + ext
		if !existingNames[candidate] {
			return candidate
		}
	}
}

func ExistingNameSet(files []FileMeta, ignoreID string) map[string]bool {
	names := make(map[string]bool, len(files))
	for _, file := range files {
		if file.ID == ignoreID {
			continue
		}
		names[file.Name] = true
	}
	return names
}

type FileSnapshot struct {
	ID           string `json:"id"`
	ParentID     string `json:"parentId"`
	Name         string `json:"name"`
	ModifiedTime string `json:"modifiedTime"`
	MD5Checksum  string `json:"md5Checksum,omitempty"`
}

func HasRemoteConflict(snapshot FileSnapshot, remote FileMeta, siblings []FileMeta) bool {
	if remote.ID == "" || remote.Trashed {
		return true
	}
	if remote.ModifiedTime != snapshot.ModifiedTime {
		return true
	}
	for _, file := range siblings {
		if file.ID != snapshot.ID && file.Name == snapshot.Name {
			return true
		}
	}
	return false
}

func EscapeDriveQueryValue(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `'`, `\'`)
	return value
}

func sortByName(files []FileMeta) {
	sort.SliceStable(files, func(i, j int) bool {
		return strings.ToLower(files[i].Name) < strings.ToLower(files[j].Name)
	})
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
