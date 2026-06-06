package drive

import (
	"context"
	"errors"

	"vaultedit/internal/core"
)

type SaveRequest struct {
	ParentID string
	Name     string
	Content  string
	Snapshot *core.FileSnapshot
}

type SaveResult struct {
	File     core.FileMeta `json:"file"`
	Name     string        `json:"name"`
	Conflict bool          `json:"conflict"`
	Created  bool          `json:"created"`
}

func SaveMarkdown(ctx context.Context, client Client, req SaveRequest) (SaveResult, error) {
	name := core.NormalizeMarkdownName(req.Name)
	if req.Snapshot == nil {
		siblings, err := client.ListChildren(ctx, req.ParentID)
		if err != nil {
			return SaveResult{}, err
		}
		existing := core.ExistingNameSet(siblings, "")
		unique := core.UniqueNumberedName(name, existing)
		file, err := client.CreateText(ctx, req.ParentID, unique, req.Content)
		if err != nil {
			return SaveResult{}, err
		}
		return SaveResult{File: file, Name: unique, Conflict: unique != name, Created: true}, nil
	}

	parentID := req.ParentID
	if parentID == "" {
		parentID = req.Snapshot.ParentID
	}
	if name == ".md" {
		name = req.Snapshot.Name
	}

	remote, remoteErr := client.GetMetadata(ctx, req.Snapshot.ID)
	siblings, err := client.ListChildren(ctx, parentID)
	if err != nil {
		return SaveResult{}, err
	}
	conflict := false
	if remoteErr != nil {
		if !errors.Is(remoteErr, ErrNotFound) {
			return SaveResult{}, remoteErr
		}
		conflict = true
	} else {
		conflict = core.HasRemoteConflict(*req.Snapshot, remote, siblings)
	}
	for _, file := range siblings {
		if file.ID != req.Snapshot.ID && file.Name == name {
			conflict = true
			break
		}
	}
	if !conflict {
		file, err := client.UpdateText(ctx, req.Snapshot.ID, name, req.Content)
		if err != nil {
			if !errors.Is(err, ErrNotFound) {
				return SaveResult{}, err
			}
			conflict = true
		} else {
			return SaveResult{File: file, Name: name}, nil
		}
	}

	existing := core.ExistingNameSet(siblings, "")
	existing[name] = true
	unique := core.UniqueNumberedName(name, existing)
	file, err := client.CreateText(ctx, parentID, unique, req.Content)
	if err != nil {
		return SaveResult{}, err
	}
	return SaveResult{File: file, Name: unique, Conflict: true, Created: true}, nil
}
