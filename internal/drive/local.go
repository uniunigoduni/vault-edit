package drive

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"time"

	"vaultedit/internal/core"
)

// localRootID is the fake root file ID used by Local, mirroring the "root" placeholder ID
// used elsewhere in the app for the top of a Drive tree.
const localRootID = "root"

// Local is a drive.Client backed by a real folder on the local filesystem instead of Google
// Drive. It is used by テスト動作確認モード (test mode) so the app can be driven end-to-end
// against a dummy vault without any network access or OAuth. Because it implements the same
// Client interface as Google, any feature written against drive.Client keeps working against
// Local without needing separate test-mode-specific code.
type Local struct {
	root string
}

// NewLocal returns a Local client rooted at dir. dir must already exist.
func NewLocal(dir string) *Local {
	return &Local{root: dir}
}

func (l *Local) resolve(id string) (string, error) {
	if id == "" || id == localRootID {
		return l.root, nil
	}
	clean := filepath.Clean(id)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) || filepath.IsAbs(clean) {
		return "", ErrNotFound
	}
	full := filepath.Join(l.root, clean)
	rel, err := filepath.Rel(l.root, full)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", ErrNotFound
	}
	return full, nil
}

func toID(root, full string) string {
	if full == root {
		return localRootID
	}
	rel, err := filepath.Rel(root, full)
	if err != nil {
		return localRootID
	}
	return filepath.ToSlash(rel)
}

func mimeTypeFor(name string) string {
	if strings.EqualFold(filepath.Ext(name), ".md") {
		return "text/markdown"
	}
	return "application/octet-stream"
}

func metaFor(root, full string, info os.FileInfo) core.FileMeta {
	meta := core.FileMeta{
		ID:           toID(root, full),
		Name:         info.Name(),
		ModifiedTime: info.ModTime().UTC().Format(time.RFC3339Nano),
	}
	if info.IsDir() {
		meta.MimeType = core.FolderMimeType
		return meta
	}
	meta.Size = info.Size()
	meta.MimeType = mimeTypeFor(info.Name())
	if b, err := os.ReadFile(full); err == nil {
		sum := md5.Sum(b)
		meta.MD5Checksum = hex.EncodeToString(sum[:])
	}
	return meta
}

func (l *Local) ListChildren(ctx context.Context, parentID string) ([]core.FileMeta, error) {
	dir, err := l.resolve(parentID)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	out := make([]core.FileMeta, 0, len(entries))
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			return nil, err
		}
		out = append(out, metaFor(l.root, filepath.Join(dir, entry.Name()), info))
	}
	return out, nil
}

func (l *Local) ListFolders(ctx context.Context, parentID string) ([]core.FileMeta, error) {
	children, err := l.ListChildren(ctx, parentID)
	if err != nil {
		return nil, err
	}
	out := make([]core.FileMeta, 0, len(children))
	for _, child := range children {
		if child.IsFolder() {
			out = append(out, child)
		}
	}
	return out, nil
}

func (l *Local) GetMetadata(ctx context.Context, fileID string) (core.FileMeta, error) {
	full, err := l.resolve(fileID)
	if err != nil {
		return core.FileMeta{}, err
	}
	info, err := os.Stat(full)
	if err != nil {
		if os.IsNotExist(err) {
			return core.FileMeta{}, ErrNotFound
		}
		return core.FileMeta{}, err
	}
	return metaFor(l.root, full, info), nil
}

func (l *Local) DownloadText(ctx context.Context, fileID string) (string, core.FileMeta, error) {
	full, err := l.resolve(fileID)
	if err != nil {
		return "", core.FileMeta{}, err
	}
	b, err := os.ReadFile(full)
	if err != nil {
		if os.IsNotExist(err) {
			return "", core.FileMeta{}, ErrNotFound
		}
		return "", core.FileMeta{}, err
	}
	info, err := os.Stat(full)
	if err != nil {
		return "", core.FileMeta{}, err
	}
	return string(b), metaFor(l.root, full, info), nil
}

func (l *Local) CreateFolder(ctx context.Context, parentID, name string) (core.FileMeta, error) {
	dir, err := l.resolve(parentID)
	if err != nil {
		return core.FileMeta{}, err
	}
	full := filepath.Join(dir, name)
	if err := os.Mkdir(full, 0o700); err != nil {
		return core.FileMeta{}, err
	}
	info, err := os.Stat(full)
	if err != nil {
		return core.FileMeta{}, err
	}
	return metaFor(l.root, full, info), nil
}

func (l *Local) CreateText(ctx context.Context, parentID, name, content string) (core.FileMeta, error) {
	dir, err := l.resolve(parentID)
	if err != nil {
		return core.FileMeta{}, err
	}
	full := filepath.Join(dir, name)
	if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
		return core.FileMeta{}, err
	}
	info, err := os.Stat(full)
	if err != nil {
		return core.FileMeta{}, err
	}
	return metaFor(l.root, full, info), nil
}

// MoveFolder relocates a folder (or file) under a new parent, mirroring the semantics of
// Google's AddParents/RemoveParents on Files.Update. oldParentID is unused by the local
// filesystem implementation (a plain os.Rename does not need to know the prior parent), but is
// kept in the signature to match the drive.Client interface shared with Google.
func (l *Local) MoveFolder(ctx context.Context, folderID, oldParentID, newParentID string) (core.FileMeta, error) {
	full, err := l.resolve(folderID)
	if err != nil {
		return core.FileMeta{}, err
	}
	newParentDir, err := l.resolve(newParentID)
	if err != nil {
		return core.FileMeta{}, err
	}
	target := filepath.Join(newParentDir, filepath.Base(full))
	if err := os.Rename(full, target); err != nil {
		if os.IsNotExist(err) {
			return core.FileMeta{}, ErrNotFound
		}
		return core.FileMeta{}, err
	}
	info, err := os.Stat(target)
	if err != nil {
		return core.FileMeta{}, err
	}
	return metaFor(l.root, target, info), nil
}

func (l *Local) UpdateText(ctx context.Context, fileID, name, content string) (core.FileMeta, error) {
	full, err := l.resolve(fileID)
	if err != nil {
		return core.FileMeta{}, err
	}
	if _, err := os.Stat(full); err != nil {
		if os.IsNotExist(err) {
			return core.FileMeta{}, ErrNotFound
		}
		return core.FileMeta{}, err
	}
	target := full
	if name != "" && name != filepath.Base(full) {
		target = filepath.Join(filepath.Dir(full), name)
		if err := os.Rename(full, target); err != nil {
			return core.FileMeta{}, err
		}
	}
	if err := os.WriteFile(target, []byte(content), 0o600); err != nil {
		return core.FileMeta{}, err
	}
	info, err := os.Stat(target)
	if err != nil {
		return core.FileMeta{}, err
	}
	return metaFor(l.root, target, info), nil
}
