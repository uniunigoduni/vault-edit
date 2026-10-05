// Package testmode wires up テスト動作確認モード (test mode): a self-contained run of
// vault-edit that never touches the real vault-edit_data/, never calls Google, and skips
// OAuth entirely. It is only ever activated by main.go when vault-edit is started with the
// --test command line flag; a normal launch never imports behavior from here beyond the
// no-op of not calling Setup.
package testmode

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"vaultedit/internal/config"
	"vaultedit/internal/drive"
)

const (
	vaultDirName     = "dummy_vault"
	dummyVaultRootID = "root"
	dummyVaultName   = "テスト用ダミーVault"
)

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

	return drive.NewLocal(vaultDir), nil
}

func seedVault(vaultDir string) error {
	dirs := []string{
		vaultDir,
		filepath.Join(vaultDir, "メモ"),
		filepath.Join(vaultDir, "プロジェクト"),
	}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
	}
	files := map[string]string{
		filepath.Join(vaultDir, "ようこそ.md"): "# ようこそ\n\nこれはテスト動作確認モード用のダミーVaultです。\n" +
			"実行ファイル横の vault-edit_data_test フォルダの中にあり、Google Driveへは一切アクセスしません。\n" +
			"自由に編集・保存してWeb UI/CLIの動作を確認できます。\n",
		filepath.Join(vaultDir, "メモ", "買い物リスト.md"): "# 買い物リスト\n\n- 卵\n- 牛乳\n- コーヒー\n",
		filepath.Join(vaultDir, "参考資料.txt"):         "これは Markdown 以外のファイル表示の確認用です。\n",
	}
	for path, content := range files {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			return err
		}
	}
	return nil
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
	return paths.SaveConfig(config.AppConfig{VaultRootID: dummyVaultRootID, VaultRootName: dummyVaultName})
}
