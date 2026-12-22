package components

import (
	"math"
	"strings"
	"testing"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch/pkg/rentest"
)

func TestSliderKeysStepAndClamp(t *testing.T) {
	value := 0.5
	s := Slider{
		Value:    value,
		Width:    11,
		Label:    true,
		OnChange: func(next float64) { value = next },
	}
	if screen := renderElement(t, s); !strings.Contains(screen, "●") || !strings.Contains(screen, "50%") {
		t.Fatalf("screen = %q, want a knob and 50%%", screen)
	}
	if !s.OnKey(ranch.Key{Code: ranch.KeyRight}) {
		t.Fatal("Right not handled")
	}
	if math.Abs(value-0.55) > 1e-9 {
		t.Fatalf("value = %v, want 0.55", value)
	}
	s.Value = value
	if !s.OnKey(ranch.Key{Code: ranch.KeyEnd}) || value != 1 {
		t.Fatalf("End: value = %v, want 1", value)
	}
	s.Value = 1
	if s.OnKey(ranch.Key{Code: ranch.KeyRight}) {
		t.Fatal("Right at max reported handled")
	}
	if !s.OnKey(ranch.Key{Code: ranch.KeyHome}) || value != 0 {
		t.Fatalf("Home: value = %v, want 0", value)
	}
	s.Value = 0
	if s.OnKey(ranch.Key{Code: ranch.KeyLeft}) {
		t.Fatal("Left at min reported handled")
	}
	s.Value = 0.5
	if !s.OnKey(ranch.Key{Code: ranch.KeyPgUp}) || math.Abs(value-0.6) > 1e-9 {
		t.Fatalf("PgUp: value = %v, want 0.6", value)
	}
	s.Value = 0.5
	if !s.OnKey(ranch.Key{Code: ranch.KeyPgDown}) || math.Abs(value-0.4) > 1e-9 {
		t.Fatalf("PgDown: value = %v, want 0.4", value)
	}
}

func TestSliderClickSelectsPosition(t *testing.T) {
	value := 0.0
	s := Slider{
		Value:    value,
		Width:    11,
		OnChange: func(next float64) { value = next },
	}
	h := rentest.Render(t, s, rentest.Size{Width: 20, Height: 3})
	defer h.Close()
	if !h.WaitText("●") {
		t.Fatalf("screen = %q, want the slider knob", h.Text())
	}
	h.Click(10, 0)
	if !h.WaitFor(func() bool { return value == 1 }) {
		t.Fatalf("value = %v, want 1 after clicking the last cell", value)
	}
}

func TestSliderDisabledIgnoresInput(t *testing.T) {
	s := Slider{Disabled: true, OnChange: func(float64) { t.Fatal("disabled slider changed") }}
	if s.OnKey(ranch.Key{Code: ranch.KeyRight}) {
		t.Fatal("disabled slider handled Right")
	}
}

func TestSliderFocusGatesKeys(t *testing.T) {
	focus := ranch.NewFocus("first", "second")
	var first, second bool
	firstSlider := Slider{ID: "first", Focus: focus, Value: 0.5, OnChange: func(float64) { first = true }}
	secondSlider := Slider{ID: "second", Focus: focus, Value: 0.5, OnChange: func(float64) { second = true }}
	if !firstSlider.OnKey(ranch.Key{Code: ranch.KeyRight}) || !first {
		t.Fatal("focused slider did not take Right")
	}
	if secondSlider.OnKey(ranch.Key{Code: ranch.KeyRight}) {
		t.Fatal("unfocused slider took Right")
	}
	if second {
		t.Fatal("unfocused slider changed")
	}
}
