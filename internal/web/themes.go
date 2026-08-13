// Hallmark · pre-emit critique: P5 H5 E5 S5 R5 V5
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
	// OKLCH fixed-lightness palette themes (see SKILL.md).
	// Semantic role colors share one Lightness per mode (dark L=50-52%,
	// light L=60%); identity comes from the low-chroma neutral hue tint.
	// Accent=success H~150, Accent2=info H~215, Danger=error H~20-25.
	{
		ID:   "lumen-dark",
		Name: "Lumen Dark",
		Mode: "dark",
		// neutral H250 (cool gray), role L=50%
		Colors: themeColors{
			BG: "#0e1217", Panel: "#181e23", Panel2: "#252c33", Surface: "#060a0e",
			Text: "#e7ecf0", Muted: "#9fa5ac", Line: "#3c434b",
			Accent: "#007834", Accent2: "#007494", Danger: "#ac3037",
		},
	},
	{
		ID:   "lumen-light",
		Name: "Lumen Light",
		Mode: "light",
		// neutral H250 (cool gray), role L=60%
		Colors: themeColors{
			BG: "#f6f9fb", Panel: "#eff2f6", Panel2: "#e1e5ea", Surface: "#fcfeff",
			Text: "#25292f", Muted: "#5e646a", Line: "#d4d8dd",
			Accent: "#25984d", Accent2: "#0094b7", Danger: "#d24c49",
		},
	},
	{
		ID:   "verdant-lumen",
		Name: "Verdant Lumen",
		Mode: "dark",
		// neutral H150 (green gray), role L=50%
		Colors: themeColors{
			BG: "#0f1610", Panel: "#1a211b", Panel2: "#283029", Surface: "#080d09",
			Text: "#e3eae4", Muted: "#99a19a", Line: "#3e4840",
			Accent: "#007840", Accent2: "#007296", Danger: "#ac2f3b",
		},
	},
	{
		ID:   "sandstone-lumen",
		Name: "Sandstone Lumen",
		Mode: "light",
		// neutral H75 (warm sand), role L=60%
		Colors: themeColors{
			BG: "#faf4ec", Panel: "#f2eae0", Panel2: "#e6dcd0", Surface: "#fffdf8",
			Text: "#332d24", Muted: "#70685c", Line: "#d9cfc3",
			Accent: "#319751", Accent2: "#0093b4", Danger: "#d24c49",
		},
	},
	{
		ID:   "iris-lumen",
		Name: "Iris Lumen",
		Mode: "dark",
		// neutral H300 (violet gray), role L=52%
		Colors: themeColors{
			BG: "#131018", Panel: "#1e1b24", Panel2: "#2d2934", Surface: "#0a080e",
			Text: "#eceaf1", Muted: "#a6a3ac", Line: "#44404c",
			Accent: "#007f35", Accent2: "#007b9e", Danger: "#b3363d",
		},
	},
	{
		ID:   "synthwave",
		Name: "Synthwave '84",
		Mode: "dark",
		Colors: themeColors{
			BG: "#1a132e", Panel: "#241a40", Panel2: "#322252", Surface: "#120c22",
			Text: "#f5e6ff", Muted: "#a98fd0", Line: "#432f6b",
			Accent: "#ff2e97", Accent2: "#36f9f6", Danger: "#fe4450",
		},
	},
	{
		ID:   "cyberpunk",
		Name: "Cyberpunk",
		Mode: "dark",
		Colors: themeColors{
			BG: "#0a0a0f", Panel: "#12121c", Panel2: "#1d1d2b", Surface: "#050507",
			Text: "#f0f0f5", Muted: "#9a9ab0", Line: "#2c2c40",
			Accent: "#fcee0a", Accent2: "#00f0ff", Danger: "#ff003c",
		},
	},
	{
		ID:   "rose-pine",
		Name: "Rosé Pine",
		Mode: "dark",
		Colors: themeColors{
			BG: "#191724", Panel: "#1f1d2e", Panel2: "#26233a", Surface: "#14121f",
			Text: "#e0def4", Muted: "#908caa", Line: "#403d52",
			Accent: "#ebbcba", Accent2: "#9ccfd8", Danger: "#eb6f92",
		},
	},
	{
		ID:   "kanagawa",
		Name: "Kanagawa",
		Mode: "dark",
		Colors: themeColors{
			BG: "#1f1f28", Panel: "#2a2a37", Panel2: "#363646", Surface: "#16161d",
			Text: "#dcd7ba", Muted: "#727169", Line: "#54546d",
			Accent: "#98bb6c", Accent2: "#7fb4ca", Danger: "#e46876",
		},
	},
	{
		ID:   "everforest-dark",
		Name: "Everforest Dark",
		Mode: "dark",
		Colors: themeColors{
			BG: "#2d353b", Panel: "#343f44", Panel2: "#3d484d", Surface: "#232a2e",
			Text: "#d3c6aa", Muted: "#859289", Line: "#475258",
			Accent: "#a7c080", Accent2: "#7fbbb3", Danger: "#e67e80",
		},
	},
	{
		ID:   "iceberg-light",
		Name: "Iceberg Light",
		Mode: "light",
		Colors: themeColors{
			BG: "#e8e9ec", Panel: "#dcdfe7", Panel2: "#cad0de", Surface: "#f4f5f8",
			Text: "#33374c", Muted: "#6b7089", Line: "#bcc0d0",
			Accent: "#2d539e", Accent2: "#3f83a6", Danger: "#cc517a",
		},
	},
	{
		ID:   "lavender-light",
		Name: "Lavender Light",
		Mode: "light",
		Colors: themeColors{
			BG: "#f6f3fb", Panel: "#efe9f7", Panel2: "#e4dbf0", Surface: "#fdfbff",
			Text: "#312843", Muted: "#6f6388", Line: "#ddd2ec",
			Accent: "#7c5cd6", Accent2: "#5b8bd0", Danger: "#c2557e",
		},
	},
	{
		ID:   "mint-cream",
		Name: "Mint Cream",
		Mode: "light",
		Colors: themeColors{
			BG: "#f3faf6", Panel: "#e6f4ed", Panel2: "#d4ebe0", Surface: "#fbfffd",
			Text: "#1f3a30", Muted: "#5a7a6e", Line: "#cae3d8",
			Accent: "#14a37f", Accent2: "#2f8fb3", Danger: "#d76a5b",
		},
	},
	{
		ID:   "mocha-coffee",
		Name: "Mocha Coffee",
		Mode: "dark",
		Colors: themeColors{
			BG: "#1e1815", Panel: "#29211c", Panel2: "#382b23", Surface: "#150f0c",
			Text: "#ece0d3", Muted: "#b09a88", Line: "#483830",
			Accent: "#c08552", Accent2: "#a8b58c", Danger: "#d4705c",
		},
	},
	{
		ID:   "crimson-noir",
		Name: "Crimson Noir",
		Mode: "dark",
		Colors: themeColors{
			BG: "#0c0a0b", Panel: "#161113", Panel2: "#241a1d", Surface: "#060405",
			Text: "#f3eaec", Muted: "#a98f95", Line: "#3a2a2e",
			Accent: "#e11d3c", Accent2: "#9aa6b2", Danger: "#ff5566",
		},
	},
	// Original work-oriented palettes. These avoid the catalog's common green/blue
	// editor-theme pairing and instead use a wider set of restrained material,
	// editorial, signal, botanical, and drafting-room color relationships.
	{
		ID:   "signal-amber",
		Name: "Signal Amber",
		Mode: "dark",
		Colors: themeColors{
			BG: "#111417", Panel: "#191e22", Panel2: "#252c31", Surface: "#0a0d0f",
			Text: "#edf0f2", Muted: "#a3adb3", Line: "#38434a",
			Accent: "#ffd166", Accent2: "#64c7d9", Danger: "#ff6b6b",
		},
	},
	{
		ID:   "cobalt-ember",
		Name: "Cobalt Ember",
		Mode: "dark",
		Colors: themeColors{
			BG: "#0d1424", Panel: "#141f35", Panel2: "#20304d", Surface: "#080d18",
			Text: "#edf2ff", Muted: "#9ba9c4", Line: "#344866",
			Accent: "#ffc09a", Accent2: "#76b7ff", Danger: "#ff7585",
		},
	},
	{
		ID:   "verdigris-brass",
		Name: "Verdigris Brass",
		Mode: "dark",
		Colors: themeColors{
			BG: "#101716", Panel: "#182321", Panel2: "#24322f", Surface: "#090e0d",
			Text: "#e9f0ec", Muted: "#9eaea7", Line: "#354841",
			Accent: "#83dbc1", Accent2: "#e6c46a", Danger: "#ff7b72",
		},
	},
	{
		ID:   "aubergine-gold",
		Name: "Aubergine Gold",
		Mode: "dark",
		Colors: themeColors{
			BG: "#171119", Panel: "#231a26", Panel2: "#33263a", Surface: "#0e0a10",
			Text: "#f1eaf2", Muted: "#b3a1b5", Line: "#4a394f",
			Accent: "#d9b8ff", Accent2: "#edc86b", Danger: "#ff7d8f",
		},
	},
	{
		ID:   "graphite-apricot",
		Name: "Graphite Apricot",
		Mode: "dark",
		Colors: themeColors{
			BG: "#151515", Panel: "#1e2021", Panel2: "#2b2e30", Surface: "#0d0e0e",
			Text: "#f0efec", Muted: "#aaa8a1", Line: "#404344",
			Accent: "#ffd0a8", Accent2: "#aeb8ff", Danger: "#ff7d76",
		},
	},
	{
		ID:   "petrol-coral",
		Name: "Petrol Coral",
		Mode: "dark",
		Colors: themeColors{
			BG: "#07191b", Panel: "#0d2427", Panel2: "#173338", Surface: "#041012",
			Text: "#e5f2f1", Muted: "#91aaa9", Line: "#2d4a4d",
			Accent: "#ffc4b5", Accent2: "#75d5d0", Danger: "#ff6f7b",
		},
	},
	{
		ID:   "mulberry-sage",
		Name: "Mulberry Sage",
		Mode: "dark",
		Colors: themeColors{
			BG: "#1a1016", Panel: "#271820", Panel2: "#38242f", Surface: "#10090d",
			Text: "#f2e9ed", Muted: "#b49da7", Line: "#513744",
			Accent: "#cfe38c", Accent2: "#e7a9c1", Danger: "#ff7b78",
		},
	},
	{
		ID:   "bordeaux-ice",
		Name: "Bordeaux Ice",
		Mode: "dark",
		Colors: themeColors{
			BG: "#1c1014", Panel: "#29191e", Panel2: "#3b262d", Surface: "#10090c",
			Text: "#f3eaed", Muted: "#baa0a7", Line: "#52363f",
			Accent: "#9edff2", Accent2: "#e3b37a", Danger: "#ff7780",
		},
	},
	{
		ID:   "basalt-orchid",
		Name: "Basalt Orchid",
		Mode: "dark",
		Colors: themeColors{
			BG: "#141317", Panel: "#1d1c22", Panel2: "#2b2931", Surface: "#0b0a0d",
			Text: "#efedf2", Muted: "#a6a1ad", Line: "#403d48",
			Accent: "#e1b7f4", Accent2: "#8bd5c6", Danger: "#ff7586",
		},
	},
	{
		ID:   "moss-lantern",
		Name: "Moss Lantern",
		Mode: "dark",
		Colors: themeColors{
			BG: "#10150e", Panel: "#192017", Panel2: "#273023", Surface: "#090c08",
			Text: "#edf0e7", Muted: "#a6ad9a", Line: "#3c4636",
			Accent: "#d9e58f", Accent2: "#efb96b", Danger: "#ff786f",
		},
	},
	{
		ID:   "ledger-blue",
		Name: "Ledger Blue",
		Mode: "light",
		Colors: themeColors{
			BG: "#f8f3e8", Panel: "#eee7da", Panel2: "#e1d7c7", Surface: "#fffaf1",
			Text: "#24282f", Muted: "#5c5d60", Line: "#cec4b4",
			Accent: "#2456a6", Accent2: "#853f29", Danger: "#9e2732",
		},
	},
	{
		ID:   "celadon-ink",
		Name: "Celadon Ink",
		Mode: "light",
		Colors: themeColors{
			BG: "#edf5ee", Panel: "#e1ece3", Panel2: "#d2e0d5", Surface: "#f8fbf7",
			Text: "#20302b", Muted: "#52615a", Line: "#c1d2c5",
			Accent: "#176a63", Accent2: "#75517d", Danger: "#a53e4c",
		},
	},
	{
		ID:   "apricot-studio",
		Name: "Apricot Studio",
		Mode: "light",
		Colors: themeColors{
			BG: "#fff1e7", Panel: "#f5e4d7", Panel2: "#ead3c2", Surface: "#fffaf5",
			Text: "#352923", Muted: "#66554d", Line: "#dbc3b1",
			Accent: "#883f20", Accent2: "#3f4f8a", Danger: "#9e2c37",
		},
	},
	{
		ID:   "mineral-sky",
		Name: "Mineral Sky",
		Mode: "light",
		Colors: themeColors{
			BG: "#eef4f7", Panel: "#e2ebf0", Panel2: "#d2dee5", Surface: "#f9fcfd",
			Text: "#25313a", Muted: "#52616a", Line: "#c0cfd8",
			Accent: "#2e5d8c", Accent2: "#48602f", Danger: "#95323f",
		},
	},
	{
		ID:   "lilac-draft",
		Name: "Lilac Draft",
		Mode: "light",
		Colors: themeColors{
			BG: "#f5f1f8", Panel: "#eae4ef", Panel2: "#ddd4e4", Surface: "#fcf9fd",
			Text: "#302a38", Muted: "#5d5565", Line: "#cfc4d5",
			Accent: "#6847a8", Accent2: "#1e6865", Danger: "#963047",
		},
	},
	{
		ID:   "concrete-vermilion",
		Name: "Concrete Vermilion",
		Mode: "light",
		Colors: themeColors{
			BG: "#f2f1ee", Panel: "#e7e5e0", Panel2: "#d7d4cd", Surface: "#faf9f6",
			Text: "#292a2c", Muted: "#595a5c", Line: "#c6c3bc",
			Accent: "#913124", Accent2: "#2e527e", Danger: "#952638",
		},
	},
	{
		ID:   "butter-ledger",
		Name: "Butter Ledger",
		Mode: "light",
		Colors: themeColors{
			BG: "#fbf4d9", Panel: "#f1e8c9", Panel2: "#e4d9b8", Surface: "#fffbee",
			Text: "#302f24", Muted: "#5e5943", Line: "#d1c69f",
			Accent: "#355b3a", Accent2: "#81445a", Danger: "#a5383e",
		},
	},
	{
		ID:   "chalk-magenta",
		Name: "Chalk Magenta",
		Mode: "light",
		Colors: themeColors{
			BG: "#f7f4f6", Panel: "#ece7eb", Panel2: "#ded6dc", Surface: "#fdfbfd",
			Text: "#302a2f", Muted: "#615760", Line: "#cec3ca",
			Accent: "#923b72", Accent2: "#2e528b", Danger: "#922b39",
		},
	},
	{
		ID:   "white-soft",
		Name: "#FFFFFF Soft",
		Mode: "light",
		Colors: themeColors{
			BG: "#ffffff", Panel: "#ffffff", Panel2: "#ffffff", Surface: "#ffffff",
			Text: "#2b2b2b", Muted: "#707070", Line: "#d4d4d4",
			Accent: "#2b2b2b", Accent2: "#2b2b2b", Danger: "#2b2b2b",
		},
	},
	{
		ID:   "black-soft",
		Name: "#000000 Soft",
		Mode: "dark",
		Colors: themeColors{
			BG: "#000000", Panel: "#000000", Panel2: "#000000", Surface: "#000000",
			Text: "#d6d6d6", Muted: "#8a8a8a", Line: "#3a3a3a",
			Accent: "#d6d6d6", Accent2: "#d6d6d6", Danger: "#d6d6d6",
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
