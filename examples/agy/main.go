// Command agy recreates the Antigravity CLI terminal interface with ranch and
// ranch-ui-kit: the gradient block logo header, the account and model lines,
// the transcript of prompts, tool rows with expandable output, the streaming
// markdown answer, the status and task bars, and the rule-bordered composer.
//
// Type a prompt and press Enter to start the scripted turn; Shift+Enter,
// Ctrl+J, or Alt+Enter adds a line break to a multiline prompt. Ctrl+O toggles
// the expanded tool output, Esc cancels a running turn, Ctrl+T cycles themes,
// type / for the slash-command list, and Ctrl+C quits. Pass -inline to draw
// inline instead of on the alternate screen.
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
	versionLine = "Antigravity CLI 1.6.1"
	accountLine = "google@gmail.com (Google Ultra Plan)"
	modelLine   = "Gemini Helium (Medium)"

	// frameMs is the scripted timeline frame duration.
	frameMs = 33

	// Timeline thresholds in frames from the prompt submit.
	tickBackground = 15
	tickRetry      = 54
	tickAnswer     = 105
	tickFail       = 30

	// composerMaxLines bounds the visible rows of the multiline composer.
	composerMaxLines = 6

	// slashNameWidth aligns the slash-command descriptions.
	slashNameWidth = 14

	ruleWidth = 60

	commandSuccess = "ping google.com -c 20"
	commandFailure = "ping google -c 20"

	backgroundSuffix = " in the background (10 of 20 packets received so far). I'll share the full results once it finishes."

	failureOutput = "ping: google: Temporary failure in name resolution"
)

// tickEnd is the frame the success turn settles on.
var tickEnd = tickAnswer + 15

// agySpinnerGlyphs are the frames of the Antigravity status spinner.
var agySpinnerGlyphs = [...]string{"⣾", "⣽", "⣻", "⢿", "⡿", "⣟", "⣯", "⣷"}

// pingTail are the last ping output lines shown when a successful tool row is
// expanded.
var pingTail = [...]string{
	"64 bytes from any-in-2678.1e100.net (216.239.38.120): icmp_seq=15 ttl=248 time=28.9 ms",
	"64 bytes from any-in-2678.1e100.net (216.239.38.120): icmp_seq=16 ttl=248 time=34.6 ms",
	"64 bytes from any-in-2678.1e100.net (216.239.38.120): icmp_seq=17 ttl=248 time=29.4 ms",
	"64 bytes from any-in-2678.1e100.net (216.239.38.120): icmp_seq=18 ttl=248 time=29.9 ms",
	"64 bytes from any-in-2678.1e100.net (216.239.38.120): icmp_seq=19 ttl=248 time=29.4 ms",
	"64 bytes from any-in-2678.1e100.net (216.239.38.120): icmp_seq=20 ttl=248 time=30.7 ms",
}

// pingStats are the summary output lines under the completed command.
var pingStats = [...]string{
	"--- google.com ping statistics ---",
	"20 packets transmitted, 20 received, 0% packet loss, time 19028ms",
	"rtt min/avg/max/mdev = 28.643/30.437/34.580/1.677 ms",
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
	{"/tasks", "show background tasks"},
	{"/btw", "ask a question without breaking context"},
	{"/theme", "cycle the active theme"},
	{"/clear", "clear the conversation"},
	{"/quit", "quit Antigravity CLI"},
}

// phase is where a turn is on its scripted timeline.
type phase uint8

const (
	phaseInfo phase = iota
	phaseRunning
	phaseBackground
	phaseRetry
	phaseAnswer
	phaseDone
	phaseInterrupted
)

// turn is one prompt and the scripted response drawn under it. StartMs is the
// application clock time the prompt was submitted; Command and Failed are the
// scripted shell command and whether it fails; Info marks a slash-command reply.
type turn struct {
	Prompt      string
	Command     string
	Failed      bool
	StartMs     int
	Info        bool
	Note        string
	Interrupted bool
}

// endTick reports the frame the turn's timeline ends on.
func (t turn) endTick() int {
	if t.Failed {
		return tickFail
	}
	return tickEnd
}

