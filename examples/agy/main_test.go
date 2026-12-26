package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch/pkg/rentest"
)

func renderAgy(t *testing.T) (*rentest.Handle, *App) {
	t.Helper()
	provider, app, err := newApp()
	if err != nil {
		t.Fatalf("newApp() error = %v", err)
	}
	h := rentest.Render(t, provider, rentest.Size{Width: 234, Height: 58})
	t.Cleanup(h.Close)
	return h, app
}

// waitTextLong waits for substr across several rentest wait windows.
func waitTextLong(t *testing.T, h *rentest.Handle, substr string) {
	t.Helper()
	for tries := 0; tries < 4; tries++ {
		if h.WaitText(substr) {
			return
		}
	}
	t.Fatalf("screen = %q, want %q", h.Text(), substr)
}

func TestAgyWelcomeScreen(t *testing.T) {
	h, app := renderAgy(t)
	for _, want := range []string{
		"▄▀▀▄",
		"Antigravity CLI 1.6.1",
		"google@gmail.com (Google Ultra Plan)",
		"Gemini Helium (Medium)",
		app.dir,
		strings.Repeat("─", ruleWidth),
		"? for shortcuts",
		"auto · Gemini Helium · medium",
	} {
		if !h.WaitText(want) {
			t.Fatalf("screen = %q, want %q", h.Text(), want)
		}
	}
}

func TestAgyFailedPingTurn(t *testing.T) {
	h, app := renderAgy(t)
	h.Type("ping google -c 20")
	app.OnKey(ranch.Key{Code: ranch.KeyEnter})
	for _, want := range []string{
		"> ping google -c 20",
		"● Ran (ping google -c 20) failed (ctrl+o to expand)",
		"ping google -c 20 failed with:",
		"Temporary failure in name resolution",
		"Did you mean google.com (ping google.com -c 20)?",
	} {
		if !h.WaitText(want) {
			t.Fatalf("screen = %q, want %q", h.Text(), want)
		}
	}
}

func TestAgySuccessTurnShowsStatusTaskAndSummary(t *testing.T) {
	h, app := renderAgy(t)
	h.Type("google.com")
	app.OnKey(ranch.Key{Code: ranch.KeyEnter})
	if !h.WaitFor(func() bool {
		text := h.Text()
		return strings.Contains(text, "Running command...") && strings.Contains(text, "└ Tip: Use /btw")
	}) {
		t.Fatalf("screen = %q, want the running status and tip", h.Text())
	}
	if !h.WaitText("● Ran (ping google.com -c 20) (ctrl+o to expand)") {
		t.Fatalf("screen = %q, want the tool row", h.Text())
	}
	if !h.WaitText("1 task(s) · /tasks") {
		t.Fatalf("screen = %q, want the task bar and task footer", h.Text())
	}
	if !h.WaitText("Model unavailable (attempt 1/9)") {
		t.Fatalf("screen = %q, want the model retry status", h.Text())
	}
	waitTextLong(t, h, "ping google.com -c 20 completed:")
	for _, want := range []string{
		"Target: google.com (216.239.38.120 / any-in-2678.1e100.net)",
		"Packet loss: 0% (20/20 received)",
		"Latency: 28.6 ms min / 30.4 ms avg / 34.6 ms max (mdev 1.7 ms)",
	} {
		if !h.WaitText(want) {
			t.Fatalf("screen = %q, want %q", h.Text(), want)
		}
	}
	if !h.WaitFor(func() bool { return !app.busy() }) {
		t.Fatal("turn still busy after the success timeline")
	}
}

func TestAgyCtrlOTogglesExpandedOutput(t *testing.T) {
	h, app := renderAgy(t)
	h.Type("google.com")
	app.OnKey(ranch.Key{Code: ranch.KeyEnter})
	if !h.WaitText("● Ran (ping google.com -c 20) (ctrl+o to expand)") {
		t.Fatalf("screen = %q, want the collapsed tool row", h.Text())
	}
	h.Press(ranch.Key{Code: ranch.KeyO, Mods: ranch.ModCtrl})
	if !h.WaitText("● Bash(ping google.com -c 20) (ctrl+o to collapse)") {
		t.Fatalf("screen = %q, want the expanded tool row", h.Text())
	}
	if !h.WaitText("<output +19 lines>") {
		t.Fatalf("screen = %q, want the expanded output", h.Text())
	}
	h.Press(ranch.Key{Code: ranch.KeyO, Mods: ranch.ModCtrl})
	if !h.WaitText("● Ran (ping google.com -c 20) (ctrl+o to expand)") {
		t.Fatalf("screen = %q, want the collapsed tool row again", h.Text())
	}
	if strings.Contains(h.Text(), "<output +19 lines>") {
		t.Fatalf("screen = %q, want the expanded output hidden", h.Text())
	}
}

func TestAgyComposerMultiline(t *testing.T) {
	h, app := renderAgy(t)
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
	if !h.WaitText("Running command...") {
		t.Fatalf("screen = %q, want enter to submit the multiline prompt", h.Text())
	}
	if !h.WaitText("second line") {
		t.Fatalf("screen = %q, want the multiline prompt in the transcript", h.Text())
	}
	if got := app.store.Get().Draft; got != "" {
		t.Fatalf("draft = %q, want the draft cleared after submit", got)
	}
}

