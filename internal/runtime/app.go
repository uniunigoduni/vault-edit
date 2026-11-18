package runtime

import (
	"context"
	"fmt"
	"log"
	"regexp"
	"sort"
	"sync"
	"time"

	"vaultedit/internal/auth"
	"vaultedit/internal/config"
	"vaultedit/internal/core"
	"vaultedit/internal/diary"
	"vaultedit/internal/draft"
	"vaultedit/internal/drive"
	"vaultedit/internal/i18n"
)

// diaryTickInterval controls how often StartDiaryTicker re-checks the date and archives old
// year folders. It is intentionally coarse (unlike Instant Diary's 60s browser-side interval)
// since a diary only needs to exist by the time a user opens it, not within the same minute the
// date rolled over, and vault-edit's ticker keeps running even with no browser tab open.
const diaryTickInterval = 5 * time.Minute

// diaryListRefreshTimeout bounds each background diary-list cache refresh (see
// RefreshDiaryListCacheAsync) so a stalled Drive call can't wedge diaryListRefreshing true
// forever and silently stop the cache from ever updating again.
const diaryListRefreshTimeout = 2 * time.Minute
const // Full recursive Drive scans are expensive; local saves update the cache
// directly and the background scan is reserved for external changes.
diaryListMinRefreshInterval = 60 * time.Second

const Version = "0.8.5"

type App struct {
	Paths  config.Paths
	Auth   *auth.Manager
	Drafts *draft.Store

	mu            sync.RWMutex
	drive         drive.Client
	driveFactory  func(ctx context.Context) (drive.Client, error)
	authResetHook func() error
	webURL        string
	lanURLs       []string
	diaryNotice   *diaryNotice

	diaryListCache          []diary.Entry
	diaryListCacheReady     bool
	diaryListRefreshing     bool
	diaryListEpoch          uint64
	diaryListUpdatedAt      time.Time
	diaryListRefreshAttempt time.Time
}

// diaryNotice records the diary file the background ticker most recently auto-created, so the
// Web UI can show a one-time "today's diary was created" notice in Explorer (in the same spot as
// the unsaved-drafts notice) until the user opens it or explicitly dismisses it.
type diaryNotice struct {
	File     core.FileMeta
	ParentID string
}

func New(paths config.Paths) *App {
	app := &App{
		Paths:  paths,
		Auth:   auth.New(paths),
		Drafts: draft.NewStore(paths.DraftsFile),
	}
	app.driveFactory = app.newGoogleDrive
	return app
}

func (a *App) newGoogleDrive(ctx context.Context) (drive.Client, error) {
	httpClient, err := a.Auth.HTTPClient(ctx)
	if err != nil {
		return nil, err
	}
	return drive.NewGoogle(ctx, httpClient)
}

func (a *App) SetDriveForTest(client drive.Client) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.drive = client
}

// SetDriveFactory overrides how a Drive client is (re)created whenever the cached client is
// empty (first use, or after ResetAuth/ResetVaultRoot). テスト動作確認モード uses this to keep
// serving a local dummy client instead of ever going through real Google OAuth.
func (a *App) SetDriveFactory(factory func(ctx context.Context) (drive.Client, error)) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.driveFactory = factory
}

// SetAuthResetHook runs right after ResetAuth/ResetAuthAndVault delete token.json. テスト動作確認モード
// uses this to immediately re-seed a dummy token.json so the UI does not get stuck on a
// non-functional "please re-authenticate" screen after a test-mode reset.
func (a *App) SetAuthResetHook(hook func() error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.authResetHook = hook
}

func (a *App) WebURL() string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.webURL
}

func (a *App) WebLANURLs() []string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return append([]string(nil), a.lanURLs...)
}

func (a *App) SetWebURLs(url string, lanURLs []string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.webURL = url
	a.lanURLs = append([]string(nil), lanURLs...)
}

func (a *App) Config() (config.AppConfig, error) {
	return a.Paths.LoadConfig()
}

func (a *App) WebSettings() (config.WebSettings, error) {
	return a.Paths.LoadWebSettings()
}

func (a *App) Language() (string, error) {
	settings, err := a.WebSettings()
	if err != nil {
		return "", err
	}
	return i18n.ValidLanguage(settings.Language), nil
}

func (a *App) SaveLanguage(language string) error {
	settings, err := a.WebSettings()
	if err != nil {
		return err
	}
	settings.Language = i18n.ValidLanguage(language)
	return a.SaveWebSettings(settings)
}

func (a *App) DiarySettings() (diary.Settings, error) {
	settings, err := a.WebSettings()
	if err != nil {
		return diary.Settings{}, err
	}
	return diary.ValidSettings(settings.Diary), nil
}

