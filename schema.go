package uikit

import (
	"fmt"
	"math"

	"github.com/bluespada/ranch"
)

// Brightness selects whether a generated schema is dark or light.
type Brightness uint8

const (
	// Dark is a dark background with light text. It is the zero value.
	Dark Brightness = iota
	// Light is a light background with dark text.
	Light
)

// Schema is a compact theme definition in the spirit of FlexColorScheme: a few
// seed colors and a brightness expand into the full tonal ramps and semantic
// colors a theme needs. Primary seeds the accent, Secondary and Tertiary seed
// the secondary ramps (the second glitch color comes from Tertiary), Error
// seeds danger and the first glitch color, and Neutral seeds the grey ramp. A
// zero seed is derived from Primary.
type Schema struct {
	// Name is the theme name Options.DefaultTheme and SetTheme match.
	Name string
	// Brightness selects a dark or light surface. Zero is Dark.
	Brightness Brightness
	// Primary is the accent seed. Zero uses the default accent blue.
	Primary ranch.Color
	// Secondary seeds the secondary ramp. Zero rotates Primary's hue.
	Secondary ranch.Color
	// Tertiary seeds the tertiary ramp and the second glitch color. Zero
	// rotates Primary's hue the other way.
	Tertiary ranch.Color
	// Error seeds the danger color and the first glitch color. Zero uses red.
	Error ranch.Color
	// Neutral seeds the grey ramp. Zero desaturates Primary.
	Neutral ranch.Color
	// Blend is the percent of Primary blended into the background and surface
	// colors, 0 to 100. Zero keeps the neutral tones pure.
	Blend int
}

// Scheme expands the schema into the data Scheme: tonal ramps under "primary",
// "secondary", "tertiary", "error", and "grey", and the semantic colors that
// reference them. Resolve the result to get a Theme.
func (s Schema) Scheme() Scheme {
	primary := seedColor(s.Primary, ranch.ColorHex("7AA2F7"))
	secondary := seedColor(s.Secondary, rotateHue(primary, 60))
	tertiary := seedColor(s.Tertiary, rotateHue(primary, -60))
	danger := seedColor(s.Error, ranch.ColorHex("FF4D6D"))
	neutral := seedColor(s.Neutral, neutralSeed(primary))
	_, saturation, _, _ := colorHSL(primary)
	warning := hslColor(35, math.Min(saturation, 0.85), 0.58)
	success := hslColor(145, math.Min(saturation, 0.6), 0.55)
	info := hslColor(205, math.Min(saturation, 0.75), 0.6)
	vars := Vars{
		"primary":   RampFrom(primary),
		"secondary": RampFrom(secondary),
		"tertiary":  RampFrom(tertiary),
		"error":     RampFrom(danger),
		"warning":   RampFrom(warning),
		"success":   RampFrom(success),
		"info":      RampFrom(info),
		"grey":      RampFrom(neutral),
	}
	grey := vars["grey"]
	backgroundStep, surfaceStep, surfaceAltStep, foregroundStep := 1100, 900, 800, 100
	borderStep, borderSubtleStep := 700, 800
	if s.Brightness == Light {
		backgroundStep, surfaceStep, surfaceAltStep, foregroundStep = 100, 200, 300, 900
		borderStep, borderSubtleStep = 400, 300
	}
	blend := float64(min(max(s.Blend, 0), 100)) / 100
	background := blendHex(ranch.ColorHex(grey[backgroundStep]), primary, blend)
	surface := blendHex(ranch.ColorHex(grey[surfaceStep]), primary, blend)
	colors := map[string]string{
		ColorBackground:        hexOfColor(background),
		ColorSurface:           hexOfColor(surface),
		ColorSurfaceAlt:        grey[surfaceAltStep],
		ColorForeground:        grey[foregroundStep],
		ColorMuted:             grey[600],
		ColorAccent:            vars["primary"][400],
		ColorSecondary:         vars["secondary"][400],
		ColorDanger:            vars["error"][400],
		ColorWarning:           vars["warning"][400],
		ColorSuccess:           vars["success"][400],
		ColorInfo:              vars["info"][400],
		ColorBorder:            grey[borderStep],
		ColorBorderActive:      vars["primary"][400],
		ColorBorderSubtle:      grey[borderSubtleStep],
		ColorGlitchA:           vars["error"][400],
		ColorGlitchB:           vars["tertiary"][400],
		ColorSyntaxComment:     grey[600],
		ColorSyntaxKeyword:     vars["secondary"][400],
		ColorSyntaxFunction:    vars["primary"][400],
		ColorSyntaxVariable:    grey[foregroundStep],
		ColorSyntaxString:      vars["success"][400],
		ColorSyntaxNumber:      vars["warning"][400],
		ColorSyntaxType:        vars["info"][400],
		ColorSyntaxOperator:    vars["tertiary"][400],
		ColorSyntaxPunctuation: grey[600],
	}
	return Scheme{Name: s.Name, Vars: vars, Colors: colors}
}

// Theme resolves the schema into a theme for Options.Themes and SetTheme. The
// generated references are always valid, so it panics only on a bug.
func (s Schema) Theme() Resolved {
	resolved, err := s.Scheme().Resolve()
	if err != nil {
		panic(fmt.Sprintf("uikit: invalid schema %q: %v", s.Name, err))
	}
	return resolved
}

