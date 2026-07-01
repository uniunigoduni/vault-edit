package drive

import (
	"context"
	"strings"

	"vaultedit/internal/core"
)

// ResolveOrCreateFolder finds a folder named name directly under parentID, creating it if it
// does not exist yet. Unlike CreateFolderUnique, this never adds a numbered suffix: repeated
// calls with the same parentID/name are idempotent and return the same folder, which is what
// callers building a fixed path (e.g. a diary root or YYYY-MM folder) need.
func ResolveOrCreateFolder(ctx context.Context, client Client, parentID, name string) (core.FileMeta, error) {
	children, err := client.ListChildren(ctx, parentID)
	if err != nil {
		return core.FileMeta{}, err
	}
	for _, child := range children {
		if child.IsFolder() && child.Name == name {
			return child, nil
		}
	}
	return client.CreateFolder(ctx, parentID, name)
}

// ResolvePath walks path (slash-separated, vault-relative) from rootID one segment at a time,
// matching folders and, for the final segment, files too. It never creates anything; it returns
// ErrNotFound if any segment along the way is missing.
func ResolvePath(ctx context.Context, client Client, rootID, path string) (core.FileMeta, error) {
	segments := splitPath(path)
	if len(segments) == 0 {
		return core.FileMeta{}, ErrNotFound
	}
	parentID := rootID
	var current core.FileMeta
	for i, segment := range segments {
		children, err := client.ListChildren(ctx, parentID)
		if err != nil {
			return core.FileMeta{}, err
		}
		found := false
		for _, child := range children {
			if child.Name != segment {
				continue
			}
			isLast := i == len(segments)-1
			if !isLast && !child.IsFolder() {
				continue
			}
			current = child
			parentID = child.ID
			found = true
			break
		}
		if !found {
			return core.FileMeta{}, ErrNotFound
		}
	}
	return current, nil
}

func splitPath(path string) []string {
	path = strings.Trim(strings.TrimSpace(path), "/")
	if path == "" {
		return nil
	}
	parts := strings.Split(path, "/")
	segments := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		segments = append(segments, part)
	}
	return segments
}
