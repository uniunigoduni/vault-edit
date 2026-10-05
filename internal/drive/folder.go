package drive

import (
	"context"

	"vaultedit/internal/core"
)

type CreateFolderResult struct {
	Folder  core.FileMeta `json:"folder"`
	Name    string        `json:"name"`
	Renamed bool          `json:"renamed"`
}

func CreateFolderUnique(ctx context.Context, client Client, parentID, name string) (CreateFolderResult, error) {
	siblings, err := client.ListChildren(ctx, parentID)
	if err != nil {
		return CreateFolderResult{}, err
	}
	unique := core.UniqueNumberedName(name, core.ExistingNameSet(siblings, ""))
	folder, err := client.CreateFolder(ctx, parentID, unique)
	if err != nil {
		return CreateFolderResult{}, err
	}
	return CreateFolderResult{Folder: folder, Name: unique, Renamed: unique != name}, nil
}
