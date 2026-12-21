package uikit

import (
	"testing"

	"github.com/bluespada/ranch"
)

func luminance(color ranch.Color) float64 {
	r, g, b, ok := color.RGB()
	if !ok {
		return 0
	}
	return (0.2126*float64(r) + 0.7152*float64(g) + 0.0722*float64(b)) / 255
}

func TestSchemaDarkAndLightMapRoles(t *testing.T) {
	dark := Schema{Name: "dark", Primary: ranch.ColorHex("7AA2F7")}.Theme().Colors()
	if luminance(dark.Background) >= luminance(dark.Foreground) {
		t.Errorf("dark background %v is not darker than foreground %v", dark.Background, dark.Foreground)
	}
	light := Schema{Name: "light", Brightness: Light, Primary: ranch.ColorHex("1E66F5")}.Theme().Colors()
	if luminance(light.Background) <= luminance(light.Foreground) {
		t.Errorf("light background %v is not lighter than foreground %v", light.Background, light.Foreground)
	}
	if dark.Accent == dark.Danger {
		t.Error("accent and danger share a color, want distinct roles")
	}
	if dark.GlitchA == dark.GlitchB {
		t.Error("glitch colors share a color, want distinct roles")
	}
}

func TestRampFromOrdersSteps(t *testing.T) {
	ramp := RampFrom(ranch.ColorHex("7AA2F7"))
	if len(ramp) != 12 {
		t.Fatalf("len(ramp) = %d, want 12 steps", len(ramp))
	}
	light, dark := ranch.ColorHex(ramp[100]), ranch.ColorHex(ramp[1200])
	if luminance(light) <= luminance(dark) {
		t.Errorf("step 100 %v is not lighter than step 1200 %v", light, dark)
	}
	if len(RampFrom(ranch.ColorDefault)) != 0 {
		t.Error("RampFrom(zero) = non-empty, want no ramp without RGB")
	}
}

func TestSchemaBlendTintsSurface(t *testing.T) {
	plain := Schema{Name: "plain", Primary: ranch.ColorHex("7AA2F7")}.Theme().Colors()
	blended := Schema{Name: "blended", Primary: ranch.ColorHex("7AA2F7"), Blend: 40}.Theme().Colors()
	if plain.Surface == blended.Surface {
		t.Fatal("Blend did not change the surface color")
	}
	if luminance(blended.Surface) <= luminance(plain.Surface) {
		t.Errorf("blended surface %v is not brighter than plain %v, want primary tint", blended.Surface, plain.Surface)
	}
}

func TestSchemaDerivesMissingSeeds(t *testing.T) {
	scheme := Schema{Name: "derived", Primary: ranch.ColorHex("7AA2F7")}.Scheme()
	for _, name := range []string{"primary", "secondary", "tertiary", "error", "grey"} {
		ramp := scheme.Vars[name]
		if len(ramp) != 12 {
			t.Errorf("ramp %q has %d steps, want 12", name, len(ramp))
		}
	}
	for _, name := range []string{
		ColorBackground, ColorSurface, ColorSurfaceAlt, ColorForeground, ColorMuted,
		ColorAccent, ColorSecondary, ColorDanger, ColorWarning, ColorSuccess, ColorInfo,
		ColorBorder, ColorBorderActive, ColorBorderSubtle, ColorGlitchA, ColorGlitchB,
	} {
		if scheme.Colors[name] == "" {
			t.Errorf("semantic color %q missing from generated scheme", name)
		}
	}
	colors := Schema{Name: "derived", Primary: ranch.ColorHex("7AA2F7")}.Theme().Colors()
	for _, field := range []struct {
		name  string
		color ranch.Color
	}{
		{"surface-alt", colors.SurfaceAlt},
		{"secondary", colors.Secondary},
		{"warning", colors.Warning},
		{"success", colors.Success},
		{"info", colors.Info},
		{"border", colors.Border},
		{"border-active", colors.BorderActive},
		{"border-subtle", colors.BorderSubtle},
		{"diff-added", colors.Diff.Added},
		{"diff-removed", colors.Diff.Removed},
		{"diff-added-bg", colors.Diff.AddedBg},
	} {
		if _, _, _, ok := field.color.RGB(); !ok {
			t.Errorf("%s = %v, want an RGB color", field.name, field.color)
		}
	}
}
