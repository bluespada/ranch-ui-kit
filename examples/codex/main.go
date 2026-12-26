// Command codex recreates the OpenAI Codex CLI's terminal interface with ranch
// and ranch-ui-kit: the two-line welcome header, the getting-started list, the
// transcript of prompts, explored files, ran commands, and streamed answers,
// the bare composer, the two-line footer, and the command-approval menu that
// takes the composer's spot.
//
// Type a prompt and press Enter to start the scripted turn; Shift+Enter,
// Ctrl+J, or Alt+Enter adds a line break to a multiline prompt. The turn asks
// to run go test ./... before running it: choose with Up and Down and press
// Enter to confirm, or Esc to decline. Press Esc while a turn runs to
// interrupt it. Type / for the slash-command list, Ctrl+T cycles themes, and
// Ctrl+C quits. Pass -inline to draw inline instead of on the alternate screen.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"math"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch-ui-kit"
	"github.com/bluespada/ranch-ui-kit/components"
	"github.com/bluespada/ranch-ui-kit/themes"
)

const (
	version = "v0.0.1"

	// frameTick is the timeline frame duration. It matches the stream frame
	// default of components.Text so the scripted timeline and the stream
	// animation share one clock.
	frameTick = 33 * time.Millisecond
	// answerRate is the streaming answer speed in runes per second.
	answerRate = 120

	// Timeline thresholds in frames from the prompt submit.
	tickApproval    = 20
	tickCommandDone = 55
	tickAnswer      = tickCommandDone

	// pulseFrames is the number of frames in the Working pulse.
	pulseFrames = 24

	// gutterUser and gutterAgent are the role glyphs at the left of a row.
	gutterUser  = "›"
	gutterAgent = "•"

	// slashNameWidth aligns the slash-command descriptions.
	slashNameWidth = 12

	// threadTitleMax caps the thread title the footer shows.
	threadTitleMax = 28

	// composerMaxLines bounds the visible rows of the multiline composer.
	composerMaxLines = 6

	modelName   = "gpt-5-codex"
	effortName  = "medium"
	commandLine = "go test ./..."
	commandOut  = "ok github.com/bluespada/ranch-ui-kit/components 0.002s"

	answerText = "The test suite passes. Every package reports ok, so the fix that " +
		"made the store use the new signature holds. Run go vet ./... before " +
		"committing to catch unused imports and shadowed names."
)

// tickEnd is the frame the answer stream settles on.
var tickEnd = tickAnswer + streamTicks(utf8.RuneCountInString(answerText), answerRate)

// answerCycleMs is one stream pass of the kit's Text component: exactly the
// frames the reveal takes, so the prebuilt frame list stays short.
var answerCycleMs = (tickEnd - tickAnswer) * components.DefaultFrameMs

// streamTicks reports how many frames a Text stream of runes runes at rate
// runes per second takes, including its settle window.
func streamTicks(runes, rate int) int {
	totalMs := (float64(runes) + float64(components.DefaultWindow)) * 1000 / float64(rate)
	frameMs := float64(frameTick) / float64(time.Millisecond)
	return int(math.Ceil(totalMs/frameMs)) + 1
}

// approvalOptions are the choices in the approval menu, in order, matching the
// wording of the Codex CLI.
var approvalOptions = [...]string{
	"Yes, just this once",
	"Yes, and don't ask again for this command in this session",
	"No, and tell Codex what to do differently",
}

// Choices the approval menu returns to resolveApproval.
const (
	choiceYes = iota
	choiceAlways
	choiceDecline
)

// exploredItems are the read and search steps listed under the Explored cell.
var exploredItems = [...]string{
	"Read examples/ai-chat/main.go",
	`Search "NewStore" in **/*.go`,
}

// startingCommands are the command hints the welcome screen lists before the
// first prompt.
var startingCommands = [...]string{
	"/init - create an AGENTS.md file with instructions for Codex",
	"/status - show current session configuration",
	"/permissions - choose what Codex is allowed to do",
	"/model - choose what model and reasoning effort to use",
	"/review - review any changes and find issues",
}

// slashCommand is one entry of the slash-command menu.
type slashCommand struct {
	Name        string
	Description string
}

// slashCommands are the commands the composer menu offers.
var slashCommands = [...]slashCommand{
	{"/init", "create an AGENTS.md file with instructions for Codex"},
	{"/status", "show current session configuration"},
	{"/permissions", "choose what Codex is allowed to do"},
	{"/model", "choose what model and reasoning effort to use"},
	{"/review", "review any changes and find issues"},
	{"/theme", "cycle the active theme"},
	{"/quit", "quit Codex"},
}

// phase is where a turn is on its scripted timeline.
type phase uint8

