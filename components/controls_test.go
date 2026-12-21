package components

import (
	"strings"
	"testing"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch/pkg/rentest"
)

func TestControlGlyphsAreSingleCell(t *testing.T) {
	for _, glyph := range []string{"▾", "▸", "▴", "›", "•", "●", "○", "☐", "☑", "☒"} {
		if w := ranch.StringWidth(glyph); w != 1 {
			t.Errorf("control glyph %q width = %d, want 1", glyph, w)
		}
	}
}

func TestCheckboxTogglesWithKeysAndClicks(t *testing.T) {
	checked := false
	box := Checkbox{
		Label:    "Email updates",
		OnChange: func(next bool) { checked = next },
	}
	h := rentest.Render(t, box, rentest.Size{Width: 40, Height: 4})
	defer h.Close()
	if !h.WaitText("☐  Email updates") {
		t.Fatalf("screen = %q, want an unchecked checkbox", h.Text())
	}
	h.Key(ranch.KeySpace)
	if !checked {
		t.Fatal("Space did not check the checkbox")
	}
	checked = false
	h.Key(ranch.KeyEnter)
	if !checked {
		t.Fatal("Enter did not check the checkbox")
	}
	h.Click(2, 0)
	if !checked {
		t.Fatal("click did not check the checkbox")
	}
}

func TestDisabledCheckboxIgnoresInput(t *testing.T) {
	box := Checkbox{
		Label:    "Locked",
		Disabled: true,
		OnChange: func(bool) { t.Fatal("disabled checkbox changed") },
	}
	if box.OnKey(ranch.Key{Code: ranch.KeySpace}) {
		t.Fatal("disabled checkbox handled Space, want false")
	}
}

func TestSwitchTogglesWithSpace(t *testing.T) {
	on := false
	sw := Switch{Label: "Stream", OnChange: func(next bool) { on = next }}
	h := rentest.Render(t, sw, rentest.Size{Width: 40, Height: 4})
	defer h.Close()
	if !h.WaitText("○ Stream") {
		t.Fatalf("screen = %q, want an off switch", h.Text())
	}
	h.Key(ranch.KeySpace)
	if !on {
		t.Fatal("Space did not turn the switch on")
	}
}

func TestRadioGroupArrowsSelectOptions(t *testing.T) {
	value := "a"
	group := RadioGroup{
		Options: []RadioOption{
			{Value: "a", Label: "Alpha"},
			{Value: "b", Label: "Beta"},
			{Value: "c", Label: "Gamma", Disabled: true},
		},
		Value:    "a",
		OnChange: func(next string) { value = next },
	}
	if !strings.Contains(renderElement(t, group), "☑  Alpha") {
		t.Fatalf("screen = %q, want Alpha selected", renderElement(t, group))
	}
	if !group.OnKey(ranch.Key{Code: ranch.KeyDown}) {
		t.Fatal("Down not handled")
	}
	if value != "b" {
		t.Fatalf("value = %q, want b after Down", value)
	}
	value = "b"
	group.Value = "b"
	if group.OnKey(ranch.Key{Code: ranch.KeyDown}) {
		t.Fatal("Down past the last enabled option reported handled")
	}
	if value != "b" {
		t.Fatalf("value = %q, want b to stay put over the disabled option", value)
	}
}

func TestSelectOpensMovesAndCloses(t *testing.T) {
	value, open := "a", false
	sel := Select{
		Options: []SelectOption{
			{Value: "a", Label: "Alpha"},
			{Value: "b", Label: "Beta"},
		},
		Value:        "a",
		OnChange:     func(next string) { value = next },
		OnOpenChange: func(next bool) { open = next },
	}
	sel.Open = false
	if !sel.OnKey(ranch.Key{Code: ranch.KeyEnter}) || !open {
		t.Fatal("Enter did not open the select")
	}
	sel.Open = true
	if !sel.OnKey(ranch.Key{Code: ranch.KeyDown}) || value != "b" {
		t.Fatalf("Down: value = %q, want b", value)
	}
	if !sel.OnKey(ranch.Key{Code: ranch.KeyEnter}) || open {
		t.Fatal("Enter did not close the select")
	}
	rendered := renderElement(t, Select{Options: sel.Options, Value: "b", Open: true})
	if !strings.Contains(rendered, "Beta") || !strings.Contains(rendered, "›") {
		t.Fatalf("screen = %q, want the open list with Beta selected", rendered)
	}
}

