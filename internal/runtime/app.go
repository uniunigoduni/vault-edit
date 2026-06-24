package runtime

import (
	"context"
	"fmt"
	"sync"

	"vaultedit/internal/auth"
	"vaultedit/internal/config"
	"vaultedit/internal/draft"
	"vaultedit/internal/drive"
	"vaultedit/internal/i18n"
)

const Version = "0.5.0"

type App struct {
	Paths  config.Paths
	Auth   *auth.Manager
	Drafts *draft.Store

	mu      sync.RWMutex
	drive   drive.Client
	webURL  string
	lanURLs []string
}

func New(paths config.Paths) *App {
	return &App{
		Paths:  paths,
		Auth:   auth.New(paths),
		Drafts: draft.NewStore(paths.DraftsFile),
	}
}

func (a *App) SetDriveForTest(client drive.Client) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.drive = client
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

func (a *App) SaveVaultRoot(id, name string) error {
	return a.Paths.SaveConfig(config.AppConfig{VaultRootID: id, VaultRootName: name})
}

func (a *App) SaveWebSettings(settings config.WebSettings) error {
	return a.Paths.SaveWebSettings(settings)
}

func (a *App) ResetAuth() error {
	a.mu.Lock()
	a.drive = nil
	a.mu.Unlock()
	return a.Paths.ResetAuth()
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
	a.mu.Unlock()
	return a.Paths.ResetAuthAndVault()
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
	a.mu.RUnlock()
	if client != nil {
		return client, nil
	}

	// The Drive client is cached across requests, so its OAuth token source must not
	// be bound to a request-scoped context. Individual Drive API calls still receive
	// the caller's ctx, preserving per-request cancellation where it is appropriate.
	clientCtx := context.Background()

	httpClient, err := a.Auth.HTTPClient(clientCtx)
	if err != nil {
		return nil, err
	}
	googleDrive, err := drive.NewGoogle(clientCtx, httpClient)
	if err != nil {
		return nil, err
	}
	a.mu.Lock()
	a.drive = googleDrive
	a.mu.Unlock()
	return googleDrive, nil
}