const (
	// phaseWorking runs before the command starts.
	phaseWorking phase = iota
	// phaseApproval waits for the approval menu.
	phaseApproval
	// phaseCommand runs the command.
	phaseCommand
	// phaseAnswer streams the final answer.
	phaseAnswer
	// phaseDone is a finished turn.
	phaseDone
	// phaseInterrupted is a turn stopped with Esc.
	phaseInterrupted
	// phaseDeclined is a turn whose command was declined.
	phaseDeclined
	// phaseInfo is a slash-command reply.
	phaseInfo
)

// turn is one prompt and the scripted response drawn under it. Tick is the
// timeline frame since the prompt was submitted; At is the completion clock
// shown next to the Worked for line; Note is the body of a slash command
// reply.
type turn struct {
	Prompt string
	Phase  phase
	Tick   int
	At     string
	Note   string
}

// busy reports whether the turn still streams: while true Enter queues nothing
// and Esc interrupts.
func (t turn) busy() bool {
	switch t.Phase {
	case phaseWorking, phaseApproval, phaseCommand, phaseAnswer:
		return true
	}
	return false
}

// state is the application store: the transcript, the composer draft and its
// caret, the approval choice, and whether "don't ask again" is granted.
type state struct {
	Turns       []turn
	Draft       string
	Cursor      ranch.InputCursor
	Choice      int
	AutoApprove bool
}

// streamSlot keeps the stream frames built by components.Text and the finished
// text of the answer per theme, so the frames are built once per theme instead
// of on every tick.
type streamSlot struct {
	theme  string
	frames []ranch.Element
	still  ranch.Element
}

// frame returns the prebuilt stream frame at index, or the finished text once
// settled is set, rebuilding the frames when the theme changed.
func (c *streamSlot) frame(theme string, config components.Text, index int, settled bool) ranch.Element {
	if c.frames == nil || c.theme != theme {
		c.theme = theme
		c.frames = config.Frames(0)
		config.Finished = true
		c.still = config.Animate(0)
	}
	if settled {
		return c.still
	}
	index = min(max(index, 0), len(c.frames)-1)
	return c.frames[index]
}

// App is the application component. MaterialKit wraps it, so main fills in the
// theme names once the provider exists.
type App struct {
	store          *ranch.Store[state]
	theme          *ranch.Store[int]
	follow         *components.Follower
	names          []string
	dir            string
	ctx            context.Context
	cancel         context.CancelFunc
	timelineCancel context.CancelFunc
	answer         streamSlot
	// inline reports inline drawing. The root then leaves the height to the
	// content, so an inline frame reserves no rows.
	inline bool
}

// OnMount creates the context every timeline worker derives from.
func (app *App) OnMount() {
	app.ctx, app.cancel = context.WithCancel(context.Background())
}

// OnUnmount stops the timeline ticker.
func (app *App) OnUnmount() {
	app.stopTimeline()
	if app.cancel != nil {
		app.cancel()
		app.cancel = nil
		app.ctx = nil
	}
}

