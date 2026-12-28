package themes

import uikit "github.com/bluespada/ranch-ui-kit"

// CatppuccinLatteScheme is the Catppuccin Latte light scheme.
var CatppuccinLatteScheme = uikit.Scheme{
	Name: "catppuccin-latte",
	Vars: uikit.Vars{
		"grey": uikit.Ramp{
			100:  "#EFF1F5", // base
			200:  "#CCD0DA", // surface0
			300:  "#BCC0CC", // surface1
			400:  "#ACB0BE", // surface2
			500:  "#9CA0B0", // overlay0
			600:  "#7C7F93", // overlay2
			700:  "#6C6F85", // subtext0
			800:  "#5C5F77", // subtext1
			900:  "#4C4F69", // text
			1000: "#2C2F43",
			1100: "#1D1F2D",
			1200: "#101117",
		},
		"primary": uikit.Ramp{
			100:  "#DCE8FF",
			200:  "#B5CEFF",
			300:  "#8AB2FF",
			400:  "#1E66F5", // blue
			500:  "#1854CC",
			600:  "#1342A3",
			700:  "#0E317A",
			800:  "#0A2252",
			900:  "#06152E",
			1000: "#040D1C",
			1100: "#020711",
			1200: "#010308",
		},
		"red": uikit.Ramp{
			100:  "#FFE4EA",
			200:  "#FFC2CE",
			300:  "#FA91A7",
			400:  "#D20F39", // red
			500:  "#AE0C2F",
			600:  "#8A0A26",
			700:  "#66071C",
			800:  "#450513",
			900:  "#29030B",
			1000: "#170206",
			1100: "#0B0103",
			1200: "#050001",
		},
		"cyan": uikit.Ramp{
			100:  "#E0F6FF",
			200:  "#B5E9FF",
			300:  "#7FD9FC",
			400:  "#04A5E5", // sky
			500:  "#0487BD",
			600:  "#046994",
			700:  "#034D6E",
			800:  "#02354C",
			900:  "#012130",
			1000: "#01131C",
			1100: "#000A10",
			1200: "#000508",
		},
	},
	Colors: map[string]string{
		uikit.ColorBackground:         "$grey.100",
		uikit.ColorSurface:            "$grey.200",
		uikit.ColorSurfaceAlt:         "#CCD0DA",
		uikit.ColorForeground:         "$grey.900",
		uikit.ColorMuted:              "$grey.600",
		uikit.ColorAccent:             "$primary.400",
		uikit.ColorSecondary:          "#8839EF",
		uikit.ColorDanger:             "$red.400",
		uikit.ColorWarning:            "#DF8E1D",
		uikit.ColorSuccess:            "#40A02B",
		uikit.ColorInfo:               "#04A5E5",
		uikit.ColorBorder:             "#ACB0BE",
		uikit.ColorBorderActive:       "$primary.400",
		uikit.ColorGlitchA:            "$red.400",
		uikit.ColorGlitchB:            "$cyan.400",
		uikit.ColorSelectedBg:         "#C5D5F5",
		uikit.ColorSelectedFg:         "#4C4F69",
		uikit.ColorHoverBg:            "#C4C8D3",
		uikit.ColorFocusBg:            "#BBC5DD",
		uikit.ColorSearchMatchBg:      "#EBD5B9",
		uikit.ColorSearchMatchFg:      "#4C4F69",
		uikit.ColorMessageUserBg:      "#CCD0DA",
		uikit.ColorMessageUserFg:      "#4C4F69",
		uikit.ColorMessageCustomBg:    "#C5C1DC",
		uikit.ColorMessageCustomFg:    "#4C4F69",
		uikit.ColorMessageCustomLabel: "#8839EF",
		uikit.ColorToolPendingBg:      "#CCD0DA",
		uikit.ColorToolSuccessBg:      "#D3E4D5",
		uikit.ColorToolErrorBg:        "#EACDD7",
		uikit.ColorToolTitle:          "#4C4F69",
		uikit.ColorToolOutput:         "#7C7F93",
		uikit.ColorThinkingFg:         "#7C7F93",
		uikit.ColorScrollbarTrack:     "#CCD0DA",
		uikit.ColorScrollbarThumb:     "#ACB0BE",
		uikit.ColorBgRaised:           "#C4C8D3",
		uikit.ColorBgDeep:             "#CBCDD0",
		uikit.ColorBorderStrong:       "#1E66F5",
		uikit.ColorBorderFocus:        "#1E66F5",
		uikit.ColorBorderInverse:      "#EFF1F5",
		uikit.ColorDangerBg:           "#EAC8D3",
		uikit.ColorWarningBg:          "#ECDFCE",
		uikit.ColorSuccessBg:          "#D0E2D1",
		uikit.ColorInfoBg:             "#C5E3F2",
		uikit.ColorAccentFg:           "#EFF1F5",
		uikit.ColorAccentHover:        "#2463E4",
		uikit.ColorTextFaint:          "#999CAC",
		uikit.ColorTextDim:            "#AAADBA",
		uikit.ColorTextInverse:        "#EFF1F5",
		"overlay":                     "$primary.400/20",
		uikit.ColorSyntaxComment:      "#7C7F93",
		uikit.ColorSyntaxKeyword:      "#8839EF",
		uikit.ColorSyntaxFunction:     "#1E66F5",
		uikit.ColorSyntaxVariable:     "#4C4F69",
		uikit.ColorSyntaxString:       "#40A02B",
		uikit.ColorSyntaxNumber:       "#FE640B",
		uikit.ColorSyntaxType:         "#DF8E1D",
		uikit.ColorSyntaxOperator:     "#04A5E5",
		uikit.ColorSyntaxPunctuation:  "#6C6F85",
	},
}

// CatppuccinLatte is CatppuccinLatteScheme resolved to terminal colors.
var CatppuccinLatte = CatppuccinLatteScheme.MustResolve()
