package web

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	goruntime "runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"vaultedit/internal/auth"
	"vaultedit/internal/config"
	"vaultedit/internal/core"
	"vaultedit/internal/diary"
	"vaultedit/internal/draft"
	"vaultedit/internal/drive"
	"vaultedit/internal/i18n"
	"vaultedit/internal/runtime"
	"vaultedit/internal/setup"
)

//go:embed assets/*
var embeddedAssets embed.FS

const (
	defaultWebPort          = 18231
	maxPortRetries          = 50
	oauthReauthRequiredCode = "oauth_reauth_required"
)

type Server struct {
	server   *http.Server
	listener net.Listener
}

func Start(app *runtime.App) (*Server, error) {
	login, err := newLoginManager(app.Paths)
	if err != nil {
		return nil, err
	}
	listener, err := listenFixedPort()
	if err != nil {
		return nil, err
	}
	port := listener.Addr().(*net.TCPAddr).Port
	url := "http://127.0.0.1:" + strconv.Itoa(port)
	lanURLs := lanURLs(port)
	app.SetWebURLs(url, lanURLs)
	_ = app.Paths.SaveWebPort(config.WebPort{
		URL:          url,
		LANURLs:      lanURLs,
		Port:         port,
		PasswordFile: app.Paths.WebPasswordFile,
	})

	mux := http.NewServeMux()
	api := &apiServer{app: app, login: login}
	api.mount(mux)

	assets, err := fs.Sub(embeddedAssets, "assets")
	if err != nil {
		_ = listener.Close()
		return nil, err
	}
	mux.Handle("/", pwaStaticHeaders(http.FileServer(http.FS(assets))))

	server := &http.Server{
		Handler:           traceHTTP(compressHTTP(mux)),
		ReadHeaderTimeout: 5 * time.Second,
	}
	wrapped := &Server{server: server, listener: listener}
	go func() {
		_ = server.Serve(listener)
	}()
	return wrapped, nil
}

func listenFixedPort() (net.Listener, error) {
	var lastErr error
	for port := defaultWebPort; port < defaultWebPort+maxPortRetries; port++ {
		listener, err := net.Listen("tcp", "0.0.0.0:"+strconv.Itoa(port))
		if err == nil {
			return listener, nil
		}
		lastErr = err
	}
	return nil, fmt.Errorf("Web UI用ポート %d-%d を開けません: %w", defaultWebPort, defaultWebPort+maxPortRetries-1, lastErr)
}

func pwaStaticHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return s.server.Shutdown(ctx)
}

type apiServer struct {
	app            *runtime.App
	login          *loginManager
	saveMu         sync.Mutex
	saveOperations map[string]*saveOperation
}

type statusResponse struct {
	Version           string                `json:"version"`
	WebURL            string                `json:"webUrl"`
	LANURLs           []string              `json:"lanUrls"`
	DataDir           string                `json:"dataDir"`
	OAuthClientFile   string                `json:"oauthClientFile"`
	WebPasswordFile   string                `json:"webPasswordFile"`
	WebLoginRequired  bool                  `json:"webLoginRequired"`
	WebAuthenticated  bool                  `json:"webAuthenticated"`
	SetupHTML         string                `json:"setupHtml"`
	OAuthClientExists bool                  `json:"oauthClientExists"`
	Authenticated     bool                  `json:"authenticated"`
	Vault             config.AppConfig      `json:"vault"`
	ThemeID           string                `json:"themeId"`
	Themes            []themeDefinition     `json:"themes"`
	FontStack         []string              `json:"fontStack"`
	Language          string                `json:"language"`
	Languages         []i18n.Language       `json:"languages"`
	Changelog         []runtime.ReleaseNote `json:"changelog"`
	Diary             diary.Settings        `json:"diary"`
}

type selectVaultRequest struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type themeRequest struct {
	ID string `json:"id"`
}

type languageRequest struct {
	ID string `json:"id"`
}

type fontRequest struct {
	FontStack []string `json:"fontStack"`
}

type themeResponse struct {
	ThemeID string            `json:"themeId"`
	Theme   themeDefinition   `json:"theme"`
	Themes  []themeDefinition `json:"themes"`
}

type languageResponse struct {
	Language  string          `json:"language"`
	Languages []i18n.Language `json:"languages"`
}