func TestFieldDrawsLabelRequiredAndError(t *testing.T) {
	screen := renderElement(t, Field{
		Label:    "Email",
		Required: true,
		Error:    "address is invalid",
		Child:    ranch.Text{Child: "☐ Subscribe"},
	})
	for _, want := range []string{"Email *", "☐ Subscribe", "! address is invalid"} {
		if !strings.Contains(screen, want) {
			t.Fatalf("screen = %q, want %q", screen, want)
		}
	}
	withDescription := renderElement(t, Field{Label: "Email", Description: "We only send receipts.", Child: ranch.Text{Child: "x"}})
	if !strings.Contains(withDescription, "We only send receipts.") {
		t.Fatalf("screen = %q, want the description", withDescription)
	}
}

func TestTabsMoveWithArrows(t *testing.T) {
	active := 0
	tabs := Tabs{
		Tabs: []Tab{
			{Label: "Form", Content: ranch.Text{Child: "form page"}},
			{Label: "Tree", Content: ranch.Text{Child: "tree page"}},
		},
		Active:   0,
		OnChange: func(index int) { active = index },
	}
	screen := renderElement(t, tabs)
	if !strings.Contains(screen, "form page") {
		t.Fatalf("screen = %q, want the form page", screen)
	}
	if !tabs.OnKey(ranch.Key{Code: ranch.KeyRight}) || active != 1 {
		t.Fatalf("active = %d, want 1 after Right", active)
	}
	tabs.Active = 1
	screen = renderElement(t, tabs)
	if !strings.Contains(screen, "tree page") {
		t.Fatalf("screen = %q, want the tree page", screen)
	}
	if tabs.OnKey(ranch.Key{Code: ranch.KeyRight}) {
		t.Fatal("Right past the last tab reported handled")
	}
}

func TestTreeNavigatesAndToggles(t *testing.T) {
	selected := "root"
	expanded := map[string]bool{}
	tree := Tree{
		Items: []TreeItem{
			{ID: "root", Label: "project", Children: []TreeItem{
				{ID: "a", Label: "README.md"},
				{ID: "b", Label: "main.go"},
			}},
			{ID: "other", Label: "other"},
		},
		Expanded: expanded,
		Selected: selected,
		OnSelect: func(id string) { selected = id },
		OnToggle: func(id string, open bool) { expanded[id] = open },
	}
	screen := renderElement(t, tree)
	if !strings.Contains(screen, "▸ project") {
		t.Fatalf("screen = %q, want the collapsed project row", screen)
	}
	if !tree.OnKey(ranch.Key{Code: ranch.KeyRight}) || !expanded["root"] {
		t.Fatalf("Right did not expand project: expanded = %v", expanded)
	}
	screen = renderElement(t, tree)
	if !strings.Contains(screen, "▾ project") || !strings.Contains(screen, "README.md") {
		t.Fatalf("screen = %q, want the expanded project with children", screen)
	}
	if !tree.OnKey(ranch.Key{Code: ranch.KeyDown}) || selected != "a" {
		t.Fatalf("selected = %q, want a after Down", selected)
	}
	tree.Selected = "a"
	if !tree.OnKey(ranch.Key{Code: ranch.KeyLeft}) || selected != "root" {
		t.Fatalf("selected = %q, want root after Left on a child", selected)
	}
	tree.Selected = "root"
	if !tree.OnKey(ranch.Key{Code: ranch.KeyLeft}) || expanded["root"] {
		t.Fatalf("Left did not collapse project: expanded = %v", expanded)
	}
}

func TestTreeSkipsDisabledNodes(t *testing.T) {
	selected := "a"
	tree := Tree{
		Items: []TreeItem{
			{ID: "a", Label: "first"},
			{ID: "b", Label: "disabled", Disabled: true},
			{ID: "c", Label: "third"},
		},
		Selected: "a",
		OnSelect: func(id string) { selected = id },
	}
	tree.OnKey(ranch.Key{Code: ranch.KeyDown})
	if selected != "c" {
		t.Fatalf("selected = %q, want c past the disabled node", selected)
	}
}

func TestFocusGatesControls(t *testing.T) {
	focus := ranch.NewFocus("first", "second")
	var first, second bool
	box := Checkbox{ID: "second", Focus: focus, OnChange: func(bool) { second = true }}
	firstBox := Checkbox{ID: "first", Focus: focus, OnChange: func(bool) { first = true }}
	if firstBox.OnKey(ranch.Key{Code: ranch.KeySpace}) != true || !first {
		t.Fatal("focused checkbox did not take Space")
	}
	if box.OnKey(ranch.Key{Code: ranch.KeySpace}) {
		t.Fatal("unfocused checkbox took Space")
	}
	if second {
		t.Fatal("unfocused checkbox changed")
	}
}

// renderElement paints element as the whole screen and returns its text.
func renderElement(t *testing.T, element ranch.Element) string {
	t.Helper()
	h := rentest.Render(t, element, rentest.Size{Width: 50, Height: 10})
	defer h.Close()
	h.WaitFor(func() bool { return strings.TrimSpace(h.Text()) != "" })
	return h.Text()
}
