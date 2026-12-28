package uikit

import (
	"errors"
	"testing"

	"github.com/bluespada/ranch"
)

func TestDefaultSchemeResolvesToTheTokyoNightPalette(t *testing.T) {
	colors := DefaultTheme.Colors()
	cases := []struct {
		name string
		got  ranch.Color
		want string
	}{
		{"background", colors.Background, "1A1B26"},
		{"surface", colors.Surface, "24283B"},
		{"foreground", colors.Foreground, "F5E0DC"},
		{"muted", colors.Muted, "565F89"},
		{"accent", colors.Accent, "7AA2F7"},
		{"danger", colors.Danger, "FF4D6D"},
		{"glitch-a", colors.GlitchA, "FF4D6D"},
		{"glitch-b", colors.GlitchB, "00E5FF"},
	}
	for _, tc := range cases {
		if want := ranch.ColorHex(tc.want); tc.got != want {
			t.Errorf("%s = %v, want #%s", tc.name, tc.got, tc.want)
		}
	}
}

func TestSchemeResolvesReferencesAndAlpha(t *testing.T) {
	scheme := Scheme{
		Name: "test",
		Vars: Vars{
			"grey":    Ramp{1100: "#1A1B26"},
			"primary": Ramp{400: "#7AA2F7"},
		},
		Colors: map[string]string{
			ColorBackground: "$grey.1100",
			ColorAccent:     "$primary.400",
			"overlay":       "$primary.400/20",
			"transparent":   "$primary.400/0",
			"hex-alpha":     "#FFFFFF00",
			"solid-hex":     "#123456",
		},
	}
	resolved, err := scheme.Resolve()
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	overlay, ok := resolved.Token("overlay")
	if !ok {
		t.Fatal("Token(overlay) missing")
	}
	// 20% of #7AA2F7 over #1A1B26.
	if want := ranch.ColorHex("2D3650"); overlay != want {
		t.Errorf("overlay = %v, want %v (#2D3650)", overlay, want)
	}
	if got, _ := resolved.Token("transparent"); got != resolved.Colors().Background {
		t.Errorf("transparent = %v, want the background", got)
	}
	if got, _ := resolved.Token("hex-alpha"); got != resolved.Colors().Background {
		t.Errorf("hex-alpha = %v, want the background", got)
	}
	if got, _ := resolved.Token("solid-hex"); got != ranch.ColorHex("123456") {
		t.Errorf("solid-hex = %v, want #123456", got)
	}
}