func (a *App) SaveDiarySettings(diarySettings diary.Settings) error {
	settings, err := a.WebSettings()
	if err != nil {
		return err
	}
	settings.Diary = diarySettings
	if err := a.SaveWebSettings(settings); err != nil {
		return err
	}
	a.InvalidateDiaryListCache()
	return nil
}

// StartDiaryTicker launches a background goroutine that periodically archives old diary year
// folders and creates today's diary file, independent of whether any Web UI tab is open (unlike
// Instant Diary's browser-side interval, this keeps working under systemd/headless operation).
// It silently does nothing whenever Instant Diary is disabled or auth/vault are not configured
// yet, and logs (without crashing the process) if a run fails.
func (a *App) StartDiaryTicker() {
	go func() {
		a.runDiaryTick()
		ticker := time.NewTicker(diaryTickInterval)
		defer ticker.Stop()
		for range ticker.C {
			a.runDiaryTick()
		}
	}()
}

// RunDiaryTickNow performs one diary tick (archive old year folders + ensure today's diary)
// immediately, the same work StartDiaryTicker's background loop does periodically. The Web UI
// calls this right when the user enables Instant Diary from the settings dialog, instead of
// making them wait up to diaryTickInterval for the next scheduled tick.
func (a *App) RunDiaryTickNow() {
	a.runDiaryTick()
}

func (a *App) runDiaryTick() {
	settings, err := a.DiarySettings()
	if err != nil || !settings.Enabled {
		return
	}
	cfg, err := a.Config()
	if err != nil || cfg.VaultRootID == "" {
		return
	}
	if !a.Auth.TokenExists() {
		return
	}
	ctx := context.Background()
	client, err := a.Drive(ctx)
	if err != nil {
		log.Printf("diary: drive client unavailable: %v", err)
		return
	}
	if err := diary.ArchiveOldYearFolders(ctx, client, cfg.VaultRootID, settings); err != nil {
		log.Printf("diary: archive old year folders failed: %v", err)
	}
	created, file, parentID, err := diary.EnsureTodayDiary(ctx, client, cfg.VaultRootID, settings)
	if err != nil {
		log.Printf("diary: ensure today's diary failed: %v", err)
		return
	}
	if created {
		a.SetDiaryNotice(file, parentID)
		// Warm the list cache right away instead of just invalidating it, so the day's
		// first Web UI visit after the date rolled over already gets a ready cache
		// instead of triggering its own slow synchronous fetch.
		a.UpsertDiaryListCache(file, parentID, true)
		a.RefreshDiaryListCacheAsync(client, cfg.VaultRootID, settings)
	}
}

// DiaryNotice returns the pending one-time "auto-created today's diary" notice, if any.
func (a *App) DiaryNotice() (file core.FileMeta, parentID string, ok bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.diaryNotice == nil {
		return core.FileMeta{}, "", false
	}
	return a.diaryNotice.File, a.diaryNotice.ParentID, true
}

// SetDiaryNotice records that the background ticker just auto-created today's diary.
func (a *App) SetDiaryNotice(file core.FileMeta, parentID string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.diaryNotice = &diaryNotice{File: file, ParentID: parentID}
}

// ClearDiaryNotice dismisses the pending notice, e.g. once the user has opened the file from it.
func (a *App) ClearDiaryNotice() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.diaryNotice = nil
}

// DiaryListCache returns the process-wide cached diary list, if one has been fetched since the
// process started. Unlike a per-tab browser cache, this survives page reloads: it lives as long
// as the vault-edit process does, so a reloaded tab still gets an instant response instead of
// waiting on a fresh recursive Drive walk.
func (a *App) DiaryListCache() ([]diary.Entry, bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if !a.diaryListCacheReady {
		return nil, false
	}
	return a.diaryListCache, true
}

// SetDiaryListCache stores entries as the current diary list cache.
func (a *App) SetDiaryListCache(entries []diary.Entry) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.setDiaryListCacheLocked(entries)
}
func (a *App) setDiaryListCacheLocked(entries []diary.Entry) {
	a.diaryListCache = append([]diary.Entry(nil), entries...)
	a.diaryListCacheReady = true
	a.diaryListUpdatedAt = time.Now()
	a.diaryListEpoch++
}

func (a *App) InvalidateDiaryListCache() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.diaryListEpoch++
	a.diaryListCache = nil
	a.diaryListCacheReady = false
}

var diaryCacheFilename = regexp.MustCompile("^([0-9]{4}-[0-9]{2}-[0-9]{2})(?: \\([0-9]+\\))?\\.md$")