// OnKey implements ranch.KeyHandler: Enter submits the draft, Esc interrupts a
// running turn, and Ctrl+T cycles themes. Alt+Enter, Ctrl+Enter, and Ctrl+J
// insert a newline in the composer draft; the focused multiline input handles
// typing, Shift+Enter, and the newline Enter itself before keys reach this
// handler. While the approval menu is open it takes Up, Down, Enter, and Esc
// instead.
func (app *App) OnKey(key ranch.Key) bool {
	if key.Kind == ranch.KeyRelease {
		return false
	}
	if app.approving() {
		return app.approvalKey(key)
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

// insertNewline inserts a line break at the composer caret. The multiline
// input inserts line breaks for Enter and Shift+Enter itself; Ctrl+J,
// Ctrl+Enter, and Alt+Enter reach the application, so they run here.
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

// composerCursorHandler makes Enter submit while the composer is multiline.
// The kit's multiline Input inserts a newline for Enter and Shift+Enter, and
// only Ctrl or Alt combinations reach the application; intercepting Enter
// here keeps the Codex mapping of Enter to send. Every other key falls
// through to the built-in handling.
func (app *App) composerCursorHandler() ranch.InputCursorHandler {
	return func(key ranch.Key, x, y int) (int, int, error) {
		if key.Kind != ranch.KeyRelease && key.Code == ranch.KeyEnter && key.Mods == 0 {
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

// editLatestTurn copies the turn slice before changing the newest turn, so a
// render holding the previous snapshot never sees a field change.
func (s *state) editLatestTurn(fn func(t *turn)) bool {
	if len(s.Turns) == 0 {
		return false
	}
	turns := append([]turn(nil), s.Turns...)
	fn(&turns[len(turns)-1])
	s.Turns = turns
	return true
}

// submit sends the composer draft as a prompt or runs it as a slash command.
// While a turn streams the draft stays in the composer and Enter does nothing.
// It reports whether the draft was consumed.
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
	app.store.Update(func(s *state) {
		s.Turns = append(s.Turns, turn{Prompt: draft, Phase: phaseWorking})
		s.Draft = ""
		s.Cursor = ranch.InputCursor{}
	})
	app.follow.Pin()
	app.startTimeline()
	return true
}

// interrupt stops a running turn with Esc. The approval menu takes Esc while
// it is open, so this only sees turns that already started.
func (app *App) interrupt() bool {
	stopped := false
	app.store.Update(func(s *state) {
		s.editLatestTurn(func(t *turn) {
			switch t.Phase {
			case phaseWorking, phaseCommand, phaseAnswer:
				t.Phase = phaseInterrupted
				stopped = true
			}
		})
	})
	if stopped {
		app.stopTimeline()
	}
	return stopped
}

// busy reports whether the newest turn still streams.
func (app *App) busy() bool {
	turns := app.store.Get().Turns
	return len(turns) > 0 && turns[len(turns)-1].busy()
}

// approving reports whether the newest turn waits for the approval menu.
func (app *App) approving() bool {
	turns := app.store.Get().Turns
	return len(turns) > 0 && turns[len(turns)-1].Phase == phaseApproval
}

// approvalKey drives the approval menu that takes the composer's spot: Up and
// Down move the choice, Enter confirms it, and Esc declines.
func (app *App) approvalKey(key ranch.Key) bool {
	if escKey(key) {
		app.resolveApproval(choiceDecline)
		return true
	}
	if key.Mods != 0 {
		return false
	}
	switch key.Code {
	case ranch.KeyUp:
		app.store.Update(func(s *state) { s.Choice = max(s.Choice-1, choiceYes) })
		return true
	case ranch.KeyDown:
		app.store.Update(func(s *state) { s.Choice = min(s.Choice+1, len(approvalOptions)-1) })
		return true
	case ranch.KeyEnter:
		app.resolveApproval(app.store.Get().Choice)
		return true
	}
	return false
}

// runCommand executes a slash command and reports whether draft named one. A
// unique prefix runs its command, matching the filtered menu the composer
// shows; a draft that names no command is sent as a prompt instead.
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
	case "/status":
		app.appendInfo(draft, fmt.Sprintf("model: %s %s · cwd: %s · context: 0%% used · auto-approve: %t",
			modelName, effortName, app.dir, app.store.Get().AutoApprove))
		return true
	case "/model":
		app.appendInfo(draft, fmt.Sprintf("model: %s · reasoning: %s · /model to change", modelName, effortName))
		return true
	case "/permissions":
		app.appendInfo(draft, "permissions: Codex asks before running a command")
		return true
	case "/init":
		app.appendInfo(draft, "AGENTS.md already has instructions for this repository")
		return true
	case "/review":
		app.appendInfo(draft, "review: working tree is clean")
		return true
	}
	return false
}

// matchCommand resolves name to a slash command. An exact name wins; a unique
// prefix resolves to its command. It reports false when name matches no
// command or more than one.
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
		s.Turns = append(s.Turns, turn{Prompt: prompt, Phase: phaseInfo, Note: note})
		s.Draft = ""
		s.Cursor = ranch.InputCursor{}
	})
	app.follow.Pin()
}

// cycleTheme moves to the next theme and hands it to MaterialKit.
func (app *App) cycleTheme() {
	app.theme.Update(func(index *int) { *index = (*index + 1) % len(app.names) })
	uikit.SetTheme(app.names[app.theme.Get()])
}

// startTimeline advances the newest turn one frame per tick until it pauses
// for approval or finishes, then returns so the frame clock can go idle.
func (app *App) startTimeline() {
	app.stopTimeline()
	root := app.ctx
	if root == nil {
		root = context.Background()
	}
	ctx, cancel := context.WithCancel(root)
	app.timelineCancel = cancel
	tick := app.latestTick()
	ranch.Go(func() {
		ticker := time.NewTicker(frameTick)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				tick++
				if app.advance(tick) {
					return
				}
			}
		}
	})
}

// stopTimeline cancels the timeline worker if it is running.
func (app *App) stopTimeline() {
	if app.timelineCancel != nil {
		app.timelineCancel()
		app.timelineCancel = nil
	}
}

// latestTick reports the tick the newest turn has committed.
func (app *App) latestTick() int {
	turns := app.store.Get().Turns
	if len(turns) == 0 {
		return 0
	}
	return turns[len(turns)-1].Tick
}

