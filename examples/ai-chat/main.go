// Command ai-chat shows a polished agent chat transcript pushed one message at
// a time: the user question, an assistant thinking row, tool calls that spin
// while running and settle when done, and finally a streaming answer. Each row
// tracks its own elapsed time, and the transcript replays when it finishes.
//
// A timeline worker advances the transcript clock store once per frame while
// the transcript runs and stops once the answer settles, so the engine redraws
// the growing view and then goes idle. Each streaming row streams from its own
// start time, so a row that appears late in the transcript animates from its
// first rune.
//
// The app is wrapped in MaterialKit: colors come from the active theme, space
// cycles themes, and r replays the transcript.
//
// Press space to cycle themes, r to replay, and q or Esc to quit. Pass -inline
// to draw inline instead of on the alternate screen.
package main

import (
	"context"
	"flag"
	"fmt"
	"math"
	"os"
	"strings"
	"time"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch-ui-kit"
	"github.com/bluespada/ranch-ui-kit/components"
	"github.com/bluespada/ranch-ui-kit/themes"
)

const (
	frameTick   = 33 * time.Millisecond
	frameTickMs = int(frameTick / time.Millisecond)
	answerRate  = 120 // runes per second for the streaming answer
	thinkRate   = 240 // runes per second for the thinking row

	// Timeline thresholds in ticks of frameTick.
	tickUser       = 3
	tickThinking   = 21
	tickReadStart  = 45
	tickReadDone   = 63
	tickGrepStart  = 72
	tickGrepDone   = 87
	tickShellStart = 93
	tickShellDone  = 120
	tickAnswer     = 126
)

// Ticks where each streaming row finishes settling. After the answer settles the
// transcript is complete: the timeline stops and every animation draws its
// Finished state, so the frame clock goes idle.
var (
	tickThinkingDone = tickThinking + streamTicks(len([]rune(thinkingText)), thinkRate)
	tickAnswerDone   = tickAnswer + streamTicks(len([]rune(answerText)), answerRate)
	tickEnd          = tickAnswerDone
)

// streamTicks reports how many frames a Text stream of runes runes at rate
// runes per second takes, including its settle window.
func streamTicks(runes, rate int) int {
	totalMs := (float64(runes) + float64(components.DefaultWindow)) * 1000 / float64(rate)
	return int(math.Ceil(totalMs/float64(frameTickMs))) + 1
}

const (
	userQuestion = "Can you inspect the theme-kit example and explain how its " +
		"themes resolve?"
	thinkingText = "Planning: read the theme-kit example, check how daylight " +
		"resolves its ramps, then summarize."
	answerText = "I inspected examples/theme-kit/main.go. daylight resolves its " +
		"ramp references at startup, blends alpha onto the background, and " +
		"UseColors hands the palette to every component. The provider " +
		"re-renders only components that read the active theme."
)

// toolSpec describes one tool call row: the command, its result, and the ticks
// it starts and finishes on.
type toolSpec struct {
	name, args, result string
	start, done        int
}

var toolCalls = []toolSpec{
	{"read_file", "examples/theme-kit/main.go", "120 lines, 4.8 KB", tickReadStart, tickReadDone},
	{"grep", "UseTheme in examples/", "3 matches", tickGrepStart, tickGrepDone},
	{"shell", "go test ./...", "ok 6 packages", tickShellStart, tickShellDone},
}

// spinnerGlyphs are the frames of the running-tool spinner.
var spinnerGlyphs = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// statusWidth is the fixed width of the tool status suffix: the spinner, a
// gap, and "running".
const statusWidth = 9

// Gutter glyphs. Plain narrow marks render one cell in almost every terminal
// font; star and gear symbols can render double width and break the gutter
// column, so they stay out.
const (
	gutterUser      = "›"
	gutterAssistant = "•"
	gutterTool      = "•"
)

// App is the application component. The transcript clock lives in a store the
// timeline worker advances, so the engine redraws the transcript while it runs
// and goes idle once the answer settles.
type App struct {
	theme *ranch.Store[int]
	// run bumps when r replays the transcript, so the frame rebuilds with the
	// new start time.
	run    *ranch.Store[int]
	follow *components.Follower
	start  *ranch.Store[time.Time]
	// ms is the transcript clock the view reads. The timeline worker advances
	// it while the transcript runs so the engine redraws each frame.
	ms       *ranch.Store[int]
	ctx      context.Context
	cancel   context.CancelFunc
	timeline context.CancelFunc
	names    []string
	inline   bool
}

