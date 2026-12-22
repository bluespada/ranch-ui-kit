package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch-ui-kit/components"
	"github.com/bluespada/ranch/pkg/rentest"
)

func renderCodex(t *testing.T) (*rentest.Handle, *App) {
	t.Helper()
	provider, app, err := newApp()
	if err != nil {
		t.Fatalf("newApp() error = %v", err)
	}
	h := rentest.Render(t, provider, rentest.Size{Width: 100, Height: 34})
	t.Cleanup(h.Close)
	return h, app
}

func TestCodexWelcomeScreen(t *testing.T) {
	h, app := renderCodex(t)
	for _, want := range []string{
		"OpenAI Codex (v0.0.1)",
		app.dir,
		"To get started, describe a task or try one of these commands:",
		"/status - show current session configuration",
		"Ask Codex to do anything",
		"? for shortcuts",
		"Context 0% used",
		"gpt-5-codex medium",
		"default (1/15)",
	} {
		if !h.WaitText(want) {
			t.Fatalf("screen = %q, want %q", h.Text(), want)
		}
	}
}

func TestCodexTurnRunsScriptedSteps(t *testing.T) {
	h, _ := renderCodex(t)
	h.Type("run the tests")
	h.Key(ranch.KeyEnter)
	if !h.WaitText("Would you like to run the following command?") {
		t.Fatalf("screen = %q, want the approval menu", h.Text())
	}
	if !h.WaitText("$ go test ./...") {
		t.Fatalf("screen = %q, want the command in the approval menu", h.Text())
	}
	if !h.WaitText("• Working") {
		t.Fatalf("screen = %q, want the transcript left visible above the approval menu", h.Text())
	}
	if strings.Contains(h.Text(), "? for shortcuts") {
		t.Fatalf("screen = %q, want the composer and footer replaced by the approval menu", h.Text())
	}
	h.Key(ranch.KeyEnter)
	if !h.WaitText("Explored") {
		t.Fatalf("screen = %q, want the Explored cell", h.Text())
	}
	if !h.WaitText("Read examples/ai-chat/main.go") {
		t.Fatalf("screen = %q, want the explored file", h.Text())
	}
	if !h.WaitText("Ran go test ./...") {
		t.Fatalf("screen = %q, want the finished command row", h.Text())
	}
	if !h.WaitText("ok github.com/bluespada/ranch-ui-kit/components") {
		t.Fatalf("screen = %q, want the command output", h.Text())
	}
	if !h.WaitText("Worked for") {
		t.Fatalf("screen = %q, want the finished turn status line", h.Text())
	}
	if !h.WaitText("The test suite passes") {
		t.Fatalf("screen = %q, want the settled answer", h.Text())
	}
}

func TestCodexStreamsWithoutApproval(t *testing.T) {
	h, app := renderCodex(t)
	app.store.Update(func(s *state) { s.AutoApprove = true })
	h.Type("run the tests")
	if !app.OnKey(ranch.Key{Code: ranch.KeyEnter}) {
		t.Fatal("OnKey(Enter) = false, want the prompt submitted")
	}
	if !h.WaitText("› run the tests") {
		t.Fatalf("screen = %q, want the user prompt row", h.Text())
	}
	if !h.WaitText("Working (") {
		t.Fatalf("screen = %q, want the working row", h.Text())
	}
	if !h.WaitFor(func() bool { return !strings.Contains(h.Text(), "To get started") }) {
		t.Fatalf("screen = %q, want the getting-started block gone after the first prompt", h.Text())
	}
	if !h.WaitText("Explored") {
		t.Fatalf("screen = %q, want the Explored cell", h.Text())
	}
	if !h.WaitText("Running go test ./...") {
		t.Fatalf("screen = %q, want the running command row", h.Text())
	}
	if !h.WaitText("Ran go test ./...") {
		t.Fatalf("screen = %q, want the finished command row", h.Text())
	}
	if !h.WaitText("Worked for") {
		t.Fatalf("screen = %q, want the finished turn status line", h.Text())
	}
	if !h.WaitText("The test suite passes") {
		t.Fatalf("screen = %q, want the settled answer", h.Text())
	}
}

func TestCodexComposerMultiline(t *testing.T) {
	h, app := renderCodex(t)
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
	h.Key(ranch.KeyEnter)
	if !h.WaitText("Would you like to run the following command?") {
		t.Fatalf("screen = %q, want enter to submit the multiline prompt", h.Text())
	}
	if !h.WaitText("second line") {
		t.Fatalf("screen = %q, want the multiline prompt in the transcript", h.Text())
	}
	if got := app.store.Get().Draft; got != "" {
		t.Fatalf("draft = %q, want the draft cleared after submit", got)
	}
}

func TestCodexEscDeclinesApproval(t *testing.T) {
	h, app := renderCodex(t)
	h.Type("run the tests")
	h.Key(ranch.KeyEnter)
	if !h.WaitText("Would you like to run the following command?") {
		t.Fatalf("screen = %q, want the approval menu", h.Text())
	}
	h.Key(ranch.KeyEsc)
	if !h.WaitText("Declined") {
		t.Fatalf("screen = %q, want the declined status line", h.Text())
	}
	if app.busy() {
		t.Fatal("turn still busy after declining the command")
	}
}

