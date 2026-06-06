package config

import (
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
	if filepath.Base(paths.AuthURLFile) != AuthURLFileName {
		t.Fatalf("AuthURLFile=%q", paths.AuthURLFile)
	}
}
