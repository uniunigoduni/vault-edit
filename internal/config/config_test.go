package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPathsFromExecutable(t *testing.T) {
	paths := PathsFromExecutable(filepath.Join("tmp", "vault-edit"))
	if filepath.Base(paths.DataDir) != DataDirName {
		t.Fatalf("DataDir=%q", paths.DataDir)
	}
	if filepath.Base(paths.ConfigFile) != ConfigFileName {
		t.Fatalf("ConfigFile=%q", paths.ConfigFile)
	}
	if filepath.Base(paths.TokenFile) != TokenFileName {
		t.Fatalf("TokenFile=%q", paths.TokenFile)
	}
	if filepath.Base(paths.OAuthClientFile) != OAuthClientFileName {
		t.Fatalf("OAuthClientFile=%q", paths.OAuthClientFile)
	}
	if filepath.Base(paths.WebPasswordFile) != WebPasswordFileName {
		t.Fatalf("WebPasswordFile=%q", paths.WebPasswordFile)
	}
	if filepath.Base(paths.WebSettingsFile) != WebSettingsFileName {
		t.Fatalf("WebSettingsFile=%q", paths.WebSettingsFile)
	}
	if filepath.Base(paths.AuthURLFile) != AuthURLFileName {
		t.Fatalf("AuthURLFile=%q", paths.AuthURLFile)
	}
}

func TestWebSettingsLoadSave(t *testing.T) {
	paths := PathsFromExecutable(filepath.Join(t.TempDir(), "vault-edit"))
	if err := paths.Ensure(); err != nil {
		t.Fatalf("Ensure returned error: %v", err)
	}
	settings, err := paths.LoadWebSettings()
	if err != nil {
		t.Fatalf("LoadWebSettings returned error: %v", err)
	}
	if settings.ThemeID != "" {
		t.Fatalf("ThemeID=%q", settings.ThemeID)
	}
	if settings.Language != "" {
		t.Fatalf("Language=%q", settings.Language)
	}
	if len(settings.FontStack) != 0 {
		t.Fatalf("FontStack=%q", settings.FontStack)
	}
	fontStack := []string{"noto-sans-mono", "system"}
	if err := paths.SaveWebSettings(WebSettings{ThemeID: "dracula", Language: "en", FontStack: fontStack}); err != nil {
		t.Fatalf("SaveWebSettings returned error: %v", err)
	}
	if _, err := os.Stat(paths.WebSettingsFile); err != nil {
		t.Fatalf("web settings file was not written: %v", err)
	}
	settings, err = paths.LoadWebSettings()
	if err != nil {
		t.Fatalf("LoadWebSettings returned error after save: %v", err)
	}
	if settings.ThemeID != "dracula" {
		t.Fatalf("ThemeID=%q", settings.ThemeID)
	}
	if settings.Language != "en" {
		t.Fatalf("Language=%q", settings.Language)
	}
	if len(settings.FontStack) != 2 || settings.FontStack[0] != "noto-sans-mono" || settings.FontStack[1] != "system" {
		t.Fatalf("FontStack=%q", settings.FontStack)
	}
}
