// Command dashboard shows a login screen that opens a web-style error tracking
// dashboard built from the kit: a sidebar, metric cards, charts, an issue
// table, release and transaction timelines, a detail dialog, and toasts.
//
// Type any username and password and press Enter to sign in. In the dashboard
// Tab moves focus, Up and Down move the page or select an issue, Left and
// Right move the time range, Enter opens the issue dialog, r refreshes, t
// cycles themes, l signs out, and q quits. Pass -inline to draw inline instead
// of on the alternate screen.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch-ui-kit"
	"github.com/bluespada/ranch-ui-kit/components"
	"github.com/bluespada/ranch-ui-kit/themes"
)

const (
	// frameMs is the sign-in timeline frame duration.
	frameMs = 33
	// signInMs is how long the authenticating spinner runs.
	signInMs = 900
	// toastDuration is the default toast auto-hide.
	toastDuration = 3 * time.Second
)

// State is the application state shared by the login screen and the dashboard.
type State struct {
	User         string
	Password     string
	ShowPassword bool
	Error        string
	SigningIn    bool
	SignInAtMs   int64
	Tab          int
	Range        int
	Selected     int
	SortColumn   int
	SortDesc     bool
	Page         int
	Sidebar      int
	DialogOpen   bool
	Choice       int
	Refreshed    int
}

// App is the login component and the owner of the shared state. The dashboard
// route pushed after sign in reads the same state and provider.
type App struct {
	state  *ranch.Store[State]
	theme  *ranch.Store[int]
	toasts *components.ToastProvider
	focus  *ranch.Focus
	names  []string
	themes []uikit.Theme
	ctx    context.Context
	cancel context.CancelFunc
	inline bool
}

// OnMount creates the context the sign-in worker derives from.
func (app *App) OnMount() {
	app.ctx, app.cancel = context.WithCancel(context.Background())
}

// OnUnmount stops any sign-in worker still waiting.
func (app *App) OnUnmount() {
	if app.cancel != nil {
		app.cancel()
		app.cancel = nil
		app.ctx = nil
	}
}

// colors reports the palette of the active theme without storing a copy in
// component state.
func (app *App) colors() uikit.Colors {
	index := app.theme.Get()
	if index < 0 || index >= len(app.themes) {
		return uikit.Colors{}
	}
	return app.themes[index].Colors()
}

// OnKey implements ranch.KeyHandler: Enter signs in and q or Esc quits.
func (app *App) OnKey(key ranch.Key) bool {
	if key.Mods != 0 || key.Kind == ranch.KeyRelease {
		return false
	}
	if app.focus.HandleKey(key) {
		return true
	}
	switch key.Code {
	case ranch.KeyEnter:
		app.signIn()
		return true
	case ranch.KeyQ, ranch.KeyEsc:
		ranch.Quit()
		return true
	}
	return false
}

// Render implements ranch.Component. While the sign-in spinner runs the view
// renders on the frame clock; the clock stops once the dashboard is pushed.
func (app *App) Render() ranch.Element {
	app.focus.Use()
	state := app.state.Use()
	colors := uikit.UseColors()
	size := ranch.TerminalSize()
	if state.SigningIn {
		start := time.UnixMilli(state.SignInAtMs)
		return &components.Tick{
			Start:   start,
			UntilMs: signInMs + frameMs,
			Build:   func(int) ranch.Element { return app.loginView(state, colors, size) },
		}
	}
	return app.loginView(state, colors, size)
}

// signIn checks the fields and starts the authenticating spinner.
func (app *App) signIn() {
	state := app.state.Get()
	if state.SigningIn {
		return
	}
	if strings.TrimSpace(state.User) == "" || state.Password == "" {
		app.update(func(s *State) { s.Error = "Enter a username and password" })
		return
	}
	app.update(func(s *State) {
		s.Error = ""
		s.SigningIn = true
		s.SignInAtMs = time.Now().UnixMilli()
	})
	root := app.ctx
	if root == nil {
		root = context.Background()
	}
	ranch.Go(func() {
		timer := time.NewTimer(signInMs * time.Millisecond)
		defer timer.Stop()
		select {
		case <-root.Done():
			return
		case <-timer.C:
			app.completeSignIn()
		}
	})
}

// completeSignIn opens the dashboard route and stops the sign-in spinner.
func (app *App) completeSignIn() {
	if !app.state.Get().SigningIn {
		return
	}
	ranch.Push(newDashboard(app), nil)
	app.update(func(s *State) { s.SigningIn = false })
}

// update applies fn to the state store.
func (app *App) update(fn func(s *State)) {
	app.state.Update(fn)
}

// toast shows a message in the corner popup. A zero duration uses the provider
// default.
func (app *App) toast(message, glyph string, color ranch.Color, duration time.Duration) {
	app.toasts.Show(components.Toast{
		Message:  message,
		Glyph:    glyph,
		Color:    color,
		Duration: duration,
	})
}