// advance folds one timeline frame into the newest turn. It reports whether
// the timeline should stop: the turn finished, or it paused to show the
// approval menu and resolveApproval will restart the ticker.
//
// The timeline runs every frame, but the store is written only when what the
// screen shows changes: a whole elapsed second passes, or the turn reaches
// the next phase. That keeps the frame clock idle between changes while the
// animated elements drive their own frames.
func (app *App) advance(tick int) (finished bool) {
	turns := app.store.Get().Turns
	if len(turns) == 0 {
		return true
	}
	t := turns[len(turns)-1]
	if !t.busy() {
		return true
	}
	switch t.Phase {
	case phaseWorking:
		if tick < tickApproval {
			app.commitTick(t.Tick, tick)
			return false
		}
		approve := app.store.Get().AutoApprove
		app.store.Update(func(s *state) {
			s.editLatestTurn(func(t *turn) {
				t.Tick = tick
				if approve {
					t.Phase = phaseCommand
				} else {
					t.Phase = phaseApproval
					s.Choice = choiceYes
				}
			})
		})
		if !approve {
			return true
		}
		return false
	case phaseCommand:
		if tick < tickCommandDone {
			app.commitTick(t.Tick, tick)
			return false
		}
		app.store.Update(func(s *state) {
			s.editLatestTurn(func(t *turn) {
				t.Tick = tick
				t.Phase = phaseAnswer
			})
		})
		return false
	case phaseAnswer:
		if tick < tickEnd {
			// The answer reveal is driven by the tick itself: every frame picks
			// the next components.Text stream frame, so the store is written
			// each tick while the answer streams.
			app.store.Update(func(s *state) {
				s.editLatestTurn(func(t *turn) {
					if t.busy() {
						t.Tick = tick
					}
				})
			})
			return false
		}
		app.store.Update(func(s *state) {
			s.editLatestTurn(func(t *turn) {
				t.Tick = tick
				t.Phase = phaseDone
				t.At = time.Now().Format("15:04")
			})
		})
		return true
	}
	return false
}

// commitTick writes tick to the newest turn when the visible second changed
// since the committed tick, so the elapsed label repaints.
func (app *App) commitTick(prev, tick int) {
	if elapsedSeconds(prev) == elapsedSeconds(tick) {
		return
	}
	app.store.Update(func(s *state) {
		s.editLatestTurn(func(t *turn) {
			if t.busy() {
				t.Tick = tick
			}
		})
	})
}

// resolveApproval applies the approval menu choice: approving resumes the
// timeline, declining ends the turn. Choosing "don't ask again" auto-approves
// later turns.
func (app *App) resolveApproval(choice int) {
	resumed := false
	app.store.Update(func(s *state) {
		s.editLatestTurn(func(t *turn) {
			if t.Phase != phaseApproval {
				return
			}
			if choice == choiceDecline {
				t.Phase = phaseDeclined
				return
			}
			if choice == choiceAlways {
				s.AutoApprove = true
			}
			t.Phase = phaseCommand
			resumed = true
		})
	})
	if resumed {
		app.follow.Pin()
		app.startTimeline()
	}
}

// Render implements ranch.Component.
func (app *App) Render() ranch.Element {
	s := app.store.Use()
	theme := uikit.UseTheme()
	colors := uikit.UseColors()
	stream := colors.StreamStyle()
	themeIndex := ranch.Use(app.theme, func(index *int) int { return *index })
	approving := app.approving()
	busy := len(s.Turns) > 0 && s.Turns[len(s.Turns)-1].busy()
	themeName := theme.Name()

	rows := app.transcript(s, themeName, themeIndex, colors, stream)

	size := ranch.TerminalSize()
	var under []ranch.Element
	if approving {
		under = []ranch.Element{approvalView(s, colors)}
	} else {
		if menu := slashMenu(s.Draft, colors); menu != nil {
			under = append(under, menu)
		}
		under = append(under,
			app.composerView(s, colors),
			app.footer(colors, threadTitle(s), busy),
		)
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
	return ranch.Box{
		Style:    root,
		Children: []ranch.Element{transcriptScroll(content, app.follow.Offset, viewport), bottom},
	}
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

// transcript builds every row in the transcript in order: the welcome header,
// the getting-started list until the first prompt, and the turns.
func (app *App) transcript(s state, themeName string, themeIndex int, colors uikit.Colors, stream components.TextStyle) []ranch.Element {
	rows := []ranch.Element{app.welcome(colors, themeName, themeIndex)}
	if len(s.Turns) == 0 {
		rows = append(rows, gettingStarted(colors))
		return rows
	}
	for _, t := range s.Turns {
		rows = append(rows, app.turnRows(t, themeName, colors, stream)...)
	}
	return rows
}

// welcome draws the two-line header that opens the transcript: the logo and
// version with the active theme, and the working directory under it.
func (app *App) welcome(colors uikit.Colors, themeName string, themeIndex int) ranch.Element {
	label := fmt.Sprintf("%s (%d/%d)", themeName, themeIndex+1, len(app.names))
	return ranch.Box{
		Style: ranch.BoxStyle{
			Flex:    ranch.StyleFlexCol,
			Padding: ranch.Padding{Left: 2},
		},
		Children: []ranch.Element{
			ranch.Box{
				Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Justify: ranch.JustifySpaceBetween, Gap: 2},
				Children: []ranch.Element{
					ranch.Box{
						Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1},
						Children: []ranch.Element{
							ranch.Text{Style: ranch.TextStyle{Color: colors.Accent, Bold: true}, Child: ">_"},
							ranch.Text{
								Style: ranch.TextStyle{Color: colors.Foreground, Bold: true},
								Child: fmt.Sprintf("OpenAI Codex (%s)", version),
							},
						},
					},
					ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: label},
				},
			},
			ranch.Box{
				Style:    ranch.BoxStyle{Padding: ranch.Padding{Left: 3}},
				Children: []ranch.Element{ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: app.dir}},
			},
		},
	}
}

