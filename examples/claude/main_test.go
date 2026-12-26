package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch/pkg/rentest"
)

func renderClaude(t *testing.T) (*rentest.Handle, *App) {
	t.Helper()
	provider, app, err := newApp()
	if err != nil {
		t.Fatalf("newApp() error = %v", err)
	}
	h := rentest.Render(t, provider, rentest.Size{Width: 110, Height: 36})
	t.Cleanup(h.Close)
	return h, app
}

// waitTextLong waits for substr across several rentest wait windows: the
// scripted turn takes longer than one five second window.
func waitTextLong(t *testing.T, h *rentest.Handle, substr string) {
	t.Helper()
	for tries := 0; tries < 4; tries++ {
		if h.WaitText(substr) {
			return
		}
	}
	t.Fatalf("screen = %q, want %q", h.Text(), substr)
}

func TestClaudeWelcomeScreen(t *testing.T) {
	h, app := renderClaude(t)
	for _, want := range []string{
		"▐▛███▛█",
		"Claude Code",
		"v2.1.353",
		"Opus 5.5 with medium effort · Claude Ultra",
		app.dir,
		"Updated: 31 features, 202 fixes, 70 other changes",
		"/changelog",
		"/help for help, /status for your current setup",
		"bypass permissions on",
		"shift+tab to cycle",
	} {
		if !h.WaitText(want) {
			t.Fatalf("screen = %q, want %q", h.Text(), want)
		}
	}
}

func TestClaudeTurnRunsScriptedSteps(t *testing.T) {
	h, app := renderClaude(t)
	h.Type("do ping google.com -c 20")
	app.OnKey(ranch.Key{Code: ranch.KeyEnter})
	if !h.WaitText("❯ do ping google.com -c 20") {
		t.Fatalf("screen = %q, want the user prompt row", h.Text())
	}
	if !h.WaitText("Thinking… (esc to interrupt") {
		t.Fatalf("screen = %q, want the thinking status line", h.Text())
	}
	if !h.WaitText("Bash(ping google.com -c 20)") {
		t.Fatalf("screen = %q, want the running shell command", h.Text())
	}
	waitTextLong(t, h, "Thought for 5s, ran 1 shell command")
	if !h.WaitText("All 20 pings got through") {
		t.Fatalf("screen = %q, want the streaming markdown answer", h.Text())
	}
	waitTextLong(t, h, "Brewed for")
	if !h.WaitText("busy network or Wi-Fi") {
		t.Fatalf("screen = %q, want the settled answer", h.Text())
	}
	if !h.WaitText("done") {
		t.Fatalf("screen = %q, want the done timestamp", h.Text())
	}
}

func TestClaudeComposerMultiline(t *testing.T) {
	h, app := renderClaude(t)
	h.Type("first line")
	h.Press(ranch.Key{Code: ranch.KeyJ, Mods: ranch.ModCtrl})
	if !h.WaitFor(func() bool { return app.store.Get().Draft == "first line\n" }) {
		t.Fatalf("draft = %q, want a newline after ctrl+j", app.store.Get().Draft)
	}
	h.Type("second line")
	if !app.OnKey(ranch.Key{Code: ranch.KeyEnter, Mods: ranch.ModAlt}) {
		t.Fatal("OnKey(Alt+Enter) = false, want a newline")
	}
	if got := app.store.Get().Draft; got != "first line\nsecond line\n" {
		t.Fatalf("draft = %q, want the alt+enter newline inserted at the caret", got)
	}
	h.Type("third line")
	if !h.WaitText("third line") {
		t.Fatalf("screen = %q, want the multiline draft visible", h.Text())
	}
	app.OnKey(ranch.Key{Code: ranch.KeyEnter})
	if !h.WaitText("Thinking… (esc to interrupt") {
		t.Fatalf("screen = %q, want enter to submit the multiline prompt", h.Text())
	}
	if !h.WaitText("second line") {
		t.Fatalf("screen = %q, want the multiline prompt in the transcript", h.Text())
	}
	if got := app.store.Get().Draft; got != "" {
		t.Fatalf("draft = %q, want the draft cleared after submit", got)
	}
}

func TestClaudeEscInterruptsWorkingTurn(t *testing.T) {
	h, app := renderClaude(t)
	h.Type("do ping google.com -c 20")
	app.OnKey(ranch.Key{Code: ranch.KeyEnter})
	if !h.WaitText("Thinking… (esc to interrupt") {
		t.Fatalf("screen = %q, want the thinking status line", h.Text())
	}
	if !app.OnKey(ranch.Key{Code: ranch.KeyEsc}) {
		t.Fatal("OnKey(Esc) = false, want the turn interrupted")
	}
	if !h.WaitText("Interrupted") {
		t.Fatalf("screen = %q, want the interrupted status line", h.Text())
	}
	if app.busy() {
		t.Fatal("turn still busy after interrupt")
	}
}

func TestClaudeShiftTabCyclesPermissionMode(t *testing.T) {
	h, app := renderClaude(t)
	if !h.WaitText("bypass permissions on") {
		t.Fatalf("screen = %q, want the bypass permission mode", h.Text())
	}
	h.Press(ranch.Key{Code: ranch.KeyTab, Mods: ranch.ModShift})
	if !h.WaitText("accept edits on") {
		t.Fatalf("screen = %q, want the accept-edits permission mode", h.Text())
	}
	if got := app.store.Get().Permission; got != 1 {
		t.Fatalf("Permission = %d, want 1", got)
	}
}

