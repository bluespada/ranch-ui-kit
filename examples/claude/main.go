// Command claude recreates the Claude Code terminal interface with ranch and
// ranch-ui-kit: the block logo header, the update notice, the transcript of
// prompts, thinking, shell commands, and streamed markdown answers, the rule
// bordered prompt box, and the permission-mode footer.
//
// Type a prompt and press Enter to start the scripted turn; Shift+Enter,
// Ctrl+J, or Alt+Enter adds a line break to a multiline prompt. Shift+Tab
// cycles the permission mode shown in the footer, Esc interrupts a running
// turn, Ctrl+T cycles themes, type / for the slash-command list, and Ctrl+C
// quits. Pass -inline to draw inline instead of on the alternate screen.
package main

import (
	"context"
	"errors"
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
	claudeVersion = "v2.1.353"
	modelLine     = "Opus 5.5 with medium effort · Claude Ultra"
	noticeLine    = "Updated: 31 features, 202 fixes, 70 other changes"

	// frameMs is the scripted timeline frame duration.
	frameMs = 33

	// Timeline thresholds in frames from the prompt submit.
	tickToolStart = 96
	tickToolDone  = 160
	tickAnswer    = tickToolDone

	// answerRate is the streaming answer speed in runes per second.
	answerRate = 120

	// composerMaxLines bounds the visible rows of the multiline composer.
	composerMaxLines = 6

	// slashNameWidth aligns the slash-command descriptions.
	slashNameWidth = 14

	commandLine = "ping google.com -c 20"
	commandOut  = "PING google.com (142.250.72.14) 56(84) bytes of data."

	answerText = "All 20 pings got through, with 0% packet loss and 19027 ms total.\n\n" +
		"- Latency ranged from 29.5 ms (lowest) to 200 ms (highest), averaging 92.99 ms with 52.27 ms of jitter\n" +
		"- `google.com` resolved to `forcesafesearch.google.com` (216.239.38.120), which suggests your DNS is set to a filtering resolver (SafeSearch / family-safety style)\n" +
		"- The round-trip times are unusually spiky — anything from 30 ms to 200 ms with no clear pattern, which points to a busy network or Wi-Fi rather than a steady connection"
)

// answerMs is how long the markdown answer takes to stream at answerRate.
var answerMs = (&components.Markdown{Content: answerText}).StreamMs(answerRate)

// tickEnd is the frame the answer stream settles on.
var tickEnd = tickAnswer + (answerMs+frameMs-1)/frameMs + 1

// claudeSpinnerGlyphs are the frames of the Claude Code status spinner.
var claudeSpinnerGlyphs = [...]string{"·", "✢", "✳", "✶", "✻", "✽"}

// permissionMode is one mode of the footer's permission indicator.
type permissionMode struct {
	icon  string
	label string
}

// permissionModes are the modes Shift+Tab cycles, starting with the bypass
// mode shown in the Claude Code session this example follows.
var permissionModes = [...]permissionMode{
	{"⏵⏵", "bypass permissions on"},
	{"⏵⏵", "accept edits on"},
	{"⏸", "plan mode on"},
	{"  ", "default mode"},
}

// slashCommand is one entry of the slash-command menu.
type slashCommand struct {
	Name        string
	Description string
}

// slashCommands are the commands the composer menu offers.
var slashCommands = [...]slashCommand{
	{"/help", "show help and available commands"},
	{"/status", "show current session configuration"},
	{"/model", "show the current model"},
	{"/permissions", "show the current permission mode"},
	{"/theme", "cycle the active theme"},
	{"/clear", "clear the conversation"},
	{"/quit", "quit Claude Code"},
}

// phase is where a turn is on its scripted timeline.
type phase uint8

const (
	phaseInfo phase = iota
	phaseWorking
	phaseTool
	phaseAnswer
	phaseDone
	phaseInterrupted
)

// turn is one prompt and the scripted response drawn under it. StartMs is the
// application clock time the prompt was submitted; Info marks a slash-command
// reply; Interrupted marks a turn stopped with Esc.
type turn struct {
	Prompt      string
	StartMs     int
	Info        bool
	Interrupted bool
	Note        string
}

