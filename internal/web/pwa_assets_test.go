package web

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestPWAManifestUsesSystemOrientationPolicy(t *testing.T) {
	manifestBytes, err := embeddedAssets.ReadFile("assets/manifest.json")
	if err != nil {
		t.Fatalf("read manifest.json: %v", err)
	}

	var manifest map[string]any
	if err := json.Unmarshal(manifestBytes, &manifest); err != nil {
		t.Fatalf("parse manifest.json: %v", err)
	}
	if orientation, ok := manifest["orientation"]; ok {
		t.Fatalf("manifest must inherit the OS orientation policy; found orientation=%v", orientation)
	}

	const manifestURL = "/manifest.json?v=orientation-os-v1"
	indexBytes, err := embeddedAssets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatalf("read index.html: %v", err)
	}
	if !strings.Contains(string(indexBytes), manifestURL) {
		t.Fatalf("index.html must reference cache-busted manifest URL %q", manifestURL)
	}

	swBytes, err := embeddedAssets.ReadFile("assets/sw.js")
	if err != nil {
		t.Fatalf("read sw.js: %v", err)
	}
	sw := string(swBytes)
	if !strings.Contains(sw, `const CACHE_NAME = "vault-edit-pwa-v36"`) {
		t.Fatal("service worker cache generation was not bumped")
	}
	if !strings.Contains(sw, manifestURL) {
		t.Fatalf("service worker must cache the same manifest URL %q", manifestURL)
	}
}