func TestClaudeCtrlTCyclesThemes(t *testing.T) {
	h, app := renderClaude(t)
	if len(app.names) < 2 || app.names[0] != "claude" {
		t.Fatalf("theme names = %v, want claude first", app.names)
	}
	h.Press(ranch.Key{Code: ranch.KeyT, Mods: ranch.ModCtrl})
	if !h.WaitFor(func() bool { return app.theme.Get() == 1 }) {
		t.Fatalf("theme index = %d, want 1", app.theme.Get())
	}
	if app.names[1] != "default" {
		t.Fatalf("theme names = %v, want default second", app.names)
	}
}

func TestClaudeSlashMenuFiltersCommands(t *testing.T) {
	h, _ := renderClaude(t)
	h.Type("/")
	if !h.WaitText("› /help") {
		t.Fatalf("screen = %q, want the slash-command menu", h.Text())
	}
	h.Type("st")
	if !h.WaitFor(func() bool {
		text := h.Text()
		return strings.Contains(text, "› /status") && !strings.Contains(text, "› /help")
	}) {
		t.Fatalf("screen = %q, want the menu filtered to /status", h.Text())
	}
	h.Key(ranch.KeyEnter)
	if !h.WaitText("❯ /st") {
		t.Fatalf("screen = %q, want the command prompt row", h.Text())
	}
	if !h.WaitText("model: Opus 5.5 with medium effort") {
		t.Fatalf("screen = %q, want the /status reply", h.Text())
	}
	if !h.WaitText("theme: claude") {
		t.Fatalf("screen = %q, want the active theme in the /status reply", h.Text())
	}
}

func TestClaudeTallTranscriptClipsAndFollows(t *testing.T) {
	provider, app, err := newApp()
	if err != nil {
		t.Fatalf("newApp() error = %v", err)
	}
	app.store.Update(func(s *state) {
		for i := 1; i <= 3; i++ {
			s.Turns = append(s.Turns, turn{
				Prompt:  fmt.Sprintf("prompt number %d", i),
				StartMs: -tickEnd * frameMs,
			})
		}
	})
	h := rentest.Render(t, provider, rentest.Size{Width: 110, Height: 24})
	t.Cleanup(h.Close)
	if !h.WaitText("bypass permissions on") {
		t.Fatalf("screen = %q, want the footer kept at the bottom", h.Text())
	}
	if !h.WaitText("prompt number 3") {
		t.Fatalf("screen = %q, want the newest turn pinned in view", h.Text())
	}
	if strings.Contains(h.Text(), "❯ prompt number 1") {
		t.Fatalf("screen = %q, want the oldest turn scrolled out of the transcript", h.Text())
	}
}

func TestClaudePhaseTimeline(t *testing.T) {
	sample := turn{Prompt: "hi"}
	if got := sample.phaseAt(0); got != phaseWorking {
		t.Fatalf("phaseAt(0) = %v, want phaseWorking", got)
	}
	if got := sample.phaseAt(tickToolStart); got != phaseTool {
		t.Fatalf("phaseAt(tickToolStart) = %v, want phaseTool", got)
	}
	if got := sample.phaseAt(tickToolDone); got != phaseAnswer {
		t.Fatalf("phaseAt(tickToolDone) = %v, want phaseAnswer", got)
	}
	if got := sample.phaseAt(tickEnd); got != phaseDone {
		t.Fatalf("phaseAt(tickEnd) = %v, want phaseDone", got)
	}
	interrupted := turn{Prompt: "hi", Interrupted: true}
	if got := interrupted.phaseAt(0); got != phaseInterrupted {
		t.Fatalf("interrupted phaseAt(0) = %v, want phaseInterrupted", got)
	}
}

func TestMatchCommand(t *testing.T) {
	if cmd, ok := matchCommand("/st"); !ok || cmd.Name != "/status" {
		t.Fatalf("matchCommand(/st) = %q, %v, want /status", cmd.Name, ok)
	}
	if cmd, ok := matchCommand("/theme"); !ok || cmd.Name != "/theme" {
		t.Fatalf("matchCommand(/theme) = %q, %v, want /theme", cmd.Name, ok)
	}
	if _, ok := matchCommand("/"); ok {
		t.Fatal("matchCommand(/) matched, want an ambiguous prefix rejected")
	}
	if _, ok := matchCommand("/nope"); ok {
		t.Fatal("matchCommand(/nope) matched, want an unknown command rejected")
	}
}

// TestClaudeAnswerSurvivesResize pins the markdown answer to the app's one
// renderer: a resize re-renders the parsed document instead of dropping it.
func TestClaudeAnswerSurvivesResize(t *testing.T) {
	h, app := renderClaude(t)
	h.Type("do ping google.com -c 20")
	app.OnKey(ranch.Key{Code: ranch.KeyEnter})
	waitTextLong(t, h, "All 20 pings got through")
	h.Resize(140, 40)
	h.Wait()
	if !h.WaitText("All 20 pings got through") {
		t.Fatalf("screen = %q, want the answer after resize", h.Text())
	}
}

func TestElapsedSeconds(t *testing.T) {
	if got := elapsedSeconds(0); got != 0 {
		t.Fatalf("elapsedSeconds(0) = %d, want 0", got)
	}
	if got := elapsedSeconds(31); got != 1 {
		t.Fatalf("elapsedSeconds(31) = %d, want 1", got)
	}
}
