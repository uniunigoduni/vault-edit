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