type fontResponse struct {
	FontStack []string `json:"fontStack"`
}

type saveRequest struct {
	ClientMutationID string             `json:"clientMutationId"`
	ParentID         string             `json:"parentId"`
	Name             string             `json:"name"`
	Content          string             `json:"content"`
	Snapshot         *core.FileSnapshot `json:"snapshot"`
	DraftID          string             `json:"draftId,omitempty"`
	RefreshView      string             `json:"refreshView,omitempty"`
	RefreshFolderID  string             `json:"refreshFolderId,omitempty"`
	RefreshParent    bool               `json:"refreshParent,omitempty"`
}

type saveResponse struct {
	drive.SaveResult
	DraftDeleted    bool                  `json:"draftDeleted,omitempty"`
	ExplorerEntries []core.ExplorerEntry  `json:"explorerEntries,omitempty"`
	Drafts          []draft.Draft         `json:"drafts,omitempty"`
	DiaryNotice     *diaryNoticeResponse  `json:"diaryNotice,omitempty"`
	DiaryEntries    []diary.Entry         `json:"diaryEntries,omitempty"`
	RefreshError    string                `json:"refreshError,omitempty"`
}

type draftSaveRequest struct {
	ID              string             `json:"id"`
	ParentID        string             `json:"parentId"`
	Name            string             `json:"name"`
	Content         string             `json:"content"`
	OriginalName    string             `json:"originalName"`
	OriginalContent string             `json:"originalContent"`
	Snapshot        *core.FileSnapshot `json:"snapshot"`
}

type draftDriveSaveRequest struct {
	ID string `json:"id"`
}

type createFolderRequest struct {
	ParentID string `json:"parentId"`
	Name     string `json:"name"`
}

type loginRequest struct {
	Password string `json:"password"`
}

type diarySettingsResponse struct {
	Settings diary.Settings `json:"settings"`
}

type diaryCreateResponse struct {
	File     core.FileMeta `json:"file"`
	ParentID string        `json:"parentId"`
}

type diaryNoticeResponse struct {
	File     *core.FileMeta `json:"file"`
	ParentID string         `json:"parentId,omitempty"`
}

type authCompleteRequest struct {
	CallbackURL string `json:"callbackUrl"`
	Code        string `json:"code"`
	State       string `json:"state"`
}

func (a *apiServer) mount(mux *http.ServeMux) {
	mux.HandleFunc("/api/status", a.status)
	mux.HandleFunc("/api/diagnostics/events", a.requireLogin(a.diagnosticEvents))
	mux.HandleFunc("/api/diagnostics/export", a.requireLogin(a.diagnosticExport))
	mux.HandleFunc("/api/login", a.loginHandler)
	mux.HandleFunc("/api/logout", a.requireLogin(a.logoutHandler))
	mux.HandleFunc("/api/auth/start", a.requireLogin(a.authStart))
	mux.HandleFunc("/api/auth/complete", a.requireLogin(a.authComplete))
	mux.HandleFunc("/api/vault/folders", a.requireLogin(a.vaultFolders))
	mux.HandleFunc("/api/vault/select", a.requireLogin(a.vaultSelect))
	mux.HandleFunc("/api/list", a.requireLogin(a.list))
	mux.HandleFunc("/api/file", a.requireLogin(a.file))
	mux.HandleFunc("/api/save", a.requireLogin(a.save))
	mux.HandleFunc("/api/drafts", a.requireLogin(a.drafts))
	mux.HandleFunc("/api/draft", a.requireLogin(a.draft))
	mux.HandleFunc("/api/draft/save", a.requireLogin(a.draftSave))
	mux.HandleFunc("/api/folder", a.requireLogin(a.folder))
	mux.HandleFunc("/api/diary/list", a.requireLogin(a.diaryList))
	mux.HandleFunc("/api/diary/create-today", a.requireLogin(a.diaryCreateToday))
	mux.HandleFunc("/api/diary/settings", a.requireLogin(a.diarySettingsHandler))
	mux.HandleFunc("/api/diary/folders", a.requireLogin(a.diaryFolders))
	mux.HandleFunc("/api/diary/notice", a.requireLogin(a.diaryNotice))
	mux.HandleFunc("/api/diary/notice/dismiss", a.requireLogin(a.diaryNoticeDismiss))
	mux.HandleFunc("/api/theme", a.requireLogin(a.theme))
	mux.HandleFunc("/api/font", a.requireLogin(a.font))
	mux.HandleFunc("/api/language", a.requireLogin(a.language))
	mux.HandleFunc("/api/reset", a.requireLogin(a.reset))
	mux.HandleFunc("/api/reset/oauth", a.requireLogin(a.resetOAuth))
	mux.HandleFunc("/api/reset/vault", a.requireLogin(a.resetVault))
	mux.HandleFunc("/api/system/cpu-temp", a.requireLogin(a.cpuTemp))
}