// phaseAt reports the phase of the turn at tick frames since submit.
func (t turn) phaseAt(tick int) phase {
	if t.Info {
		return phaseInfo
	}
	if t.Interrupted {
		return phaseInterrupted
	}
	if t.Failed {
		if tick < tickFail {
			return phaseRunning
		}
		return phaseDone
	}
	switch {
	case tick < tickBackground:
		return phaseRunning
	case tick < tickRetry:
		return phaseBackground
	case tick < tickAnswer:
		return phaseRetry
	case tick < tickEnd:
		return phaseAnswer
	default:
		return phaseDone
	}
}

// tickAt reports the turn's timeline frame at application time tMs.
func (t turn) tickAt(tMs int) int {
	return min(max(tMs-t.StartMs, 0)/frameMs, t.endTick())
}

// busyAt reports whether the turn is still running at application time tMs.
func (t turn) busyAt(tMs int) bool {
	if t.Info || t.Interrupted {
		return false
	}
	return tMs-t.StartMs < t.endTick()*frameMs
}

// state is the application store: the transcript, the composer draft and its
// caret, and whether tool output is expanded.
type state struct {
	Turns    []turn
	Draft    string
	Cursor   ranch.InputCursor
	Expanded bool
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

// OnKey implements ranch.KeyHandler: Enter submits the draft, Ctrl+O toggles
// expanded tool output, Esc cancels a running turn, and Ctrl+T cycles themes.
// Alt+Enter, Ctrl+Enter, and Ctrl+J insert a newline; the focused multiline
// input handles typing and Shift+Enter itself before keys reach this handler.
func (app *App) OnKey(key ranch.Key) bool {
	if key.Kind == ranch.KeyRelease {
		return false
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
		case ranch.KeyO:
			app.store.Update(func(s *state) { s.Expanded = !s.Expanded })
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

// composerCursorHandler makes Enter submit while the composer is focused.
func (app *App) composerCursorHandler() ranch.InputCursorHandler {
	return func(key ranch.Key, x, y int) (int, int, error) {
		if key.Kind == ranch.KeyRelease {
			return 0, 0, errNotCursorKey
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

// scriptFor chooses the scripted command and whether it fails: a prompt that
// mentions google without google.com reproduces the failed ping and suggestion,
// while anything else runs the successful ping.
func scriptFor(prompt string) (command string, failed bool) {
	lower := strings.ToLower(prompt)
	if strings.Contains(lower, "google") && !strings.Contains(lower, "google.com") {
		return commandFailure, true
	}
	return commandSuccess, false
}

// submit sends the composer draft as a prompt or runs it as a slash command.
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
	command, failed := scriptFor(draft)
	now := app.nowMs()
	app.store.Update(func(s *state) {
		s.Turns = append(s.Turns, turn{Prompt: draft, Command: command, Failed: failed, StartMs: now})
		s.Draft = ""
		s.Cursor = ranch.InputCursor{}
	})
	app.follow.Pin()
	app.startTimeline()
	return true
}

// interrupt cancels the newest running turn with Esc.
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

// busy reports whether the newest turn still runs.
func (app *App) busy() bool {
	return app.busyAt(app.nowMs())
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
		app.appendInfo(draft, fmt.Sprintf("model: %s · account: %s · cwd: %s · theme: %s",
			modelLine, accountLine, app.dir, app.names[app.theme.Get()]))
		return true
	case "/model":
		app.appendInfo(draft, "model: "+modelLine)
		return true
	case "/tasks":
		app.appendInfo(draft, "tasks: none")
		return true
	case "/btw":
		app.appendInfo(draft, "btw: use /btw to ask a question without breaking context")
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

// view lays out the transcript, slash menu, composer, status and task bars,
// and footer.
func (app *App) view(s state, colors uikit.Colors, tMs int, size ranch.Size) ranch.Element {
	rows := app.transcript(s, colors, tMs)
	under := []ranch.Element{ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol},
		Children: app.bottomView(s, colors, tMs),
	}}
	if menu := slashMenu(s.Draft, colors); menu != nil {
		under = append([]ranch.Element{menu}, under...)
	}
	bottom := ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol, Gap: 1},
		Children: under,
	}
	content := ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol},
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

// transcript builds every row in the transcript: the logo header and rule, then
// each turn with its own 60-cell rule before the prompt.
func (app *App) transcript(s state, colors uikit.Colors, tMs int) []ranch.Element {
	rows := app.headerRows(colors)
	for i, t := range s.Turns {
		if i > 0 {
			rows = append(rows, blankRow())
			rows = append(rows, ruleRow(colors))
		}
		rows = append(rows, app.turnRows(t, s.Expanded, colors, tMs)...)
	}
	return rows
}

// headerRows draws the five-row gradient logo with the version, account, model,
// and directory lines, then a blank row and the 60-cell rule.
func (app *App) headerRows(colors uikit.Colors) []ranch.Element {
	title := ranch.Text{Style: ranch.TextStyle{Color: colors.Accent, Bold: true}, Child: versionLine}
	account := ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: accountLine}
	model := ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: modelLine}
	dir := ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: app.dir}
	return []ranch.Element{
		logoLine(agyLogo[0], title),
		logoLine(agyLogo[1], account),
		logoLine(agyLogo[2], model),
		logoLine(agyLogo[3], dir),
		logoLine(agyLogo[4], ranch.Spacer{}),
		blankRow(),
		ruleRow(colors),
	}
}

