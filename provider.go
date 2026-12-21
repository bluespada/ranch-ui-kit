package uikit

import (
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/bluespada/ranch"
)

// DefaultNavigationDuration is how long a page transition takes when Options
// does not set one.
const DefaultNavigationDuration = 300 * time.Millisecond

var (
	// ErrNilApp is returned by MaterialKit when the application is nil.
	ErrNilApp = errors.New("uikit: nil application")
	// ErrNilTheme is returned when Options.Themes holds a nil theme.
	ErrNilTheme = errors.New("uikit: nil theme")
	// ErrEmptyThemeName is returned when a theme's Name is empty.
	ErrEmptyThemeName = errors.New("uikit: empty theme name")
	// ErrDuplicateTheme is returned when two themes share a name.
	ErrDuplicateTheme = errors.New("uikit: duplicate theme name")
	// ErrUnknownTheme is returned when Options.DefaultTheme names no theme.
	ErrUnknownTheme = errors.New("uikit: unknown theme name")
)

// Options configures MaterialKit.
type Options struct {
	// Themes are the themes the app can switch between. Empty uses
	// DefaultTheme alone. Names must be unique and not empty.
	Themes []Theme
	// DefaultTheme is the name of the theme active at startup. Empty uses the
	// first theme in Themes.
	DefaultTheme string
	// NavigationTransition selects how kit pages animate in.
	NavigationTransition Transition
	// NavigationDuration is how long a page transition takes. Zero uses
	// DefaultNavigationDuration.
	NavigationDuration time.Duration
}

// providerState is the provider store value. Every field is immutable except
// activeName, which SetTheme changes.
type providerState struct {
	themes     map[string]Theme
	order      []string
	activeName string
	transition Transition
	duration   time.Duration
}

// Provider wraps an application with the options passed to MaterialKit. It is
// the root component handed to ranch.Runtime.Render: it renders the wrapped
// application and forwards its key and lifecycle hooks. Read the provider from
// components with UseTheme, UseColors, UseTransition, and SetTheme.
type Provider struct {
	app   ranch.Component
	store *ranch.Store[providerState]
}

// active is the provider of the running process. A ranch runtime owns one
// terminal per process, so one provider serves the app and its routes.
var active atomic.Pointer[Provider]

// MaterialKit wraps app with opts and makes the provider the active one.
//
// It returns an error when opts names an unknown default theme or the themes
// are invalid. The themes and transition are fixed for the run; the active
// theme can change with SetTheme.
func MaterialKit(app ranch.Component, opts Options) (*Provider, error) {
	if app == nil {
		return nil, ErrNilApp
	}
	themes := opts.Themes
	if len(themes) == 0 {
		themes = []Theme{DefaultTheme}
	}
	state := providerState{
		themes:     make(map[string]Theme, len(themes)),
		order:      make([]string, 0, len(themes)),
		transition: opts.NavigationTransition,
		duration:   opts.NavigationDuration,
	}
	for _, theme := range themes {
		if theme == nil {
			return nil, ErrNilTheme
		}
		name := theme.Name()
		if name == "" {
			return nil, ErrEmptyThemeName
		}
		if _, duplicate := state.themes[name]; duplicate {
			return nil, fmt.Errorf("%w: %q", ErrDuplicateTheme, name)
		}
		state.themes[name] = theme
		state.order = append(state.order, name)
	}
	state.activeName = opts.DefaultTheme
	if state.activeName == "" {
		state.activeName = state.order[0]
	}
	if _, ok := state.themes[state.activeName]; !ok {
		return nil, fmt.Errorf("%w: %q", ErrUnknownTheme, state.activeName)
	}
	if state.duration <= 0 {
		state.duration = DefaultNavigationDuration
	}
	provider := &Provider{app: app, store: ranch.NewStore(state)}
	active.Store(provider)
	return provider, nil
}

// Render implements ranch.Component by rendering the wrapped application.
func (p *Provider) Render() ranch.Element {
	return p.app.Render()
}

// OnKey implements ranch.KeyHandler by forwarding to the wrapped application
// when it handles keys.
func (p *Provider) OnKey(key ranch.Key) bool {
	handler, ok := p.app.(ranch.KeyHandler)
	return ok && handler.OnKey(key)
}

// OnMount implements ranch.Mounted by forwarding to the wrapped application.
func (p *Provider) OnMount() {
	if mounted, ok := p.app.(ranch.Mounted); ok {
		mounted.OnMount()
	}
}

// OnUnmount implements ranch.Unmounted by forwarding to the wrapped
// application.
func (p *Provider) OnUnmount() {
	if unmounted, ok := p.app.(ranch.Unmounted); ok {
		unmounted.OnUnmount()
	}
}

// Theme reports the active theme.
func (p *Provider) Theme() Theme {
	return p.themeOf(p.store.Get().activeName)
}

// Themes reports every theme in the order Options.Themes listed them.
func (p *Provider) Themes() []Theme {
	state := p.store.Get()
	out := make([]Theme, 0, len(state.order))
	for _, name := range state.order {
		out = append(out, state.themes[name])
	}
	return out
}

// SetTheme switches the active theme to the theme named name. It reports
// whether the theme exists; an unknown name leaves the active theme unchanged.
func (p *Provider) SetTheme(name string) bool {
	found := false
	p.store.Update(func(state *providerState) {
		if _, ok := state.themes[name]; ok {
			state.activeName = name
			found = true
		}
	})
	return found
}

// Transition reports the configured page transition.
func (p *Provider) Transition() Transition {
	return p.store.Get().transition
}

// NavigationDuration reports the configured page transition duration.
func (p *Provider) NavigationDuration() time.Duration {
	return p.store.Get().duration
}

// themeOf returns the theme named name, or DefaultTheme when it is missing.
func (p *Provider) themeOf(name string) Theme {
	if theme, ok := p.store.Get().themes[name]; ok {
		return theme
	}
	return DefaultTheme
}

// activeProvider reports the provider installed by MaterialKit, or nil when the
// app does not use one.
func activeProvider() *Provider {
	return active.Load()
}

// UseTheme reports the active theme and records a dependency on the active
// theme name, so a component re-renders when SetTheme changes it. Without a
// provider it reports DefaultTheme.
func UseTheme() Theme {
	provider := activeProvider()
	if provider == nil {
		return DefaultTheme
	}
	name := ranch.Use(provider.store, func(state *providerState) string { return state.activeName })
	return provider.themeOf(name)
}

// UseColors reports the active theme's palette. See UseTheme for rendering.
func UseColors() Colors {
	return UseTheme().Colors()
}

// UseTransition reports the configured page transition.
func UseTransition() Transition {
	provider := activeProvider()
	if provider == nil {
		return TransitionNone
	}
	return ranch.Use(provider.store, func(state *providerState) Transition { return state.transition })
}

// UseNavigationDuration reports the configured page transition duration.
func UseNavigationDuration() time.Duration {
	provider := activeProvider()
	if provider == nil {
		return DefaultNavigationDuration
	}
	return ranch.Use(provider.store, func(state *providerState) time.Duration { return state.duration })
}

// SetTheme switches the active theme to the theme named name and reports
// whether the theme exists. Without a provider it reports false.
func SetTheme(name string) bool {
	provider := activeProvider()
	if provider == nil {
		return false
	}
	return provider.SetTheme(name)
}