func isRaspberryPi() bool {
	if goruntime.GOOS != "linux" {
		return false
	}
	model, err := os.ReadFile("/proc/device-tree/model")
	if err != nil {
		return false
	}
	return strings.Contains(strings.ToLower(string(model)), "raspberry pi")
}

func (a *apiServer) cpuTemp(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	if !isRaspberryPi() {
		writeJSON(w, map[string]any{"available": false})
		return
	}
	data, err := os.ReadFile("/sys/class/thermal/thermal_zone0/temp")
	if err != nil {
		writeJSON(w, map[string]any{"available": false})
		return
	}
	milli, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		writeJSON(w, map[string]any{"available": false})
		return
	}
	writeJSON(w, map[string]any{"available": true, "celsius": milli / 1000})
}

func (a *apiServer) status(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	themeID, err := a.themeID()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	language, err := a.languageID()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	fontStack, err := a.fontStack()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	diarySettings, err := a.app.DiarySettings()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	webAuthenticated := a.isAuthenticated(r)
	if !webAuthenticated {
		writeJSON(w, statusResponse{
			Version:          runtime.Version,
			WebURL:           a.app.WebURL(),
			LANURLs:          a.app.WebLANURLs(),
			WebPasswordFile:  a.app.Paths.WebPasswordFile,
			WebLoginRequired: true,
			WebAuthenticated: false,
			ThemeID:          themeID,
			Themes:           allThemes(),
			FontStack:        fontStack,
			Language:         language,
			Languages:        i18n.Languages(),
			Changelog:        runtime.Changelog,
			Diary:            diarySettings,
		})
		return
	}
	cfg, err := a.app.Config()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, statusResponse{
		Version:           runtime.Version,
		WebURL:            a.app.WebURL(),
		LANURLs:           a.app.WebLANURLs(),
		DataDir:           a.app.Paths.DataDir,
		OAuthClientFile:   a.app.Paths.OAuthClientFile,
		WebPasswordFile:   a.app.Paths.WebPasswordFile,
		WebLoginRequired:  true,
		WebAuthenticated:  true,
		SetupHTML:         setup.HTML(a.app.Paths.OAuthClientFile, language),
		OAuthClientExists: a.app.Auth.OAuthClientExists(),
		Authenticated:     a.app.Auth.TokenExists(),
		Vault:             cfg,
		ThemeID:           themeID,
		Themes:            allThemes(),
		FontStack:         fontStack,
		Language:          language,
		Languages:         i18n.Languages(),
		Changelog:         runtime.Changelog,
		Diary:             diarySettings,
	})
}

func (a *apiServer) loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if !a.login.checkPassword(req.Password) {
		writeError(w, http.StatusUnauthorized, errors.New("パスワードが違います"))
		return
	}
	token, err := a.login.createSession()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   7 * 24 * 60 * 60,
	})
	writeJSON(w, map[string]bool{"ok": true})
}

