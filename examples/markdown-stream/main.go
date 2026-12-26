// Command markdown-stream streams a markdown document into the terminal with
// the kit's Markdown component: headings, lists, a quote, a table, LaTeX math,
// a mermaid diagram, and a syntax highlighted code fence render with the
// active theme's markdown and syntax colors while the newest text runes fade
// in or glitch. Tables and diagrams are fixed structure and draw without the
// effect.
//
// The stream runs on ranch's frame clock through components.Tick, so the
// application starts no timer: the engine draws frames while the stream runs
// and goes idle once the document settles. Press space to cycle the stream
// speed, tab to cycle the animation style, t to cycle the theme, r to restart
// the stream, and q or Esc to quit. The stream holds the finished document
// until r restarts it. Pass -inline to draw inline instead of on the alternate
// screen.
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

const document = `# ranch-ui-kit markdown

A **streaming** markdown renderer built on *goldmark* and ` + "`chroma`" + `.

## Features

- Headings, lists, and task boxes
- [Links](https://github.com/bluespada/ranch-ui-kit) as OSC 8 hyperlinks
- Tables and quoted text

> Markdown is rendered once at the layout width and streamed rune by rune.

- [x] syntax highlighting
- [ ] mermaid diagrams

| token | color |
|-------|-------|
| keyword | accent |
| string | cyan |

## Math

Inline math $E = mc^2$ and $a^2 + b^2 = c^2$.

$$
\int_0^1 x^2 \, dx = \frac{1}{3}
$$

## Diagram

` + "```mermaid\nflowchart LR\n    A[Input] --> B[Parse] --> C[Render]\n```" + `

## Code

` + "```go\nfunc main() {\n\tfmt.Println(\"hello\")\n}\n```" + `

` + "```js\nfunction greet(name) {\n  const message = `hello ${name}`\n  console.log(message)\n}\n```" + `

` + "```python\ndef fib(n: int) -> int:\n    a, b = 0, 1\n    for _ in range(n):\n        a, b = b, a + b\n    return a\n```" + `

` + "```c\n#include <stdio.h>\n\nint main(void) {\n    for (int i = 0; i < 3; i++) {\n        printf(\"%d\\n\", i);\n    }\n    return 0;\n}\n```" + `
`

// speeds are the stream rates in runes per second the space key cycles.
var speeds = []int{45, 450, 1500}

// effects are the animation styles the tab key cycles.
var effects = []components.Effect{components.Opacity, components.Glitch}

// App is the application component. The stream runs on ranch's frame clock
// through components.Tick, so the app owns no ticker: the engine draws frames
// while the tick is active and goes idle when the document settles.
type App struct {
	speed  *ranch.Store[int]
	effect *ranch.Store[int]
	theme  *ranch.Store[int]
	// run bumps when r restarts the stream, so the frame rebuilds with the new
	// start time.
	run    *ranch.Store[int]
	scroll *ranch.Store[int]
	start  *ranch.Store[time.Time]
	names  []string
	doc    components.Markdown
	inline bool
}

// NewApp returns the application at the slowest speed with the opacity
// animation.
func NewApp() *App {
	app := &App{
		speed:  ranch.NewStore(0),
		effect: ranch.NewStore(0),
		theme:  ranch.NewStore(0),
		run:    ranch.NewStore(0),
		scroll: ranch.NewStore(0),
		start:  ranch.NewStore(time.Now()),
	}
	app.doc.Content = document
	return app
}

// OnMount starts the stream when the application mounts.
func (app *App) OnMount() { app.start.Set(time.Now()) }

// OnKey implements ranch.KeyHandler.
func (app *App) OnKey(key ranch.Key) bool {
	if key.Mods != 0 || key.Kind == ranch.KeyRelease {
		return false
	}
	switch key.Code {
	case ranch.KeySpace:
		app.speed.Update(func(index *int) { *index = (*index + 1) % len(speeds) })
	case ranch.KeyTab:
		app.effect.Update(func(index *int) { *index = (*index + 1) % len(effects) })
	case 't':
		app.theme.Update(func(index *int) { *index = (*index + 1) % len(app.names) })
		uikit.SetTheme(app.names[app.theme.Get()])
	case 'r':
		app.start.Set(time.Now())
		app.scroll.Set(0)
		app.run.Update(func(run *int) { *run++ })
	case ranch.KeyQ, ranch.KeyEsc:
		ranch.Quit()
	default:
		return false
	}
	return true
}

// Render implements ranch.Component.
func (app *App) Render() ranch.Element {
	index := ranch.Use(app.speed, func(index *int) int { return *index })
	effectIndex := ranch.Use(app.effect, func(index *int) int { return *index })
	themeIndex := ranch.Use(app.theme, func(index *int) int { return *index })
	_ = ranch.Use(app.run, func(run *int) int { return *run })
	colors := uikit.UseColors()
	theme := uikit.UseTheme()
	md := &app.doc
	md.Style = colors.MarkdownStyle()
	md.Effect = effects[effectIndex]
	speed := speeds[index]
	// The frame is parsed into elements at the width they are laid out in: the
	// terminal minus the column padding (left 2 + right 2).
	width := max(ranch.TerminalSize().Width-4, 1)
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
			ranch.ScrollView{
				Offset: app.scroll,
				Child: &components.Tick{
					Start:   app.start.Get(),
					UntilMs: md.StreamMs(speed),
					Build:   func(tMs int) ranch.Element { return md.Frame(width, tMs, speed) },
				},
			},
		},
	}
	return ranch.Box{
		Style: root,
		Children: []ranch.Element{
			ranch.Box{
				Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Justify: ranch.JustifySpaceBetween},
				Children: []ranch.Element{
					ranch.Text{Style: ranch.TextStyle{Bold: true, Color: colors.Accent}, Child: "markdown-stream"},
					ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: fmt.Sprintf("%s (%d/%d) · %d t/s · %s", theme.Name(), themeIndex+1, len(app.names), speed, md.Effect)},
				},
			},
			scroll,
			components.Hints{
				Style: colors.StreamStyle(),
				Items: []components.KeyHint{
					{Key: "space", Label: "speed"},
					{Key: "tab", Label: "animation"},
					{Key: "t", Label: "theme"},
					{Key: "r", Label: "restart"},
					{Key: "q", Label: "quit"},
				},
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
	app := NewApp()
	app.inline = *inline
	provider, err := uikit.MaterialKit(app, uikit.Options{
		Themes:       themes.All(),
		DefaultTheme: "default",
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "markdown-stream:", err)
		os.Exit(1)
	}
	names := provider.Themes()
	app.names = make([]string, len(names))
	for i, theme := range names {
		app.names[i] = theme.Name()
	}

	render, err := ranch.New(ranch.Options{
		ScreenMode:   mode,
		MaxFPS:       30,
		DisableMouse: *inline,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "markdown-stream:", err)
		os.Exit(1)
	}
	defer render.Close()

	if err := render.Render(provider); err != nil {
		fmt.Fprintln(os.Stderr, "markdown-stream:", err)
		os.Exit(1)
	}
}