// gettingStarted draws the hint block shown before the first prompt. The
// block disappears once a turn is submitted.
func gettingStarted(colors uikit.Colors) ranch.Element {
	rows := make([]ranch.Element, 0, len(startingCommands)+2)
	rows = append(rows,
		ranch.Text{
			Style: ranch.TextStyle{Color: colors.Foreground},
			Child: "To get started, describe a task or try one of these commands:",
		},
		ranch.Text{Child: ""},
	)
	for _, command := range startingCommands {
		rows = append(rows, ranch.Text{Style: ranch.TextStyle{Color: colors.Foreground}, Child: command})
	}
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol, Padding: ranch.Padding{Left: 2}},
		Children: rows,
	}
}

// turnRows builds the rows one turn contributes: the prompt, the details that
// have appeared so far, the answer once it streams, and the status line that
// closes the turn.
func (app *App) turnRows(t turn, themeName string, colors uikit.Colors, stream components.TextStyle) []ranch.Element {
	rows := []ranch.Element{userCell(colors, t.Prompt)}
	switch t.Phase {
	case phaseInfo:
		return append(rows, infoCell(colors, stream, t.Note))
	case phaseDeclined:
		return append(rows, endLine(colors, "Declined · tell Codex what to do differently"))
	}
	details := t.Phase == phaseCommand || t.Phase == phaseAnswer || t.Phase == phaseDone || t.Phase == phaseInterrupted
	if details && t.Tick >= tickApproval {
		rows = append(rows,
			exploredCell(colors, stream),
			execCell(colors, stream, t.Tick, t.Phase == phaseInterrupted),
		)
	}
	switch t.Phase {
	case phaseAnswer:
		rows = append(rows, app.answerCell(themeName, colors, stream, t.Tick, false))
	case phaseDone:
		rows = append(rows, app.answerCell(themeName, colors, stream, t.Tick, true))
	case phaseInterrupted:
		if t.Tick >= tickAnswer {
			rows = append(rows, app.answerCell(themeName, colors, stream, t.Tick, false))
		}
	}
	switch t.Phase {
	case phaseWorking, phaseApproval, phaseCommand, phaseAnswer:
		rows = append(rows, workingCell(colors, stream, t.Tick))
	case phaseInterrupted:
		rows = append(rows, endLine(colors, "Interrupted"))
	case phaseDone:
		rows = append(rows, endLine(colors, fmt.Sprintf("Worked for %ds • %s", elapsedSeconds(t.Tick), t.At)))
	}
	return rows
}

// userCell draws the user's prompt in the full-width band Codex paints behind
// user messages, with one cell of band above and below the prompt row. The
// prompt glyph is bold and dim in the band's text color.
func userCell(colors uikit.Colors, prompt string) ranch.Element {
	return ranch.Box{
		Style: ranch.BoxStyle{
			Flex:       ranch.StyleFlexCol,
			Background: userBand(colors),
			Padding:    ranch.Padding{Top: 1, Bottom: 1},
		},
		Children: []ranch.Element{
			ranch.Box{
				Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1},
				Children: []ranch.Element{
					ranch.Text{Style: ranch.TextStyle{Color: colors.Foreground, Bold: true, Dim: true}, Child: gutterUser},
					ranch.Box{
						Style:    ranch.BoxStyle{Flex: ranch.StyleFlexRow, Grow: 1, Shrink: 1},
						Children: []ranch.Element{ranch.Text{Style: ranch.TextStyle{Color: colors.Foreground}, Child: prompt}},
					},
				},
			},
		},
	}
}