func (a *apiServer) logoutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	if cookie, err := r.Cookie(sessionCookieName); err == nil {
		a.login.deleteSession(cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
	writeJSON(w, map[string]bool{"ok": true})
}

func (a *apiServer) authStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	session, err := a.app.Auth.Start(r.Context())
	if err != nil {
		if errors.Is(err, auth.ErrMissingOAuthClient) {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, map[string]any{"url": session.URL, "port": session.Port})
}

func (a *apiServer) authComplete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req authCompleteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	code := strings.TrimSpace(req.Code)
	state := strings.TrimSpace(req.State)
	if strings.TrimSpace(req.CallbackURL) != "" {
		parsedCode, parsedState, err := auth.ParseCallbackURL(req.CallbackURL)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		code = parsedCode
		state = parsedState
	}
	if err := a.app.Auth.Complete(context.Background(), code, state); err != nil {
		status := http.StatusInternalServerError
		switch {
		case errors.Is(err, auth.ErrMissingOAuthCode), errors.Is(err, auth.ErrInvalidOAuthState):
			status = http.StatusBadRequest
		case errors.Is(err, auth.ErrNoActiveSession), errors.Is(err, auth.ErrOAuthCompleted):
			status = http.StatusConflict
		}
		writeError(w, status, err)
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

func (a *apiServer) vaultFolders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	parentID := r.URL.Query().Get("parent")
	if parentID == "" {
		parentID = "root"
	}
	client, err := a.app.Drive(r.Context())
	if err != nil {
		a.writeAppError(w, http.StatusUnauthorized, err)
		return
	}
	folders, err := client.ListFolders(r.Context(), parentID)
	if err != nil {
		a.writeAppError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, folders)
}

// diaryFolders lists subfolders for the Instant Diary root-folder picker. Unlike vaultFolders
// (which browses all of Drive to pick a new vault root), this defaults to and is meant to be
// browsed from the current vault root, since the diary root folder is always vault-relative.
func (a *apiServer) diaryFolders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	cfg, err := a.app.Config()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if cfg.VaultRootID == "" {
		writeError(w, http.StatusBadRequest, errors.New("vault rootが未設定です"))
		return
	}
	parentID := r.URL.Query().Get("parent")
	if parentID == "" {
		parentID = cfg.VaultRootID
	}
	client, err := a.app.Drive(r.Context())
	if err != nil {
		a.writeAppError(w, http.StatusUnauthorized, err)
		return
	}
	folders, err := client.ListFolders(r.Context(), parentID)
	if err != nil {
		a.writeAppError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, folders)
}

func (a *apiServer) vaultSelect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req selectVaultRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if strings.TrimSpace(req.ID) == "" || strings.TrimSpace(req.Name) == "" {
		writeError(w, http.StatusBadRequest, errors.New("vault rootを選択してください"))
		return
	}
	if err := a.app.SaveVaultRoot(req.ID, req.Name); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

func (a *apiServer) list(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	folderID := r.URL.Query().Get("folder")
	if folderID == "" {
		cfg, err := a.app.Config()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		folderID = cfg.VaultRootID
	}
	if folderID == "" {
		writeError(w, http.StatusBadRequest, errors.New("vault rootが未設定です"))
		return
	}
	client, err := a.app.Drive(r.Context())
	if err != nil {
		a.writeAppError(w, http.StatusUnauthorized, err)
		return
	}
	var files []core.FileMeta
	if cfg, cfgErr := a.app.Config(); cfgErr == nil && cfg.VaultRootID != "" {
		if idx, idxErr := a.app.VaultIndex(r.Context(), cfg.VaultRootID); idxErr == nil && idx != nil {
			files, err = idx.ListChildren(r.Context(), folderID)
		} else {
			files, err = client.ListChildren(r.Context(), folderID)
		}
	} else {
		files, err = client.ListChildren(r.Context(), folderID)
	}
	if err != nil {
		a.writeAppError(w, http.StatusInternalServerError, err)
		return
	}
	canGoParent := r.URL.Query().Get("parent") == "1"
	writeJSON(w, core.BuildExplorerEntries(files, canGoParent))
}

func (a *apiServer) file(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	fileID := r.URL.Query().Get("id")
	parentID := r.URL.Query().Get("parent")
	if fileID == "" {
		writeError(w, http.StatusBadRequest, errors.New("file idが必要です"))
		return
	}
	client, err := a.app.Drive(r.Context())
	if err != nil {
		a.writeAppError(w, http.StatusUnauthorized, err)
		return
	}
	content, meta, err := client.DownloadText(r.Context(), fileID)
	if err != nil {
		a.writeAppError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, map[string]any{
		"content": content,
		"snapshot": core.FileSnapshot{
			ID:           meta.ID,
			ParentID:     parentID,
			Name:         meta.Name,
			ModifiedTime: meta.ModifiedTime,
			MD5Checksum:  meta.MD5Checksum,
		},
	})
}

