package themes

import uikit "github.com/bluespada/ranch-ui-kit"

// TokyoNightScheme is the built-in dark Tokyo Night scheme. It is
// uikit.DefaultScheme under the tokyo-night name.
var TokyoNightScheme = uikit.Scheme{
	Name:   "tokyo-night",
	Vars:   uikit.DefaultScheme().Vars,
	Colors: uikit.DefaultScheme().Colors,
}

// TokyoNight is TokyoNightScheme resolved to terminal colors.
var TokyoNight = TokyoNightScheme.MustResolve()