// OnMount starts the transcript when the application mounts.
func (app *App) OnMount() {
	app.ctx, app.cancel = context.WithCancel(context.Background())
	app.start.Set(time.Now())
	app.startTimeline()
}

// OnUnmount stops the timeline worker and cancels the worker context.
func (app *App) OnUnmount() {
	app.stopTimeline()
	if app.cancel != nil {
		app.cancel()
		app.cancel = nil
	}
}

// startTimeline runs the transcript on a worker that advances the clock store
// the view reads. It writes the store once per frame and stops when the
// transcript finishes, so the loop goes idle once the answer settles.
func (app *App) startTimeline() {
	app.stopTimeline()
	root := app.ctx
	if root == nil {
		root = context.Background()
	}
	ctx, cancel := context.WithCancel(root)
	app.timeline = cancel
	app.ms.Set(0)
	ranch.Go(func() {
		ticker := time.NewTicker(frameTick)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				ms := int(time.Since(app.start.Get()) / time.Millisecond)
				app.ms.Set(ms)
				if ms >= tickEnd*frameTickMs {
					return
				}
			}
		}
	})
}

// stopTimeline cancels the timeline worker if it is running.
func (app *App) stopTimeline() {
	if app.timeline != nil {
		app.timeline()
		app.timeline = nil
	}
}

// OnKey implements ranch.KeyHandler.
func (app *App) OnKey(key ranch.Key) bool {
	if key.Mods != 0 || key.Kind == ranch.KeyRelease {
		return false
	}
	switch key.Code {
	case ranch.KeySpace:
		app.theme.Update(func(index *int) { *index = (*index + 1) % len(app.names) })
		uikit.SetTheme(app.names[app.theme.Get()])
	case ranch.KeyR:
		app.start.Set(time.Now())
		app.follow.Pin()
		app.run.Update(func(run *int) { *run++ })
		app.startTimeline()
	case ranch.KeyQ, ranch.KeyEsc:
		ranch.Quit()
	default:
		return false
	}
	return true
}

// Render implements ranch.Component.
func (app *App) Render() ranch.Element {
	themeIndex := ranch.Use(app.theme, func(index *int) int { return *index })
	_ = ranch.Use(app.run, func(run *int) int { return *run })
	theme := uikit.UseTheme()
	colors := uikit.UseColors()
	transition := uikit.UseTransition()
	stream := colors.StreamStyle()
	themeName := theme.Name()
	size := ranch.TerminalSize()
	tMs := ranch.Use(app.ms, func(ms *int) int { return *ms })
	tick := min(tMs/frameTickMs, tickEnd)
	return app.transcript(themeName, colors, stream, themeIndex, transition, tick, tMs, size)
}

// transcript builds the transcript at tick, with tMs milliseconds since the
// transcript started.
func (app *App) transcript(themeName string, colors uikit.Colors, stream components.TextStyle, themeIndex int, transition uikit.Transition, tick, tMs int, size ranch.Size) ranch.Element {
	rows := make([]ranch.Element, 0, len(toolCalls)+5)
	rows = append(rows, app.header(colors, themeName, themeIndex, transition, tick))
	if tick >= tickUser {
		rows = append(rows, userMessage(colors, stream, tick >= tickThinking))
	}
	if tick >= tickThinking {
		rows = append(rows, thinkingMessage(colors, stream, rowMs(tMs, tickThinking), tick))
	}
	for _, spec := range toolCalls {
		if tick >= spec.start {
			rows = append(rows, toolMessage(colors, spec, tick, stream))
		}
	}
	if tick >= tickAnswer {
		rows = append(rows, answerMessage(colors, stream, rowMs(tMs, tickAnswer), tick))
	}
	root := ranch.BoxStyle{
		Flex:    ranch.StyleFlexCol,
		Gap:     1,
		Padding: ranch.Padding{Top: 1, Bottom: 1, Left: 2, Right: 2},
	}
	// The alternate screen fills the terminal so the transcript clips inside a
	// bounded viewport. Inline drawing leaves the height to the content.
	if !app.inline {
		root.Height = size.Height
	}
	hints := components.Hints{
		Style: stream,
		Items: []components.KeyHint{
			{Key: "space", Label: "theme"},
			{Key: "r", Label: "replay"},
			{Key: "q", Label: "quit"},
		},
	}
	content := ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol, Gap: 1},
		Children: rows,
	}
	constraints := ranch.Constraints{MaxWidth: max(size.Width-4, 1)}
	contentHeight := content.Measure(constraints).Height
	hintsHeight := hints.Measure(constraints).Height
	// The transcript shows what the root leaves after its vertical padding, the
	// gap, and the hints row. Inline drawing paints the whole transcript.
	viewport := max(size.Height-3-hintsHeight, 0)
	if app.inline {
		viewport = contentHeight
	}
	app.follow.Follow(contentHeight, viewport)
	scroll := ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexCol, Grow: 1, Shrink: 1},
		Children: []ranch.Element{
			ranch.ScrollView{
				Offset: app.follow.Offset,
				Child:  content,
			},
		},
	}
	return ranch.Box{
		Style:    root,
		Children: []ranch.Element{scroll, hints},
	}
}

