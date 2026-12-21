package themes

import uikit "github.com/bluespada/ranch-ui-kit"

// DraculaScheme is the Dracula scheme.
var DraculaScheme = uikit.Scheme{
	Name: "dracula",
	Vars: uikit.Vars{
		"grey": uikit.Ramp{
			100:  "#F8F8F2",
			200:  "#D9DAE3",
			300:  "#B8BAC8",
			400:  "#948EB0",
			500:  "#7A7AA0",
			600:  "#6272A4", // comment
			700:  "#565A78",
			800:  "#44475A", // current line
			900:  "#343746",
			1000: "#282A36", // background
			1100: "#21222C",
			1200: "#191A21",
		},
		"primary": uikit.Ramp{
			100:  "#F0E8FF",
			200:  "#DECAFF",
			300:  "#CDAEFF",
			400:  "#BD93F9", // purple
			500:  "#9E7AD4",
			600:  "#7E61AC",
			700:  "#5F4884",
			800:  "#43325F",
			900:  "#2C2140",
			1000: "#1B1428",
			1100: "#100C18",
			1200: "#08060C",
		},
		"red": uikit.Ramp{
			100:  "#FFE3E3",
			200:  "#FFC0C0",
			300:  "#FF9A9A",
			400:  "#FF5555", // red
			500:  "#D94444",
			600:  "#B03535",
			700:  "#852828",
			800:  "#5C1C1C",
			900:  "#3B1212",
			1000: "#240B0B",
			1100: "#150606",
			1200: "#0A0303",
		},
		"cyan": uikit.Ramp{
			100:  "#E6FCFF",
			200:  "#BCF6FF",
			300:  "#A4F1FE",
			400:  "#8BE9FD", // cyan
			500:  "#6EC5D6",
			600:  "#539BAA",
			700:  "#3C737E",
			800:  "#284E56",
			900:  "#182F35",
			1000: "#0E1B1F",
			1100: "#070F11",
			1200: "#030708",
		},
	},
	Colors: map[string]string{
		uikit.ColorBackground:        "$grey.1000",
		uikit.ColorSurface:           "$grey.800",
		uikit.ColorSurfaceAlt:        "#44475A",
		uikit.ColorForeground:        "$grey.100",
		uikit.ColorMuted:             "$grey.600",
		uikit.ColorAccent:            "$primary.400",
		uikit.ColorSecondary:         "#FF79C6",
		uikit.ColorDanger:            "$red.400",
		uikit.ColorWarning:           "#FFB86C",
		uikit.ColorSuccess:           "#50FA7B",
		uikit.ColorInfo:              "#8BE9FD",
		uikit.ColorBorder:            "#6272A4",
		uikit.ColorBorderActive:      "$primary.400",
		uikit.ColorGlitchA:           "$red.400",
		uikit.ColorGlitchB:           "$cyan.400",
		"overlay":                    "$primary.400/20",
		uikit.ColorSyntaxComment:     "#6272A4",
		uikit.ColorSyntaxKeyword:     "#FF79C6",
		uikit.ColorSyntaxFunction:    "#50FA7B",
		uikit.ColorSyntaxVariable:    "#F8F8F2",
		uikit.ColorSyntaxString:      "#F1FA8C",
		uikit.ColorSyntaxNumber:      "#BD93F9",
		uikit.ColorSyntaxType:        "#8BE9FD",
		uikit.ColorSyntaxOperator:    "#FF79C6",
		uikit.ColorSyntaxPunctuation: "#F8F8F2",
	},
}

// Dracula is DraculaScheme resolved to terminal colors.
var Dracula = DraculaScheme.MustResolve()