func (a *apiServer) save(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req saveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if !core.ValidMarkdownBaseName(req.Name) {
		writeError(w, http.StatusBadRequest, errors.New("ファイル名が不正です"))
		return
	}
	acquireStarted := time.Now()
	slog.Info("drive.file.save.acquire.start", "request_id", cleanDiagnosticToken(r.Header.Get("X-Vault-Request-ID")))
	client, err := a.app.Drive(r.Context())
	if err != nil {
		slog.Warn("drive.file.save.acquire.failed", "request_id", cleanDiagnosticToken(r.Header.Get("X-Vault-Request-ID")), "duration_ms", time.Since(acquireStarted).Milliseconds())
		a.writeAppError(w, http.StatusUnauthorized, err)
		return
	}
	cfg, _ := a.app.Config()
	var idx *drive.VaultIndex
	if cfg.VaultRootID != "" {
		idx, _ = a.app.VaultIndex(r.Context(), cfg.VaultRootID)
	}
	result, conflict, err := a.saveOnce(r.Context(), req, func() (drive.SaveResult, error) {
		transferStarted := time.Now()
		slog.Info("drive.file.save.transfer.start", "request_id", cleanDiagnosticToken(r.Header.Get("X-Vault-Request-ID")), "content_bytes", len(req.Content), "acquire_ms", time.Since(acquireStarted).Milliseconds())
		result, saveErr := drive.SaveMarkdown(r.Context(), client, drive.SaveRequest{
			ParentID: req.ParentID,
			Name:     req.Name,
			Content:  req.Content,
			Snapshot: req.Snapshot,
			Index:    idx,
		})
		if saveErr != nil {
			slog.Warn("drive.file.save.transfer.failed", "request_id", cleanDiagnosticToken(r.Header.Get("X-Vault-Request-ID")), "duration_ms", time.Since(transferStarted).Milliseconds())
		} else {
			slog.Info("drive.file.save.transfer.finish", "request_id", cleanDiagnosticToken(r.Header.Get("X-Vault-Request-ID")), "duration_ms", time.Since(transferStarted).Milliseconds())
		}
		return result, saveErr
	})
	if conflict {
		writeError(w, http.StatusConflict, fmt.Errorf("idempotency key reused for different content"))
		return
	}
	if err != nil {
		a.writeAppError(w, http.StatusInternalServerError, err)
		return
	}
	resp := saveResponse{SaveResult: result}
	if strings.TrimSpace(req.DraftID) != "" {
		if delErr := a.app.Drafts.Delete(strings.TrimSpace(req.DraftID)); delErr == nil {
			resp.DraftDeleted = true
		}
	}
	switch req.RefreshView {
	case "explorer":
		folderID := req.RefreshFolderID
		if folderID == "" {
			folderID = cfg.VaultRootID
		}
		var files []core.FileMeta
		var listErr error
		if idx != nil {
			files, listErr = idx.ChildrenSnapshot(folderID)
		} else {
			files, listErr = client.ListChildren(r.Context(), folderID)
		}
		if listErr != nil {
			resp.RefreshError = listErr.Error()
		} else {
			resp.ExplorerEntries = core.BuildExplorerEntries(files, req.RefreshParent)
			if !req.RefreshParent {
				if drafts, dErr := a.app.Drafts.List(); dErr == nil {
					resp.Drafts = drafts
				}
				if noticeFile, noticeParent, ok := a.app.DiaryNotice(); ok {
					resp.DiaryNotice = &diaryNoticeResponse{File: &noticeFile, ParentID: noticeParent}
				} else {
					resp.DiaryNotice = &diaryNoticeResponse{}
				}
			}
		}
	case "diary":
		if settings, sErr := a.app.DiarySettings(); sErr != nil {
			resp.RefreshError = sErr.Error()
		} else {
			var entries []diary.Entry
			var dErr error
			if idx != nil {
				entries, dErr = diary.ListDiaryEntriesSnapshot(idx, settings)
			} else {
				entries, dErr = diary.ListDiaryEntries(r.Context(), client, cfg.VaultRootID, settings)
			}
			if dErr != nil {
				resp.RefreshError = dErr.Error()
			} else {
				resp.DiaryEntries = entries
			}
		}
	}
	writeJSON(w, resp)
}

func (a *apiServer) drafts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	drafts, err := a.app.Drafts.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, drafts)
}

