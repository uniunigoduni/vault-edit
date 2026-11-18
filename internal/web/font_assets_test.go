package web

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func TestBundledFontAssets(t *testing.T) {
	fontFiles := []string{
		"noto-sans-mono.woff2",
		"shippori-mincho.woff2",
		"noto-sans-jp.woff2",
		"noto-serif-jp.woff2",
		"zen-kaku-gothic-new.woff2",
		"zen-maru-gothic.woff2",
		"zen-old-mincho.woff2",
		"kh-dot-akihabara-16.woff2",
		"kh-dot-dougenzaka-12.woff2",
		"kh-dot-dougenzaka-16.woff2",
		"kh-dot-hatchoubori-16.woff2",
		"kh-dot-kabutochou-16.woff2",
		"kh-dot-kagurazaka-12.woff2",
		"kh-dot-kagurazaka-16.woff2",
		"kh-dot-kodenmachou-12.woff2",
		"kh-dot-kodenmachou-12-ki.woff2",
		"kh-dot-kodenmachou-12-ko.woff2",
		"kh-dot-kodenmachou-16.woff2",
		"kh-dot-kodenmachou-16-ki.woff2",
		"kh-dot-ningyouchou-16.woff2",
	}

	cssBytes, err := embeddedAssets.ReadFile("assets/fonts.css")
	if err != nil {
		t.Fatalf("read fonts.css: %v", err)
	}
	css := string(cssBytes)
	var total int
	for _, name := range fontFiles {
		path := "assets/fonts/" + name
		data, err := embeddedAssets.ReadFile(path)
		if err != nil {
			t.Errorf("read %s: %v", path, err)
			continue
		}
		if len(data) < 4 || !bytes.Equal(data[:4], []byte("wOF2")) {
			t.Errorf("%s does not have a WOFF2 header", path)
		}
		if !strings.Contains(css, fmt.Sprintf("/fonts/%s", name)) {
			t.Errorf("fonts.css does not reference %s", name)
		}
		total += len(data)
	}
	if total > 30*1024*1024 {
		t.Errorf("bundled WOFF2 files are too large: %d bytes", total)
	}
}

func TestFontSettingsAssetsAndCachePolicy(t *testing.T) {
	indexBytes, err := embeddedAssets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatalf("read index.html: %v", err)
	}
	index := string(indexBytes)
	if !strings.Contains(index, `id="fontBtn"`) {
		t.Error("font settings button is missing")
	}
	if strings.Contains(index, "data-font-choice") {
		t.Error("legacy Gothic/Mincho toggle is still present")
	}

	swBytes, err := embeddedAssets.ReadFile("assets/sw.js")
	if err != nil {
		t.Fatalf("read sw.js: %v", err)
	}
	sw := strings.ReplaceAll(string(swBytes), "\r\n", "\n")
	if !strings.Contains(sw, `const FONT_CACHE_NAME = "vault-edit-fonts-v1"`) {
		t.Error("font cache is missing")
	}
	staticListEnd := strings.Index(sw, "];\n\nself.addEventListener")
	if staticListEnd < 0 {
		t.Fatal("could not locate the static asset list")
	}
	if strings.Contains(sw[:staticListEnd], ".woff2") {
		t.Error("font binaries must not be pre-cached")
	}
}
