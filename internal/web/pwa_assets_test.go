package web

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestPWAManifestMatchesStandaloneLANShortcutContract(t *testing.T) {
	manifestBytes, err := embeddedAssets.ReadFile("assets/manifest.webmanifest")
	if err != nil {
		t.Fatalf("read manifest.webmanifest: %v", err)
	}

	var manifest map[string]any
	if err := json.Unmarshal(manifestBytes, &manifest); err != nil {
		t.Fatalf("parse manifest.webmanifest: %v", err)
	}
	if got := manifest["display"]; got != "standalone" {
		t.Fatalf("manifest display = %v, want standalone", got)
	}
	if orientation, ok := manifest["orientation"]; ok {
		t.Fatalf("manifest must inherit the OS orientation policy; found orientation=%v", orientation)
	}

	legacyBytes, err := embeddedAssets.ReadFile("assets/manifest.json")
	if err != nil {
		t.Fatalf("read legacy manifest.json: %v", err)
	}
	if string(legacyBytes) != string(manifestBytes) {
		t.Fatal("legacy manifest.json must stay in sync with manifest.webmanifest")
	}

	indexBytes, err := embeddedAssets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatalf("read index.html: %v", err)
	}
	index := string(indexBytes)
	if !strings.Contains(index, `rel="manifest" href="manifest.webmanifest"`) {
		t.Fatal("index.html must use the canonical manifest.webmanifest link")
	}
	if !strings.Contains(index, `navigator.serviceWorker.register("/sw.js")`) {
		t.Fatal("index.html must register the service worker directly")
	}

	swBytes, err := embeddedAssets.ReadFile("assets/sw.js")
	if err != nil {
		t.Fatalf("read sw.js: %v", err)
	}
	sw := string(swBytes)
	if !strings.Contains(sw, `const CACHE_NAME = "vault-edit-pwa-v42"`) {
		t.Fatal("service worker cache generation was not bumped")
	}
	if !strings.Contains(sw, `"/diagnostics.js?v=1"`) {
		t.Error("diagnostics script must be cached for offline use")
	}
	if !strings.Contains(index, `src="/diagnostics.js?v=1"`) {
		t.Fatal("index must load diagnostics before app.js")
	}
	if !strings.Contains(sw, `"/manifest.webmanifest"`) {
		t.Fatal("service worker must cache manifest.webmanifest")
	}
}
