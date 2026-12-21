package themes

import uikit "github.com/bluespada/ranch-ui-kit"

// GruvboxDarkScheme is the Gruvbox Dark scheme.
var GruvboxDarkScheme = uikit.Scheme{
	Name: "gruvbox-dark",
	Vars: uikit.Vars{
		"grey": uikit.Ramp{
			100:  "#FBF1C7",
			200:  "#EBDBB2",
			300:  "#D5C4A1",
			400:  "#BDAE93",
			500:  "#A89984",
			600:  "#928374", // gray
			700:  "#665C54",
			800:  "#504945",
			900:  "#3C3836",
			1000: "#282828", // bg
			1100: "#1D2021", // bg0 hard
			1200: "#141617",
		},
		"primary": uikit.Ramp{
			100:  "#FFF4D6",
			200:  "#FEE8A8",
			300:  "#FED67A",
			400:  "#FABD2F", // yellow
			500:  "#D19E27",
			600:  "#A67E1F",
			700:  "#7C5E17",
			800:  "#543F0F",
			900:  "#322609",
			1000: "#1E1705",
			1100: "#120D03",
			1200: "#090602",
		},
		"red": uikit.Ramp{
			100:  "#FFE0DA",
			200:  "#FFC0B5",
			300:  "#FD9E8F",
			400:  "#FB4934", // bright red
			500:  "#D33D2C",
			600:  "#A83124",
			700:  "#7D251B",
			800:  "#551912",
			900:  "#38100C",
			1000: "#230A08",
			1100: "#140504",
			1200: "#0A0202",
		},
		"cyan": uikit.Ramp{
			100:  "#E4F0EA",
			200:  "#C5E0D4",
			300:  "#A6CFBD",
			400:  "#83A598", // bright blue
			500:  "#6A887E",
			600:  "#526B63",
			700:  "#3C4F49",
			800:  "#283530",
			900:  "#18201D",
			1000: "#0F1412",
			1100: "#080B0A",
			1200: "#040606",
		},
	},
	Colors: map[string]string{
		uikit.ColorBackground:        "$grey.1000",
		uikit.ColorSurface:           "$grey.900",
		uikit.ColorSurfaceAlt:        "#504945",
		uikit.ColorForeground:        "$grey.200",
		uikit.ColorMuted:             "$grey.600",
		uikit.ColorAccent:            "$primary.400",
		uikit.ColorSecondary:         "#D3869B",
		uikit.ColorDanger:            "$red.400",
		uikit.ColorWarning:           "#FE8019",
		uikit.ColorSuccess:           "#B8BB26",
		uikit.ColorInfo:              "#8EC07C",
		uikit.ColorBorder:            "#665C54",
		uikit.ColorBorderActive:      "$primary.400",
		uikit.ColorGlitchA:           "$red.400",
		uikit.ColorGlitchB:           "$cyan.400",
		"overlay":                    "$primary.400/20",
		uikit.ColorSyntaxComment:     "#928374",
		uikit.ColorSyntaxKeyword:     "#FB4934",
		uikit.ColorSyntaxFunction:    "#B8BB26",
		uikit.ColorSyntaxVariable:    "#EBDBB2",
		uikit.ColorSyntaxString:      "#B8BB26",
		uikit.ColorSyntaxNumber:      "#D3869B",
		uikit.ColorSyntaxType:        "#FABD2F",
		uikit.ColorSyntaxOperator:    "#FE8019",
		uikit.ColorSyntaxPunctuation: "#EBDBB2",
	},
}

// GruvboxDark is GruvboxDarkScheme resolved to terminal colors.
var GruvboxDark = GruvboxDarkScheme.MustResolve()