func (a *apiServer) draft(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var req draftSaveRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		if strings.TrimSpace(req.ParentID) == "" {
			writeError(w, http.StatusBadRequest, errors.New("parentIdが必要です"))
			return
		}
		if strings.TrimSpace(req.Name) != "" && !core.ValidMarkdownBaseName(req.Name) {
			writeError(w, http.StatusBadRequest, errors.New("ファイル名が不正です"))
			return
		}
		if err := a.app.Drafts.Save(draft.SaveRequest{
			ID:              req.ID,
			ParentID:        req.ParentID,
			Name:            req.Name,
			Content:         req.Content,
			OriginalName:    req.OriginalName,
			OriginalContent: req.OriginalContent,
			Snapshot:        req.Snapshot,
		}); err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, map[string]bool{"ok": true})
	case http.MethodDelete:
		id := r.URL.Query().Get("id")
		if err := a.app.Drafts.Delete(id); err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, map[string]bool{"ok": true})
	default:
		methodNotAllowed(w)
	}
}

func (a *apiServer) draftSave(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req draftDriveSaveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	d, ok, err := a.app.Drafts.Get(req.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if !ok {
		writeError(w, http.StatusNotFound, errors.New("下書きが見つかりません"))
		return
	}
	if !core.ValidMarkdownBaseName(d.Name) {
		writeError(w, http.StatusBadRequest, errors.New("ファイル名が不正です"))
		return
	}
	client, err := a.app.Drive(r.Context())
	if err != nil {
		a.writeAppError(w, http.StatusUnauthorized, err)
		return
	}
	result, err := drive.SaveMarkdown(r.Context(), client, drive.SaveRequest{
		ParentID: d.ParentID,
		Name:     d.Name,
		Content:  d.Content,
		Snapshot: d.Snapshot,
	})
	if err != nil {
		a.writeAppError(w, http.StatusInternalServerError, err)
		return
	}
	if err := a.app.Drafts.Delete(d.ID); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, result)
}

func (a *apiServer) folder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req createFolderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if strings.TrimSpace(req.ParentID) == "" {
		writeError(w, http.StatusBadRequest, errors.New("parentIdが必要です"))
		return
	}
	if !core.ValidFolderName(req.Name) {
		writeError(w, http.StatusBadRequest, errors.New("フォルダ名が不正です"))
		return
	}
	client, err := a.app.Drive(r.Context())
	if err != nil {
		a.writeAppError(w, http.StatusUnauthorized, err)
		return
	}
	result, err := drive.CreateFolderUnique(r.Context(), client, req.ParentID, strings.TrimSpace(req.Name))
	if err != nil {
		a.writeAppError(w, http.StatusInternalServerError, err)
		return
	}
	if cfg, cfgErr := a.app.Config(); cfgErr == nil && cfg.VaultRootID != "" {
		if idx, idxErr := a.app.VaultIndex(r.Context(), cfg.VaultRootID); idxErr == nil && idx != nil {
			idx.RecordUpsert(result.Folder, req.ParentID)
		}
	}
	writeJSON(w, result)
}

func (a *apiServer) diaryList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	cfg, err := a.app.Config()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if cfg.VaultRootID == "" {
		writeError(w, http.StatusBadRequest, errors.New("vault rootが未設定です"))
		return
	}
	settings, err := a.app.DiarySettings()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	client, err := a.app.Drive(r.Context())
	if err != nil {
		a.writeAppError(w, http.StatusUnauthorized, err)
		return
	}
	var entries []diary.Entry
	if idx, idxErr := a.app.VaultIndex(r.Context(), cfg.VaultRootID); idxErr == nil && idx != nil {
		entries, err = diary.ListDiaryEntriesWithIndex(r.Context(), idx, settings)
	} else {
		entries, err = diary.ListDiaryEntries(r.Context(), client, cfg.VaultRootID, settings)
	}
	if err != nil {
		a.writeAppError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, entries)
}

func (a *apiServer) diaryCreateToday(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	cfg, err := a.app.Config()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if cfg.VaultRootID == "" {
		writeError(w, http.StatusBadRequest, errors.New("vault rootが未設定です"))
		return
	}
	settings, err := a.app.DiarySettings()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	client, err := a.app.Drive(r.Context())
	if err != nil {
		a.writeAppError(w, http.StatusUnauthorized, err)
		return
	}
	file, parentID, err := diary.CreateManualDiary(r.Context(), client, cfg.VaultRootID, settings)
	if err != nil {
		a.writeAppError(w, http.StatusInternalServerError, err)
		return
	}
	if idx, idxErr := a.app.VaultIndex(r.Context(), cfg.VaultRootID); idxErr == nil && idx != nil {
		idx.RecordUpsert(file, parentID)
	}
	writeJSON(w, diaryCreateResponse{File: file, ParentID: parentID})
}