// UpsertDiaryListCache updates known cached diary files immediately, without
// a full recursive Google Drive scan. New entries can only be inserted when
// their parent is already known, or when trusted diary-create code opts in.
func (a *App) UpsertDiaryListCache(file core.FileMeta, parentID string, trustedCreate bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.diaryListCacheReady {
		return
	}
	match := diaryCacheFilename.FindStringSubmatch(file.Name)
	next := make([]diary.Entry, 0, len(a.diaryListCache)+1)
	found := false
	knownParent := false
	for _, entry := range a.diaryListCache {
		if entry.ParentID == parentID {
			knownParent = true
		}
		if entry.File.ID == file.ID {
			found = true
			continue
		}
		next = append(next, entry)
	}
	if !found && !knownParent && !trustedCreate {
		return
	}
	if len(match) > 0 {
		next = append(next, diary.Entry{File: file, ParentID: parentID, Date: match[1]})
	}
	sort.SliceStable(next, func(i, j int) bool { return next[i].File.Name > next[j].File.Name })
	for i := range next {
		next[i].DayBoundary = i == len(next)-1 || next[i].Date != next[i+1].Date
	}
	a.setDiaryListCacheLocked(next)
}

// RefreshDiaryListCacheAsync updates stale cached data without blocking a
// viewer. Each fetch is tied to the cache generation at its start so a save
// or synchronous refresh cannot be overwritten by an older Drive result.
func (a *App) RefreshDiaryListCacheAsync(client drive.Client, vaultRootID string, settings diary.Settings) {
	a.mu.Lock()
	now := time.Now()
	if a.diaryListRefreshing ||
		(a.diaryListCacheReady && now.Sub(a.diaryListUpdatedAt) < diaryListMinRefreshInterval) ||
		now.Sub(a.diaryListRefreshAttempt) < diaryListMinRefreshInterval {
		a.mu.Unlock()
		return
	}
	a.diaryListRefreshing = true
	a.diaryListRefreshAttempt = now
	generation := a.diaryListEpoch
	a.mu.Unlock()
	go func() {
		defer func() { a.mu.Lock(); a.diaryListRefreshing = false; a.mu.Unlock() }()
		ctx, cancel := context.WithTimeout(context.Background(), diaryListRefreshTimeout)
		defer cancel()
		entries, err := diary.ListDiaryEntries(ctx, client, vaultRootID, settings)
		if err != nil {
			log.Printf("diary: background list refresh failed: %v", err)
			return
		}
		a.mu.Lock()
		if a.diaryListEpoch == generation {
			a.setDiaryListCacheLocked(entries)
		}
		a.mu.Unlock()
	}()
}

func (a *App) SaveVaultRoot(id, name string) error {
	return a.Paths.SaveConfig(config.AppConfig{VaultRootID: id, VaultRootName: name})
}

func (a *App) SaveWebSettings(settings config.WebSettings) error {
	return a.Paths.SaveWebSettings(settings)
}

func (a *App) ResetAuth() error {
	a.mu.Lock()
	a.drive = nil
	hook := a.authResetHook
	a.mu.Unlock()
	if err := a.Paths.ResetAuth(); err != nil {
		return err
	}
	if hook != nil {
		return hook()
	}
	return nil
}

func (a *App) ResetVaultRoot() error {
	a.mu.Lock()
	a.drive = nil
	a.mu.Unlock()
	return a.Paths.ResetVaultRoot()
}

func (a *App) ResetAuthAndVault() error {
	a.mu.Lock()
	a.drive = nil
	hook := a.authResetHook
	a.mu.Unlock()
	if err := a.Paths.ResetAuthAndVault(); err != nil {
		return err
	}
	if hook != nil {
		return hook()
	}
	return nil
}

func (a *App) HandleAuthError(err error) error {
	if err == nil {
		return nil
	}
	if !auth.IsReauthRequired(err) {
		return err
	}
	if resetErr := a.ResetAuth(); resetErr != nil {
		return fmt.Errorf("%w token.json の削除に失敗しました: %v", auth.ErrOAuthReauthRequired, resetErr)
	}
	return auth.ErrOAuthReauthRequired
}

func (a *App) Drive(ctx context.Context) (drive.Client, error) {
	a.mu.RLock()
	client := a.drive
	factory := a.driveFactory
	a.mu.RUnlock()
	if client != nil {
		return client, nil
	}

	// The Drive client is cached across requests, so its OAuth token source must not
	// be bound to a request-scoped context. Individual Drive API calls still receive
	// the caller's ctx, preserving per-request cancellation where it is appropriate.
	clientCtx := context.Background()

	newClient, err := factory(clientCtx)
	if err != nil {
		return nil, err
	}
	a.mu.Lock()
	a.drive = newClient
	a.mu.Unlock()
	return newClient, nil
}
