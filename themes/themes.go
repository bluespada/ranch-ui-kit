// Package themes holds the built-in ranch-ui-kit color schemes, one file per
// theme. Each theme is a Scheme with its ramps and native semantic colors, and
// the resolved Theme next to it is what Options.Themes and SetTheme take.
package themes

import uikit "github.com/bluespada/ranch-ui-kit"

// All returns every built-in named theme with the default theme first.
func All() []uikit.Theme {
	return []uikit.Theme{
		uikit.DefaultTheme,
		TokyoNight,
		CatppuccinMocha,
		CatppuccinLatte,
		Dracula,
		Nord,
		GruvboxDark,
		Kanagawa,
		OneDark,
		Graphite,
		Aurora,
		BlulocoDark,
		Brogrammer,
		RosePine,
		RosePineMoon,
	}
}