// blankRow is an empty transcript row used for spacing.
func blankRow() ranch.Element {
	return ranch.Box{Style: ranch.BoxStyle{Height: 1}}
}

// ruleRow is the 60-cell horizontal rule the CLI prints under the header and
// before each prompt.
func ruleRow(colors uikit.Colors) ranch.Element {
	return ranch.Text{
		Style: ranch.TextStyle{Color: colors.Muted},
		Child: strings.Repeat("─", ruleWidth),
	}
}

// turnRows builds the rows one turn contributes: the prompt, the tool row and
// its optional expanded output, the assistant text, and the result.
func (app *App) turnRows(t turn, expanded bool, colors uikit.Colors, tMs int) []ranch.Element {
	rows := []ranch.Element{userRow(colors, t.Prompt)}
	if t.Info {
		return append(rows, blankRow(), infoCell(colors, t.Note))
	}
	if t.Interrupted {
		return append(rows, blankRow(), cancelledLine(colors))
	}
	tick := t.tickAt(tMs)
	phase := t.phaseAt(tick)
	toolVisible := false
	if t.Failed {
		toolVisible = phase == phaseDone
	} else {
		toolVisible = phase == phaseBackground || phase == phaseRetry || phase == phaseAnswer || phase == phaseDone
	}
	if toolVisible {
		rows = append(rows, blankRow(), toolBlock(t, expanded, colors))
	}
	if t.Failed {
		if phase == phaseDone {
			rows = append(rows,
				blankRow(), failedLine(colors, t.Command),
				blankRow(), failureOutputLine(colors),
				blankRow(), suggestionLine(colors),
			)
		}
		return rows
	}
	if phase == phaseBackground || phase == phaseRetry || phase == phaseAnswer || phase == phaseDone {
		rows = append(rows, blankRow(), backgroundText(colors, t.Command))
	}
	if phase == phaseAnswer || phase == phaseDone {
		rows = append(rows,
			blankRow(), completedLine(colors, t.Command),
			blankRow(), outputBlock(colors),
			blankRow(), summaryRows(colors),
		)
	}
	return rows
}

// userRow draws the transcript prompt: the blue prompt glyph and bold blue
// prompt text.
func userRow(colors uikit.Colors, prompt string) ranch.Element {
	return ranch.Text{
		Style: ranch.TextStyle{Color: colors.Info, Bold: true},
		Child: "> " + prompt,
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

// cancelledLine draws the muted line left after Esc cancels a turn.
func cancelledLine(colors uikit.Colors) ranch.Element {
	return ranch.Box{
		Style: ranch.BoxStyle{Padding: ranch.Padding{Left: 2}},
		Children: []ranch.Element{
			ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: "Cancelled"},
		},
	}
}

// toolBlock draws the tool row and, when expanded, the command output under it.
func toolBlock(t turn, expanded bool, colors uikit.Colors) ranch.Element {
	children := []ranch.Element{toolRow(t, expanded, colors)}
	if expanded {
		children = append(children, expandedOutput(t, colors)...)
	}
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol},
		Children: children,
	}
}