func TestSchemeResolveErrors(t *testing.T) {
	base := Scheme{
		Name: "test",
		Vars: Vars{"primary": Ramp{400: "#7AA2F7"}},
	}
	cases := []struct {
		name  string
		value string
		want  error
	}{
		{name: "no sigil", value: "primary.400", want: ErrBadReference},
		{name: "unknown ramp", value: "$nope.400", want: ErrUnknownRamp},
		{name: "unknown step", value: "$primary.999", want: ErrUnknownStep},
		{name: "bad alpha", value: "$primary.400/150", want: ErrBadAlpha},
		{name: "bad hex", value: "#zzzzzz", want: ErrBadReference},
		{name: "short ref", value: "$primary", want: ErrBadReference},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			scheme := base
			scheme.Colors = map[string]string{ColorAccent: tc.value}
			if _, err := scheme.Resolve(); !errors.Is(err, tc.want) {
				t.Fatalf("Resolve() error = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestResolvedSchemeIsAProviderTheme(t *testing.T) {
	clearProvider(t)
	theme := mustResolve(Scheme{
		Name:   "custom",
		Vars:   Vars{"primary": Ramp{400: "#00FF00"}},
		Colors: map[string]string{ColorAccent: "$primary.400"},
	})
	provider, err := MaterialKit(themeText{}, Options{Themes: []Theme{DefaultTheme, theme}, DefaultTheme: "custom"})
	if err != nil {
		t.Fatalf("MaterialKit() error = %v", err)
	}
	if got := provider.Theme().Name(); got != "custom" {
		t.Fatalf("Theme().Name() = %q, want custom", got)
	}
	if got := UseColors().Accent; got != ranch.ColorHex("00FF00") {
		t.Fatalf("UseColors().Accent = %v, want #00FF00", got)
	}
}
func TestResolvedSchemeFillsNewTokensFromFallbacks(t *testing.T) {
	resolved := mustResolve(Scheme{
		Name: "fallback",
		Vars: Vars{"grey": Ramp{1100: "#101010"}, "primary": Ramp{400: "#6060FF"}},
		Colors: map[string]string{
			ColorBackground: "$grey.1100",
			ColorSurface:    "#181818",
			ColorForeground: "#F0F0F0",
			ColorAccent:     "$primary.400",
			ColorMuted:      "#808080",
			ColorDanger:     "#FF0000",
			ColorSuccess:    "#00FF00",
			ColorWarning:    "#FFFF00",
			ColorInfo:       "#00FFFF",
		},
	})
	colors := resolved.Colors()
	for _, tc := range []struct {
		name string
		got  ranch.Color
	}{
		{"selected-bg", colors.SelectedBg},
		{"selected-fg", colors.SelectedFg},
		{"hover-bg", colors.HoverBg},
		{"focus-bg", colors.FocusBg},
		{"search-match-bg", colors.SearchMatchBg},
		{"search-match-fg", colors.SearchMatchFg},
		{"message-user-bg", colors.MessageUserBg},
		{"message-user-fg", colors.MessageUserFg},
		{"message-custom-bg", colors.MessageCustomBg},
		{"message-custom-fg", colors.MessageCustomFg},
		{"message-custom-label", colors.MessageCustomLabel},
		{"tool-pending-bg", colors.ToolPendingBg},
		{"tool-success-bg", colors.ToolSuccessBg},
		{"tool-error-bg", colors.ToolErrorBg},
		{"tool-title", colors.ToolTitle},
		{"tool-output", colors.ToolOutput},
		{"thinking-fg", colors.ThinkingFg},
		{"scrollbar-track", colors.ScrollbarTrack},
		{"scrollbar-thumb", colors.ScrollbarThumb},
		{"bg-raised", colors.BgRaised},
		{"bg-deep", colors.BgDeep},
		{"border-strong", colors.BorderStrong},
		{"border-focus", colors.BorderFocus},
		{"border-inverse", colors.BorderInverse},
		{"danger-bg", colors.DangerBg},
		{"warning-bg", colors.WarningBg},
		{"success-bg", colors.SuccessBg},
		{"info-bg", colors.InfoBg},
		{"accent-fg", colors.AccentFg},
		{"accent-hover", colors.AccentHover},
		{"text-faint", colors.TextFaint},
		{"text-dim", colors.Dim},
		{"text-inverse", colors.TextInverse},
	} {
		if _, _, _, ok := tc.got.RGB(); !ok {
			t.Errorf("%s fallback did not resolve to an RGB color", tc.name)
		}
	}
}

func TestSchemeAcceptsNewTokensAsExplicitColors(t *testing.T) {
	resolved := mustResolve(Scheme{
		Name: "explicit",
		Vars: Vars{
			"accent":  Ramp{400: "#3366CC"},
			"success": Ramp{400: "#33CC66"},
		},
		Colors: map[string]string{
			ColorBackground:     "#000000",
			ColorSelectedBg:     "$accent.400/20",
			ColorSelectedFg:     "#FFFFFF",
			ColorScrollbarThumb: "#123456",
			ColorToolSuccessBg:  "$success.400/18",
			ColorTextInverse:    "#ABCDEF",
			ColorTextDim:        "#123412",
		},
	})
	colors := resolved.Colors()
	if got := colors.ScrollbarThumb; got != ranch.ColorHex("123456") {
		t.Errorf("ScrollbarThumb = %v, want #123456", got)
	}
	if got := colors.TextInverse; got != ranch.ColorHex("ABCDEF") {
		t.Errorf("TextInverse = %v, want #ABCDEF", got)
	}
	if got := colors.Dim; got != ranch.ColorHex("123412") {
		t.Errorf("Dim = %v, want #123412", got)
	}
	if _, _, _, ok := colors.SelectedBg.RGB(); !ok {
		t.Error("SelectedBg did not resolve an explicit alpha reference")
	}
}
