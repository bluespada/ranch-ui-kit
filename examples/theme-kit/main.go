// Command theme-kit shows the uikit provider: it wraps the app in MaterialKit
// with a themed colorscheme list, streams text using the active theme's
// StreamStyle, and cycles themes with space.
//
// Press space to cycle themes, and q or Esc to quit. Pass -inline to draw inline
// instead of on the alternate screen.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch-ui-kit"
	"github.com/bluespada/ranch-ui-kit/components"
	"github.com/bluespada/ranch-ui-kit/themes"
)

const lorem = "Lorem ipsum dolor sit amet, consectetur adipiscing elit, sed do " +
	"eiusmod tempor incididunt ut labore et dolore magna aliqua. Ut enim ad " +
	"minim veniam, quis nostrud exercitation ullamco laboris nisi ut aliquip " +
	"ex ea commodo consequat. Duis aute irure dolor in reprehenderit in " +
	"voluptate velit esse cillum dolore eu fugiat nulla pariatur."

// daylight is a light theme built from a seed schema: the primary, error, and
// neutral seeds generate the tonal ramps and every semantic color.
var daylight = uikit.Schema{
	Name:       "daylight",
	Brightness: uikit.Light,
	Primary:    ranch.ColorHex("1E66F5"),
	Error:      ranch.ColorHex("D20F39"),
	Neutral:    ranch.ColorHex("6C7086"),
}

// App is the application component. MaterialKit wraps it, so main fills in the
// store and the theme names once the provider exists.
type App struct {
	store  *ranch.Store[int]
	names  []string
	inline bool
}

// OnKey implements ranch.KeyHandler.
func (app *App) OnKey(key ranch.Key) bool {
	if key.Mods != 0 || key.Kind == ranch.KeyRelease {
		return false
	}
	switch key.Code {
	case ranch.KeySpace:
		app.store.Update(func(index *int) { *index = (*index + 1) % len(app.names) })
		uikit.SetTheme(app.names[app.store.Get()])
	case ranch.KeyQ, ranch.KeyEsc:
		ranch.Quit()
	default:
		return false
	}
	return true
}

// Render implements ranch.Component.
func (app *App) Render() ranch.Element {
	index := ranch.Use(app.store, func(index *int) int { return *index })
	theme := uikit.UseTheme()
	colors := uikit.UseColors()
	text := components.Text{
		Content:  lorem,
		Style:    colors.StreamStyle(),
		Effect:   components.Glitch,
		Progress: true,
	}
	size := ranch.TerminalSize()
	root := ranch.BoxStyle{
		Flex:    ranch.StyleFlexCol,
		Gap:     1,
		Padding: ranch.Padding{Top: 1, Bottom: 1, Left: 2, Right: 2},
	}
	if !app.inline {
		root.Height = size.Height
	}
	stream := colors.StreamStyle()
	pages := []ranch.Element{
		components.Card{
			Style: stream,
			Children: []ranch.Element{
				components.CardHeader{Title: "Palette", Meta: theme.Name(), Style: stream},
				components.CardBody{Content: swatches(colors)},
				components.CardFooter{Text: "space cycles themes", Meta: "18 colors", Style: stream},
			},
		},
		components.Card{
			Style: stream,
			Children: []ranch.Element{
				components.CardHeader{Title: "Streaming text", Description: "Glitch effect on the active theme", Style: stream},
				components.CardBody{Content: text.Animate(0)},
				components.CardFooter{Text: "lorem ipsum", Meta: "glitch", Style: stream},
			},
		},
	}
	scroll := ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexCol, Grow: 1, Shrink: 1},
		Children: []ranch.Element{
			ranch.ScrollView{
				Child: ranch.Box{
					Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol, Gap: 1},
					Children: pages,
				},
			},
		},
	}
	return ranch.Box{
		Style: root,
		Children: []ranch.Element{
			ranch.Text{
				Style: ranch.TextStyle{Bold: true, Color: colors.Accent},
				Child: "theme-kit",
			},
			ranch.Text{
				Style: ranch.TextStyle{Color: colors.Muted},
				Child: fmt.Sprintf("%s (%d/%d) · %s %s",
					theme.Name(), index+1, len(app.names),
					uikit.UseTransition(), uikit.UseNavigationDuration().Round(time.Millisecond)),
			},
			scroll,
			components.Hints{
				Style: colors.StreamStyle(),
				Items: []components.KeyHint{
					{Key: "space", Label: "theme"},
					{Key: "q", Label: "quit"},
				},
			},
		},
	}
}

// newApp builds the app and the MaterialKit provider around it. The provider
// carries every built-in theme plus the custom daylight schema.
func newApp() (ranch.Component, *App, error) {
	app := &App{store: ranch.NewStore(0)}
	list := append(themes.All(), daylight.Theme())
	provider, err := uikit.MaterialKit(app, uikit.Options{
		Themes:               list,
		DefaultTheme:         "default",
		NavigationTransition: uikit.TransitionCupertino,
		NavigationDuration:   250 * time.Millisecond,
	})
	if err != nil {
		return nil, nil, err
	}
	app.names = themeNames(provider)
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
		fmt.Fprintln(os.Stderr, "theme-kit:", err)
		os.Exit(1)
	}
	app.inline = *inline

	render, err := ranch.New(ranch.Options{
		ScreenMode:   mode,
		MaxFPS:       30,
		DisableMouse: *inline,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "theme-kit:", err)
		os.Exit(1)
	}
	defer render.Close()

	if err := render.Render(provider); err != nil {
		fmt.Fprintln(os.Stderr, "theme-kit:", err)
		os.Exit(1)
	}
}

// themeNames lists the theme names the provider knows, in order.
func themeNames(provider *uikit.Provider) []string {
	list := provider.Themes()
	names := make([]string, len(list))
	for i, theme := range list {
		names[i] = theme.Name()
	}
	return names
}

// hexString formats a color as #RRGGBB, or "default" without RGB channels.
func hexString(color ranch.Color) string {
	r, g, b, ok := color.RGB()
	if !ok {
		return "default"
	}
	return fmt.Sprintf("#%02X%02X%02X", r, g, b)
}
