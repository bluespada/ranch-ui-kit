package components

import "github.com/bluespada/ranch"

// TabVariant selects how a Tabs bar draws its tabs.
type TabVariant uint8

const (
	// TabVariantUnderline is the zero value: the active tab is bold, accent
	// colored, and underlined.
	TabVariantUnderline TabVariant = iota
	// TabVariantBoxed pads each tab like a card without a border. The active
	// tab fills with the accent background and its text uses the background
	// color; inactive tabs draw plain foreground labels.
	TabVariantBoxed
)

// Tab is one page of a Tabs control.
type Tab struct {
	// Label is the text of the tab button.
	Label string
	// Content is drawn under the tab bar while the tab is active.
	Content ranch.Element
	// Disabled mutes the tab and skips it during keyboard navigation.
	Disabled bool
}

// Tabs is a controlled tab bar with its active page. Active is the index into
// Tabs and OnChange receives the requested index.
//
// Left and Right move between enabled tabs and call OnChange; a click selects
// a tab and focuses the bar. The bar is one focus stop through Focus and ID.
type Tabs struct {
	// Tabs are the pages in display order.
	Tabs []Tab
	// Active is the index of the shown tab.
	Active int
	// Focus and ID connect the bar to a focus manager. Nil Focus means the
	// bar is always active.
	Focus *ranch.Focus
	ID    string
	// OnChange receives the newly active index.
	OnChange func(index int)
	// Variant selects how the tab buttons are drawn. Zero is
	// TabVariantUnderline.
	Variant TabVariant
	// Style is the palette. Zero uses DefaultTextStyle.
	Style TextStyle
}

// Measure implements ranch.Element by measuring the bar and active page.
func (t Tabs) Measure(constraints ranch.Constraints) ranch.Size {
	return t.tree().Measure(constraints)
}

// Paint implements ranch.Element by painting the bar and active page.
func (t Tabs) Paint(p *ranch.Painter) {
	p.Child(t.tree(), ranch.Rect{Width: p.Size().Width, Height: p.Size().Height})
}

// OnKey implements ranch.KeyHandler: left and right select the previous and
// next enabled tab.
func (t Tabs) OnKey(key ranch.Key) bool {
	if !keyPress(key) || !controlActive(t.Focus, t.ID) {
		return false
	}
	switch key.Code {
	case ranch.KeyLeft:
		return t.move(-1)
	case ranch.KeyRight:
		return t.move(1)
	}
	return false
}

// move selects the enabled tab delta places from the active one, stops at the
// ends, and reports whether the active tab moved.
func (t Tabs) move(delta int) bool {
	for i := t.Active + delta; i >= 0 && i < len(t.Tabs); i += delta {
		if !t.Tabs[i].Disabled {
			t.selectIndex(i)
			return true
		}
	}
	return false
}

// selectIndex requests index and focuses the bar.
func (t Tabs) selectIndex(index int) {
	focusControl(t.Focus, t.ID)
	if index == t.Active || t.OnChange == nil {
		return
	}
	t.OnChange(index)
}

// tree draws the tab bar and the active page.
func (t Tabs) tree() ranch.Element {
	style := styleOrDefault(t.Style)
	buttons := make([]ranch.Element, len(t.Tabs))
	for i, tab := range t.Tabs {
		active := i == t.Active
		button := t.tabButton(tab, active, style)
		if !tab.Disabled {
			index := i
			button.OnClick = func() { t.selectIndex(index) }
		}
		buttons[i] = button
	}
	children := []ranch.Element{ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1},
		Children: buttons,
	}}
	if t.Active >= 0 && t.Active < len(t.Tabs) && t.Tabs[t.Active].Content != nil {
		children = append(children, t.Tabs[t.Active].Content)
	}
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol, Gap: 1},
		Children: children,
	}
}

// tabButton draws one tab as an underlined label or a filled card, depending
// on Variant.
func (t Tabs) tabButton(tab Tab, active bool, style TextStyle) ranch.Box {
	if t.Variant == TabVariantBoxed {
		box := ranch.BoxStyle{
			Flex:    ranch.StyleFlexRow,
			Padding: ranch.Padding{Left: 1, Right: 1},
		}
		text := ranch.TextStyle{Color: style.Foreground}
		switch {
		case active && !tab.Disabled:
			box.Background = style.Bar
			text = ranch.TextStyle{Color: style.Background, Bold: true}
		case tab.Disabled:
			text.Color = style.Muted
		}
		return ranch.Box{
			Style:    box,
			Children: []ranch.Element{ranch.Text{Style: text, Child: tab.Label}},
		}
	}
	color, bold, underline := style.Foreground, false, false
	if active {
		color, bold, underline = style.Bar, true, true
	}
	if tab.Disabled {
		color, bold, underline = style.Muted, false, false
	}
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexRow},
		Children: []ranch.Element{ranch.Text{Style: ranch.TextStyle{Color: color, Bold: bold, Underline: underline}, Child: tab.Label}},
	}
}
