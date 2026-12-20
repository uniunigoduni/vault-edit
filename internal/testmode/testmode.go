// Package testmode wires up テスト動作確認モード (test mode): a self-contained run of
// vault-edit that never touches the real vault-edit_data/, never calls Google, and skips
// OAuth entirely. It is only ever activated by main.go when vault-edit is started with the
// --test command line flag; a normal launch never imports behavior from here beyond the
// no-op of not calling Setup.
package testmode

import (
	_ "embed"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"vaultedit/internal/config"
	"vaultedit/internal/diary"
	"vaultedit/internal/drive"
)

const (
	vaultDirName     = "dummy_vault"
	dummyVaultRootID = "root"
	dummyVaultName   = "テスト用ダミーVault"
)

//go:embed seed_vault.json
var seedVaultJSON []byte

type seedFile struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

// Setup ensures the dummy storage folder and dummy auth/config files exist under paths.DataDir,
// then returns a drive.Client backed by that dummy folder. paths must already point at a
// test-mode-only data directory (see config.ResolveTestPaths); Setup never touches anything
// outside of paths.DataDir.
func Setup(paths config.Paths) (*drive.Local, error) {
	vaultDir := filepath.Join(paths.DataDir, vaultDirName)
	if _, err := os.Stat(vaultDir); os.IsNotExist(err) {
		if err := seedVault(vaultDir); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}

	if err := ensureDummyOAuthClient(paths); err != nil {
		return nil, err
	}
	if err := RewriteDummyToken(paths); err != nil {
		return nil, err
	}
	if err := ensureVaultRootConfig(paths); err != nil {
		return nil, err
	}
	if err := ensureDefaultWebSettings(paths); err != nil {
		return nil, err
	}

	return drive.NewLocal(vaultDir), nil
}

func seedVault(vaultDir string) error {
	var files []seedFile
	if err := json.Unmarshal(seedVaultJSON, &files); err != nil {
		return err
	}
	if err := os.MkdirAll(vaultDir, 0o700); err != nil {
		return err
	}
	for _, file := range files {
		target := filepath.Join(vaultDir, filepath.FromSlash(file.Path))
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			return err
		}
		if err := os.WriteFile(target, []byte(file.Content), 0o600); err != nil {
			return err
		}
	}
	refPath := filepath.Join(vaultDir, "参考資料.txt")
	return os.WriteFile(refPath, []byte("これは Markdown 以外のファイル表示の確認用です。\n"), 0o600)
}

func ensureDummyOAuthClient(paths config.Paths) error {
	if paths.OAuthClientExists() {
		return nil
	}
	dummy := []byte(`{"installed":{"client_id":"test-mode-dummy.apps.googleusercontent.com","client_secret":"test-mode-dummy-secret","redirect_uris":["http://127.0.0.1"],"auth_uri":"https://accounts.google.com/o/oauth2/auth","token_uri":"https://oauth2.googleapis.com/token"}}`)
	return os.WriteFile(paths.OAuthClientFile, dummy, 0o600)
}

// RewriteDummyToken (re)writes a dummy token.json that only exists to satisfy
// auth.Manager.TokenExists() so the UI shows the app as authenticated. It is never actually
// used to call Google, because test mode overrides App's drive factory to always return the
// local dummy client.
func RewriteDummyToken(paths config.Paths) error {
	token := map[string]any{
		"access_token":  "test-mode-dummy-access-token",
		"token_type":    "Bearer",
		"refresh_token": "test-mode-dummy-refresh-token",
		"expiry":        time.Now().Add(24 * time.Hour).Format(time.RFC3339),
	}
	b, err := json.MarshalIndent(token, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(paths.TokenFile, b, 0o600)
}

func ensureVaultRootConfig(paths config.Paths) error {
	cfg, err := paths.LoadConfig()
	if err != nil {
		return err
	}
	if cfg.VaultRootID != "" {
		return nil
	}
	return paths.SaveConfig(config.AppConfig{
		VaultRootID:   dummyVaultRootID,
		VaultRootName: dummyVaultName,
	})
}

func ensureDefaultWebSettings(paths config.Paths) error {
	if _, err := os.Stat(paths.WebSettingsFile); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	return paths.SaveWebSettings(config.WebSettings{
		Diary: diary.Settings{
			Enabled:    true,
			RootFolder: diary.DefaultRootFolder,
		},
	})
}