// rampLightness is the lightness each ramp step maps to, like a Material 3
// tonal palette: 100 is the lightest step and 1200 the darkest, independent of
// the seed's own lightness.
var rampLightness = map[int]float64{
	100: 0.94, 200: 0.88, 300: 0.80, 400: 0.68,
	500: 0.58, 600: 0.48, 700: 0.38, 800: 0.30,
	900: 0.24, 1000: 0.18, 1100: 0.14, 1200: 0.10,
}

// RampFrom derives a 100..1200 tonal ramp from one seed color: the seed's hue
// and saturation carry across a fixed lightness scale, so 100 is the lightest
// step and 1200 the darkest. Saturation tapers toward both ends so the light
// steps stay soft and the dark steps stay deep instead of neon. It is the
// compact form of a Scheme's Vars for a theme defined by seed colors.
func RampFrom(seed ranch.Color) Ramp {
	h, s, _, ok := colorHSL(seed)
	if !ok {
		return Ramp{}
	}
	ramp := make(Ramp, 12)
	for step := 100; step <= 1200; step += 100 {
		l := rampLightness[step]
		saturation := s * taper(step)
		ramp[step] = hexOfColor(hslColor(h, saturation, l))
	}
	return ramp
}

// taper reports how much of the seed's saturation a ramp step keeps: full at
// the mid tones, tapering toward the light and dark ends.
func taper(step int) float64 {
	switch {
	case step < 400:
		return 0.75 + 0.25*float64(step-100)/300
	case step > 400:
		return 1 - 0.45*float64(step-400)/800
	default:
		return 1
	}
}

// seedColor returns color when it has RGB channels, or fallback otherwise.
func seedColor(color, fallback ranch.Color) ranch.Color {
	if _, _, _, ok := color.RGB(); ok {
		return color
	}
	return fallback
}

// rotateHue returns color with its hue moved by degrees.
func rotateHue(color ranch.Color, degrees float64) ranch.Color {
	h, s, l, ok := colorHSL(color)
	if !ok {
		return color
	}
	return hslColor(math.Mod(h+degrees+360, 360), s, l)
}

// neutralSeed derives the grey seed from primary: the same hue at a low
// saturation, so surfaces carry a hint of the accent without reading as color.
func neutralSeed(primary ranch.Color) ranch.Color {
	h, s, _, ok := colorHSL(primary)
	if !ok {
		return ranch.ColorHex("8E8A99")
	}
	return hslColor(h, s*0.15, 0.5)
}

// blendHex mixes base toward fg by alpha, 0 to 1. Colors without RGB channels
// keep base.
func blendHex(base, fg ranch.Color, alpha float64) ranch.Color {
	if alpha <= 0 {
		return base
	}
	if _, _, _, ok := base.RGB(); !ok {
		return base
	}
	return blendColor(base, fg, alpha)
}

// hexOfColor formats color as #RRGGBB, or the empty string without RGB
// channels.
func hexOfColor(color ranch.Color) string {
	r, g, b, ok := color.RGB()
	if !ok {
		return ""
	}
	return fmt.Sprintf("#%02X%02X%02X", r, g, b)
}

// colorHSL converts color to hue in degrees, saturation, and lightness, each
// from 0 to 1 except hue. It reports false without RGB channels.
func colorHSL(color ranch.Color) (h, s, l float64, ok bool) {
	r, g, b, ok := color.RGB()
	if !ok {
		return 0, 0, 0, false
	}
	rf, gf, bf := float64(r)/255, float64(g)/255, float64(b)/255
	maxC := math.Max(rf, math.Max(gf, bf))
	minC := math.Min(rf, math.Min(gf, bf))
	l = (maxC + minC) / 2
	if maxC == minC {
		return 0, 0, l, true
	}
	d := maxC - minC
	if l > 0.5 {
		s = d / (2 - maxC - minC)
	} else {
		s = d / (maxC + minC)
	}
	switch maxC {
	case rf:
		h = (gf - bf) / d
		if gf < bf {
			h += 6
		}
	case gf:
		h = (bf-rf)/d + 2
	default:
		h = (rf-gf)/d + 4
	}
	return h * 60, s, l, true
}

// hslColor converts hue in degrees, saturation, and lightness to a color.
func hslColor(h, s, l float64) ranch.Color {
	h = math.Mod(math.Mod(h, 360)+360, 360)
	s = math.Min(math.Max(s, 0), 1)
	l = math.Min(math.Max(l, 0), 1)
	if s == 0 {
		v := uint8(math.Round(l * 255))
		return ranch.RGB(v, v, v)
	}
	q := l * (1 + s)
	if l >= 0.5 {
		q = l + s - l*s
	}
	p := 2*l - q
	channel := func(t float64) uint8 {
		t = math.Mod(t+1, 1)
		switch {
		case t < 1.0/6:
			return uint8(math.Round((p + (q-p)*6*t) * 255))
		case t < 0.5:
			return uint8(math.Round(q * 255))
		case t < 2.0/3:
			return uint8(math.Round((p + (q-p)*(2.0/3-t)*6) * 255))
		default:
			return uint8(math.Round(p * 255))
		}
	}
	hue := h / 360
	return ranch.RGB(channel(hue+1.0/3), channel(hue), channel(hue-1.0/3))
}