// toolRow draws the collapsed "Ran" row or the expanded "Bash" row. The bullet
// is green for a successful command and red for a failed one.
func toolRow(t turn, expanded bool, colors uikit.Colors) ranch.Element {
	bullet := colors.Success
	if t.Failed {
		bullet = colors.Danger
	}
	spans := []ranch.Span{
		{Text: "● ", Style: ranch.TextStyle{Color: bullet}},
	}
	if expanded {
		spans = append(spans,
			ranch.Span{Text: "Bash", Style: ranch.TextStyle{Color: colors.Warning, Bold: true}},
			ranch.Span{Text: "(" + t.Command + ")", Style: ranch.TextStyle{Color: colors.Foreground}},
			ranch.Span{Text: " (ctrl+o to collapse)", Style: ranch.TextStyle{Color: colors.Foreground}},
		)
	} else {
		spans = append(spans,
			ranch.Span{Text: "Ran", Style: ranch.TextStyle{Color: colors.Warning, Bold: true}},
			ranch.Span{Text: " (" + t.Command + ")", Style: ranch.TextStyle{Color: colors.Foreground}},
		)
		if t.Failed {
			spans = append(spans, ranch.Span{Text: " failed", Style: ranch.TextStyle{Color: colors.Foreground}})
		}
		spans = append(spans, ranch.Span{Text: " (ctrl+o to expand)", Style: ranch.TextStyle{Color: colors.Foreground}})
	}
	return ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow},
		Children: []ranch.Element{
			ranch.Spans{Lines: [][]ranch.Span{spans}},
		},
	}
}

// expandedOutput draws the command output lines shown when the tool row is
// expanded.
func expandedOutput(t turn, colors uikit.Colors) []ranch.Element {
	if t.Failed {
		return []ranch.Element{
			outputPrefixRow(colors, "Command exited with code 2."),
			blankRow(),
			indentedText(colors, 5, "Command output:", colors.Foreground),
			toggleOutputRow(colors, 5, failureOutput),
		}
	}
	rows := []ranch.Element{outputPrefixRow(colors, "<output +19 lines>")}
	for _, line := range pingTail {
		rows = append(rows, indentedText(colors, 5, line, colors.Foreground))
	}
	rows = append(rows, blankRow())
	for i, line := range pingStats {
		if i == len(pingStats)-1 {
			rows = append(rows, toggleOutputRow(colors, 5, line))
			continue
		}
		rows = append(rows, indentedText(colors, 5, line, colors.Foreground))
	}
	return rows
}

// outputPrefixRow draws the "  ⎿  " prefix in white followed by text.
func outputPrefixRow(colors uikit.Colors, text string) ranch.Element {
	return ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow},
		Children: []ranch.Element{
			ranch.Spans{Lines: [][]ranch.Span{{
				{Text: "  ⎿  ", Style: ranch.TextStyle{Color: colors.Foreground}},
				{Text: text, Style: ranch.TextStyle{Color: colors.Foreground}},
			}}},
		},
	}
}

// indentedText draws text at the given left indent in color.
func indentedText(colors uikit.Colors, indent int, text string, color ranch.Color) ranch.Element {
	return ranch.Box{
		Style: ranch.BoxStyle{Padding: ranch.Padding{Left: indent}},
		Children: []ranch.Element{
			ranch.Text{Style: ranch.TextStyle{Color: color}, Child: text},
		},
	}
}

// toggleOutputRow draws an output line with the collapse hint appended in white.
func toggleOutputRow(colors uikit.Colors, indent int, text string) ranch.Element {
	return ranch.Box{
		Style: ranch.BoxStyle{Padding: ranch.Padding{Left: indent}},
		Children: []ranch.Element{
			ranch.Spans{Lines: [][]ranch.Span{{
				{Text: text + " ", Style: ranch.TextStyle{Color: colors.Foreground}},
				{Text: "(ctrl+o to collapse)", Style: ranch.TextStyle{Color: colors.Foreground}},
			}}},
		},
	}
}

// backgroundText draws the assistant's background-running message with the
// command highlighted in bright blue.
func backgroundText(colors uikit.Colors, command string) ranch.Element {
	return ranch.Box{
		Style: ranch.BoxStyle{Padding: ranch.Padding{Left: 2}},
		Children: []ranch.Element{
			components.Spans{
				Lines: [][]ranch.Span{{
					{Text: "Running ", Style: ranch.TextStyle{Color: colors.Foreground}},
					{Text: command, Style: ranch.TextStyle{Color: colors.Accent}},
					{Text: backgroundSuffix, Style: ranch.TextStyle{Color: colors.Foreground}},
				}},
			},
		},
	}
}

