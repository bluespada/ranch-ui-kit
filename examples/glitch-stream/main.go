// Command glitch-stream streams lorem ipsum text into the terminal with a
// per-rune glitch, built on components.Text with the Glitch effect. Each rune
// arrives as scrambled Unicode noise in glitch colors and settles into the real
// character; the text is clean once the stream finishes.
//
// Press space to cycle the stream speed through the configured rates, and q or
// Esc to quit. Pass -inline to draw inline instead of on the alternate screen.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch-ui-kit/components"
)

const lorem = "Lorem ipsum dolor sit amet, consectetur adipiscing elit, sed do " +
	"eiusmod tempor incididunt ut labore et dolore magna aliqua. Ut enim ad " +
	"minim veniam, quis nostrud exercitation ullamco laboris nisi ut aliquip " +
	"ex ea commodo consequat. Duis aute irure dolor in reprehenderit in " +
	"voluptate velit esse cillum dolore eu fugiat nulla pariatur."

// App is the application component.
type App struct {
	store  *ranch.Store[int]
	text   components.Text
	inline bool
}

// NewApp returns the application at the slowest speed.
func NewApp() *App {
	return &App{
		store: ranch.NewStore(0),
		text: components.Text{
			Content:  lorem,
			Style:    components.DefaultTextStyle(),
			Effect:   components.Glitch,
			Progress: true,
		},
	}
}

// OnKey implements ranch.KeyHandler.
func (app *App) OnKey(key ranch.Key) bool {
	if key.Mods != 0 || key.Kind == ranch.KeyRelease {
		return false
	}
	switch key.Code {
	case ranch.KeySpace:
		app.store.Update(func(index *int) { *index = (*index + 1) % app.text.SpeedCount() })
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
	size := ranch.TerminalSize()
	root := ranch.BoxStyle{
		Flex:    ranch.StyleFlexCol,
		Gap:     1,
		Padding: ranch.Padding{Top: 1, Bottom: 1, Left: 2, Right: 2},
	}
	if !app.inline {
		root.Height = size.Height
	}
	scroll := ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexCol, Grow: 1, Shrink: 1},
		Children: []ranch.Element{
			ranch.ScrollView{Child: app.text.Animate(index)},
		},
	}
	return ranch.Box{
		Style: root,
		Children: []ranch.Element{
			ranch.Text{
				Style: ranch.TextStyle{Bold: true, Color: ranch.ColorBrightCyan},
				Child: "glitch-stream",
			},
			scroll,
			ranch.Text{
				Style: ranch.TextStyle{Dim: true},
				Child: "space speed · q quits",
			},
		},
	}
}

func main() {
	inline := flag.Bool("inline", false, "draw inline instead of on the alternate screen")
	flag.Parse()
	mode := ranch.AltRenderer
	if *inline {
		mode = ranch.InlineRenderer
	}
	render, err := ranch.New(ranch.Options{
		ScreenMode:   mode,
		MaxFPS:       30,
		DisableMouse: *inline,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "glitch-stream:", err)
		os.Exit(1)
	}
	defer render.Close()

	app := NewApp()
	app.inline = *inline
	if err := render.Render(app); err != nil {
		fmt.Fprintln(os.Stderr, "glitch-stream:", err)
		os.Exit(1)
	}
}