// userBand is the background the user message block paints. Codex uses a
// surface one step lighter than the composer band; mixing the theme surface
// toward the foreground gives that same lifted look in every kit theme.
func userBand(colors uikit.Colors) ranch.Color {
	return mix(colors.Surface, colors.Foreground, 0.16)
}

// endLine draws the dim status line that closes a turn, indented two cells
// like the transcript body.
func endLine(colors uikit.Colors, text string) ranch.Element {
	return ranch.Box{
		Style: ranch.BoxStyle{Padding: ranch.Padding{Left: 2}},
		Children: []ranch.Element{
			ranch.Text{Style: ranch.TextStyle{Color: colors.Foreground, Dim: true}, Child: text},
		},
	}
}

// agentGutter is the dim bullet Codex draws in front of agent cells.
func agentGutter(colors uikit.Colors) ranch.Element {
	return ranch.Text{Style: ranch.TextStyle{Color: colors.Foreground, Dim: true}, Child: gutterAgent}
}

// workingCell draws the status row shown while a turn streams: a pulsing
// Working word, the elapsed seconds, and the interrupt hint. It sits at the
// bottom of the transcript until the turn completes. The gap between the word
// and the hint is a box gap because Text collapses runs of spaces.
func workingCell(colors uikit.Colors, stream components.TextStyle, tick int) ranch.Element {
	elapsed := fmt.Sprintf("(%ds • esc to interrupt)", elapsedSeconds(tick))
	frames := make([]ranch.Element, pulseFrames)
	for i := range frames {
		glow := 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/pulseFrames)
		frames[i] = ranch.Box{
			Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1},
			Children: []ranch.Element{
				ranch.Text{
					Style: ranch.TextStyle{Color: mix(colors.Background, colors.Accent, 0.45+0.55*glow), Bold: true},
					Child: "Working",
				},
				ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: elapsed},
			},
		}
	}
	return components.MessageContent{
		PrefixStyle: components.PrefixShimmerWave,
		Prefix:      agentGutter(colors),
		Content: ranch.Animate{
			Children:   frames,
			DurationMs: 1200,
			Transition: ranch.TransitionTween,
			Ease:       ranch.EaseLinear,
		},
		Style:    stream,
		Finished: false,
	}
}

// exploredCell groups the file reads and searches the turn performed under an
// Explored header.
func exploredCell(colors uikit.Colors, stream components.TextStyle) ranch.Element {
	lines := make([]ranch.Element, 0, len(exploredItems)+1)
	lines = append(lines, ranch.Text{Style: ranch.TextStyle{Color: colors.Foreground}, Child: "Explored"})
	for _, item := range exploredItems {
		lines = append(lines, branchLine(colors, item))
	}
	return components.MessageContent{
		PrefixStyle: components.PrefixColorMorph,
		Prefix:      agentGutter(colors),
		Content:     ranch.Box{Style: ranch.BoxStyle{Flex: ranch.StyleFlexCol}, Children: lines},
		Style:       stream,
		Finished:    true,
	}
}

// execCell draws the command the turn ran: Running while it executes, Ran
// with its output when it finishes, and Stopped when the turn was interrupted
// first.
func execCell(colors uikit.Colors, stream components.TextStyle, tick int, interrupted bool) ranch.Element {
	title, finished := "Running "+commandLine, false
	switch {
	case interrupted && tick < tickCommandDone:
		title, finished = "Stopped "+commandLine, true
	case tick >= tickCommandDone:
		title, finished = "Ran "+commandLine, true
	}
	lines := []ranch.Element{
		ranch.Text{Style: ranch.TextStyle{Color: colors.Foreground}, Child: title},
	}
	if tick >= tickCommandDone {
		lines = append(lines, branchLine(colors, commandOut))
	}
	return components.MessageContent{
		PrefixStyle: components.PrefixColorMorph,
		Prefix:      agentGutter(colors),
		Content:     ranch.Box{Style: ranch.BoxStyle{Flex: ranch.StyleFlexCol}, Children: lines},
		Style:       stream,
		Finished:    finished,
	}
}

// branchLine draws one muted tree-branch line under a cell header.
func branchLine(colors uikit.Colors, text string) ranch.Element {
	return ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1},
		Children: []ranch.Element{
			ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: "└"},
			ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: text},
		},
	}
}

// infoCell draws the muted reply of a slash command.
func infoCell(colors uikit.Colors, stream components.TextStyle, note string) ranch.Element {
	return components.MessageContent{
		PrefixStyle: components.PrefixColorMorph,
		Prefix:      agentGutter(colors),
		Content:     ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: note},
		Style:       stream,
		Finished:    true,
	}
}