// loginView draws the centered sign-in card with the username, password, and
// action buttons.
func (app *App) loginView(state State, colors uikit.Colors, size ranch.Size) ranch.Element {
	style := colors.StreamStyle()
	fields := []ranch.Element{
		ranch.Box{
			Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1},
			Children: []ranch.Element{
				ranch.Text{Style: ranch.TextStyle{Color: colors.Accent, Bold: true}, Child: "◈"},
				ranch.Text{Style: ranch.TextStyle{Color: colors.Foreground, Bold: true}, Child: "senter"},
			},
		},
		ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: "Sign in to your senter workspace."},
		components.Field{
			Label: "Username",
			Child: ranch.Input{
				Value:       state.User,
				Placeholder: "admin",
				Focused:     app.focus.Active() == "user",
				Style: ranch.InputStyle{
					Color:       colors.Foreground,
					Placeholder: colors.Muted,
					Cursor:      colors.Accent,
				},
				OnClick: func() { app.focus.Set("user") },
				OnChange: func(value string) {
					app.update(func(s *State) {
						s.User = value
						s.Error = ""
					})
				},
			},
			Style: style,
		},
		components.Field{
			Label: "Password",
			Child: ranch.Input{
				Value:        state.Password,
				Placeholder:  "password",
				Focused:      app.focus.Active() == "password",
				ObscureText:  !state.ShowPassword,
				ObscureLabel: "*",
				Style: ranch.InputStyle{
					Color:       colors.Foreground,
					Placeholder: colors.Muted,
					Cursor:      colors.Accent,
				},
				OnClick: func() { app.focus.Set("password") },
				OnChange: func(value string) {
					app.update(func(s *State) {
						s.Password = value
						s.Error = ""
					})
				},
			},
			Style: style,
		},
		components.Checkbox{
			Label:    "Show password",
			Checked:  state.ShowPassword,
			Focus:    app.focus,
			ID:       "show",
			OnChange: func(next bool) { app.update(func(s *State) { s.ShowPassword = next }) },
			Style:    style,
		},
	}
	switch {
	case state.SigningIn:
		fields = append(fields, components.Spinner{
			Label: "Authenticating " + strings.TrimSpace(state.User) + "...",
			Style: style,
		})
	case state.Error != "":
		fields = append(fields, ranch.Text{Style: ranch.TextStyle{Color: colors.Danger}, Child: "! " + state.Error})
	}
	fields = append(fields, ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1, Justify: ranch.JustifyEnd},
		Children: []ranch.Element{
			components.Button{Label: "Quit", Focus: app.focus, ID: "quit", OnPress: ranch.Quit, Style: style},
			components.Button{Label: "Sign in", Primary: true, Focus: app.focus, ID: "signin", OnPress: app.signIn, Style: style},
		},
	})
	card := ranch.Box{
		Style: ranch.BoxStyle{
			Flex:       ranch.StyleFlexCol,
			Gap:        1,
			Width:      48,
			Padding:    ranch.Padding{Top: 1, Bottom: 1, Left: 2, Right: 2},
			Border:     ranch.BorderOutline{Variant: ranch.BorderVariantRounded},
			Color:      colors.Border,
			Background: colors.Surface,
		},
		Children: fields,
	}
	note := ranch.Text{
		Style: ranch.TextStyle{Color: colors.Muted},
		Child: "Demo: any username and any password.",
	}
	root := ranch.BoxStyle{
		Flex:    ranch.StyleFlexCol,
		Width:   size.Width,
		Justify: ranch.JustifyCenter,
		Align:   ranch.AlignCenter,
	}
	if !app.inline {
		root.Height = size.Height
	}
	return ranch.Box{
		Style: root,
		Children: []ranch.Element{
			ranch.Box{
				Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol, Gap: 1, Align: ranch.AlignCenter},
				Children: []ranch.Element{card, note},
			},
		},
	}
}

// newApp builds the login app and the MaterialKit provider around it.
func newApp() (ranch.Component, *App, error) {
	app := &App{
		state:  ranch.NewStore(State{Sidebar: sidebarWidth, SortColumn: -1}),
		theme:  ranch.NewStore(0),
		toasts: components.NewToastProvider(components.ToastBottomRight, toastDuration),
		focus:  ranch.NewFocus("user", "password", "show", "signin", "quit"),
	}
	provider, err := uikit.MaterialKit(app, uikit.Options{
		Themes:               themes.All(),
		DefaultTheme:         "default",
		NavigationTransition: uikit.TransitionFade,
	})
	if err != nil {
		return nil, nil, err
	}
	list := provider.Themes()
	app.names = make([]string, len(list))
	app.themes = list
	for i, theme := range list {
		app.names[i] = theme.Name()
	}
	app.toasts.Style = provider.Theme().Colors().StreamStyle()
	return provider, app, nil
}

func main() {
	inline := flag.Bool("inline", false, "draw inline instead of on the alternate screen")
	flag.Parse()
	mode := ranch.AltRenderer
	if *inline {
		mode = ranch.InlineRenderer
	}
	provider, app, err := newApp()
	if err != nil {
		fmt.Fprintln(os.Stderr, "dashboard:", err)
		os.Exit(1)
	}
	app.inline = *inline

	render, err := ranch.New(ranch.Options{
		ScreenMode:   mode,
		MaxFPS:       30,
		DisableMouse: *inline,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "dashboard:", err)
		os.Exit(1)
	}
	defer render.Close()

	if err := render.Render(provider); err != nil {
		fmt.Fprintln(os.Stderr, "dashboard:", err)
		os.Exit(1)
	}
}