func TestAgyEscCancelsRunningTurn(t *testing.T) {
	h, app := renderAgy(t)
	h.Type("google.com")
	app.OnKey(ranch.Key{Code: ranch.KeyEnter})
	if !h.WaitText("Running command...") {
		t.Fatalf("screen = %q, want the running status", h.Text())
	}
	if !app.OnKey(ranch.Key{Code: ranch.KeyEsc}) {
		t.Fatal("OnKey(Esc) = false, want the turn cancelled")
	}
	if !h.WaitText("Cancelled") {
		t.Fatalf("screen = %q, want the cancelled line", h.Text())
	}
	if app.busy() {
		t.Fatal("turn still busy after cancel")
	}
}

func TestAgyCtrlTCyclesThemes(t *testing.T) {
	h, app := renderAgy(t)
	if len(app.names) < 2 || app.names[0] != "agy" {
		t.Fatalf("theme names = %v, want agy first", app.names)
	}
	h.Press(ranch.Key{Code: ranch.KeyT, Mods: ranch.ModCtrl})
	if !h.WaitFor(func() bool { return app.theme.Get() == 1 }) {
		t.Fatalf("theme index = %d, want 1", app.theme.Get())
	}
	if app.names[1] != "default" {
		t.Fatalf("theme names = %v, want default second", app.names)
	}
}

func TestAgySlashMenuFiltersCommands(t *testing.T) {
	h, _ := renderAgy(t)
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
	if !h.WaitText("> /st") {
		t.Fatalf("screen = %q, want the command prompt row", h.Text())
	}
	if !h.WaitText("model: Gemini Helium (Medium)") {
		t.Fatalf("screen = %q, want the /status reply", h.Text())
	}
	if !h.WaitText("account: google@gmail.com (Google Ultra Plan)") {
		t.Fatalf("screen = %q, want the account in the /status reply", h.Text())
	}
	if !h.WaitText("theme: agy") {
		t.Fatalf("screen = %q, want the active theme in the /status reply", h.Text())
	}
}

func TestAgyTallTranscriptClipsAndFollows(t *testing.T) {
	provider, app, err := newApp()
	if err != nil {
		t.Fatalf("newApp() error = %v", err)
	}
	app.store.Update(func(s *state) {
		for i := 1; i <= 3; i++ {
			s.Turns = append(s.Turns, turn{
				Prompt:  fmt.Sprintf("prompt number %d", i),
				Command: commandSuccess,
				StartMs: -tickEnd * frameMs,
			})
		}
	})
	h := rentest.Render(t, provider, rentest.Size{Width: 234, Height: 30})
	t.Cleanup(h.Close)
	if !h.WaitText("auto · Gemini Helium · medium") {
		t.Fatalf("screen = %q, want the footer kept at the bottom", h.Text())
	}
	if !h.WaitText("prompt number 3") {
		t.Fatalf("screen = %q, want the newest turn pinned in view", h.Text())
	}
	if strings.Contains(h.Text(), "> prompt number 1") {
		t.Fatalf("screen = %q, want the oldest turn scrolled out of the transcript", h.Text())
	}
}

func TestAgyPhaseTimeline(t *testing.T) {
	sample := turn{Prompt: "hi", Command: commandSuccess}
	if got := sample.phaseAt(0); got != phaseRunning {
		t.Fatalf("phaseAt(0) = %v, want phaseRunning", got)
	}
	if got := sample.phaseAt(tickBackground); got != phaseBackground {
		t.Fatalf("phaseAt(tickBackground) = %v, want phaseBackground", got)
	}
	if got := sample.phaseAt(tickRetry); got != phaseRetry {
		t.Fatalf("phaseAt(tickRetry) = %v, want phaseRetry", got)
	}
	if got := sample.phaseAt(tickAnswer); got != phaseAnswer {
		t.Fatalf("phaseAt(tickAnswer) = %v, want phaseAnswer", got)
	}
	if got := sample.phaseAt(tickEnd); got != phaseDone {
		t.Fatalf("phaseAt(tickEnd) = %v, want phaseDone", got)
	}
	failed := turn{Prompt: "hi", Command: commandFailure, Failed: true}
	if got := failed.phaseAt(0); got != phaseRunning {
		t.Fatalf("failed phaseAt(0) = %v, want phaseRunning", got)
	}
	if got := failed.phaseAt(tickFail); got != phaseDone {
		t.Fatalf("failed phaseAt(tickFail) = %v, want phaseDone", got)
	}
	interrupted := turn{Prompt: "hi", Interrupted: true}
	if got := interrupted.phaseAt(0); got != phaseInterrupted {
		t.Fatalf("interrupted phaseAt(0) = %v, want phaseInterrupted", got)
	}
	info := turn{Prompt: "/status", Info: true}
	if got := info.phaseAt(0); got != phaseInfo {
		t.Fatalf("info phaseAt(0) = %v, want phaseInfo", got)
	}
}

func TestScriptFor(t *testing.T) {
	if cmd, failed := scriptFor("ping google -c 20"); !failed || cmd != commandFailure {
		t.Fatalf("scriptFor(ping google) = %q, %v, want the failure script", cmd, failed)
	}
	if cmd, failed := scriptFor("google.com"); failed || cmd != commandSuccess {
		t.Fatalf("scriptFor(google.com) = %q, %v, want the success script", cmd, failed)
	}
	if cmd, failed := scriptFor("run the tests"); failed || cmd != commandSuccess {
		t.Fatalf("scriptFor(run the tests) = %q, %v, want the success script", cmd, failed)
	}
}

func TestRetryStatusText(t *testing.T) {
	if got := retryStatusText(0); got != "Model unavailable (attempt 1/9), retrying in 55s..." {
		t.Fatalf("retryStatusText(0) = %q", got)
	}
	if got := retryStatusText(2500); got != "Model unavailable (attempt 3/9), retrying in 52s..." {
		t.Fatalf("retryStatusText(2500) = %q", got)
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