// answerCell draws the final answer one components.Text stream frame at a time,
// chosen from the turn's timeline tick so the reveal starts when the answer
// begins instead of at an arbitrary phase of the frame clock. It settles to the
// finished text when the stream completes.
func (app *App) answerCell(themeName string, colors uikit.Colors, stream components.TextStyle, tick int, settled bool) ranch.Element {
	content := app.answer.frame(themeName, components.Text{
		Content: answerText,
		Style:   stream,
		Effect:  components.Opacity,
		Speeds:  []int{answerRate},
		CycleMs: answerCycleMs,
	}, tick-tickAnswer, settled)
	return components.MessageContent{
		PrefixStyle: components.PrefixShimmerWave,
		Prefix:      agentGutter(colors),
		Content:     content,
		Style:       stream,
		Finished:    settled,
	}
}

// composerView draws the prompt row at the bottom on the Codex composer band:
// one cell of band above and below the row, the bold prompt glyph, and the
// controlled ranch.Input. The input stays focused while a turn streams so a
// draft can be typed ahead. Input.Placeholder is left empty and the placeholder
// is drawn next to the input instead: ranch.Input puts its cursor cell on the
// first placeholder rune, which reads as a stray highlighted letter.
func (app *App) composerView(s state, colors uikit.Colors) ranch.Element {
	band := userBand(colors)
	cursor := s.Cursor
	content := []ranch.Element{ranch.Input{
		Style: ranch.InputStyle{
			Color:         colors.Foreground,
			Background:    band,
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
	}}
	if s.Draft == "" {
		content = append(content, ranch.Text{
			Style: ranch.TextStyle{Color: colors.Foreground, Dim: true},
			Child: "Ask Codex to do anything",
		})
	}
	return ranch.Box{
		Style: ranch.BoxStyle{
			Flex:       ranch.StyleFlexCol,
			Background: band,
			Padding:    ranch.Padding{Top: 1, Bottom: 1},
		},
		Children: []ranch.Element{
			ranch.Box{
				Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1},
				Children: []ranch.Element{
					ranch.Text{Style: ranch.TextStyle{Color: colors.Foreground, Bold: true}, Child: gutterUser},
					ranch.Box{
						Style:    ranch.BoxStyle{Flex: ranch.StyleFlexRow, Grow: 1, Shrink: 1},
						Children: content,
					},
				},
			},
		},
	}
}

// footer draws the two-line status block under the composer, matching the
// Codex footer: a colored status line (model, directory, thread title, context
// usage) and a hint line with bold key glyphs.
func (app *App) footer(colors uikit.Colors, title string, busy bool) ranch.Element {
	// Wrap lets a long directory or title push the tail of the status line
	// onto a second row, keeping each segment whole, like the Codex footer.
	status := ranch.Wrap{
		Gap: 1,
		Children: []ranch.Element{
			statusPart(colors.GlitchB, modelName+" "+effortName),
			statusPart(colors.Muted, "·"),
			statusPart(colors.Accent, app.dir),
			statusPart(colors.Muted, "·"),
			statusPart(colors.Foreground, title),
			statusPart(colors.Muted, "·"),
			statusPart(colors.Muted, "Context 0% used"),
			statusPart(colors.Muted, "·"),
			statusPart(colors.Muted, "62.7K in"),
			statusPart(colors.Muted, "·"),
			statusPart(colors.Muted, "1.05K out"),
		},
	}
	hint := ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1},
		Children: []ranch.Element{
			ranch.Text{Style: ranch.TextStyle{Color: colors.Foreground, Bold: true}, Child: "←"},
			ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: "for agents"},
			statusPart(colors.Muted, "·"),
			ranch.Text{Style: ranch.TextStyle{Color: colors.Foreground, Bold: true}, Child: "?"},
			ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: "for shortcuts"},
		},
	}
	if busy {
		hint = ranch.Box{
			Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1},
			Children: []ranch.Element{
				ranch.Text{Style: ranch.TextStyle{Color: colors.Foreground, Bold: true}, Child: "esc"},
				ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: "to interrupt"},
			},
		}
	}
	return ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexCol, Padding: ranch.Padding{Left: 2}},
		Children: []ranch.Element{
			status,
			hint,
		},
	}
}

// statusPart draws one text run of the footer status line in color.
func statusPart(color ranch.Color, text string) ranch.Element {
	return ranch.Text{Style: ranch.TextStyle{Color: color}, Child: text}
}