// rowMs reports how many milliseconds a row that starts at startTick has been
// streaming at timeline time tMs.
func rowMs(tMs, startTick int) int {
	return max(tMs-startTick*frameTickMs, 0)
}

// header draws the title on the left and the active theme and playhead on the
// right.
func (app *App) header(colors uikit.Colors, themeName string, themeIndex int, transition uikit.Transition, tick int) ranch.Element {
	label := fmt.Sprintf("%s (%d/%d) · %s", themeName, themeIndex+1, len(app.names), transition)
	label = fmt.Sprintf("%s · %s", label, playhead(tick))
	return ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexCol, Gap: 1},
		Children: []ranch.Element{
			ranch.Box{
				Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Justify: ranch.JustifySpaceBetween},
				Children: []ranch.Element{
					ranch.Box{
						Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1},
						Children: []ranch.Element{
							ranch.Text{
								Style: ranch.TextStyle{Bold: true, Color: colors.Accent},
								Child: "ai-chat",
							},
							ranch.Text{
								Style: ranch.TextStyle{Color: colors.Muted},
								Child: "agent transcript",
							},
						},
					},
					ranch.Text{
						Style: ranch.TextStyle{Color: colors.Muted},
						Child: label,
					},
				},
			},
			ranch.Separator{Color: colors.Surface},
		},
	}
}

// userMessage draws the user's question with a live pulsating prefix that
// settles once the assistant starts.
func userMessage(colors uikit.Colors, stream components.TextStyle, finished bool) ranch.Element {
	return components.MessageContent{
		PrefixStyle: components.PrefixPulsating,
		Prefix:      components.Gutter{Glyph: gutterUser, Color: colors.Accent},
		Content: ranch.Box{
			Style: ranch.BoxStyle{
				Flex:       ranch.StyleFlexRow,
				Background: colors.Surface,
				Padding:    ranch.Padding{Left: 1, Right: 1},
			},
			Children: []ranch.Element{
				ranch.Text{Style: ranch.TextStyle{Color: colors.Foreground, Bold: true}, Child: userQuestion},
			},
		},
		Style:    stream,
		Finished: finished,
	}
}

// thinkingMessage glitch-streams the assistant's plan from the row's own start
// time while its prefix pulses, then settles to still text and a still prefix.
func thinkingMessage(colors uikit.Colors, stream components.TextStyle, rowTMs, tick int) ranch.Element {
	settled := tick >= tickThinkingDone
	content := components.Text{
		Content:  thinkingText,
		Style:    thinkingStream(stream, colors),
		Effect:   components.Glitch,
		Finished: settled,
	}.Frame(rowTMs, thinkRate)
	return components.MessageContent{
		PrefixStyle: components.PrefixPulsating,
		Prefix:      components.Gutter{Glyph: gutterAssistant, Color: colors.Accent},
		Content:     content,
		Style:       stream,
		Finished:    settled,
	}
}

// thinkingStream returns stream with the muted foreground so the assistant's
// plan reads as secondary text next to the answer.
func thinkingStream(stream components.TextStyle, colors uikit.Colors) components.TextStyle {
	stream.Foreground = colors.Muted
	return stream
}

