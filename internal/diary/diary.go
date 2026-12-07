// Package diary ports the automatic diary-file organization from the user's Obsidian plugin
// "Instant Diary" (github.com/uniunigoduni/Instant_Diary) onto vault-edit's Google
// Drive-backed, ID-based storage model. Unlike Obsidian, vault-edit has no vault-relative path
// API and no local filesystem to read for free, so folder/file lookups here are built out of
// drive.Client.ListChildren plus the path helpers in internal/drive, and the management view
// intentionally omits the original plugin's stats/streak page (it would require downloading
// every diary file's content on every view open).
package diary

import (
	"context"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"vaultedit/internal/core"
	"vaultedit/internal/drive"
)

const DefaultRootFolder = "diary"

// VaultRootFolder is the sentinel RootFolder value meaning "the vault root itself", as opposed to
// a subfolder. It is what the GUI folder picker stores when the user selects the vault root
// instead of a subfolder, and is kept distinct from "" so ValidSettings can still tell an
// unconfigured Settings zero-value (RootFolder == "") apart from an explicit choice of the vault
// root.
const VaultRootFolder = "."

// Settings mirrors Instant Diary's settings.ts, minus the fields that don't translate to
// vault-edit's single-pane Web UI (openStyle, autoOpenManagement, fontSize) or that were dropped
// for cost reasons (simpleMode's stats page). Enabled is the vault-edit equivalent of
// installing/enabling the plugin: it defaults to false (Go's zero value for bool), so the
// feature does nothing until a user explicitly turns it on from the Instant Diary settings
// dialog.
type Settings struct {
	Enabled      bool   `json:"enabled"`
	RootFolder   string `json:"rootFolder"`
	TemplateFile string `json:"templateFile"`
}

// ValidSettings fills in defaults for empty fields, the same way internal/i18n.ValidLanguage
// normalizes a possibly-empty stored language setting.
func ValidSettings(s Settings) Settings {
	trimmed := strings.Trim(strings.TrimSpace(s.RootFolder), "/")
	if trimmed == "" {
		trimmed = DefaultRootFolder
	}
	s.RootFolder = trimmed
	return s
}

func isVaultRoot(rootFolder string) bool {
	return rootFolder == VaultRootFolder
}

