package themes

import uikit "github.com/bluespada/ranch-ui-kit"

// NordScheme is the Nord scheme.
var NordScheme = uikit.Scheme{
	Name: "nord",
	Vars: uikit.Vars{
		"grey": uikit.Ramp{
			100:  "#ECEFF4", // snow storm 3
			200:  "#E5E9F0", // snow storm 2
			300:  "#D8DEE9", // snow storm 1
			400:  "#A9B3C4",
			500:  "#81A1C1", // frost 2
			600:  "#616E88",
			700:  "#4C566A", // polar night 4
			800:  "#434C5E", // polar night 3
			900:  "#3B4252", // polar night 2
			1000: "#2E3440", // polar night 1
			1100: "#272C36",
			1200: "#1E222A",
		},
		"primary": uikit.Ramp{
			100:  "#E0F4F7",
			200:  "#C0E6EC",
			300:  "#A4D8E0",
			400:  "#88C0D0", // frost 2
			500:  "#6FA2B0",
			600:  "#57848F",
			700:  "#41666F",
			800:  "#2D4950",
			900:  "#1D3035",
			1000: "#121E21",
			1100: "#0A1214",
			1200: "#05090A",
		},
		"red": uikit.Ramp{
			100:  "#FCE6E8",
			200:  "#F6CBD0",
			300:  "#EDB0B8",
			400:  "#BF616A", // aurora red
			500:  "#9E4F57",
			600:  "#7D3E45",
			700:  "#5D2E33",
			800:  "#402023",
			900:  "#291417",
			1000: "#190C0E",
			1100: "#0E0708",
			1200: "#070304",
		},
		"cyan": uikit.Ramp{
			100:  "#E6F6F5",
			200:  "#CDEDEB",
			300:  "#B0E0DE",
			400:  "#8FBCBB", // frost 4
			500:  "#749C9B",
			600:  "#597B7A",
			700:  "#405B5A",
			800:  "#2B3D3C",
			900:  "#1B2726",
			1000: "#111818",
			1100: "#0A0E0E",
			1200: "#050707",
		},
	},
	Colors: map[string]string{
		uikit.ColorBackground:         "$grey.1000",
		uikit.ColorSurface:            "$grey.900",
		uikit.ColorSurfaceAlt:         "#434C5E",
		uikit.ColorForeground:         "$grey.100",
		uikit.ColorMuted:              "$grey.600",
		uikit.ColorAccent:             "$primary.400",
		uikit.ColorSecondary:          "#81A1C1",
		uikit.ColorDanger:             "$red.400",
		uikit.ColorWarning:            "#EBCB8B",
		uikit.ColorSuccess:            "#A3BE8C",
		uikit.ColorInfo:               "#8FBCBB",
		uikit.ColorBorder:             "#4C566A",
		uikit.ColorBorderActive:       "$primary.400",
		uikit.ColorGlitchA:            "$red.400",
		uikit.ColorGlitchB:            "$cyan.400",
		uikit.ColorSelectedBg:         "#40505D",
		uikit.ColorSelectedFg:         "#ECEFF4",
		uikit.ColorHoverBg:            "#4D5667",
		uikit.ColorFocusBg:            "#4A5869",
		uikit.ColorSearchMatchBg:      "#635E55",
		uikit.ColorSearchMatchFg:      "#ECEFF4",
		uikit.ColorMessageUserBg:      "#434C5E",
		uikit.ColorMessageUserFg:      "#ECEFF4",
		uikit.ColorMessageCustomBg:    "#424C5D",
		uikit.ColorMessageCustomFg:    "#ECEFF4",
		uikit.ColorMessageCustomLabel: "#81A1C1",
		uikit.ColorToolPendingBg:      "#434C5E",
		uikit.ColorToolSuccessBg:      "#414A4C",
		uikit.ColorToolErrorBg:        "#453B47",
		uikit.ColorToolTitle:          "#ECEFF4",
		uikit.ColorToolOutput:         "#616E88",
		uikit.ColorThinkingFg:         "#616E88",
		uikit.ColorScrollbarTrack:     "#3B4252",
		uikit.ColorScrollbarThumb:     "#4C566A",
		uikit.ColorBgRaised:           "#4D5667",
		uikit.ColorBgDeep:             "#272C36",
		uikit.ColorBorderStrong:       "#88C0D0",
		uikit.ColorBorderFocus:        "#88C0D0",
		uikit.ColorBorderInverse:      "#2E3440",
		uikit.ColorDangerBg:           "#483C48",
		uikit.ColorWarningBg:          "#504F4E",
		uikit.ColorSuccessBg:          "#434D4E",
		uikit.ColorInfoBg:             "#3F4C56",
		uikit.ColorAccentFg:           "#2E3440",
		uikit.ColorAccentHover:        "#94C6D4",
		uikit.ColorTextFaint:          "#546076",
		uikit.ColorTextDim:            "#4D576B",
		uikit.ColorTextInverse:        "#2E3440",
		"overlay":                     "$primary.400/20",
		uikit.ColorSyntaxComment:      "#616E88",
		uikit.ColorSyntaxKeyword:      "#81A1C1",
		uikit.ColorSyntaxFunction:     "#88C0D0",
		uikit.ColorSyntaxVariable:     "#D8DEE9",
		uikit.ColorSyntaxString:       "#A3BE8C",
		uikit.ColorSyntaxNumber:       "#B48EAD",
		uikit.ColorSyntaxType:         "#8FBCBB",
		uikit.ColorSyntaxOperator:     "#81A1C1",
		uikit.ColorSyntaxPunctuation:  "#D8DEE9",
	},
}

// Nord is NordScheme resolved to terminal colors.
var Nord = NordScheme.MustResolve()