// answerMessage streams the final answer with the opacity effect from the
// row's own start time while its prefix shimmers, then settles when the stream
// completes.
func answerMessage(colors uikit.Colors, stream components.TextStyle, rowTMs, tick int) ranch.Element {
	settled := tick >= tickAnswerDone
	content := components.Text{
		Content:  answerText,
		Style:    stream,
		Effect:   components.Opacity,
		Finished: settled,
	}.Frame(rowTMs, answerRate)
	return components.MessageContent{
		PrefixStyle: components.PrefixShimmerWave,
		Prefix:      components.Gutter{Glyph: gutterAssistant, Color: colors.Accent},
		Content:     content,
		Style:       stream,
		Finished:    settled,
	}
}

// toolElapsed reports how long a tool call has run, frozen at its finish tick so
// the label stops when the call completes. The millisecond keeps the label
// shown on the start frame, so the column does not pop in a tick later.
func toolElapsed(spec toolSpec, tick int) time.Duration {
	at := min(tick, spec.done)
	return time.Duration(at-spec.start)*frameTick + time.Millisecond
}

// toolMessage draws one tool call row: a gutter prefix, the command and once
// done its result, a spinner or done suffix, and the tool's elapsed time.
func toolMessage(colors uikit.Colors, spec toolSpec, tick int, stream components.TextStyle) ranch.Element {
	done := tick >= spec.done
	lines := []ranch.Element{
		ranch.Box{
			Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1},
			Children: []ranch.Element{
				ranch.Text{Style: ranch.TextStyle{Color: colors.Accent, Bold: true}, Child: spec.name},
				ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: spec.args},
			},
		},
	}
	var suffix ranch.Element
	if done {
		lines = append(lines, ranch.Text{
			Style: ranch.TextStyle{Color: colors.Muted, Dim: true},
			Child: "→ " + spec.result,
		})
		// done is padded to statusWidth so the status column matches the
		// running spinner row and the elapsed column stays aligned.
		suffix = ranch.Text{Style: ranch.TextStyle{Color: colors.GlitchB}, Child: fmt.Sprintf("%-*s", statusWidth, "✓ done")}
	} else {
		suffix = ranch.Box{
			Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1},
			Children: []ranch.Element{
				spinner(colors),
				ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: "running"},
			},
		}
	}
	return components.MessageContent{
		PrefixStyle: components.PrefixColorMorph,
		Prefix:      components.Gutter{Glyph: gutterTool, Color: colors.Accent},
		Content: ranch.Box{
			Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol},
			Children: lines,
		},
		Suffix:   suffix,
		Elapsed:  toolElapsed(spec, tick),
		Style:    stream,
		Finished: done,
	}
}

// spinner returns a braille spinner on the frame clock.
func spinner(colors uikit.Colors) ranch.Element {
	children := make([]ranch.Element, len(spinnerGlyphs))
	for i, glyph := range spinnerGlyphs {
		children[i] = ranch.Text{Style: ranch.TextStyle{Color: colors.Accent}, Child: glyph}
	}
	return ranch.Animate{
		Children:   children,
		DurationMs: 800,
		Transition: ranch.TransitionTween,
		Ease:       ranch.EaseLinear,
	}
}

// playhead formats the transcript position as a short progress bar.
func playhead(tick int) string {
	const width = 12
	filled := tick * width / tickEnd
	if filled > width {
		filled = width
	}
	return "[" + strings.Repeat("━", filled) + strings.Repeat("─", width-filled) + "]"
}

// newApp builds the app and the MaterialKit provider around it.
func newApp() (ranch.Component, *App, error) {
	app := &App{theme: ranch.NewStore(0), run: ranch.NewStore(0), follow: components.NewFollower(ranch.NewStore(0)), start: ranch.NewStore(time.Now()), ms: ranch.NewStore(0)}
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
	for i, theme := range list {
		app.names[i] = theme.Name()
	}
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
		fmt.Fprintln(os.Stderr, "ai-chat:", err)
		os.Exit(1)
	}
	app.inline = *inline

	render, err := ranch.New(ranch.Options{
		ScreenMode:   mode,
		MaxFPS:       30,
		DisableMouse: *inline,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "ai-chat:", err)
		os.Exit(1)
	}
	defer render.Close()

	if err := render.Render(provider); err != nil {
		fmt.Fprintln(os.Stderr, "ai-chat:", err)
		os.Exit(1)
	}
}
