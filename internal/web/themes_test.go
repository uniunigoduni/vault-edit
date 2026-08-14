package web

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"testing"
)

func TestOriginalThemePalettes(t *testing.T) {
	wantModes := map[string]string{
		"signal-amber":       "dark",
		"cobalt-ember":       "dark",
		"verdigris-brass":    "dark",
		"aubergine-gold":     "dark",
		"graphite-apricot":   "dark",
		"petrol-coral":       "dark",
		"mulberry-sage":      "dark",
		"bordeaux-ice":       "dark",
		"basalt-orchid":      "dark",
		"moss-lantern":       "dark",
		"ledger-blue":        "light",
		"celadon-ink":        "light",
		"apricot-studio":     "light",
		"mineral-sky":        "light",
		"lilac-draft":        "light",
		"concrete-vermilion": "light",
		"butter-ledger":      "light",
		"chalk-magenta":      "light",
	}

	seenIDs := make(map[string]bool, len(themeCatalog))
	for _, theme := range themeCatalog {
		if seenIDs[theme.ID] {
			t.Fatalf("duplicate theme id %q", theme.ID)
		}
		seenIDs[theme.ID] = true
	}

	darkCount, lightCount := 0, 0
	for id, mode := range wantModes {
		theme, ok := findTheme(id)
		if !ok {
			t.Errorf("theme %q is missing", id)
			continue
		}
		if theme.Mode != mode {
			t.Errorf("theme %q mode = %q, want %q", id, theme.Mode, mode)
		}
		if mode == "dark" {
			darkCount++
		} else {
			lightCount++
		}
		assertThemeContrast(t, theme)
	}
	if darkCount != 10 || lightCount != 8 {
		t.Fatalf("new theme split = %d dark / %d light, want 10 / 8", darkCount, lightCount)
	}
}

func TestThemeModeFilterAssets(t *testing.T) {
	appBytes, err := embeddedAssets.ReadFile("assets/app.js")
	if err != nil {
		t.Fatalf("read app.js: %v", err)
	}
	app := string(appBytes)
	for _, fragment := range []string{
		`data-theme-mode="light"`,
		`data-theme-mode="dark"`,
		`themes().filter(theme => theme.mode === mode)`,
		`currentTheme()?.mode === "light"`,
	} {
		if !strings.Contains(app, fragment) {
			t.Errorf("theme mode filter is missing %q", fragment)
		}
	}

	styleBytes, err := embeddedAssets.ReadFile("assets/style.css")
	if err != nil {
		t.Fatalf("read style.css: %v", err)
	}
	style := string(styleBytes)
	if !strings.Contains(style, `.thememodebar`) || !strings.Contains(style, `.thememodebar button.active`) {
		t.Fatal("theme mode filter styles are missing")
	}
}

func assertThemeContrast(t *testing.T, theme themeDefinition) {
	t.Helper()
	backgrounds := []struct {
		name  string
		color string
	}{
		{name: "background", color: theme.Colors.BG},
		{name: "panel", color: theme.Colors.Panel},
		{name: "panel2", color: theme.Colors.Panel2},
		{name: "surface", color: theme.Colors.Surface},
	}
	checks := []struct {
		name       string
		foreground string
		minimum    float64
	}{
		{name: "text", foreground: theme.Colors.Text, minimum: 7},
		{name: "muted", foreground: theme.Colors.Muted, minimum: 4.5},
		{name: "accent", foreground: theme.Colors.Accent, minimum: 4.5},
		{name: "accent2", foreground: theme.Colors.Accent2, minimum: 4.5},
		{name: "danger", foreground: theme.Colors.Danger, minimum: 4.5},
	}
	for _, background := range backgrounds {
		for _, check := range checks {
			ratio, err := contrastRatio(check.foreground, background.color)
			if err != nil {
				t.Errorf("theme %q %s on %s: %v", theme.ID, check.name, background.name, err)
				continue
			}
			if ratio < check.minimum {
				t.Errorf("theme %q %s on %s contrast = %.2f, want >= %.1f", theme.ID, check.name, background.name, ratio, check.minimum)
			}
		}
	}

	accentLuminance, err := relativeLuminance(theme.Colors.Accent)
	if err != nil {
		t.Errorf("theme %q accent: %v", theme.ID, err)
		return
	}
	accentText := "#ffffff"
	if accentLuminance > 0.55 {
		accentText = "#000000"
	}
	ratio, err := contrastRatio(theme.Colors.Accent, accentText)
	if err != nil {
		t.Errorf("theme %q accent text: %v", theme.ID, err)
		return
	}
	if ratio < 4.5 {
		t.Errorf("theme %q accent text contrast = %.2f, want >= 4.5", theme.ID, ratio)
	}
}

func contrastRatio(a, b string) (float64, error) {
	aLuminance, err := relativeLuminance(a)
	if err != nil {
		return 0, err
	}
	bLuminance, err := relativeLuminance(b)
	if err != nil {
		return 0, err
	}
	lightest := math.Max(aLuminance, bLuminance)
	darkest := math.Min(aLuminance, bLuminance)
	return (lightest + 0.05) / (darkest + 0.05), nil
}

func relativeLuminance(hex string) (float64, error) {
	value := strings.TrimPrefix(hex, "#")
	if len(value) != 6 {
		return 0, fmt.Errorf("invalid color %q", hex)
	}
	channels := make([]float64, 3)
	for i := range channels {
		parsed, err := strconv.ParseUint(value[i*2:i*2+2], 16, 8)
		if err != nil {
			return 0, fmt.Errorf("invalid color %q", hex)
		}
		channel := float64(parsed) / 255
		if channel <= 0.03928 {
			channels[i] = channel / 12.92
		} else {
			channels[i] = math.Pow((channel+0.055)/1.055, 2.4)
		}
	}
	return 0.2126*channels[0] + 0.7152*channels[1] + 0.0722*channels[2], nil
}
