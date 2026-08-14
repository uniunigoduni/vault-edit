package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"vaultedit/internal/diary"
)

const (
	DataDirName         = "vault-edit_data"
	TestDataDirName     = "vault-edit_data_test"
	ConfigFileName      = "config.json"
	TokenFileName       = "token.json"
	OAuthClientFileName = "oauth_client.json"
	WebPortFileName     = "web_port.json"
	WebSettingsFileName = "web_settings.json"
	WebPasswordFileName = "web_password.txt"
	AuthURLFileName     = "auth_url.txt"
	DraftsFileName      = "drafts.json"
)

type Paths struct {
	ExePath         string
	ExeDir          string
	DataDir         string
	ConfigFile      string
	TokenFile       string
	OAuthClientFile string
	WebPortFile     string
	WebSettingsFile string
	WebPasswordFile string
	AuthURLFile     string
	DraftsFile      string
}

type AppConfig struct {
	VaultRootID   string `json:"vaultRootId"`
	VaultRootName string `json:"vaultRootName"`
}

type WebPort struct {
	URL          string   `json:"url"`
	LANURLs      []string `json:"lanUrls"`
	Port         int      `json:"port"`
	PasswordFile string   `json:"passwordFile"`
}

type WebSettings struct {
	ThemeID   string         `json:"themeId"`
	Language  string         `json:"language,omitempty"`
	FontStack []string       `json:"fontStack,omitempty"`
	Diary     diary.Settings `json:"diary,omitempty"`
}

func ResolvePaths() (Paths, error) {
	return resolvePaths(DataDirName)
}

// ResolveTestPaths resolves Paths for テスト動作確認モード, using a data directory that is
// entirely separate from the normal vault-edit_data/ so real credentials and vault settings
// are never touched by a test-mode run.
func ResolveTestPaths() (Paths, error) {
	return resolvePaths(TestDataDirName)
}

func resolvePaths(dataDirName string) (Paths, error) {
	exe, err := os.Executable()
	if err != nil {
		return Paths{}, err
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return Paths{}, err
	}
	return pathsFromExecutable(exe, dataDirName), nil
}

func PathsFromExecutable(exe string) Paths {
	return pathsFromExecutable(exe, DataDirName)
}

func pathsFromExecutable(exe, dataDirName string) Paths {
	exeDir := filepath.Dir(exe)
	dataDir := filepath.Join(exeDir, dataDirName)
	return Paths{
		ExePath:         exe,
		ExeDir:          exeDir,
		DataDir:         dataDir,
		ConfigFile:      filepath.Join(dataDir, ConfigFileName),
		TokenFile:       filepath.Join(dataDir, TokenFileName),
		OAuthClientFile: filepath.Join(dataDir, OAuthClientFileName),
		WebPortFile:     filepath.Join(dataDir, WebPortFileName),
		WebSettingsFile: filepath.Join(dataDir, WebSettingsFileName),
		WebPasswordFile: filepath.Join(dataDir, WebPasswordFileName),
		AuthURLFile:     filepath.Join(dataDir, AuthURLFileName),
		DraftsFile:      filepath.Join(dataDir, DraftsFileName),
	}
}

func (p Paths) Ensure() error {
	if err := os.MkdirAll(p.DataDir, 0700); err != nil {
		return err
	}
	probe := filepath.Join(p.DataDir, ".write-test")
	if err := os.WriteFile(probe, []byte("ok"), 0600); err != nil {
		return fmt.Errorf("%s に書き込めません: %w", p.DataDir, err)
	}
	_ = os.Remove(probe)
	return nil
}

func (p Paths) OAuthClientExists() bool {
	_, err := os.Stat(p.OAuthClientFile)
	return err == nil
}

func (p Paths) TokenExists() bool {
	_, err := os.Stat(p.TokenFile)
	return err == nil
}

func (p Paths) LoadConfig() (AppConfig, error) {
	b, err := os.ReadFile(p.ConfigFile)
	if errors.Is(err, os.ErrNotExist) {
		return AppConfig{}, nil
	}
	if err != nil {
		return AppConfig{}, err
	}
	var cfg AppConfig
	if err := json.Unmarshal(b, &cfg); err != nil {
		return AppConfig{}, err
	}
	return cfg, nil
}

func (p Paths) SaveConfig(cfg AppConfig) error {
	return writeJSON(p.ConfigFile, cfg)
}

func (p Paths) SaveWebPort(port WebPort) error {
	return writeJSON(p.WebPortFile, port)
}

func (p Paths) LoadWebSettings() (WebSettings, error) {
	b, err := os.ReadFile(p.WebSettingsFile)
	if errors.Is(err, os.ErrNotExist) {
		return WebSettings{}, nil
	}
	if err != nil {
		return WebSettings{}, err
	}
	var settings WebSettings
	if err := json.Unmarshal(b, &settings); err != nil {
		return WebSettings{}, err
	}
	return settings, nil
}

func (p Paths) SaveWebSettings(settings WebSettings) error {
	return writeJSON(p.WebSettingsFile, settings)
}

func (p Paths) ResetAuth() error {
	for _, path := range []string{p.TokenFile, p.AuthURLFile} {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

func (p Paths) ResetVaultRoot() error {
	for _, path := range []string{p.ConfigFile, p.DraftsFile} {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

func (p Paths) ResetAuthAndVault() error {
	if err := p.ResetAuth(); err != nil {
		return err
	}
	return p.ResetVaultRoot()
}

func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