// threadTitle reports the thread title the footer shows: the first prompt
// flattened to one line and shortened, or "New chat" before the first prompt.
// Slash commands do not title the thread.
func threadTitle(s state) string {
	for _, t := range s.Turns {
		title := strings.Join(strings.Fields(t.Prompt), " ")
		if title == "" || strings.HasPrefix(title, "/") {
			continue
		}
		runes := []rune(title)
		if len(runes) > threadTitleMax {
			return string(runes[:threadTitleMax-1]) + "…"
		}
		return title
	}
	return "New chat"
}

// slashMenu draws the command list above the composer while the draft is a
// slash prefix. The first match is the selection marker row, matching the
// Codex composer menu. It returns nil when the draft is a prompt or matches
// no command.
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
					Style: ranch.BoxStyle{Width: slashNameWidth},
					Children: []ranch.Element{ranch.Text{
						Style: ranch.TextStyle{Color: colors.Foreground, Bold: true},
						Child: cmd.Name,
					}},
				},
				ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: cmd.Description},
			},
		})
	}
	if len(rows) == 0 {
		return nil
	}
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol},
		Children: rows,
	}
}

// approvalView draws the command-approval menu in the composer's spot, the
// way Codex shows approval requests in the bottom pane instead of a separate
// popup. The application owns the choice index; approvalKey drives it.
func approvalView(s state, colors uikit.Colors) ranch.Element {
	options := make([]ranch.Element, 0, len(approvalOptions))
	for i, option := range approvalOptions {
		marker := ""
		textStyle := ranch.TextStyle{Color: colors.Foreground}
		if i == s.Choice {
			marker = gutterUser
			textStyle = ranch.TextStyle{Color: colors.Foreground, Bold: true}
		}
		options = append(options, ranch.Box{
			Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow},
			Children: []ranch.Element{
				ranch.Box{
					Style:    ranch.BoxStyle{Width: 2},
					Children: []ranch.Element{ranch.Text{Style: ranch.TextStyle{Color: colors.Accent, Bold: true}, Child: marker}},
				},
				ranch.Text{Style: textStyle, Child: fmt.Sprintf("%d. %s", i+1, option)},
			},
		})
	}
	return ranch.Box{
		Style: ranch.BoxStyle{
			Flex:       ranch.StyleFlexCol,
			Gap:        1,
			Background: userBand(colors),
			Padding:    ranch.Padding{Top: 1, Bottom: 1, Left: 2},
		},
		Children: []ranch.Element{
			ranch.Text{
				Style: ranch.TextStyle{Color: colors.Foreground, Bold: true},
				Child: "Would you like to run the following command?",
			},
			ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: "$ " + commandLine},
			ranch.Box{Style: ranch.BoxStyle{Flex: ranch.StyleFlexCol}, Children: options},
			ranch.Text{
				Style: ranch.TextStyle{Color: colors.Muted},
				Child: "Press enter to confirm or esc to cancel",
			},
		},
	}
}

// elapsedSeconds reports the whole seconds tick frames have run.
func elapsedSeconds(tick int) int {
	return int(time.Duration(tick) * frameTick / time.Second)
}

// mix blends base toward fg by alpha in the RGB channels, the same way the kit
// blends theme colors.
func mix(base, fg ranch.Color, alpha float64) ranch.Color {
	br, bg, bb, ok := base.RGB()
	if !ok {
		return fg
	}
	fr, fgg, fb, ok := fg.RGB()
	if !ok {
		return fg
	}
	alpha = min(max(alpha, 0), 1)
	blend := func(b, f uint8) uint8 {
		return uint8(math.Round(float64(b) + (float64(f)-float64(b))*alpha))
	}
	return ranch.RGB(blend(br, fr), blend(bg, fgg), blend(bb, fb))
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

// currentDir reports the working directory for the welcome header, or "~"
// when the process cannot read it.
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

// newApp builds the app and the MaterialKit provider around it.
func newApp() (ranch.Component, *App, error) {
	app := &App{
		store:  ranch.NewStore(state{}),
		theme:  ranch.NewStore(0),
		follow: components.NewFollower(ranch.NewStore(0)),
		dir:    currentDir(),
	}
	provider, err := uikit.MaterialKit(app, uikit.Options{
		Themes:       themes.All(),
		DefaultTheme: "default",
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
		fmt.Fprintln(os.Stderr, "codex:", err)
		os.Exit(1)
	}
	app.inline = *inline

	render, err := ranch.New(ranch.Options{
		ScreenMode:   mode,
		MaxFPS:       30,
		DisableMouse: *inline,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "codex:", err)
		os.Exit(1)
	}
	defer render.Close()

	if err := render.Render(provider); err != nil {
		fmt.Fprintln(os.Stderr, "codex:", err)
		os.Exit(1)
	}
}
