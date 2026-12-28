package themes

import (
	"testing"

	"github.com/bluespada/ranch"
	uikit "github.com/bluespada/ranch-ui-kit"
)

func TestBuiltinThemesResolveWithFullPalettes(t *testing.T) {
	all := All()
	if len(all) != 15 {
		t.Fatalf("All() = %d themes, want 15", len(all))
	}
	seen := make(map[string]bool, len(all))
	for _, theme := range all {
		name := theme.Name()
		if name == "" {
			t.Fatal("builtin theme has an empty name")
		}
		if seen[name] {
			t.Fatalf("duplicate builtin theme name %q", name)
		}
		seen[name] = true
		colors := theme.Colors()
		for _, field := range []struct {
			name  string
			color ranch.Color
		}{
			{"background", colors.Background},
			{"surface", colors.Surface},
			{"surface-alt", colors.SurfaceAlt},
			{"foreground", colors.Foreground},
			{"muted", colors.Muted},
			{"accent", colors.Accent},
			{"secondary", colors.Secondary},
			{"danger", colors.Danger},
			{"warning", colors.Warning},
			{"success", colors.Success},
			{"info", colors.Info},
			{"border", colors.Border},
			{"border-active", colors.BorderActive},
			{"glitch-a", colors.GlitchA},
			{"glitch-b", colors.GlitchB},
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
			if _, _, _, ok := field.color.RGB(); !ok {
				t.Errorf("%s.%s = %v, want an RGB color", name, field.name, field.color)
			}
		}
	}
}

func TestBuiltinSchemesMatchTheirThemes(t *testing.T) {
	cases := []struct {
		scheme uikit.Scheme
		theme  uikit.Theme
	}{
		{uikit.DefaultScheme(), uikit.DefaultTheme},
		{TokyoNightScheme, TokyoNight},
		{CatppuccinMochaScheme, CatppuccinMocha},
		{CatppuccinLatteScheme, CatppuccinLatte},
		{DraculaScheme, Dracula},
		{NordScheme, Nord},
		{GruvboxDarkScheme, GruvboxDark},
		{KanagawaScheme, Kanagawa},
		{OneDarkScheme, OneDark},
		{GraphiteScheme, Graphite},
		{AuroraScheme, Aurora},
		{BlulocoDarkScheme, BlulocoDark},
		{BrogrammerScheme, Brogrammer},
		{RosePineScheme, RosePine},
		{RosePineMoonScheme, RosePineMoon},
	}
	for _, tc := range cases {
		resolved, err := tc.scheme.Resolve()
		if err != nil {
			t.Fatalf("%s Resolve() error = %v", tc.scheme.Name, err)
		}
		if resolved.Name() != tc.scheme.Name || resolved.Name() != tc.theme.Name() {
			t.Errorf("name = %q, want %q", resolved.Name(), tc.scheme.Name)
		}
		if resolved.Colors() != tc.theme.Colors() {
			t.Errorf("%s Colors() = %v, want %v", tc.scheme.Name, resolved.Colors(), tc.theme.Colors())
		}
	}
}

func TestCatppuccinMochaMatchesItsPalette(t *testing.T) {
	colors := CatppuccinMocha.Colors()
	cases := []struct {
		got  ranch.Color
		want string
	}{
		{colors.Background, "1E1E2E"},
		{colors.Surface, "313244"},
		{colors.SurfaceAlt, "45475A"},
		{colors.Foreground, "CDD6F4"},
		{colors.Muted, "6C7086"},
		{colors.Accent, "89B4FA"},
		{colors.Secondary, "CBA6F7"},
		{colors.Danger, "F38BA8"},
		{colors.Warning, "F9E2AF"},
		{colors.Success, "A6E3A1"},
		{colors.Info, "89DCEB"},
		{colors.Border, "585B70"},
		{colors.GlitchA, "F38BA8"},
		{colors.GlitchB, "89DCEB"},
	}
	for i, tc := range cases {
		if want := ranch.ColorHex(tc.want); tc.got != want {
			t.Errorf("CatppuccinMocha color %d = %v, want #%s", i, tc.got, tc.want)
		}
	}
}

func TestBuiltinThemesKeepRolesDistinct(t *testing.T) {
	for _, theme := range All() {
		colors := theme.Colors()
		pairs := []struct {
			a, b ranch.Color
			name string
		}{
			{colors.Accent, colors.Secondary, "accent/secondary"},
			{colors.Danger, colors.Warning, "danger/warning"},
			{colors.Success, colors.Info, "success/info"},
		}
		for _, pair := range pairs {
			if pair.a == pair.b {
				t.Errorf("%s: %s share one color, want the theme's native roles", theme.Name(), pair.name)
			}
		}
	}
}

func TestBuiltinThemesFillTheMarkdownPalette(t *testing.T) {
	for _, theme := range All() {
		md := theme.Colors().Markdown
		for _, field := range []struct {
			name  string
			color ranch.Color
		}{
			{"headings", md.Headings[0]},
			{"link", md.Link},
			{"link-url", md.LinkURL},
			{"code", md.Code},
			{"code-block", md.CodeBlock},
			{"code-bg", md.CodeBG},
			{"code-block-border", md.CodeBlockBorder},
			{"quote", md.Quote},
			{"quote-border", md.QuoteBorder},
			{"rule", md.Rule},
			{"list-bullet", md.ListBullet},
			{"task-checked", md.TaskChecked},
			{"task-unchecked", md.TaskUnchecked},
			{"text", md.Text},
			{"syntax-keyword", md.Syntax.Keyword},
			{"syntax-string", md.Syntax.String},
		} {
			if _, _, _, ok := field.color.RGB(); !ok {
				t.Errorf("%s markdown.%s = %v, want an RGB color", theme.Name(), field.name, field.color)
			}
		}
	}
}
