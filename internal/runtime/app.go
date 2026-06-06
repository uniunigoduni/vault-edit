package runtime

import (
	"context"
	"sync"

	"vaultedit/internal/auth"
	"vaultedit/internal/config"
	"vaultedit/internal/drive"
)

const Version = "0.1.0"

type App struct {
	Paths config.Paths
	Auth  *auth.Manager

	mu      sync.RWMutex
	drive   drive.Client
	webURL  string
	lanURLs []string
}

func New(paths config.Paths) *App {
	return &App{
		Paths: paths,
		Auth:  auth.New(paths),
	}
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

func (a *App) SaveVaultRoot(id, name string) error {
	return a.Paths.SaveConfig(config.AppConfig{VaultRootID: id, VaultRootName: name})
}

func (a *App) ResetAuthAndVault() error {
	a.mu.Lock()
	a.drive = nil
	a.mu.Unlock()
	return a.Paths.ResetAuthAndVault()
}

func (a *App) Drive(ctx context.Context) (drive.Client, error) {
	a.mu.RLock()
	client := a.drive
	a.mu.RUnlock()
	if client != nil {
		return client, nil
	}

	httpClient, err := a.Auth.HTTPClient(ctx)
	if err != nil {
		return nil, err
	}
	googleDrive, err := drive.NewGoogle(ctx, httpClient)
	if err != nil {
		return nil, err
	}
	a.mu.Lock()
	a.drive = googleDrive
	a.mu.Unlock()
	return googleDrive, nil
}
