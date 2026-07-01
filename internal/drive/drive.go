package drive

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	gdrive "google.golang.org/api/drive/v3"
	"google.golang.org/api/googleapi"
	"google.golang.org/api/option"

	"vaultedit/internal/core"
)

var ErrNotFound = errors.New("file not found")

type Client interface {
	ListChildren(ctx context.Context, parentID string) ([]core.FileMeta, error)
	ListFolders(ctx context.Context, parentID string) ([]core.FileMeta, error)
	GetMetadata(ctx context.Context, fileID string) (core.FileMeta, error)
	DownloadText(ctx context.Context, fileID string) (string, core.FileMeta, error)
	CreateFolder(ctx context.Context, parentID, name string) (core.FileMeta, error)
	CreateText(ctx context.Context, parentID, name, content string) (core.FileMeta, error)
	UpdateText(ctx context.Context, fileID, name, content string) (core.FileMeta, error)
	MoveFolder(ctx context.Context, folderID, oldParentID, newParentID string) (core.FileMeta, error)
}

type Google struct {
	service *gdrive.Service
}

func NewGoogle(ctx context.Context, httpClient *http.Client) (*Google, error) {
	service, err := gdrive.NewService(ctx, option.WithHTTPClient(httpClient))
	if err != nil {
		return nil, err
	}
	return &Google{service: service}, nil
}

func (g *Google) ListChildren(ctx context.Context, parentID string) ([]core.FileMeta, error) {
	q := fmt.Sprintf("'%s' in parents and trashed=false", core.EscapeDriveQueryValue(parentID))
	return g.list(ctx, q)
}

func (g *Google) ListFolders(ctx context.Context, parentID string) ([]core.FileMeta, error) {
	q := fmt.Sprintf("'%s' in parents and trashed=false and mimeType='%s'", core.EscapeDriveQueryValue(parentID), core.FolderMimeType)
	return g.list(ctx, q)
}

func (g *Google) GetMetadata(ctx context.Context, fileID string) (core.FileMeta, error) {
	file, err := g.service.Files.Get(fileID).
		SupportsAllDrives(true).
		Fields("id,name,mimeType,modifiedTime,md5Checksum,size,trashed").
		Context(ctx).
		Do()
	if err != nil {
		if isGoogleNotFound(err) {
			return core.FileMeta{}, ErrNotFound
		}
		return core.FileMeta{}, err
	}
	return fromGoogleFile(file), nil
}

func (g *Google) DownloadText(ctx context.Context, fileID string) (string, core.FileMeta, error) {
	meta, err := g.GetMetadata(ctx, fileID)
	if err != nil {
		return "", core.FileMeta{}, err
	}
	res, err := g.service.Files.Get(fileID).
		SupportsAllDrives(true).
		Context(ctx).
		Download()
	if err != nil {
		if isGoogleNotFound(err) {
			return "", core.FileMeta{}, ErrNotFound
		}
		return "", core.FileMeta{}, err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		return "", core.FileMeta{}, err
	}
	return string(b), meta, nil
}

func (g *Google) CreateFolder(ctx context.Context, parentID, name string) (core.FileMeta, error) {
	meta := &gdrive.File{
		Name:     name,
		MimeType: core.FolderMimeType,
		Parents:  []string{parentID},
	}
	file, err := g.service.Files.Create(meta).
		SupportsAllDrives(true).
		Fields("id,name,mimeType,modifiedTime,trashed").
		Context(ctx).
		Do()
	if err != nil {
		return core.FileMeta{}, err
	}
	return fromGoogleFile(file), nil
}

func (g *Google) CreateText(ctx context.Context, parentID, name, content string) (core.FileMeta, error) {
	meta := &gdrive.File{
		Name:     name,
		MimeType: "text/markdown",
		Parents:  []string{parentID},
	}
	file, err := g.service.Files.Create(meta).
		Media(strings.NewReader(content), googleapi.ContentType("text/markdown; charset=utf-8")).
		SupportsAllDrives(true).
		Fields("id,name,mimeType,modifiedTime,md5Checksum,size,trashed").
		Context(ctx).
		Do()
	if err != nil {
		return core.FileMeta{}, err
	}
	return fromGoogleFile(file), nil
}

func (g *Google) UpdateText(ctx context.Context, fileID, name, content string) (core.FileMeta, error) {
	meta := &gdrive.File{Name: name, MimeType: "text/markdown"}
	file, err := g.service.Files.Update(fileID, meta).
		Media(strings.NewReader(content), googleapi.ContentType("text/markdown; charset=utf-8")).
		SupportsAllDrives(true).
		Fields("id,name,mimeType,modifiedTime,md5Checksum,size,trashed").
		Context(ctx).
		Do()
	if err != nil {
		if isGoogleNotFound(err) {
			return core.FileMeta{}, ErrNotFound
		}
		return core.FileMeta{}, err
	}
	return fromGoogleFile(file), nil
}

func (g *Google) MoveFolder(ctx context.Context, folderID, oldParentID, newParentID string) (core.FileMeta, error) {
	file, err := g.service.Files.Update(folderID, &gdrive.File{}).
		AddParents(newParentID).
		RemoveParents(oldParentID).
		SupportsAllDrives(true).
		Fields("id,name,mimeType,modifiedTime,trashed").
		Context(ctx).
		Do()
	if err != nil {
		if isGoogleNotFound(err) {
			return core.FileMeta{}, ErrNotFound
		}
		return core.FileMeta{}, err
	}
	return fromGoogleFile(file), nil
}

func (g *Google) list(ctx context.Context, query string) ([]core.FileMeta, error) {
	files := make([]core.FileMeta, 0)
	pageToken := ""
	for {
		call := g.service.Files.List().
			Q(query).
			Spaces("drive").
			SupportsAllDrives(true).
			IncludeItemsFromAllDrives(true).
			Fields("nextPageToken,files(id,name,mimeType,modifiedTime,md5Checksum,size,trashed)").
			PageSize(1000).
			Context(ctx)
		if pageToken != "" {
			call = call.PageToken(pageToken)
		}
		result, err := call.Do()
		if err != nil {
			return nil, err
		}
		for _, file := range result.Files {
			files = append(files, fromGoogleFile(file))
		}
		if result.NextPageToken == "" {
			return files, nil
		}
		pageToken = result.NextPageToken
	}
}

func fromGoogleFile(file *gdrive.File) core.FileMeta {
	return core.FileMeta{
		ID:           file.Id,
		Name:         file.Name,
		MimeType:     file.MimeType,
		ModifiedTime: file.ModifiedTime,
		MD5Checksum:  file.Md5Checksum,
		Size:         file.Size,
		Trashed:      file.Trashed,
	}
}

func isGoogleNotFound(err error) bool {
	var apiErr *googleapi.Error
	if errors.As(err, &apiErr) {
		return apiErr.Code == http.StatusNotFound || apiErr.Code == http.StatusGone
	}
	return false
}