// phaseAt reports the phase of the turn at tick frames since submit.
func (t turn) phaseAt(tick int) phase {
	if t.Info {
		return phaseInfo
	}
	if t.Interrupted {
		return phaseInterrupted
	}
	switch {
	case tick < tickToolStart:
		return phaseWorking
	case tick < tickToolDone:
		return phaseTool
	case tick < tickEnd:
		return phaseAnswer
	default:
		return phaseDone
	}
}

// tickAt reports the turn's timeline frame at application time tMs.
func (t turn) tickAt(tMs int) int {
	return min(max(tMs-t.StartMs, 0)/frameMs, tickEnd)
}

// busyAt reports whether the turn is still running at application time tMs.
func (t turn) busyAt(tMs int) bool {
	if t.Info || t.Interrupted {
		return false
	}
	return tMs-t.StartMs < tickEnd*frameMs
}

// state is the application store: the transcript, the composer draft and its
// caret, and the permission mode index.
type state struct {
	Turns      []turn
	Draft      string
	Cursor     ranch.InputCursor
	Permission int
}

// App is the application component. MaterialKit wraps it and fills in the theme
// names once the provider exists.
type App struct {
	store  *ranch.Store[state]
	theme  *ranch.Store[int]
	follow *components.Follower
	names  []string
	dir    string
	start  *ranch.Store[time.Time]
	// ms is the scripted timeline clock the view reads. The timeline worker
	// advances it while a turn runs so the engine redraws the growing view.
	ms       *ranch.Store[int]
	ctx      context.Context
	cancel   context.CancelFunc
	timeline context.CancelFunc
	// answer is the one markdown renderer of the assistant answer: it keeps
	// the parsed document across frames and resizes, so a resize re-renders
	// instead of dropping the rendered text.
	answer *components.Markdown
	// inline reports inline drawing. The root then leaves the height to the
	// content, so an inline frame reserves no rows.
	inline bool
}

// OnMount starts the application clock and the worker context when the app mounts.
func (app *App) OnMount() {
	app.ctx, app.cancel = context.WithCancel(context.Background())
	app.start.Set(time.Now())
}

// OnUnmount stops the timeline worker and cancels the worker context.
func (app *App) OnUnmount() {
	app.stopTimeline()
	if app.cancel != nil {
		app.cancel()
		app.cancel = nil
	}
}

