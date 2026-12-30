package handler

import "html/template"

// ThemeCard is one screenshot in the theme stack on the homepage. ID names the
// files in content/media: theme-<id>.webp, theme-<id>-small.webp and bg-<id>.webp.
type ThemeCard struct {
	ID   string
	Name string
}

var themeCards = []ThemeCard{
	{"sapphire", "Midnight Sapphire"},
	{"galaxy", "Fluorescent Galaxy"},
	{"valley", "Dreamy Valley"},
	{"kerst", "Smartschool Kerst"},
	{"porsche", "Neon Porsche"},
	{"cascades", "North Cascades"},
	{"sands", "Dark Sands"},
}

// TesterTheme is a theme in the homepage theme tester. The colors are copied
// from the extension's themes.json, the images are in content/media/themes.
type TesterTheme struct {
	ID                                           string
	Name                                         string
	Accent, Text, Base00, Base01, Base02, Base03 template.CSS
}

var testerThemes = []TesterTheme{
	{"darkglass", "Dark Glass", "#5e78f8", "#cbd6ff", "#010a2c", "#0a1a5b", "#142d8d", "#1e40c4"},
	{"aurora", "Aurora", "#45cb9c", "#cce9e6", "#0a1413", "#1b3632", "#2c5852", "#2d7168"},
	{"japan", "Pink Japan", "#97698b", "#d4abb8", "#170d14", "#37202f", "#57334b", "#774667"},
	{"beamngdark", "Dark Cascades", "#c69d8c", "#c28684", "#141015", "#302533", "#4c3b50", "#68516d"},
	{"fuji", "Fuji", "#834561", "#003049", "#bedefc", "#abceee", "#88b3db", "#78acdd"},
	{"sunset", "Sunset Sky", "#f57166", "#ede5ff", "#121120", "#201e38", "#2c2a4b", "#575298"},
	{"otters", "Sea Otters", "#fcc464", "#fff1d7", "#09181f", "#0c3649", "#135675", "#1a76a1"},
	{"matcha", "Matcha Green", "#d1f8e7", "#d1ebd2", "#243926", "#365138", "#456046", "#4f7a51"},
	{"hole", "Gargantua", "#b36c46", "#e4cfc2", "#100d0d", "#1d1c1b", "#2b2927", "#a3705a"},
	{"dragon", "Knight vs Dragon", "#e29376", "#ecd7ce", "#261415", "#6f4244", "#8e5052", "#bb6b6e"},
	{"winter", "Arctic Azure", "#8aadb6", "#c2bab2", "#071b2c", "#152f47", "#345f7f", "#5687b6"},
	{"fall", "Autumn Gloom", "#f46908", "#f8d8b0", "#1d0a03", "#4b1c0c", "#7f361d", "#af4623"},
	{"greenneon", "Neon Shinjuku", "#e00c1f", "#cbffd8", "#0c1710", "#16291d", "#24412f", "#c68c02"},
	{"sand", "Sahara Oasis", "#8097c5", "#c1a49c", "#2e2526", "#3d3434", "#544848", "#634f4e"},
	{"white", "Off White", "#4d5da2", "#1c1916", "#f5fefe", "#eef7f7", "#dde6e6", "#cfd7d7"},
	{"default", "Default Deluxe", "#e8e8e8", "#adadad", "#141414", "#1f1f1f", "#2c2c2c", "#383838"},
	{"ocean", "Ocean", "#679bb5", "#b8c8d5", "#08171e", "#122839", "#17384f", "#3f6981"},
	{"space", "Space", "#915ab0", "#c3bdd8", "#130f19", "#2c213a", "#45345a", "#5e477a"},
}
