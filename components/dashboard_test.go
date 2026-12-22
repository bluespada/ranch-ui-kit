package components

import (
	"strings"
	"testing"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch/pkg/rentest"
)

func TestButtonPressesWithKeysAndClicks(t *testing.T) {
	presses := 0
	button := Button{Label: "Sign in", Primary: true, OnPress: func() { presses++ }}
	h := rentest.Render(t, button, rentest.Size{Width: 30, Height: 5})
	defer h.Close()
	if !h.WaitText("Sign in") {
		t.Fatalf("screen = %q, want the button label", h.Text())
	}
	h.Key(ranch.KeyEnter)
	if presses != 1 {
		t.Fatalf("presses = %d after Enter, want 1", presses)
	}
	h.Key(ranch.KeySpace)
	if presses != 2 {
		t.Fatalf("presses = %d after Space, want 2", presses)
	}
	h.Click(3, 1)
	if presses != 3 {
		t.Fatalf("presses = %d after click, want 3", presses)
	}
}

func TestDisabledButtonIgnoresInput(t *testing.T) {
	button := Button{Label: "Locked", Disabled: true, OnPress: func() { t.Fatal("disabled button pressed") }}
	if button.OnKey(ranch.Key{Code: ranch.KeyEnter}) {
		t.Fatal("disabled button handled Enter, want false")
	}
	if screen := renderElement(t, button); !strings.Contains(screen, "Locked") {
		t.Fatalf("screen = %q, want the label", screen)
	}
}

func TestSegmentedControlMovesSelection(t *testing.T) {
	selected := 0
	control := SegmentedControl{
		Options:  []string{"1h", "24h", "7d"},
		Selected: selected,
		OnChange: func(index int) { selected = index },
	}
	h := rentest.Render(t, control, rentest.Size{Width: 30, Height: 3})
	defer h.Close()
	if !h.WaitText("1h") || !h.WaitText("24h") || !h.WaitText("7d") {
		t.Fatalf("screen = %q, want all three segments", h.Text())
	}
	h.Key(ranch.KeyRight)
	if selected != 1 {
		t.Fatalf("selected = %d after Right, want 1", selected)
	}
	h.Click(12, 0)
	if selected != 2 {
		t.Fatalf("selected = %d after clicking the last segment, want 2", selected)
	}
}

func TestStatDrawsLabelValueAndTrend(t *testing.T) {
	screen := renderElement(t, Stat{Label: "Requests", Value: "12.4k", Trend: "▲", Delta: "12.4%"})
	for _, want := range []string{"Requests", "12.4k", "▲", "12.4%"} {
		if !strings.Contains(screen, want) {
			t.Fatalf("screen = %q, want %q", screen, want)
		}
	}
}

func TestTimelineDrawsEntries(t *testing.T) {
	timeline := Timeline{Items: []TimelineItem{
		{Time: "12:41", Title: "gateway rolled", Detail: "8 replicas ready"},
		{Time: "12:36", Glyph: "▲", Title: "billing alert", Detail: "p95 crossed 200 ms"},
	}}
	screen := renderElement(t, timeline)
	for _, want := range []string{"12:41", "gateway rolled", "8 replicas ready", "▲", "billing alert"} {
		if !strings.Contains(screen, want) {
			t.Fatalf("screen = %q, want %q", screen, want)
		}
	}
}