// startTimeline runs the scripted turn on a worker that advances the clock
// store the view reads. It writes the store once per frame while a turn runs
// and stops when the turn settles, so the loop goes idle after the turn.
func (app *App) startTimeline() {
	app.stopTimeline()
	root := app.ctx
	if root == nil {
		root = context.Background()
	}
	ctx, cancel := context.WithCancel(root)
	app.timeline = cancel
	app.ms.Set(app.nowMs())
	ranch.Go(func() {
		ticker := time.NewTicker(frameMs * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				ms := app.nowMs()
				app.ms.Set(ms)
				if !app.busyAt(ms) {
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

// busyAt reports whether the newest turn still runs at application time ms.
func (app *App) busyAt(ms int) bool {
	turns := app.store.Get().Turns
	if len(turns) == 0 {
		return false
	}
	return turns[len(turns)-1].busyAt(ms)
}

// nowMs reports the application clock in milliseconds.
func (app *App) nowMs() int {
	start := app.start.Get()
	if start.IsZero() {
		return 0
	}
	ms := int(time.Since(start) / time.Millisecond)
	if ms < 0 {
		return 0
	}
	return ms
}

// OnKey implements ranch.KeyHandler: Enter submits the draft, Esc interrupts a
// running turn, Shift+Tab cycles permission modes, and Ctrl+T cycles themes.
// Alt+Enter, Ctrl+Enter, and Ctrl+J insert a newline; the focused multiline
// input handles typing and Shift+Enter itself before keys reach this handler.
func (app *App) OnKey(key ranch.Key) bool {
	if key.Kind == ranch.KeyRelease {
		return false
	}
	if key.Code == ranch.KeyTab && key.Mods.Contains(ranch.ModShift) {
		app.cyclePermission()
		return true
	}
	if escKey(key) {
		return app.interrupt()
	}
	if key.Code == ranch.KeyEnter && key.Mods.Contains(ranch.ModAlt) {
		app.insertNewline()
		return true
	}
	if key.Mods.Contains(ranch.ModCtrl) {
		switch key.Code {
		case ranch.KeyT:
			app.cycleTheme()
			return true
		case ranch.KeyJ, ranch.KeyEnter:
			app.insertNewline()
			return true
		}
		return false
	}
	if key.Mods != 0 {
		return false
	}
	if key.Code == ranch.KeyEnter {
		return app.submit()
	}
	return false
}

// insertNewline inserts a line break at the composer caret.
func (app *App) insertNewline() {
	app.store.Update(func(s *state) {
		lines := strings.Split(s.Draft, "\n")
		y := min(max(s.Cursor.Y, 0), len(lines)-1)
		offset := 0
		for i := 0; i < y; i++ {
			offset += len([]rune(lines[i])) + 1
		}
		offset += min(max(s.Cursor.X, 0), len([]rune(lines[y])))
		runes := []rune(s.Draft)
		runes = append(runes[:offset], append([]rune{'\n'}, runes[offset:]...)...)
		s.Draft = string(runes)
		s.Cursor = ranch.InputCursor{X: 0, Y: y + 1}
	})
}

// errNotCursorKey lets a key pass through the multiline input's cursor handler
// to the input's own editing and navigation handling.
var errNotCursorKey = errors.New("not a cursor key")

// composerCursorHandler makes Enter submit and Shift+Tab cycle the permission
// mode while the composer is focused. Every other key falls through to the
// built-in handling.
func (app *App) composerCursorHandler() ranch.InputCursorHandler {
	return func(key ranch.Key, x, y int) (int, int, error) {
		if key.Kind == ranch.KeyRelease {
			return 0, 0, errNotCursorKey
		}
		if key.Code == ranch.KeyTab && key.Mods.Contains(ranch.ModShift) {
			app.cyclePermission()
			return x, y, nil
		}
		if key.Code == ranch.KeyEnter && key.Mods == 0 {
			app.submit()
			return x, y, nil
		}
		return 0, 0, errNotCursorKey
	}
}

// escKey reports whether key is Esc. A terminal can report a lone Esc as
// Alt+Esc, and the rentest harness encodes it that way, so Alt does not
// disqualify it.
func escKey(key ranch.Key) bool {
	return key.Code == ranch.KeyEsc && (key.Mods == 0 || key.Mods == ranch.ModAlt)
}

// submit sends the composer draft as a prompt or runs it as a slash command.
// While a turn streams the draft stays in the composer and Enter does nothing.
func (app *App) submit() bool {
	if app.busy() {
		return false
	}
	draft := strings.TrimSpace(app.store.Get().Draft)
	if draft == "" {
		return false
	}
	if app.runCommand(draft) {
		return true
	}
	now := app.nowMs()
	app.store.Update(func(s *state) {
		s.Turns = append(s.Turns, turn{Prompt: draft, StartMs: now})
		s.Draft = ""
		s.Cursor = ranch.InputCursor{}
	})
	app.follow.Pin()
	app.startTimeline()
	return true
}

// interrupt stops a running turn with Esc.
func (app *App) interrupt() bool {
	now := app.nowMs()
	stopped := false
	app.store.Update(func(s *state) {
		if len(s.Turns) == 0 {
			return
		}
		if !s.Turns[len(s.Turns)-1].busyAt(now) {
			return
		}
		turns := append([]turn(nil), s.Turns...)
		turns[len(turns)-1].Interrupted = true
		s.Turns = turns
		stopped = true
	})
	if stopped {
		app.ms.Set(now)
	}
	return stopped
}

// busy reports whether the newest turn still streams.
func (app *App) busy() bool {
	return app.busyAt(app.nowMs())
}

// cyclePermission moves to the next permission mode in the footer.
func (app *App) cyclePermission() {
	app.store.Update(func(s *state) {
		s.Permission = (s.Permission + 1) % len(permissionModes)
	})
}

// cycleTheme moves to the next theme and hands it to MaterialKit.
func (app *App) cycleTheme() {
	app.theme.Update(func(index *int) { *index = (*index + 1) % len(app.names) })
	uikit.SetTheme(app.names[app.theme.Get()])
}

// runCommand executes a slash command and reports whether draft named one.
func (app *App) runCommand(draft string) bool {
	name, _, _ := strings.Cut(draft, " ")
	cmd, ok := matchCommand(name)
	if !ok {
		return false
	}
	switch cmd.Name {
	case "/quit":
		ranch.Quit()
		return true
	case "/theme":
		app.cycleTheme()
		app.store.Update(func(s *state) {
			s.Draft = ""
			s.Cursor = ranch.InputCursor{}
		})
		return true
	case "/clear":
		app.store.Update(func(s *state) {
			s.Turns = nil
			s.Draft = ""
			s.Cursor = ranch.InputCursor{}
		})
		app.follow.Pin()
		return true
	case "/help":
		var b strings.Builder
		b.WriteString("available commands:")
		for _, cmd := range slashCommands {
			fmt.Fprintf(&b, "\n  %s  %s", cmd.Name, cmd.Description)
		}
		app.appendInfo(draft, b.String())
		return true
	case "/status":
		app.appendInfo(draft, fmt.Sprintf("model: %s · cwd: %s · permissions: %s · theme: %s",
			modelLine, app.dir, permissionModes[app.store.Get().Permission].label, app.names[app.theme.Get()]))
		return true
	case "/model":
		app.appendInfo(draft, "model: "+modelLine)
		return true
	case "/permissions":
		app.appendInfo(draft, "permissions: "+permissionModes[app.store.Get().Permission].label+" · shift+tab to cycle")
		return true
	}
	return false
}

// matchCommand resolves name to a slash command. An exact name wins; a unique
// prefix resolves to its command.
func matchCommand(name string) (slashCommand, bool) {
	var found slashCommand
	matches := 0
	for _, cmd := range slashCommands {
		if cmd.Name == name {
			return cmd, true
		}
		if strings.HasPrefix(cmd.Name, name) {
			found = cmd
			matches++
		}
	}
	return found, matches == 1
}

// appendInfo adds a slash-command reply to the transcript as an info turn.
func (app *App) appendInfo(prompt, note string) {
	app.store.Update(func(s *state) {
		s.Turns = append(s.Turns, turn{Prompt: prompt, StartMs: app.nowMs(), Info: true, Note: note})
		s.Draft = ""
		s.Cursor = ranch.InputCursor{}
	})
	app.follow.Pin()
}

// Render implements ranch.Component. The view reads the timeline clock from a
// store the worker advances while a turn runs, so the engine redraws the
// transcript and goes idle once the turn settles.
func (app *App) Render() ranch.Element {
	s := app.store.Use()
	colors := uikit.UseColors()
	tMs := ranch.Use(app.ms, func(ms *int) int { return *ms })
	size := ranch.TerminalSize()
	return app.view(s, colors, tMs, size)
}

// view lays out the transcript, slash menu, composer, and footer.
func (app *App) view(s state, colors uikit.Colors, tMs int, size ranch.Size) ranch.Element {
	rows := app.transcript(s, colors, tMs, size.Width)
	under := []ranch.Element{ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexCol},
		Children: []ranch.Element{
			app.composerView(s, colors),
			app.footerView(s, colors),
		},
	}}
	if menu := slashMenu(s.Draft, colors); menu != nil {
		under = append([]ranch.Element{menu}, under...)
	}
	bottom := ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol, Gap: 1},
		Children: under,
	}
	content := ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol, Gap: 1},
		Children: rows,
	}
	constraints := ranch.Constraints{MaxWidth: size.Width}
	contentHeight := content.Measure(constraints).Height
	bottomHeight := bottom.Measure(constraints).Height
	viewport := max(size.Height-2-bottomHeight, 0)
	if app.inline {
		viewport = contentHeight
	}
	app.follow.Follow(contentHeight, viewport)
	root := ranch.BoxStyle{
		Flex:    ranch.StyleFlexCol,
		Gap:     1,
		Width:   size.Width,
		Padding: ranch.Padding{Top: 1},
	}
	// The alternate screen fills the terminal so the transcript clips inside a
	// bounded viewport. Inline drawing leaves the height to the content.
	if !app.inline {
		root.Height = size.Height
	}
	return ranch.Box{Style: root, Children: []ranch.Element{transcriptScroll(content, app.follow.Offset, viewport), bottom}}
}