func TestCodexEscInterruptsWorkingTurn(t *testing.T) {
	h, app := renderCodex(t)
	h.Type("run the tests")
	app.OnKey(ranch.Key{Code: ranch.KeyEnter})
	if !h.WaitText("Working (") {
		t.Fatalf("screen = %q, want the working row", h.Text())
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

func TestCodexCtrlTCyclesThemes(t *testing.T) {
	h, _ := renderCodex(t)
	if !h.WaitText("default (1/15)") {
		t.Fatalf("screen = %q, want the default theme label", h.Text())
	}
	h.Press(ranch.Key{Code: ranch.KeyT, Mods: ranch.ModCtrl})
	if !h.WaitText("tokyo-night (2/15)") {
		t.Fatalf("screen = %q, want the tokyo-night theme after ctrl+t", h.Text())
	}
}

func TestCodexSlashMenuFiltersCommands(t *testing.T) {
	h, _ := renderCodex(t)
	h.Type("/")
	if !h.WaitText("› /init") {
		t.Fatalf("screen = %q, want the slash-command menu", h.Text())
	}
	h.Type("st")
	if !h.WaitFor(func() bool {
		text := h.Text()
		return strings.Contains(text, "› /status") && !strings.Contains(text, "› /init")
	}) {
		t.Fatalf("screen = %q, want the menu filtered to /status", h.Text())
	}
	h.Key(ranch.KeyEnter)
	if !h.WaitText("› /st") {
		t.Fatalf("screen = %q, want the command prompt row", h.Text())
	}
	if !h.WaitText("model: gpt-5-codex medium") {
		t.Fatalf("screen = %q, want the /status reply", h.Text())
	}
}

func TestCodexAlwaysApprovalSkipsTheMenu(t *testing.T) {
	h, app := renderCodex(t)
	h.Type("run the tests")
	h.Key(ranch.KeyEnter)
	if !h.WaitText("Would you like to run the following command?") {
		t.Fatalf("screen = %q, want the approval menu", h.Text())
	}
	h.Key(ranch.KeyDown)
	h.Key(ranch.KeyEnter)
	if !h.WaitText("Explored") {
		t.Fatalf("screen = %q, want the approved turn to run", h.Text())
	}
	if !app.store.Get().AutoApprove {
		t.Fatal("AutoApprove = false after choosing yes, and don't ask again")
	}
	if !h.WaitText("Worked for") {
		t.Fatalf("screen = %q, want the first turn to finish", h.Text())
	}

	h.Type("run them again")
	app.OnKey(ranch.Key{Code: ranch.KeyEnter})
	if !h.WaitFor(func() bool {
		turns := app.store.Get().Turns
		return len(turns) == 2 && turns[1].Phase == phaseCommand
	}) {
		t.Fatalf("second turn = %+v, want the command phase without an approval", app.store.Get().Turns)
	}
	if strings.Contains(h.Text(), "Would you like to run the following command?") {
		t.Fatalf("screen = %q, want the approval menu skipped", h.Text())
	}
}

func TestCodexTallTranscriptClipsAndFollows(t *testing.T) {
	provider, app, err := newApp()
	if err != nil {
		t.Fatalf("newApp() error = %v", err)
	}
	app.store.Update(func(s *state) {
		for i := 1; i <= 3; i++ {
			s.Turns = append(s.Turns, turn{
				Prompt: fmt.Sprintf("prompt number %d", i),
				Phase:  phaseDone,
				Tick:   tickEnd,
				At:     "18:27",
			})
		}
	})
	h := rentest.Render(t, provider, rentest.Size{Width: 100, Height: 34})
	t.Cleanup(h.Close)
	if !h.WaitText("Ask Codex to do anything") {
		t.Fatalf("screen = %q, want the composer kept at the bottom", h.Text())
	}
	if !h.WaitText("? for shortcuts") {
		t.Fatalf("screen = %q, want the footer kept at the bottom", h.Text())
	}
	if !h.WaitText("prompt number 3") {
		t.Fatalf("screen = %q, want the newest turn pinned in view", h.Text())
	}
	if strings.Contains(h.Text(), "› prompt number 1") {
		t.Fatalf("screen = %q, want the oldest turn scrolled out of the transcript", h.Text())
	}
}

func TestAdvanceTimelinePhases(t *testing.T) {
	app := &App{
		store:  ranch.NewStore(state{Turns: []turn{{Prompt: "hi", Phase: phaseWorking}}}),
		follow: components.NewFollower(ranch.NewStore(0)),
	}
	if app.advance(1) {
		t.Fatal("advance(1) = true, want the timeline to keep running")
	}
	if !app.advance(tickApproval) {
		t.Fatal("advance(tickApproval) = false, want the timeline paused for approval")
	}
	if got := app.store.Get().Turns[0].Phase; got != phaseApproval {
		t.Fatalf("phase = %v, want phaseApproval", got)
	}
	app.store.Update(func(s *state) { s.Turns[0].Phase = phaseCommand })
	for tick := tickApproval + 1; tick < tickCommandDone; tick++ {
		if app.advance(tick) {
			t.Fatalf("advance(%d) = true, want the command phase to run", tick)
		}
	}
	if app.advance(tickCommandDone) {
		t.Fatal("advance(tickCommandDone) = true, want the answer phase to begin")
	}
	if got := app.store.Get().Turns[0].Phase; got != phaseAnswer {
		t.Fatalf("phase = %v, want phaseAnswer", got)
	}
	for tick := tickCommandDone + 1; tick < tickEnd; tick++ {
		if app.advance(tick) {
			t.Fatalf("advance(%d) = true, want the answer phase to run", tick)
		}
	}
	if !app.advance(tickEnd) {
		t.Fatal("advance(tickEnd) = false, want the timeline finished")
	}
	if got := app.store.Get().Turns[0].Phase; got != phaseDone {
		t.Fatalf("phase = %v, want phaseDone", got)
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

func TestElapsedSeconds(t *testing.T) {
	if got := elapsedSeconds(0); got != 0 {
		t.Fatalf("elapsedSeconds(0) = %d, want 0", got)
	}
	if got := elapsedSeconds(31); got != 1 {
		t.Fatalf("elapsedSeconds(31) = %d, want 1", got)
	}
}
