package web

const defaultThemeID = "default"

type themeColors struct {
	BG      string `json:"bg"`
	Panel   string `json:"panel"`
	Panel2  string `json:"panel2"`
	Surface string `json:"surface"`
	Text    string `json:"text"`
	Muted   string `json:"muted"`
	Line    string `json:"line"`
	Accent  string `json:"accent"`
	Accent2 string `json:"accent2"`
	Danger  string `json:"danger"`
}

type themeDefinition struct {
	ID     string      `json:"id"`
	Name   string      `json:"name"`
	Mode   string      `json:"mode"`
	Colors themeColors `json:"colors"`
}

var themeCatalog = []themeDefinition{
	{
		ID:   defaultThemeID,
		Name: "Default",
		Mode: "dark",
		Colors: themeColors{
			BG: "#111318", Panel: "#1b1f27", Panel2: "#242a34", Surface: "#0f1218",
			Text: "#eef2f8", Muted: "#aab3c2", Line: "#323947",
			Accent: "#43d18f", Accent2: "#5ab0ff", Danger: "#ff6f7d",
		},
	},
	{
		ID:   "white",
		Name: "#FFFFFF",
		Mode: "light",
		Colors: themeColors{
			BG: "#ffffff", Panel: "#ffffff", Panel2: "#ffffff", Surface: "#ffffff",
			Text: "#000000", Muted: "#303030", Line: "#000000",
			Accent: "#000000", Accent2: "#000000", Danger: "#000000",
		},
	},
	{
		ID:   "black",
		Name: "#000000",
		Mode: "dark",
		Colors: themeColors{
			BG: "#000000", Panel: "#000000", Panel2: "#000000", Surface: "#000000",
			Text: "#ffffff", Muted: "#bfbfbf", Line: "#ffffff",
			Accent: "#ffffff", Accent2: "#ffffff", Danger: "#ffffff",
		},
	},
	{
		ID:   "dracula",
		Name: "Dracula",
		Mode: "dark",
		Colors: themeColors{
			BG: "#282a36", Panel: "#343746", Panel2: "#44475a", Surface: "#21222c",
			Text: "#f8f8f2", Muted: "#6272a4", Line: "#44475a",
			Accent: "#50fa7b", Accent2: "#8be9fd", Danger: "#ff5555",
		},
	},
	{
		ID:   "nord",
		Name: "Nord",
		Mode: "dark",
		Colors: themeColors{
			BG: "#2e3440", Panel: "#3b4252", Panel2: "#434c5e", Surface: "#242933",
			Text: "#eceff4", Muted: "#d8dee9", Line: "#4c566a",
			Accent: "#88c0d0", Accent2: "#81a1c1", Danger: "#bf616a",
		},
	},
	{
		ID:   "solarized-dark",
		Name: "Solarized Dark",
		Mode: "dark",
		Colors: themeColors{
			BG: "#002b36", Panel: "#073642", Panel2: "#0a4654", Surface: "#00212a",
			Text: "#839496", Muted: "#93a1a1", Line: "#586e75",
			Accent: "#2aa198", Accent2: "#268bd2", Danger: "#dc322f",
		},
	},
	{
		ID:   "solarized-light",
		Name: "Solarized Light",
		Mode: "light",
		Colors: themeColors{
			BG: "#fdf6e3", Panel: "#eee8d5", Panel2: "#e3dcc5", Surface: "#fff7df",
			Text: "#657b83", Muted: "#586e75", Line: "#93a1a1",
			Accent: "#2aa198", Accent2: "#268bd2", Danger: "#dc322f",
		},
	},
	{
		ID:   "gruvbox-dark",
		Name: "Gruvbox Dark",
		Mode: "dark",
		Colors: themeColors{
			BG: "#282828", Panel: "#3c3836", Panel2: "#504945", Surface: "#1d2021",
			Text: "#ebdbb2", Muted: "#a89984", Line: "#665c54",
			Accent: "#b8bb26", Accent2: "#83a598", Danger: "#fb4934",
		},
	},
	{
		ID:   "gruvbox-light",
		Name: "Gruvbox Light",
		Mode: "light",
		Colors: themeColors{
			BG: "#fbf1c7", Panel: "#ebdbb2", Panel2: "#d5c4a1", Surface: "#f9f5d7",
			Text: "#3c3836", Muted: "#665c54", Line: "#bdae93",
			Accent: "#79740e", Accent2: "#076678", Danger: "#9d0006",
		},
	},
	{
		ID:   "one-dark",
		Name: "One Dark",
		Mode: "dark",
		Colors: themeColors{
			BG: "#282c34", Panel: "#21252b", Panel2: "#3a3f4b", Surface: "#1f2329",
			Text: "#abb2bf", Muted: "#5c6370", Line: "#3e4451",
			Accent: "#98c379", Accent2: "#61afef", Danger: "#e06c75",
		},
	},
	{
		ID:   "one-light",
		Name: "One Light",
		Mode: "light",
		Colors: themeColors{
			BG: "#fafafa", Panel: "#f0f0f0", Panel2: "#e5e5e6", Surface: "#ffffff",
			Text: "#383a42", Muted: "#696c77", Line: "#d4d4d4",
			Accent: "#50a14f", Accent2: "#4078f2", Danger: "#e45649",
		},
	},
	{
		ID:   "catppuccin-mocha",
		Name: "Catppuccin Mocha",
		Mode: "dark",
		Colors: themeColors{
			BG: "#1e1e2e", Panel: "#313244", Panel2: "#45475a", Surface: "#181825",
			Text: "#cdd6f4", Muted: "#a6adc8", Line: "#585b70",
			Accent: "#a6e3a1", Accent2: "#89b4fa", Danger: "#f38ba8",
		},
	},
	{
		ID:   "catppuccin-latte",
		Name: "Catppuccin Latte",
		Mode: "light",
		Colors: themeColors{
			BG: "#eff1f5", Panel: "#e6e9ef", Panel2: "#dce0e8", Surface: "#f9fbff",
			Text: "#4c4f69", Muted: "#6c6f85", Line: "#ccd0da",
			Accent: "#40a02b", Accent2: "#1e66f5", Danger: "#d20f39",
		},
	},
	{
		ID:   "tokyo-night",
		Name: "Tokyo Night",
		Mode: "dark",
		Colors: themeColors{
			BG: "#1a1b26", Panel: "#16161e", Panel2: "#24283b", Surface: "#11121a",
			Text: "#c0caf5", Muted: "#9aa5ce", Line: "#3b4261",
			Accent: "#9ece6a", Accent2: "#7aa2f7", Danger: "#f7768e",
		},
	},
	{
		ID:   "tokyo-night-storm",
		Name: "Tokyo Night Storm",
		Mode: "dark",
		Colors: themeColors{
			BG: "#24283b", Panel: "#1f2335", Panel2: "#292e42", Surface: "#1a1b26",
			Text: "#c0caf5", Muted: "#9aa5ce", Line: "#3b4261",
			Accent: "#9ece6a", Accent2: "#7aa2f7", Danger: "#f7768e",
		},
	},
	{
		ID:   "monokai",
		Name: "Monokai",
		Mode: "dark",
		Colors: themeColors{
			BG: "#272822", Panel: "#3e3d32", Panel2: "#49483e", Surface: "#1e1f1c",
			Text: "#f8f8f2", Muted: "#75715e", Line: "#49483e",
			Accent: "#a6e22e", Accent2: "#66d9ef", Danger: "#f92672",
		},
	},
	{
		ID:   "ayu-dark",
		Name: "Ayu Dark",
		Mode: "dark",
		Colors: themeColors{
			BG: "#0f1419", Panel: "#14191f", Panel2: "#253340", Surface: "#151a1e",
			Text: "#e6e1cf", Muted: "#5c6773", Line: "#2d3640",
			Accent: "#b8cc52", Accent2: "#36a3d9", Danger: "#ff3333",
		},
	},
	{
		ID:   "material-ocean",
		Name: "Material Ocean",
		Mode: "dark",
		Colors: themeColors{
			BG: "#0f111a", Panel: "#1a1c25", Panel2: "#292d3e", Surface: "#090b10",
			Text: "#eeffff", Muted: "#8f93a2", Line: "#4b526d",
			Accent: "#c3e88d", Accent2: "#82aaff", Danger: "#f07178",
		},
	},
	{
		ID:   "github-dark",
		Name: "GitHub Dark",
		Mode: "dark",
		Colors: themeColors{
			BG: "#0d1117", Panel: "#161b22", Panel2: "#21262d", Surface: "#010409",
			Text: "#c9d1d9", Muted: "#8b949e", Line: "#30363d",
			Accent: "#3fb950", Accent2: "#58a6ff", Danger: "#f85149",
		},
	},
	{
		ID:   "github-light",
		Name: "GitHub Light",
		Mode: "light",
		Colors: themeColors{
			BG: "#ffffff", Panel: "#f6f8fa", Panel2: "#eaeef2", Surface: "#ffffff",
			Text: "#24292f", Muted: "#57606a", Line: "#d0d7de",
			Accent: "#2da44e", Accent2: "#0969da", Danger: "#cf222e",
		},
	},
	{
		ID:   "phosphor-terminal",
		Name: "Phosphor Terminal",
		Mode: "dark",
		Colors: themeColors{
			BG: "#020403", Panel: "#061109", Panel2: "#0b1b10", Surface: "#000000",
			Text: "#7cff9b", Muted: "#3f9f5b", Line: "#175c2b",
			Accent: "#39ff6a", Accent2: "#9dffb4", Danger: "#ff6b6b",
		},
	},
	{
		ID:   "soft-paper",
		Name: "Soft Paper",
		Mode: "light",
		Colors: themeColors{
			BG: "#fbfaf7", Panel: "#f3f0ea", Panel2: "#e8e3da", Surface: "#fffdf8",
			Text: "#25211c", Muted: "#6d665d", Line: "#d8d1c6",
			Accent: "#5f7f4f", Accent2: "#6d748e", Danger: "#a24f45",
		},
	},
	{
		ID:   "soft-carbon",
		Name: "Soft Carbon",
		Mode: "dark",
		Colors: themeColors{
			BG: "#0e0e0d", Panel: "#171715", Panel2: "#24231f", Surface: "#090908",
			Text: "#dfd9cf", Muted: "#9a9286", Line: "#34322d",
			Accent: "#b6c58a", Accent2: "#8aa6a3", Danger: "#d27a6c",
		},
	},
	{
		ID:   "washi",
		Name: "Washi",
		Mode: "light",
		Colors: themeColors{
			BG: "#f8f4e6", Panel: "#ede4cd", Panel2: "#dfd2b6", Surface: "#fffaf0",
			Text: "#2b2218", Muted: "#74624c", Line: "#d6c7aa",
			Accent: "#5b7e45", Accent2: "#2f5d62", Danger: "#9f4536",
		},
	},
	{
		ID:   "sumi",
		Name: "Sumi",
		Mode: "dark",
		Colors: themeColors{
			BG: "#161412", Panel: "#211d19", Panel2: "#302a23", Surface: "#0f0d0b",
			Text: "#e7ded2", Muted: "#a89985", Line: "#443b31",
			Accent: "#b8a46f", Accent2: "#7f9d8e", Danger: "#c66b58",
		},
	},
	{
		ID:   "ai-iro",
		Name: "Ai-iro",
		Mode: "dark",
		Colors: themeColors{
			BG: "#0f1c24", Panel: "#172832", Panel2: "#213744", Surface: "#09151b",
			Text: "#d7e8e8", Muted: "#8aa9aa", Line: "#31505b",
			Accent: "#94b99f", Accent2: "#78b7c5", Danger: "#d28375",
		},
	},
	{
		ID:   "sakura-mist",
		Name: "Sakura Mist",
		Mode: "light",
		Colors: themeColors{
			BG: "#fff7f7", Panel: "#f7e9ea", Panel2: "#eadadd", Surface: "#fffdfb",
			Text: "#3b2b30", Muted: "#7a666d", Line: "#e3ccd1",
			Accent: "#9a6f7a", Accent2: "#7d8f7a", Danger: "#b75b68",
		},
	},
	{
		ID:   "matcha-clay",
		Name: "Matcha Clay",
		Mode: "light",
		Colors: themeColors{
			BG: "#f0ead8", Panel: "#dfd7bf", Panel2: "#cbc2a7", Surface: "#f7f1df",
			Text: "#313023", Muted: "#6b684e", Line: "#beb697",
			Accent: "#6f7f39", Accent2: "#8a6f45", Danger: "#9c5649",
		},
	},
	{
		ID:   "copper-night",
		Name: "Copper Night",
		Mode: "dark",
		Colors: themeColors{
			BG: "#1c1411", Panel: "#261b17", Panel2: "#3a2921", Surface: "#120d0b",
			Text: "#ead6c6", Muted: "#b09380", Line: "#4a382f",
			Accent: "#d59b63", Accent2: "#8fb0a0", Danger: "#e07a5f",
		},
	},
	{
		ID:   "blueprint",
		Name: "Blueprint",
		Mode: "dark",
		Colors: themeColors{
			BG: "#071826", Panel: "#0d2234", Panel2: "#15344d", Surface: "#04111c",
			Text: "#d6e9f7", Muted: "#8fb2c9", Line: "#254d68",
			Accent: "#8fd3ff", Accent2: "#b7c98d", Danger: "#ff8f8f",
		},
	},
	{
		ID:   "plum-wine",
		Name: "Plum Wine",
		Mode: "dark",
		Colors: themeColors{
			BG: "#21131c", Panel: "#2d1b27", Panel2: "#402737", Surface: "#180d14",
			Text: "#eadce5", Muted: "#b293a6", Line: "#513347",
			Accent: "#d68aa6", Accent2: "#b9a46a", Danger: "#ec7f7f",
		},
	},
	{
		ID:   "olive-grove",
		Name: "Olive Grove",
		Mode: "dark",
		Colors: themeColors{
			BG: "#15180f", Panel: "#202416", Panel2: "#303622", Surface: "#0f120a",
			Text: "#e1dcc4", Muted: "#a8a078", Line: "#43482e",
			Accent: "#b3c36b", Accent2: "#83a99a", Danger: "#c97963",
		},
	},
	{
		ID:   "porcelain",
		Name: "Porcelain",
		Mode: "light",
		Colors: themeColors{
			BG: "#f4f8f8", Panel: "#e7eeee", Panel2: "#d8e3e2", Surface: "#fbffff",
			Text: "#243235", Muted: "#5f7376", Line: "#c6d5d4",
			Accent: "#407f7f", Accent2: "#5d7195", Danger: "#a95757",
		},
	},
	{
		ID:   "sepia-ink",
		Name: "Sepia Ink",
		Mode: "light",
		Colors: themeColors{
			BG: "#f2e5d0", Panel: "#e4d2b5", Panel2: "#d4bea0", Surface: "#f9ecd8",
			Text: "#3a2a1f", Muted: "#765f4a", Line: "#c8ad8d",
			Accent: "#7d6b35", Accent2: "#8a5947", Danger: "#9d453e",
		},
	},
	{
		ID:   "midnight-slate",
		Name: "Midnight Slate",
		Mode: "dark",
		Colors: themeColors{
			BG: "#10151a", Panel: "#171e25", Panel2: "#232d36", Surface: "#0a0f13",
			Text: "#d7dde1", Muted: "#8f9aa3", Line: "#35414b",
			Accent: "#9dbb72", Accent2: "#76a8bd", Danger: "#d97878",
		},
	},
}

func allThemes() []themeDefinition {
	return append([]themeDefinition(nil), themeCatalog...)
}

func findTheme(id string) (themeDefinition, bool) {
	for _, theme := range themeCatalog {
		if theme.ID == id {
			return theme, true
		}
	}
	return themeDefinition{}, false
}

func validThemeID(id string) string {
	if _, ok := findTheme(id); ok {
		return id
	}
	return defaultThemeID
}
