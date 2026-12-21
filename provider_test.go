package uikit

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch/pkg/rentest"
)

// themeText renders the active theme name, the transition, and the duration.
type themeText struct{}

func (themeText) Render() ranch.Element {
	return ranch.Text{
		Child: fmt.Sprintf("%s %s %s", UseTheme().Name(), UseTransition(), UseNavigationDuration()),
	}
}

// clearProvider drops the process-wide provider when the test finishes.
func clearProvider(t *testing.T) {
	t.Cleanup(func() { active.Store(nil) })
}

func TestMaterialKitSelectsTheDefaultTheme(t *testing.T) {
	clearProvider(t)
	dark := NewTheme("dark", Colors{Background: ranch.ColorHex("000000")})
	_, err := MaterialKit(themeText{}, Options{Themes: []Theme{DefaultTheme, dark}, DefaultTheme: "dark"})
	if err != nil {
		t.Fatalf("MaterialKit() error = %v", err)
	}
	if got := UseTheme().Name(); got != "dark" {
		t.Fatalf("UseTheme().Name() = %q, want dark", got)
	}
}

func TestMaterialKitDefaultsToTheFirstTheme(t *testing.T) {
	clearProvider(t)
	dark := NewTheme("dark", Colors{})
	_, err := MaterialKit(themeText{}, Options{Themes: []Theme{dark}})
	if err != nil {
		t.Fatalf("MaterialKit() error = %v", err)
	}
	if got := UseTheme().Name(); got != "dark" {
		t.Fatalf("UseTheme().Name() = %q, want dark", got)
	}
}

func TestMaterialKitWithoutThemesUsesDefaultTheme(t *testing.T) {
	clearProvider(t)
	_, err := MaterialKit(themeText{}, Options{})
	if err != nil {
		t.Fatalf("MaterialKit() error = %v", err)
	}
	if got := UseTheme(); got != DefaultTheme {
		t.Fatalf("UseTheme() = %v, want DefaultTheme", got)
	}
}