// transcriptScroll clips the transcript into the space the root leaves above
// the bottom block.
func transcriptScroll(content ranch.Element, offset *ranch.Store[int], height int) ranch.Element {
	return ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexCol, Grow: 1, Shrink: 1},
		Children: []ranch.Element{
			ranch.ScrollView{
				Style:  ranch.ScrollStyle{Height: height},
				Offset: offset,
				Child:  content,
			},
		},
	}
}

// transcript builds every row in the transcript in order: the header, the
// update notice, the startup hint until the first prompt, and the turns.
func (app *App) transcript(s state, colors uikit.Colors, tMs, width int) []ranch.Element {
	rows := []ranch.Element{app.header(colors), app.notice(colors)}
	if len(s.Turns) == 0 {
		rows = append(rows, app.startupHint(colors))
		return rows
	}
	for _, t := range s.Turns {
		rows = append(rows, app.turnRows(t, colors, tMs, width)...)
	}
	return rows
}

// header draws the Claude Code block logo and the version, model, and working
// directory lines beside it.
func (app *App) header(colors uikit.Colors) ranch.Element {
	version := ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1},
		Children: []ranch.Element{
			ranch.Text{Style: ranch.TextStyle{Color: colors.Foreground, Bold: true}, Child: "Claude Code"},
			ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: claudeVersion},
		},
	}
	return ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexCol},
		Children: []ranch.Element{
			logoLine([]ranch.Span{
				{Text: " ▐▛", Style: ranch.TextStyle{Color: colors.Accent}},
				{Text: "███▛█", Style: ranch.TextStyle{Color: colors.Accent, Background: colors.Background}},
			}, version),
			logoLine([]ranch.Span{
				{Text: "▝▜", Style: ranch.TextStyle{Color: colors.Accent}},
				{Text: "██████", Style: ranch.TextStyle{Color: colors.Accent, Background: colors.Background}},
				{Text: "▀", Style: ranch.TextStyle{Color: colors.Accent}},
			}, ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: modelLine}),
			logoLine([]ranch.Span{
				{Text: " ▝▝   ▝▝ ", Style: ranch.TextStyle{Color: colors.Accent}},
			}, ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: app.dir}),
		},
	}
}