func (a *apiServer) diaryNotice(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	file, parentID, ok := a.app.DiaryNotice()
	if !ok {
		writeJSON(w, diaryNoticeResponse{})
		return
	}
	writeJSON(w, diaryNoticeResponse{File: &file, ParentID: parentID})
}

func (a *apiServer) diaryNoticeDismiss(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	a.app.ClearDiaryNotice()
	writeJSON(w, map[string]bool{"ok": true})
}

func (a *apiServer) diarySettingsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		settings, err := a.app.DiarySettings()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, diarySettingsResponse{Settings: settings})
	case http.MethodPost:
		var req diary.Settings
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		settings := diary.ValidSettings(req)
		if err := a.app.SaveDiarySettings(settings); err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		if settings.Enabled {
			a.app.RunDiaryTickNow()
		}
		writeJSON(w, diarySettingsResponse{Settings: settings})
	default:
		methodNotAllowed(w)
	}
}

func (a *apiServer) theme(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req themeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	theme, ok := findTheme(strings.TrimSpace(req.ID))
	if !ok {
		writeError(w, http.StatusBadRequest, errors.New("不明なテーマです"))
		return
	}
	settings, err := a.app.WebSettings()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	settings.ThemeID = theme.ID
	if err := a.app.SaveWebSettings(settings); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, themeResponse{
		ThemeID: theme.ID,
		Theme:   theme,
		Themes:  allThemes(),
	})
}

func (a *apiServer) font(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req fontRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	settings, err := a.app.WebSettings()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	settings.FontStack = normalizeFontStack(req.FontStack)
	if err := a.app.SaveWebSettings(settings); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, fontResponse{FontStack: settings.FontStack})
}

func (a *apiServer) language(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req languageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := a.app.SaveLanguage(req.ID); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, languageResponse{
		Language:  i18n.ValidLanguage(req.ID),
		Languages: i18n.Languages(),
	})
}

func (a *apiServer) reset(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	if err := a.app.ResetAuthAndVault(); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

func (a *apiServer) resetOAuth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	if err := a.app.ResetAuth(); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

func (a *apiServer) resetVault(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	if err := a.app.ResetVaultRoot(); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, err error) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

func writeErrorCode(w http.ResponseWriter, status int, code string, err error) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"code":  code,
		"error": err.Error(),
	})
}

func (a *apiServer) writeAppError(w http.ResponseWriter, status int, err error) {
	err = a.app.HandleAuthError(err)
	if errors.Is(err, auth.ErrOAuthReauthRequired) {
		writeErrorCode(w, http.StatusUnauthorized, oauthReauthRequiredCode, err)
		return
	}
	writeError(w, status, err)
}

func methodNotAllowed(w http.ResponseWriter) {
	writeError(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed"))
}

func (a *apiServer) themeID() (string, error) {
	settings, err := a.app.WebSettings()
	if err != nil {
		return "", err
	}
	return validThemeID(settings.ThemeID), nil
}

func (a *apiServer) fontStack() ([]string, error) {
	settings, err := a.app.WebSettings()
	if err != nil {
		return nil, err
	}
	return configuredFontStack(settings.FontStack), nil
}

func (a *apiServer) languageID() (string, error) {
	settings, err := a.app.WebSettings()
	if err != nil {
		return "", err
	}
	return i18n.ValidLanguage(settings.Language), nil
}

func (a *apiServer) requireLogin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !a.isAuthenticated(r) {
			writeError(w, http.StatusUnauthorized, errors.New("Web UIへのログインが必要です"))
			return
		}
		next(w, r)
	}
}

func (a *apiServer) isAuthenticated(r *http.Request) bool {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil {
		return false
	}
	return a.login.validSession(cookie.Value)
}

func lanURLs(port int) []string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	urls := make([]string, 0)
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			ip = ip.To4()
			if ip == nil || ip.IsLoopback() || ip.IsUnspecified() {
				continue
			}
			urls = append(urls, "http://"+ip.String()+":"+strconv.Itoa(port))
		}
	}
	return urls
}
