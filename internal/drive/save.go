package drive

import (
	"context"
	"errors"
	"sync"

	"vaultedit/internal/core"
)

type SaveRequest struct {
	ParentID string
	Name     string
	Content  string
	Snapshot *core.FileSnapshot
	Index    *VaultIndex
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
		var (
			siblings []core.FileMeta
			err      error
		)
		if req.Index != nil {
			_, _, siblings, err = req.Index.CheckSaveState(ctx, "", req.ParentID)
		} else {
			siblings, err = client.ListChildren(ctx, req.ParentID)
		}
		if err != nil {
			return SaveResult{}, err
		}
		existing := core.ExistingNameSet(siblings, "")
		unique := core.UniqueNumberedName(name, existing)
		file, err := client.CreateText(ctx, req.ParentID, unique, req.Content)
		if err != nil {
			return SaveResult{}, err
		}
		if req.Index != nil {
			req.Index.RecordUpsert(file, req.ParentID)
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

	var (
		remote    core.FileMeta
		remoteErr error
		siblings  []core.FileMeta
		listErr   error
	)
	if req.Index != nil {
		var found bool
		remote, found, siblings, listErr = req.Index.CheckSaveState(ctx, req.Snapshot.ID, parentID)
		if listErr != nil {
			return SaveResult{}, listErr
		}
		if !found {
			remoteErr = ErrNotFound
		}
	} else {
		// Fallback when no ChangeFeed index is attached: fetch metadata and siblings in parallel.
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			remote, remoteErr = client.GetMetadata(ctx, req.Snapshot.ID)
		}()
		go func() {
			defer wg.Done()
			siblings, listErr = client.ListChildren(ctx, parentID)
		}()
		wg.Wait()
		if listErr != nil {
			return SaveResult{}, listErr
		}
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
			if req.Index != nil {
				req.Index.RecordUpsert(file, parentID)
			}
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
	if req.Index != nil {
		req.Index.RecordUpsert(file, parentID)
	}
	return SaveResult{File: file, Name: unique, Conflict: true, Created: true}, nil
}