// logoLine draws one logo row: the 9-cell logo column, a 2-cell gap, and the
// text that starts at column 11 like the Claude Code header.
func logoLine(spans []ranch.Span, rest ranch.Element) ranch.Element {
	return ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 2},
		Children: []ranch.Element{
			ranch.Box{
				Style:    ranch.BoxStyle{Width: 9},
				Children: []ranch.Element{ranch.Spans{Lines: [][]ranch.Span{spans}}},
			},
			rest,
		},
	}
}

// notice draws the update block Claude Code prints under the header.
func (app *App) notice(colors uikit.Colors) ranch.Element {
	return ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexCol},
		Children: []ranch.Element{
			ranch.Box{
				Style: ranch.BoxStyle{Padding: ranch.Padding{Left: 2}},
				Children: []ranch.Element{
					ranch.Text{Style: ranch.TextStyle{Color: colors.Foreground, Bold: true}, Child: noticeLine},
				},
			},
			ranch.Box{
				Style: ranch.BoxStyle{Padding: ranch.Padding{Left: 2}},
				Children: []ranch.Element{
					ranch.Spans{Lines: [][]ranch.Span{{
						{Text: "/changelog", Style: ranch.TextStyle{Color: colors.Muted, Underline: true}},
						{Text: " for details", Style: ranch.TextStyle{Color: colors.Muted}},
					}}},
				},
			},
		},
	}
}

// startupHint draws the muted hint shown before the first prompt.
func (app *App) startupHint(colors uikit.Colors) ranch.Element {
	return ranch.Box{
		Style: ranch.BoxStyle{Padding: ranch.Padding{Left: 2}},
		Children: []ranch.Element{
			ranch.Text{
				Style: ranch.TextStyle{Color: colors.Muted},
				Child: "/help for help, /status for your current setup",
			},
		},
	}
}

