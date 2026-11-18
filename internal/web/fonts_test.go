package web

import (
	"fmt"
	"strings"
	"testing"
)

func TestNormalizeFontStack(t *testing.T) {
	got := normalizeFontStack([]string{"noto-serif-jp", "system", "unknown", "noto-serif-jp"})
	if len(got) != len(defaultFontStack) {
		t.Fatalf("font count=%d want=%d", len(got), len(defaultFontStack))
	}
	if got[0] != "noto-serif-jp" || got[1] != "system" {
		t.Fatalf("leading fonts=%q", got[:2])
	}
	seen := make(map[string]bool, len(got))
	for _, id := range got {
		if seen[id] {
			t.Fatalf("duplicate font ID %q", id)
		}
		seen[id] = true
	}
}

func TestConfiguredFontStackDistinguishesUnsetSetting(t *testing.T) {
	if got := configuredFontStack(nil); got != nil {
		t.Fatalf("unset font stack=%q", got)
	}
	if got := configuredFontStack([]string{"system"}); len(got) != len(defaultFontStack) || got[0] != "system" {
		t.Fatalf("configured font stack=%q", got)
	}
}

func TestServerFontCatalogMatchesBrowserCatalogOrder(t *testing.T) {
	appBytes, err := embeddedAssets.ReadFile("assets/app.js")
	if err != nil {
		t.Fatalf("read app.js: %v", err)
	}
	app := strings.ReplaceAll(string(appBytes), "\r\n", "\n")
	start := strings.Index(app, "const fontCatalog = [")
	end := strings.Index(app, "];\nconst fontCatalogByID")
	if start < 0 || end <= start {
		t.Fatal("could not locate browser font catalog")
	}
	catalog := app[start:end]
	position := -1
	for _, id := range defaultFontStack {
		next := strings.Index(catalog, fmt.Sprintf(`id: %q`, id))
		if next < 0 {
			t.Fatalf("browser font catalog is missing %q", id)
		}
		if next <= position {
			t.Fatalf("browser font catalog order differs at %q", id)
		}
		position = next
	}
}