// completedLine draws the muted "command completed:" line.
func completedLine(colors uikit.Colors, command string) ranch.Element {
	return ranch.Box{
		Style: ranch.BoxStyle{Padding: ranch.Padding{Left: 2}},
		Children: []ranch.Element{
			ranch.Spans{Lines: [][]ranch.Span{{
				{Text: command, Style: ranch.TextStyle{Color: colors.Accent}},
				{Text: " completed:", Style: ranch.TextStyle{Color: colors.Foreground}},
			}}},
		},
	}
}

// outputBlock draws the ping statistics lines in the light gray output color.
func outputBlock(colors uikit.Colors) ranch.Element {
	children := make([]ranch.Element, 0, len(pingStats))
	for _, line := range pingStats {
		children = append(children, ranch.Text{
			Style: ranch.TextStyle{Color: ranch.Palette(252)},
			Child: line,
		})
	}
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol, Padding: ranch.Padding{Left: 4}},
		Children: children,
	}
}

// summaryRows draws the three summary bullets: a bullet, a bold label, and
// values with inline code highlighted in bright blue.
func summaryRows(colors uikit.Colors) ranch.Element {
	rows := []ranch.Element{
		bulletRow(colors, []ranch.Span{
			{Text: "Target:", Style: ranch.TextStyle{Color: colors.Foreground, Bold: true}},
			{Text: " ", Style: ranch.TextStyle{Color: colors.Foreground}},
			{Text: "google.com", Style: ranch.TextStyle{Color: colors.Accent}},
			{Text: " (", Style: ranch.TextStyle{Color: colors.Foreground}},
			{Text: "216.239.38.120", Style: ranch.TextStyle{Color: colors.Accent}},
			{Text: " / ", Style: ranch.TextStyle{Color: colors.Foreground}},
			{Text: "any-in-2678.1e100.net", Style: ranch.TextStyle{Color: colors.Accent}},
			{Text: ")", Style: ranch.TextStyle{Color: colors.Foreground}},
		}),
		bulletRow(colors, []ranch.Span{
			{Text: "Packet loss:", Style: ranch.TextStyle{Color: colors.Foreground, Bold: true}},
			{Text: " 0% (20/20 received)", Style: ranch.TextStyle{Color: colors.Foreground}},
		}),
		bulletRow(colors, []ranch.Span{
			{Text: "Latency:", Style: ranch.TextStyle{Color: colors.Foreground, Bold: true}},
			{Text: " 28.6 ms min / 30.4 ms avg / 34.6 ms max (mdev 1.7 ms)", Style: ranch.TextStyle{Color: colors.Foreground}},
		}),
	}
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol, Padding: ranch.Padding{Left: 2}},
		Children: rows,
	}
}

// bulletRow draws one summary bullet with the bullet glyph in the default
// foreground and the given spans after it.
func bulletRow(colors uikit.Colors, spans []ranch.Span) ranch.Element {
	line := append([]ranch.Span{{Text: "• ", Style: ranch.TextStyle{Color: colors.Foreground}}}, spans...)
	return ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow},
		Children: []ranch.Element{
			ranch.Spans{Lines: [][]ranch.Span{line}},
		},
	}
}

// failedLine draws the assistant's "command failed with:" line.
func failedLine(colors uikit.Colors, command string) ranch.Element {
	return ranch.Box{
		Style: ranch.BoxStyle{Padding: ranch.Padding{Left: 2}},
		Children: []ranch.Element{
			ranch.Spans{Lines: [][]ranch.Span{{
				{Text: command, Style: ranch.TextStyle{Color: colors.Accent}},
				{Text: " failed with:", Style: ranch.TextStyle{Color: colors.Foreground}},
			}}},
		},
	}
}

// failureOutputLine draws the error output line in the light gray output color.
func failureOutputLine(colors uikit.Colors) ranch.Element {
	return ranch.Box{
		Style: ranch.BoxStyle{Padding: ranch.Padding{Left: 4}},
		Children: []ranch.Element{
			ranch.Text{Style: ranch.TextStyle{Color: ranch.Palette(252)}, Child: failureOutput},
		},
	}
}