// turnRows builds the rows one turn contributes: the prompt, the thinking or
// tool rows, the summary line, the streamed markdown answer, and the status
// line that closes the turn.
func (app *App) turnRows(t turn, colors uikit.Colors, tMs, width int) []ranch.Element {
	rows := []ranch.Element{userRow(colors, t.Prompt)}
	if t.Info {
		return append(rows, infoCell(colors, t.Note))
	}
	tick := t.tickAt(tMs)
	phase := t.phaseAt(tick)
	switch phase {
	case phaseWorking:
		rows = append(rows, workingLine(colors, tMs-t.StartMs, "Thinking", tick))
	case phaseTool:
		rows = append(rows, toolCell(colors, true), workingLine(colors, tMs-t.StartMs, "Running", tick))
	case phaseAnswer:
		rows = append(rows, summaryLine(colors, tickToolDone*frameMs/1000))
		rows = append(rows, app.answerRow(colors, tMs-t.StartMs-tickAnswer*frameMs, width, false))
		rows = append(rows, workingLine(colors, tMs-t.StartMs, "Brewing", tick))
	case phaseDone:
		rows = append(rows, summaryLine(colors, tickToolDone*frameMs/1000))
		rows = append(rows, app.answerRow(colors, 0, width, true))
		rows = append(rows, doneLine(colors, tickEnd*frameMs/1000, app.doneAt(t)))
	case phaseInterrupted:
		if tick >= tickAnswer {
			rows = append(rows, summaryLine(colors, tickToolDone*frameMs/1000))
			rows = append(rows, app.answerRow(colors, tMs-t.StartMs-tickAnswer*frameMs, width, false))
		} else if tick >= tickToolStart {
			rows = append(rows, toolCell(colors, false))
		}
		rows = append(rows, interruptedLine(colors))
	}
	return rows
}

// doneAt formats the completion time of a finished turn.
func (app *App) doneAt(t turn) string {
	at := app.start.Get().Add(time.Duration(t.StartMs+tickEnd*frameMs) * time.Millisecond)
	return at.Format("3:04 PM")
}

// userRow draws the user's prompt on the full-width surface band, with the
// muted prompt glyph and the white prompt text.
func userRow(colors uikit.Colors, prompt string) ranch.Element {
	return ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Background: colors.Surface, Gap: 1},
		Children: []ranch.Element{
			ranch.Text{
				Style: ranch.TextStyle{Color: colors.Muted, Background: colors.Surface},
				Child: "❯",
			},
			ranch.Box{
				Style: ranch.BoxStyle{
					Flex:       ranch.StyleFlexRow,
					Grow:       1,
					Shrink:     1,
					Background: colors.Surface,
				},
				Children: []ranch.Element{
					ranch.Text{
						Style: ranch.TextStyle{Color: colors.Foreground, Background: colors.Surface},
						Child: prompt,
					},
				},
			},
		},
	}
}

// infoCell draws the muted reply of a slash command.
func infoCell(colors uikit.Colors, note string) ranch.Element {
	return ranch.Box{
		Style: ranch.BoxStyle{Padding: ranch.Padding{Left: 2}},
		Children: []ranch.Element{
			ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: note},
		},
	}
}

// toolCell draws the shell command and its output while the tool runs. When
// the turn is interrupted before the tool finishes it shows Stopped instead.
func toolCell(colors uikit.Colors, running bool) ranch.Element {
	output := commandOut
	if !running {
		output = "Stopped"
	}
	return ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexCol},
		Children: []ranch.Element{
			ranch.Box{
				Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow},
				Children: []ranch.Element{
					ranch.Spans{Lines: [][]ranch.Span{{
						{Text: "● ", Style: ranch.TextStyle{Color: colors.Foreground}},
						{Text: "Bash", Style: ranch.TextStyle{Color: colors.Foreground, Bold: true}},
						{Text: "(" + commandLine + ")", Style: ranch.TextStyle{Color: colors.Muted}},
					}}},
				},
			},
			ranch.Box{
				Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Padding: ranch.Padding{Left: 2}},
				Children: []ranch.Element{
					ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: "⎿  " + output},
				},
			},
		},
	}
}

// summaryLine draws the muted summary that replaces the tool row once the
// command finishes: "Thought for 5s, ran 1 shell command" with the counts bold.
func summaryLine(colors uikit.Colors, seconds int) ranch.Element {
	spans := []ranch.Span{
		{Text: "Thought for ", Style: ranch.TextStyle{Color: colors.Muted}},
		{Text: fmt.Sprintf("%ds", seconds), Style: ranch.TextStyle{Color: colors.Foreground, Bold: true}},
		{Text: ", ran ", Style: ranch.TextStyle{Color: colors.Muted}},
		{Text: "1", Style: ranch.TextStyle{Color: colors.Foreground, Bold: true}},
		{Text: " shell command", Style: ranch.TextStyle{Color: colors.Muted}},
	}
	return ranch.Box{
		Style: ranch.BoxStyle{Padding: ranch.Padding{Left: 2}},
		Children: []ranch.Element{
			ranch.Spans{Lines: [][]ranch.Span{spans}},
		},
	}
}

