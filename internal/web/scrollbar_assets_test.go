package web

import (
	"strings"
	"testing"
)

func TestOverlayScrollbarAssets(t *testing.T) {
	indexBytes, err := embeddedAssets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatalf("read index.html: %v", err)
	}
	if !strings.Contains(string(indexBytes), `/scrollbars.js?v=overlay-1`) {
		t.Fatal("index.html does not load the overlay scrollbar component")
	}

	scriptBytes, err := embeddedAssets.ReadFile("assets/scrollbars.js")
	if err != nil {
		t.Fatalf("read scrollbars.js: %v", err)
	}
	script := string(scriptBytes)
	for _, selector := range []string{".list", ".contentpane", ".fontorder", ".changeloglist", ".diarypanel", ".themelist", ".cm-scroller"} {
		if !strings.Contains(script, selector) {
			t.Errorf("scrollbar component is missing selector %s", selector)
		}
	}
	if !strings.Contains(script, `setPointerCapture`) || !strings.Contains(script, `scrollTop = next`) {
		t.Fatal("scrollbar thumbs are not draggable")
	}

	styleBytes, err := embeddedAssets.ReadFile("assets/style.css")
	if err != nil {
		t.Fatalf("read style.css: %v", err)
	}
	style := string(styleBytes)
	if !strings.Contains(style, `.vault-scrollable::-webkit-scrollbar`) || !strings.Contains(style, `scrollbar-width: none`) {
		t.Fatal("native scrollbars are not hidden after overlay initialization")
	}
	if !strings.Contains(style, `background: var(--accent)`) {
		t.Fatal("overlay scrollbar does not react to the theme accent")
	}

	swBytes, err := embeddedAssets.ReadFile("assets/sw.js")
	if err != nil {
		t.Fatalf("read sw.js: %v", err)
	}
	if !strings.Contains(string(swBytes), `/scrollbars.js?v=overlay-1`) {
		t.Fatal("service worker does not cache the overlay scrollbar component")
	}
}