// suggestionLine draws the "Did you mean ...?" suggestion with the domain and
// corrected command highlighted in bright blue.
func suggestionLine(colors uikit.Colors) ranch.Element {
	return ranch.Box{
		Style: ranch.BoxStyle{Padding: ranch.Padding{Left: 2}},
		Children: []ranch.Element{
			ranch.Spans{Lines: [][]ranch.Span{{
				{Text: "Did you mean ", Style: ranch.TextStyle{Color: colors.Foreground}},
				{Text: "google.com", Style: ranch.TextStyle{Color: colors.Accent}},
				{Text: " (", Style: ranch.TextStyle{Color: colors.Foreground}},
				{Text: commandSuccess, Style: ranch.TextStyle{Color: colors.Accent}},
				{Text: ")?", Style: ranch.TextStyle{Color: colors.Foreground}},
			}}},
		},
	}
}

// bottomView draws the status line, composer, optional task bar, and footer.
func (app *App) bottomView(s state, colors uikit.Colors, tMs int) []ranch.Element {
	var rows []ranch.Element
	cancellable := false
	taskRunning := false
	var active turn
	hasActive := false
	if len(s.Turns) > 0 {
		latest := s.Turns[len(s.Turns)-1]
		if !latest.Info && !latest.Interrupted {
			active = latest
			hasActive = true
		}
	}
	if hasActive {
		tick := active.tickAt(tMs)
		switch active.phaseAt(tick) {
		case phaseRunning:
			rows = append(rows,
				statusLine(colors, tMs-active.StartMs, "Running command..."),
				tipLine(colors),
			)
			cancellable = true
		case phaseBackground:
			taskRunning = true
		case phaseRetry:
			retryMs := max(tMs-active.StartMs-tickRetry*frameMs, 0)
			rows = append(rows, statusLine(colors, tMs-active.StartMs, retryStatusText(retryMs)))
			cancellable = true
		case phaseAnswer:
			cancellable = true
		}
	}
	rows = append(rows, app.composerView(s, colors))
	if taskRunning {
		rows = append(rows,
			taskRow(colors, active.Command, app.taskTime(active)),
			ranch.Separator{Color: colors.BorderSubtle},
		)
	}
	rows = append(rows, app.footerView(colors, cancellable, taskRunning))
	return rows
}

// statusLine draws the animated spinner, two spaces, and shimmering status text.
func statusLine(colors uikit.Colors, elapsedMs int, text string) ranch.Element {
	glyph := agySpinnerGlyphs[(max(elapsedMs, 0)/120)%len(agySpinnerGlyphs)]
	spans := []ranch.Span{
		{Text: glyph, Style: ranch.TextStyle{Color: colors.Foreground}},
		{Text: "  ", Style: ranch.TextStyle{Color: colors.Foreground}},
	}
	spans = append(spans, shimmerSpans(text, max(elapsedMs, 0)/90, 5, colors.Muted, colors.Accent)...)
	return ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow},
		Children: []ranch.Element{
			ranch.Spans{Lines: [][]ranch.Span{spans}},
		},
	}
}

// shimmerSpans splits text into base runs around a moving highlight window.
func shimmerSpans(text string, pos, highlight int, base, hi ranch.Color) []ranch.Span {
	runes := []rune(text)
	if len(runes) == 0 {
		return nil
	}
	if highlight <= 0 {
		return []ranch.Span{{Text: text, Style: ranch.TextStyle{Color: base}}}
	}
	cycle := len(runes) + highlight
	pos = ((pos % cycle) + cycle) % cycle
	lo := max(pos-highlight, 0)
	hiIdx := min(pos, len(runes))
	if lo >= hiIdx {
		return []ranch.Span{{Text: text, Style: ranch.TextStyle{Color: base}}}
	}
	var spans []ranch.Span
	if lo > 0 {
		spans = append(spans, ranch.Span{Text: string(runes[:lo]), Style: ranch.TextStyle{Color: base}})
	}
	spans = append(spans, ranch.Span{Text: string(runes[lo:hiIdx]), Style: ranch.TextStyle{Color: hi}})
	if hiIdx < len(runes) {
		spans = append(spans, ranch.Span{Text: string(runes[hiIdx:]), Style: ranch.TextStyle{Color: base}})
	}
	return spans
}