// answerRow draws the assistant's markdown answer after the white bullet. The
// markdown streams rune by rune through the app's one components.Markdown and
// settles to the still document when the turn finishes. Reusing the component
// keeps the parsed document across frames and resizes: a new component per
// frame would start with an empty document and drop the answer.
func (app *App) answerRow(colors uikit.Colors, rowMs, width int, settled bool) ranch.Element {
	md := app.answer
	md.Style = colors.MarkdownStyle()
	contentWidth := max(width-2, 1)
	var content ranch.Element
	if settled {
		content = md.Static(contentWidth)
	} else {
		content = md.Frame(contentWidth, max(rowMs, 0), answerRate)
	}
	return ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow},
		Children: []ranch.Element{
			ranch.Spans{Lines: [][]ranch.Span{{
				{Text: "● ", Style: ranch.TextStyle{Color: colors.Foreground}},
			}}},
			ranch.Box{
				Style:    ranch.BoxStyle{Flex: ranch.StyleFlexRow, Grow: 1, Shrink: 1},
				Children: []ranch.Element{content},
			},
		},
	}
}

// workingLine draws the animated Claude status line: a spinner glyph, the verb
// with its ellipsis, and the interrupt hint with the elapsed seconds.
func workingLine(colors uikit.Colors, elapsedMs int, verb string, tick int) ranch.Element {
	glyph := claudeSpinnerGlyphs[(max(elapsedMs, 0)/120)%len(claudeSpinnerGlyphs)]
	spans := []ranch.Span{
		{Text: glyph, Style: ranch.TextStyle{Color: colors.Accent}},
		{Text: " " + verb + "…", Style: ranch.TextStyle{Color: colors.Muted}},
	}
	if secs := elapsedSeconds(tick); secs > 0 {
		spans = append(spans, ranch.Span{
			Text:  fmt.Sprintf(" (esc to interrupt · %ds)", secs),
			Style: ranch.TextStyle{Color: colors.Muted},
		})
	} else {
		spans = append(spans, ranch.Span{
			Text:  " (esc to interrupt)",
			Style: ranch.TextStyle{Color: colors.Muted},
		})
	}
	return ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow},
		Children: []ranch.Element{
			ranch.Spans{Lines: [][]ranch.Span{spans}},
		},
	}
}

// doneLine draws the muted status line that closes a finished turn.
func doneLine(colors uikit.Colors, seconds int, at string) ranch.Element {
	return ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow},
		Children: []ranch.Element{
			ranch.Text{
				Style: ranch.TextStyle{Color: colors.Muted},
				Child: fmt.Sprintf("✻ Brewed for %ds · done %s", seconds, at),
			},
		},
	}
}

// interruptedLine draws the muted status line of a turn stopped with Esc.
func interruptedLine(colors uikit.Colors) ranch.Element {
	return ranch.Box{
		Style: ranch.BoxStyle{Padding: ranch.Padding{Left: 2}},
		Children: []ranch.Element{
			ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: "Interrupted"},
		},
	}
}

// composerView draws the rule-bordered prompt box: the top rule, the prompt
// row, and the bottom rule. The composer has no background, matching Claude
// Code, and the input stays focused so a draft can be typed while a turn
// streams.
func (app *App) composerView(s state, colors uikit.Colors) ranch.Element {
	cursor := s.Cursor
	input := ranch.Input{
		Style: ranch.InputStyle{
			Color:         colors.Foreground,
			InputType:     ranch.InputTypeMultiLine,
			MaxLine:       composerMaxLines,
			CurPosHandler: app.composerCursorHandler(),
		},
		Value:   s.Draft,
		Cursor:  &cursor,
		Focused: true,
		OnChange: func(value string) {
			app.store.Update(func(s *state) { s.Draft = value })
		},
		OnCursorChange: func(cursor ranch.InputCursor) {
			app.store.Update(func(s *state) { s.Cursor = cursor })
		},
	}
	row := ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1},
		Children: []ranch.Element{
			ranch.Text{
				Style: ranch.TextStyle{Color: colors.Muted},
				Child: "❯",
			},
			ranch.Box{
				Style:    ranch.BoxStyle{Flex: ranch.StyleFlexRow, Grow: 1, Shrink: 1},
				Children: []ranch.Element{input},
			},
		},
	}
	return ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexCol},
		Children: []ranch.Element{
			ranch.Separator{Color: colors.BorderSubtle},
			row,
			ranch.Separator{Color: colors.BorderSubtle},
		},
	}
}

