package web

var defaultFontStack = []string{
	"system",
	"noto-sans-mono",
	"shippori-mincho",
	"noto-sans-jp",
	"noto-serif-jp",
	"zen-kaku-gothic-new",
	"zen-maru-gothic",
	"zen-old-mincho",
	"kh-dot-akihabara-16",
	"kh-dot-dougenzaka-12",
	"kh-dot-dougenzaka-16",
	"kh-dot-hatchoubori-16",
	"kh-dot-kabutochou-16",
	"kh-dot-kagurazaka-12",
	"kh-dot-kagurazaka-16",
	"kh-dot-kodenmachou-12",
	"kh-dot-kodenmachou-12-ki",
	"kh-dot-kodenmachou-12-ko",
	"kh-dot-kodenmachou-16",
	"kh-dot-kodenmachou-16-ki",
	"kh-dot-ningyouchou-16",
}

var fontIDs = func() map[string]struct{} {
	ids := make(map[string]struct{}, len(defaultFontStack))
	for _, id := range defaultFontStack {
		ids[id] = struct{}{}
	}
	return ids
}()

func normalizeFontStack(stack []string) []string {
	normalized := make([]string, 0, len(defaultFontStack))
	seen := make(map[string]struct{}, len(defaultFontStack))
	for _, id := range stack {
		if _, ok := fontIDs[id]; !ok {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		normalized = append(normalized, id)
	}
	for _, id := range defaultFontStack {
		if _, ok := seen[id]; ok {
			continue
		}
		normalized = append(normalized, id)
	}
	return normalized
}

func configuredFontStack(stack []string) []string {
	if len(stack) == 0 {
		return nil
	}
	return normalizeFontStack(stack)
}