var (
	monthFolderPattern = regexp.MustCompile(`^\d{4}-\d{2}$`)
	dateNamePattern    = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})`)
)

// ArchiveOldYearFolders moves any diary/YYYY-MM folder whose year has already passed into
// diary/YYYY/YYYY-MM, mirroring Instant Diary's manageOldYearFolders. It is a no-op if the root
// folder does not exist yet (nothing to archive).
func ArchiveOldYearFolders(ctx context.Context, client drive.Client, vaultRootID string, settings Settings) error {
	settings = ValidSettings(settings)
	rootFolder, err := resolveRootFolder(ctx, client, vaultRootID, settings.RootFolder)
	if err != nil {
		if err == drive.ErrNotFound {
			return nil
		}
		return err
	}
	children, err := client.ListChildren(ctx, rootFolder.ID)
	if err != nil {
		return err
	}
	currentYear := time.Now().Format("2006")
	for _, child := range children {
		if !child.IsFolder() || !monthFolderPattern.MatchString(child.Name) {
			continue
		}
		folderYear := child.Name[:4]
		if folderYear >= currentYear {
			continue
		}
		yearFolder, err := drive.ResolveOrCreateFolder(ctx, client, rootFolder.ID, folderYear)
		if err != nil {
			return err
		}
		if _, err := client.MoveFolder(ctx, child.ID, rootFolder.ID, yearFolder.ID); err != nil {
			return err
		}
	}
	return nil
}

// EnsureTodayDiary creates today's diary file if it does not already exist under
// root/YYYY-MM, applying the template file (if configured). It returns created=false when
// today's file already existed. It also returns the containing month folder's ID, since callers
// (the auto-create ticker's one-time Explorer notice, in particular) need a parentId to open the
// file through the existing editor.
func EnsureTodayDiary(ctx context.Context, client drive.Client, vaultRootID string, settings Settings) (created bool, file core.FileMeta, parentID string, err error) {
	settings = ValidSettings(settings)
	monthFolder, err := ensureMonthFolder(ctx, client, vaultRootID, settings)
	if err != nil {
		return false, core.FileMeta{}, "", err
	}
	today := time.Now().Format("2006-01-02")
	children, err := client.ListChildren(ctx, monthFolder.ID)
	if err != nil {
		return false, core.FileMeta{}, "", err
	}
	for _, child := range children {
		if child.IsMarkdown() && strings.HasPrefix(child.Name, today) {
			return false, child, monthFolder.ID, nil
		}
	}
	content, err := loadTemplate(ctx, client, vaultRootID, settings.TemplateFile)
	if err != nil {
		return false, core.FileMeta{}, "", err
	}
	file, err = client.CreateText(ctx, monthFolder.ID, today+".md", content)
	if err != nil {
		return false, core.FileMeta{}, "", err
	}
	return true, file, monthFolder.ID, nil
}

// CreateManualDiary always creates a new diary file for today, appending a " (N)" suffix if one
// or more files for today already exist, mirroring Instant Diary's createNewDiaryManually and
// reusing vault-edit's existing conflict-numbering scheme (internal/core.UniqueNumberedName). It
// also returns the containing month folder's ID, since the Web UI needs a parentId to open the
// new file through the existing editor.
func CreateManualDiary(ctx context.Context, client drive.Client, vaultRootID string, settings Settings) (file core.FileMeta, parentID string, err error) {
	settings = ValidSettings(settings)
	monthFolder, err := ensureMonthFolder(ctx, client, vaultRootID, settings)
	if err != nil {
		return core.FileMeta{}, "", err
	}
	today := time.Now().Format("2006-01-02")
	children, err := client.ListChildren(ctx, monthFolder.ID)
	if err != nil {
		return core.FileMeta{}, "", err
	}
	existing := core.ExistingNameSet(children, "")
	name := core.UniqueNumberedName(today+".md", existing)
	content, err := loadTemplate(ctx, client, vaultRootID, settings.TemplateFile)
	if err != nil {
		return core.FileMeta{}, "", err
	}
	file, err = client.CreateText(ctx, monthFolder.ID, name, content)
	if err != nil {
		return core.FileMeta{}, "", err
	}
	return file, monthFolder.ID, nil
}

func ensureMonthFolder(ctx context.Context, client drive.Client, vaultRootID string, settings Settings) (core.FileMeta, error) {
	rootFolder, err := ensureRootFolder(ctx, client, vaultRootID, settings.RootFolder)
	if err != nil {
		return core.FileMeta{}, err
	}
	month := time.Now().Format("2006-01")
	return drive.ResolveOrCreateFolder(ctx, client, rootFolder.ID, month)
}

func ensureRootFolder(ctx context.Context, client drive.Client, vaultRootID, rootFolder string) (core.FileMeta, error) {
	if isVaultRoot(rootFolder) {
		return core.FileMeta{ID: vaultRootID}, nil
	}
	parentID := vaultRootID
	var current core.FileMeta
	for _, segment := range strings.Split(strings.Trim(rootFolder, "/"), "/") {
		if segment == "" {
			continue
		}
		folder, err := drive.ResolveOrCreateFolder(ctx, client, parentID, segment)
		if err != nil {
			return core.FileMeta{}, err
		}
		current = folder
		parentID = folder.ID
	}
	return current, nil
}

// resolveRootFolder resolves settings.RootFolder to the folder it names without creating
// anything, treating VaultRootFolder as the vault root itself instead of a path to look up.
func resolveRootFolder(ctx context.Context, client drive.Client, vaultRootID, rootFolder string) (core.FileMeta, error) {
	if isVaultRoot(rootFolder) {
		return core.FileMeta{ID: vaultRootID}, nil
	}
	return drive.ResolvePath(ctx, client, vaultRootID, rootFolder)
}

func loadTemplate(ctx context.Context, client drive.Client, vaultRootID, templateFile string) (string, error) {
	if strings.TrimSpace(templateFile) == "" {
		return "", nil
	}
	meta, err := drive.ResolvePath(ctx, client, vaultRootID, templateFile)
	if err != nil {
		if err == drive.ErrNotFound {
			return "", nil
		}
		return "", err
	}
	content, _, err := client.DownloadText(ctx, meta.ID)
	if err != nil {
		return "", err
	}
	return content, nil
}

// Entry is one row in the diary management view: a diary file plus enough context to open it
// through the existing editor (ParentID) and to render a divider between days (DayBoundary is
// true on the last entry of each day, matching Instant Diary's view.ts divider placement).
type Entry struct {
	File        core.FileMeta `json:"file"`
	ParentID    string        `json:"parentId"`
	Date        string        `json:"date"`
	DayBoundary bool          `json:"dayBoundary"`
}

// ListDiaryEntries recursively lists every diary file under the root folder (including
// already-archived diary/YYYY/YYYY-MM folders), newest first. It returns an empty list, not an
// error, if the root folder does not exist yet.
func ListDiaryEntries(ctx context.Context, client drive.Client, vaultRootID string, settings Settings) ([]Entry, error) {
	settings = ValidSettings(settings)
	rootFolder, err := resolveRootFolder(ctx, client, vaultRootID, settings.RootFolder)
	if err != nil {
		if err == drive.ErrNotFound {
			return []Entry{}, nil
		}
		return nil, err
	}
	entries, err := collectDiaryFilesParallel(ctx, client, rootFolder.ID)
	if err != nil {
		return nil, err
	}
	return finalizeDiaryEntries(entries), nil
}

// ListDiaryEntriesWithIndex synchronously syncs VaultIndex (1 changes.list round-trip)
// and builds the diary list from the synced index without recursive Drive API calls.
func ListDiaryEntriesWithIndex(ctx context.Context, idx *drive.VaultIndex, settings Settings) ([]Entry, error) {
	settings = ValidSettings(settings)
	if err := idx.Sync(ctx); err != nil {
		return nil, err
	}
	return ListDiaryEntriesSnapshot(idx, settings)
}

// ListDiaryEntriesSnapshot builds the diary list from an already-synced VaultIndex
// (used immediately after a synced write to return fresh diary entries in 0 extra RTTs).
func ListDiaryEntriesSnapshot(idx *drive.VaultIndex, settings Settings) ([]Entry, error) {
	settings = ValidSettings(settings)
	folderID := idx.VaultRootID()
	if !isVaultRoot(settings.RootFolder) {
		rootFolder, err := idx.ResolvePathSnapshot(settings.RootFolder)
		if err != nil {
			if err == drive.ErrNotFound {
				return []Entry{}, nil
			}
			return nil, err
		}
		folderID = rootFolder.ID
	}
	raw, err := idx.CollectMarkdownSnapshot(folderID)
	if err != nil {
		if err == drive.ErrNotFound {
			return []Entry{}, nil
		}
		return nil, err
	}
	entries := make([]Entry, 0, len(raw))
	for _, item := range raw {
		match := dateNamePattern.FindStringSubmatch(item.File.Name)
		if match == nil {
			continue
		}
		entries = append(entries, Entry{File: item.File, ParentID: item.ParentID, Date: match[1]})
	}
	return finalizeDiaryEntries(entries), nil
}

func finalizeDiaryEntries(entries []Entry) []Entry {
	sort.SliceStable(entries, func(i, j int) bool {
		return entries[i].File.Name > entries[j].File.Name
	})
	for i := range entries {
		entries[i].DayBoundary = i == len(entries)-1 || entries[i].Date != entries[i+1].Date
	}
	return entries
}

func collectDiaryFilesParallel(ctx context.Context, client drive.Client, rootFolderID string) ([]Entry, error) {
	scanCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	sem := make(chan struct{}, 8)
	var (
		mu       sync.Mutex
		entries  = make([]Entry, 0)
		firstErr error
		errOnce  sync.Once
		wg       sync.WaitGroup
	)

	var walk func(folderID string)
	walk = func(folderID string) {
		defer wg.Done()
		select {
		case sem <- struct{}{}:
		case <-scanCtx.Done():
			return
		}
		children, err := client.ListChildren(scanCtx, folderID)
		<-sem
		if err != nil {
			errOnce.Do(func() {
				firstErr = err
				cancel()
			})
			return
		}
		var localEntries []Entry
		var subFolders []string
		for _, child := range children {
			if child.IsFolder() {
				subFolders = append(subFolders, child.ID)
				continue
			}
			if !child.IsMarkdown() {
				continue
			}
			match := dateNamePattern.FindStringSubmatch(child.Name)
			if match == nil {
				continue
			}
			localEntries = append(localEntries, Entry{File: child, ParentID: folderID, Date: match[1]})
		}
		if len(localEntries) > 0 {
			mu.Lock()
			entries = append(entries, localEntries...)
			mu.Unlock()
		}
		for _, subID := range subFolders {
			wg.Add(1)
			go walk(subID)
		}
	}

	wg.Add(1)
	go walk(rootFolderID)
	wg.Wait()
	if firstErr != nil {
		return nil, firstErr
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return entries, nil
}