// footerView draws the permission mode footer with its blank separator line.
func (app *App) footerView(s state, colors uikit.Colors) ranch.Element {
	mode := permissionModes[min(max(s.Permission, 0), len(permissionModes)-1)]
	spans := []ranch.Span{
		{Text: mode.icon + " " + mode.label, Style: ranch.TextStyle{Color: colors.Secondary}},
		{Text: " (shift+tab to cycle)", Style: ranch.TextStyle{Color: colors.Muted}},
		{Text: " · ← for agents", Style: ranch.TextStyle{Color: colors.Muted}},
	}
	return ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexCol},
		Children: []ranch.Element{
			ranch.Text{Child: ""},
			ranch.Box{
				Style: ranch.BoxStyle{Padding: ranch.Padding{Left: 2}},
				Children: []ranch.Element{
					ranch.Spans{Lines: [][]ranch.Span{spans}},
				},
			},
		},
	}
}

// slashMenu draws the command list above the composer while the draft is a
// slash prefix. The first match is the selection marker row. It returns nil
// when the draft is a prompt or matches no command.
func slashMenu(draft string, colors uikit.Colors) ranch.Element {
	if !strings.HasPrefix(draft, "/") || strings.ContainsAny(draft, " \n") {
		return nil
	}
	rows := make([]ranch.Element, 0, len(slashCommands))
	selected := true
	for _, cmd := range slashCommands {
		if !strings.HasPrefix(cmd.Name, draft) {
			continue
		}
		marker := "  "
		if selected {
			marker = "› "
			selected = false
		}
		rows = append(rows, ranch.Box{
			Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1},
			Children: []ranch.Element{
				ranch.Text{Style: ranch.TextStyle{Color: colors.Accent, Bold: true}, Child: marker},
				ranch.Box{
					Style:    ranch.BoxStyle{Width: slashNameWidth},
					Children: []ranch.Element{ranch.Text{Style: ranch.TextStyle{Color: colors.Foreground, Bold: true}, Child: cmd.Name}},
				},
				ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: cmd.Description},
			},
		})
	}
	if len(rows) == 0 {
		return nil
	}
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol, Padding: ranch.Padding{Left: 2}},
		Children: rows,
	}
}

// elapsedSeconds reports the whole seconds tick frames have run.
func elapsedSeconds(tick int) int {
	return tick * frameMs / 1000
}

// shortDir replaces the leading home directory with "~".
func shortDir(dir string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return dir
	}
	if dir == home {
		return "~"
	}
	if strings.HasPrefix(dir, home+string(os.PathSeparator)) {
		return "~" + strings.TrimPrefix(dir, home)
	}
	return dir
}

// currentDir reports the working directory for the header, or "~" when the
// process cannot read it.
func currentDir() string {
	dir, err := os.Getwd()
	if err != nil {
		return "~"
	}
	return shortDir(dir)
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

// newApp builds the app and the MaterialKit provider around it. The Claude
// palette is the first theme and the default; every kit theme follows it.
func newApp() (ranch.Component, *App, error) {
	app := &App{
		store:  ranch.NewStore(state{}),
		theme:  ranch.NewStore(0),
		follow: components.NewFollower(ranch.NewStore(0)),
		dir:    currentDir(),
		start:  ranch.NewStore(time.Now()),
		ms:     ranch.NewStore(0),
		answer: &components.Markdown{Content: answerText, Effect: components.Opacity},
	}
	provider, err := uikit.MaterialKit(app, uikit.Options{
		Themes:       append([]uikit.Theme{claudeTheme}, themes.All()...),
		DefaultTheme: "claude",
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
		fmt.Fprintln(os.Stderr, "claude:", err)
		os.Exit(1)
	}
	app.inline = *inline

	render, err := ranch.New(ranch.Options{
		ScreenMode:   mode,
		MaxFPS:       30,
		DisableMouse: *inline,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "claude:", err)
		os.Exit(1)
	}
	defer render.Close()

	if err := render.Render(provider); err != nil {
		fmt.Fprintln(os.Stderr, "claude:", err)
		os.Exit(1)
	}
}
