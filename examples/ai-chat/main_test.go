package main

import (
	"strings"
	"testing"
	"time"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch/pkg/rentest"
)

func renderChat(t *testing.T) (*rentest.Handle, *App) {
	t.Helper()
	provider, app, err := newApp()
	if err != nil {
		t.Fatalf("newApp() error = %v", err)
	}
	h := rentest.Render(t, provider, rentest.Size{Width: 90, Height: 30})
	t.Cleanup(h.Close)
	return h, app
}

func TestAiChatPushesMessagesInOrder(t *testing.T) {
	h, _ := renderChat(t)
	if strings.Contains(h.Text(), "read_file") {
		t.Fatalf("screen = %q, want no tool call before the timeline starts", h.Text())
	}
	if !h.WaitFor(func() bool { return strings.Contains(h.Text(), "Can you inspect") }) {
		t.Fatalf("screen = %q, want the user question", h.Text())
	}
	if !h.WaitFor(func() bool { return strings.Contains(h.Text(), "read_file") }) {
		t.Fatalf("screen = %q, want the read_file tool call", h.Text())
	}
	if !h.WaitFor(func() bool { return strings.Contains(h.Text(), "✓ done") }) {
		t.Fatalf("screen = %q, want the first tool call to finish", h.Text())
	}
	if !h.WaitFor(func() bool { return strings.Contains(h.Text(), "3 matches") }) {
		t.Fatalf("screen = %q, want the grep result", h.Text())
	}
	if !h.WaitFor(func() bool { return strings.Contains(h.Text(), "I inspected") }) {
		t.Fatalf("screen = %q, want the streaming answer", h.Text())
	}
}

func TestToolElapsedFreezesOnDone(t *testing.T) {
	spec := toolCalls[0]
	running := toolElapsed(spec, spec.start+5)
	done := toolElapsed(spec, spec.done)
	later := toolElapsed(spec, spec.done+50)
	if done <= running {
		t.Fatalf("done elapsed = %v, want more than running elapsed %v", done, running)
	}
	if done != later {
		t.Fatalf("elapsed after done = %v, want it frozen at %v", later, done)
	}
	if got := toolElapsed(spec, spec.start); got != time.Millisecond {
		t.Fatalf("elapsed on start = %v, want 1ms so the label shows on arrival", got)
	}
}

func TestAiChatDrawsRoleGutters(t *testing.T) {
	h, _ := renderChat(t)
	if !h.WaitText("›  Can you inspect") {
		t.Fatalf("screen = %q, want the user gutter before the question", h.Text())
	}
	if !h.WaitText("• Planning") {
		t.Fatalf("screen = %q, want the assistant gutter before Planning", h.Text())
	}
	if !h.WaitText("• read_file") {
		t.Fatalf("screen = %q, want the tool gutter before read_file", h.Text())
	}
}

// waitFramesIdle waits until no frame completed for quiet, so an animation that
// settles under load does not make a fixed sleep flaky.
func waitFramesIdle(h *rentest.Handle, quiet time.Duration) bool {
	deadline := time.Now().Add(6 * time.Second)
	last := h.Frames()
	stableSince := time.Now()
	for time.Now().Before(deadline) {
		time.Sleep(25 * time.Millisecond)
		now := h.Frames()
		if now != last {
			last = now
			stableSince = time.Now()
			continue
		}
		if time.Since(stableSince) >= quiet {
			return true
		}
	}
	return false
}

func TestAiChatStopsAnimatingWhenFinished(t *testing.T) {
	h, _ := renderChat(t)
	for tries := 0; tries < 4; tries++ {
		if h.WaitFor(func() bool { return strings.Contains(h.Text(), "active theme.") }) {
			break
		}
		if tries == 3 {
			t.Fatalf("screen = %q, want the full answer text", h.Text())
		}
	}
	if !waitFramesIdle(h, 300*time.Millisecond) {
		t.Fatalf("frames kept growing after the transcript finished")
	}
	before := h.Frames()
	time.Sleep(300 * time.Millisecond)
	if after := h.Frames(); after != before {
		t.Fatalf("frames grew from %d to %d after finish, want the frame clock idle", before, after)
	}
}

func TestAiChatCyclesThemesAndReplays(t *testing.T) {
	h, app := renderChat(t)
	if !h.WaitText("default (1/15)") {
		t.Fatalf("screen = %q, want the default theme label", h.Text())
	}
	app.OnKey(ranch.Key{Code: ranch.KeySpace})
	if !h.WaitText("tokyo-night (2/15)") {
		t.Fatalf("screen = %q, want the tokyo-night theme after space", h.Text())
	}
	if !h.WaitFor(func() bool { return strings.Contains(h.Text(), "read_file") }) {
		t.Fatalf("screen = %q, want the tool call before replay", h.Text())
	}
	app.OnKey(ranch.Key{Code: ranch.KeyR})
	if !h.WaitFor(func() bool { return !strings.Contains(h.Text(), "read_file") }) {
		t.Fatalf("screen = %q, want r to clear the transcript", h.Text())
	}
}