// retryStatusText formats the model-unavailable retry status for the elapsed
// retry milliseconds.
func retryStatusText(ms int) string {
	attempt := min(1+ms/1000, 9)
	elapsed := (ms + 999) / 1000
	secs := max(55-elapsed, 0)
	return fmt.Sprintf("Model unavailable (attempt %d/9), retrying in %ds...", attempt, secs)
}

// tipLine draws the tip under the running-command status with /btw highlighted.
func tipLine(colors uikit.Colors) ranch.Element {
	return ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow},
		Children: []ranch.Element{
			ranch.Spans{Lines: [][]ranch.Span{{
				{Text: "└ Tip: Use ", Style: ranch.TextStyle{Color: colors.Muted}},
				{Text: "/btw", Style: ranch.TextStyle{Color: colors.Accent}},
				{Text: " to ask a question without breaking context.", Style: ranch.TextStyle{Color: colors.Muted}},
			}}},
		},
	}
}

// taskRow draws the background task row: a green bullet, timestamp, command,
// and running label.
func taskRow(colors uikit.Colors, command, at string) ranch.Element {
	return ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow},
		Children: []ranch.Element{
			ranch.Spans{Lines: [][]ranch.Span{{
				{Text: "  "},
				{Text: "●", Style: ranch.TextStyle{Color: colors.Success}},
				{Text: " [" + at + "] ", Style: ranch.TextStyle{Color: colors.Muted}},
				{Text: command, Style: ranch.TextStyle{Color: colors.Foreground}},
				{Text: " running", Style: ranch.TextStyle{Color: colors.Warning}},
			}}},
		},
	}
}

// taskTime formats the turn's submit time as the task row timestamp.
func (app *App) taskTime(t turn) string {
	return app.start.Get().Add(time.Duration(t.StartMs) * time.Millisecond).Format("15:04:05")
}

// composerView draws the rule-bordered prompt box. The composer has no
// background and the input stays focused so a draft can be typed while a turn
// runs.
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
				Style: ranch.TextStyle{Color: colors.Accent},
				Child: ">",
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

// footerView draws the status hint on the left and the mode/model block on the
// right.
func (app *App) footerView(colors uikit.Colors, cancellable, taskRunning bool) ranch.Element {
	left := "? for shortcuts"
	if cancellable {
		left = "esc to cancel"
	}
	right := []ranch.Span{
		{Text: "auto", Style: ranch.TextStyle{Color: colors.Warning}},
		{Text: " · Gemini Helium · medium", Style: ranch.TextStyle{Color: colors.Foreground}},
	}
	if taskRunning {
		right = append(right, ranch.Span{
			Text:  " · 1 task(s) · /tasks",
			Style: ranch.TextStyle{Color: colors.Foreground},
		})
	}
	return ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Justify: ranch.JustifySpaceBetween},
		Children: []ranch.Element{
			ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: left},
			ranch.Spans{Lines: [][]ranch.Span{right}},
		},
	}
}

// slashMenu draws the command list above the composer while the draft is a
// slash prefix.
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

// newApp builds the app and the MaterialKit provider around it. The Antigravity
// palette is the first theme and the default; every kit theme follows it.
func newApp() (ranch.Component, *App, error) {
	app := &App{
		store:  ranch.NewStore(state{}),
		theme:  ranch.NewStore(0),
		follow: components.NewFollower(ranch.NewStore(0)),
		dir:    currentDir(),
		start:  ranch.NewStore(time.Now()),
		ms:     ranch.NewStore(0),
	}
	provider, err := uikit.MaterialKit(app, uikit.Options{
		Themes:       append([]uikit.Theme{agyTheme}, themes.All()...),
		DefaultTheme: "agy",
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
		fmt.Fprintln(os.Stderr, "agy:", err)
		os.Exit(1)
	}
	app.inline = *inline

	render, err := ranch.New(ranch.Options{
		ScreenMode:   mode,
		MaxFPS:       30,
		DisableMouse: *inline,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "agy:", err)
		os.Exit(1)
	}
	defer render.Close()

	if err := render.Render(provider); err != nil {
		fmt.Fprintln(os.Stderr, "agy:", err)
		os.Exit(1)
	}
}