func TestMaterialKitRejectsInvalidOptions(t *testing.T) {
	clearProvider(t)
	cases := []struct {
		name string
		app  ranch.Component
		opts Options
		want error
	}{
		{name: "nil app", app: nil, opts: Options{}, want: ErrNilApp},
		{name: "nil theme", app: themeText{}, opts: Options{Themes: []Theme{nil}}, want: ErrNilTheme},
		{name: "empty name", app: themeText{}, opts: Options{Themes: []Theme{NewTheme("", Colors{})}}, want: ErrEmptyThemeName},
		{
			name: "duplicate name",
			app:  themeText{},
			opts: Options{Themes: []Theme{DefaultTheme, NewTheme("default", Colors{})}},
			want: ErrDuplicateTheme,
		},
		{name: "unknown default", app: themeText{}, opts: Options{DefaultTheme: "missing"}, want: ErrUnknownTheme},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := MaterialKit(tc.app, tc.opts); !errors.Is(err, tc.want) {
				t.Fatalf("MaterialKit() error = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestSetThemeSwitchesActiveTheme(t *testing.T) {
	clearProvider(t)
	dark := NewTheme("dark", Colors{Foreground: ranch.ColorHex("FFFFFF")})
	provider, err := MaterialKit(themeText{}, Options{Themes: []Theme{DefaultTheme, dark}})
	if err != nil {
		t.Fatalf("MaterialKit() error = %v", err)
	}
	if provider.SetTheme("missing") {
		t.Fatal("SetTheme(missing) = true, want false")
	}
	if got := provider.Theme().Name(); got != "default" {
		t.Fatalf("Theme().Name() after unknown SetTheme = %q, want default", got)
	}
	if !SetTheme("dark") {
		t.Fatal("SetTheme(dark) = false, want true")
	}
	if got := provider.Theme().Name(); got != "dark" {
		t.Fatalf("Theme().Name() = %q, want dark", got)
	}
}

func TestTransitionOptions(t *testing.T) {
	clearProvider(t)
	duration := 450 * time.Millisecond
	provider, err := MaterialKit(themeText{}, Options{
		NavigationTransition: TransitionCupertino,
		NavigationDuration:   duration,
	})
	if err != nil {
		t.Fatalf("MaterialKit() error = %v", err)
	}
	if got := provider.Transition(); got != TransitionCupertino {
		t.Fatalf("Transition() = %v, want cupertino", got)
	}
	if got := provider.NavigationDuration(); got != duration {
		t.Fatalf("NavigationDuration() = %v, want %v", got, duration)
	}
	if got := UseTransition(); got != TransitionCupertino {
		t.Fatalf("UseTransition() = %v, want cupertino", got)
	}
	if got := TransitionCupertino.String(); got != "cupertino" {
		t.Fatalf("TransitionCupertino.String() = %q, want cupertino", got)
	}
}

func TestTransitionDefaultsToNoneAndDefaultDuration(t *testing.T) {
	clearProvider(t)
	provider, err := MaterialKit(themeText{}, Options{})
	if err != nil {
		t.Fatalf("MaterialKit() error = %v", err)
	}
	if got := provider.Transition(); got != TransitionNone {
		t.Fatalf("Transition() = %v, want none", got)
	}
	if got := provider.NavigationDuration(); got != DefaultNavigationDuration {
		t.Fatalf("NavigationDuration() = %v, want %v", got, DefaultNavigationDuration)
	}
}

func TestUseThemeWithoutProvider(t *testing.T) {
	active.Store(nil)
	if got := UseTheme(); got != DefaultTheme {
		t.Fatalf("UseTheme() = %v, want DefaultTheme", got)
	}
	if SetTheme("default") {
		t.Fatal("SetTheme without provider = true, want false")
	}
}

func TestThemeRerendersOnSetTheme(t *testing.T) {
	clearProvider(t)
	dark := NewTheme("dark", Colors{})
	provider, err := MaterialKit(themeText{}, Options{Themes: []Theme{DefaultTheme, dark}})
	if err != nil {
		t.Fatalf("MaterialKit() error = %v", err)
	}
	h := rentest.Render(t, provider, rentest.Size{Width: 48, Height: 8})
	defer h.Close()
	if !h.WaitText("default") {
		t.Fatalf("screen = %q, want the default theme name", h.Text())
	}
	if !SetTheme("dark") {
		t.Fatal("SetTheme(dark) = false, want true")
	}
	if !h.WaitText("dark") {
		t.Fatalf("screen = %q, want the dark theme name after SetTheme", h.Text())
	}
}

// keyedApp records lifecycle calls and key presses.
type keyedApp struct {
	mounted   bool
	unmounted bool
	keys      int
}

func (a *keyedApp) Render() ranch.Element {
	return ranch.Text{Child: fmt.Sprintf("keys %d", a.keys)}
}

func (a *keyedApp) OnKey(key ranch.Key) bool {
	if key.Code == 'x' {
		a.keys++
		return true
	}
	return false
}

func (a *keyedApp) OnMount()   { a.mounted = true }
func (a *keyedApp) OnUnmount() { a.unmounted = true }

func TestProviderForwardsKeysAndLifecycle(t *testing.T) {
	clearProvider(t)
	app := &keyedApp{}
	provider, err := MaterialKit(app, Options{})
	if err != nil {
		t.Fatalf("MaterialKit() error = %v", err)
	}
	h := rentest.Render(t, provider, rentest.Size{Width: 32, Height: 6})
	h.Key('x')
	if !h.WaitFor(func() bool { return app.keys == 1 }) {
		t.Fatalf("app.keys = %d, want 1 after x", app.keys)
	}
	h.Close()
	if !app.mounted {
		t.Fatal("OnMount not forwarded")
	}
	if !app.unmounted {
		t.Fatal("OnUnmount not forwarded")
	}
}

func TestStreamStyleUsesThemePalette(t *testing.T) {
	colors := Colors{
		Background: ranch.ColorHex("000000"),
		Foreground: ranch.ColorHex("FFFFFF"),
		Accent:     ranch.ColorHex("7AA2F7"),
		GlitchA:    ranch.ColorHex("FF0000"),
		GlitchB:    ranch.ColorHex("00FFFF"),
	}
	got := colors.StreamStyle()
	if got.Foreground != colors.Foreground || got.Background != colors.Background {
		t.Fatalf("StreamStyle() text colors = %v, want theme foreground and background", got)
	}
	if got.Bar != colors.Accent {
		t.Fatalf("StreamStyle().Bar = %v, want accent", got.Bar)
	}
	if got.GlitchA != colors.GlitchA || got.GlitchB != colors.GlitchB {
		t.Fatalf("StreamStyle() glitch colors = %v/%v, want theme glitch colors", got.GlitchA, got.GlitchB)
	}
}
