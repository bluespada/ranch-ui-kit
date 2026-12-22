package components

import (
	"slices"
	"sync"
	"time"

	"github.com/bluespada/ranch"
)

// ToastPosition places the toast stack in the provider's child.
type ToastPosition uint8

// Toast positions.
const (
	ToastTopLeft ToastPosition = iota
	ToastTopCenter
	ToastTopRight
	ToastBottomLeft
	ToastBottomCenter
	ToastBottomRight
)

// Toast is one message shown by a ToastProvider.
type Toast struct {
	// Message is the body text.
	Message string
	// Glyph is the prefix mark. Empty uses "●".
	Glyph string
	// Color colors the glyph and the border. Zero uses Style.Bar.
	Color ranch.Color
	// Duration overrides the provider's default auto-hide duration when
	// positive.
	Duration time.Duration
}

// ToastProvider paints live toasts over its child and hides each one when its
// duration ends on the engine clock. The application keeps one provider, wraps
// its root with Wrap in Render, and calls Show to add a message.
type ToastProvider struct {
	// Position is where the stack sits in the child.
	Position ToastPosition
	// Duration is how long a toast stays up when Toast.Duration is zero.
	Duration time.Duration
	// Width is the fixed toast width in cells. Zero fits the message up to the
	// terminal width.
	Width int
	// Style is the palette. Zero uses DefaultTextStyle.
	Style TextStyle

	mu     sync.Mutex
	toasts []liveToast
	// width and height are the child's size captured during Render, because the
	// frame clock builds outside the render session where TerminalSize is zero.
	width  int
	height int
}

// liveToast is a queued toast with its expiry on the wall clock.
type liveToast struct {
	Toast
	expires time.Time
}

// NewToastProvider returns a provider that places toasts at position and hides
// them after duration unless a toast overrides it.
func NewToastProvider(position ToastPosition, duration time.Duration) *ToastProvider {
	return &ToastProvider{Position: position, Duration: duration}
}

// Show queues a toast.
func (p *ToastProvider) Show(toast Toast) {
	duration := toast.Duration
	if duration <= 0 {
		duration = p.Duration
	}
	if duration <= 0 {
		duration = 3 * time.Second
	}
	p.mu.Lock()
	p.toasts = append(p.toasts, liveToast{Toast: toast, expires: time.Now().Add(duration)})
	p.mu.Unlock()
}

// Wrap paints the live toasts over child and keeps the frame clock running
// until the last one hides. It returns child alone when no toast is live.
func (p *ToastProvider) Wrap(child ranch.Element) ranch.Element {
	now := time.Now()
	live := p.snapshot(now)
	if len(live) == 0 {
		return child
	}
	p.width = ranch.TerminalSize().Width
	p.height = child.Measure(ranch.Constraints{MaxWidth: p.width}).Height
	until := live[len(live)-1].expires.Sub(now)
	return &Tick{
		Start:   now,
		UntilMs: int(until/time.Millisecond) + 1,
		Build:   func(int) ranch.Element { return p.overlay(child) },
	}
}

// snapshot drops expired toasts and returns a copy of the live ones.
func (p *ToastProvider) snapshot(now time.Time) []liveToast {
	p.mu.Lock()
	defer p.mu.Unlock()
	kept := p.toasts[:0]
	for _, toast := range p.toasts {
		if now.Before(toast.expires) {
			kept = append(kept, toast)
		}
	}
	p.toasts = kept
	return append([]liveToast(nil), kept...)
}

// overlay stacks the live toasts over child at the configured position.
func (p *ToastProvider) overlay(child ranch.Element) ranch.Element {
	live := p.snapshot(time.Now())
	if len(live) == 0 {
		return child
	}
	style := styleOrDefault(p.Style)
	constraints := ranch.Constraints{MaxWidth: max(p.width-4, 1)}
	limit := p.height * 4 / 5
	if limit <= 0 {
		limit = 1 << 30
	}
	rows := make([]ranch.Element, 0, len(live))
	used := 0
	// The newest toasts fill the stack first, so the oldest ones hide as soon
	// as the stack would pass the height limit.
	for i := len(live) - 1; i >= 0; i-- {
		box := p.toastBox(live[i].Toast, style)
		need := box.Measure(constraints).Height
		if len(rows) > 0 {
			need++
		}
		if len(rows) > 0 && used+need > limit {
			break
		}
		used += need
		rows = append(rows, box)
	}
	slices.Reverse(rows)
	stack := ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol, Gap: 1, Align: p.alignment()},
		Children: rows,
	}
	return ranch.Stack{Children: []ranch.Element{child, p.place(stack)}}
}

// alignment aligns the stack against the edge the position anchors.
func (p *ToastProvider) alignment() ranch.Align {
	switch p.Position {
	case ToastTopRight, ToastBottomRight:
		return ranch.AlignEnd
	case ToastTopCenter, ToastBottomCenter:
		return ranch.AlignCenter
	}
	return ranch.AlignStart
}

// place anchors the stack in the child. The center positions measure the stack
// against the terminal width.
func (p *ToastProvider) place(stack ranch.Element) ranch.Element {
	width := p.width
	size := stack.Measure(ranch.Constraints{MaxWidth: max(width-4, 1)})
	center := max((width-size.Width)/2, 0)
	switch p.Position {
	case ToastTopLeft:
		return ranch.Positioned{Left: 2, Top: 1, Child: stack}
	case ToastTopCenter:
		return ranch.Positioned{Left: center, Top: 1, Child: stack}
	case ToastTopRight:
		return ranch.Positioned{Right: 2, Top: 1, Child: stack}
	case ToastBottomLeft:
		return ranch.Positioned{Left: 2, Bottom: 1, Child: stack}
	case ToastBottomCenter:
		return ranch.Positioned{Left: center, Bottom: 1, Child: stack}
	}
	return ranch.Positioned{Right: 2, Bottom: 1, Child: stack}
}

// toastBox draws one toast: an accent border, the glyph, and the message.
func (p *ToastProvider) toastBox(toast Toast, style TextStyle) ranch.Element {
	accent := toast.Color
	if accent == ranch.ColorDefault {
		accent = style.Bar
	}
	glyph := toast.Glyph
	if glyph == "" {
		glyph = "●"
	}
	spans := []ranch.Span{
		{Text: glyph + " ", Style: ranch.TextStyle{Color: accent, Bold: true}},
		{Text: toast.Message, Style: ranch.TextStyle{Color: style.Foreground}},
	}
	width := p.Width
	if width <= 0 {
		text := ranch.StringWidth(glyph+" ") + ranch.StringWidth(toast.Message) + 4
		width = text
		if p.width > 0 {
			width = min(text, max(p.width-4, 8))
		}
	}
	return ranch.Box{
		Style: ranch.BoxStyle{
			Flex:       ranch.StyleFlexRow,
			Width:      width,
			Padding:    ranch.Padding{Left: 1, Right: 1},
			Border:     ranch.BorderOutline{Variant: ranch.BorderVariantRounded},
			Color:      accent,
			Background: style.Background,
		},
		Children: []ranch.Element{
			Spans{Lines: [][]ranch.Span{spans}},
		},
	}
}
