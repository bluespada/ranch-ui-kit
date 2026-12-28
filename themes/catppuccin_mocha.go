package themes

import uikit "github.com/bluespada/ranch-ui-kit"

// CatppuccinMochaScheme is the Catppuccin Mocha scheme.
var CatppuccinMochaScheme = uikit.Scheme{
	Name: "catppuccin-mocha",
	Vars: uikit.Vars{
		"grey": uikit.Ramp{
			100:  "#CDD6F4", // text
			200:  "#BAC2DE", // subtext1
			300:  "#A6ADC8", // subtext0
			400:  "#9399B2", // overlay2
			500:  "#7F849C", // overlay1
			600:  "#6C7086", // overlay0
			700:  "#585B70", // surface2
			800:  "#45475A", // surface1
			900:  "#313244", // surface0
			1000: "#1E1E2E", // base
			1100: "#181825", // mantle
			1200: "#11111B", // crust
		},
		"primary": uikit.Ramp{
			100:  "#E8F1FF",
			200:  "#D0E2FF",
			300:  "#B8D4FF",
			400:  "#89B4FA", // blue
			500:  "#6E96D6",
			600:  "#5578B0",
			700:  "#3E5C89",
			800:  "#2B4266",
			900:  "#1C2C48",
			1000: "#121D33",
			1100: "#0B1322",
			1200: "#060A13",
		},
		"red": uikit.Ramp{
			100:  "#FDE4EA",
			200:  "#FBCBD6",
			300:  "#F8B0C1",
			400:  "#F38BA8", // red
			500:  "#D6728D",
			600:  "#B05A72",
			700:  "#864356",
			800:  "#5E2E3C",
			900:  "#3C1D27",
			1000: "#261219",
			1100: "#160A0E",
			1200: "#0B0507",
		},
		"cyan": uikit.Ramp{
			100:  "#E8FAFF",
			200:  "#D0F4FF",
			300:  "#B0EBFF",
			400:  "#89DCEB", // sky
			500:  "#6DBDCC",
			600:  "#5398A6",
			700:  "#3C737F",
			800:  "#28505A",
			900:  "#18323A",
			1000: "#0E1E23",
			1100: "#071013",
			1200: "#030708",
		},
	},
	Colors: map[string]string{
		uikit.ColorBackground:         "$grey.1000",
		uikit.ColorSurface:            "$grey.900",
		uikit.ColorSurfaceAlt:         "#45475A",
		uikit.ColorForeground:         "$grey.100",
		uikit.ColorMuted:              "$grey.600",
		uikit.ColorAccent:             "$primary.400",
		uikit.ColorSecondary:          "#CBA6F7",
		uikit.ColorDanger:             "$red.400",
		uikit.ColorWarning:            "#F9E2AF",
		uikit.ColorSuccess:            "#A6E3A1",
		uikit.ColorInfo:               "#89DCEB",
		uikit.ColorBorder:             "#585B70",
		uikit.ColorBorderActive:       "$primary.400",
		uikit.ColorGlitchA:            "$red.400",
		uikit.ColorGlitchB:            "$cyan.400",
		uikit.ColorSelectedBg:         "#333C57",
		uikit.ColorSelectedFg:         "#CDD6F4",
		uikit.ColorHoverBg:            "#4D5063",
		uikit.ColorFocusBg:            "#4C526A",
		uikit.ColorSearchMatchBg:      "#5B5552",
		uikit.ColorSearchMatchFg:      "#CDD6F4",
		uikit.ColorMessageUserBg:      "#45475A",
		uikit.ColorMessageUserFg:      "#CDD6F4",
		uikit.ColorMessageCustomBg:    "#403E56",
		uikit.ColorMessageCustomFg:    "#CDD6F4",
		uikit.ColorMessageCustomLabel: "#CBA6F7",
		uikit.ColorToolPendingBg:      "#45475A",
		uikit.ColorToolSuccessBg:      "#343E40",
		uikit.ColorToolErrorBg:        "#402F42",
		uikit.ColorToolTitle:          "#CDD6F4",
		uikit.ColorToolOutput:         "#6C7086",
		uikit.ColorThinkingFg:         "#6C7086",
		uikit.ColorScrollbarTrack:     "#313244",
		uikit.ColorScrollbarThumb:     "#585B70",
		uikit.ColorBgRaised:           "#4D5063",
		uikit.ColorBgDeep:             "#1A1A27",
		uikit.ColorBorderStrong:       "#89B4FA",
		uikit.ColorBorderFocus:        "#89B4FA",
		uikit.ColorBorderInverse:      "#1E1E2E",
		uikit.ColorDangerBg:           "#443244",
		uikit.ColorWarningBg:          "#454145",
		uikit.ColorSuccessBg:          "#364143",
		uikit.ColorInfoBg:             "#314050",
		uikit.ColorAccentFg:           "#1E1E2E",
		uikit.ColorAccentHover:        "#91B8F9",
		uikit.ColorTextFaint:          "#595C70",
		uikit.ColorTextDim:            "#4D4F63",
		uikit.ColorTextInverse:        "#1E1E2E",
		"overlay":                     "$primary.400/20",
		uikit.ColorSyntaxComment:      "#6C7086",
		uikit.ColorSyntaxKeyword:      "#CBA6F7",
		uikit.ColorSyntaxFunction:     "#89B4FA",
		uikit.ColorSyntaxVariable:     "#CDD6F4",
		uikit.ColorSyntaxString:       "#A6E3A1",
		uikit.ColorSyntaxNumber:       "#FAB387",
		uikit.ColorSyntaxType:         "#F9E2AF",
		uikit.ColorSyntaxOperator:     "#89DCEB",
		uikit.ColorSyntaxPunctuation:  "#9399B2",
	},
}

// CatppuccinMocha is CatppuccinMochaScheme resolved to terminal colors.
var CatppuccinMocha = CatppuccinMochaScheme.MustResolve()
