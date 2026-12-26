package components

import (
	"slices"
	"time"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch/pkg/element"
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
// its root with Wrap in Render, and calls Show to add a message. Toasts live in
// a store owned by the provider, so Show is safe from any goroutine and wakes
// the frame loop.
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

	// toasts is the provider's own store. Wrap reads it through Use so a Show
	// change wakes the loop and the frame picks up the new toast.
	toasts *ranch.Store[[]liveToast]
}

// liveToast is a queued toast with its expiry on the wall clock.
type liveToast struct {
	Toast
	expires time.Time
}

// NewToastProvider returns a provider that places toasts at position and hides
// them after duration unless a toast overrides it.
func NewToastProvider(position ToastPosition, duration time.Duration) *ToastProvider {
	return &ToastProvider{Position: position, Duration: duration, toasts: ranch.NewStore[[]liveToast](nil)}
}

// Show queues a toast. It is safe from any goroutine: the store update wakes
// the frame loop. Expired toasts are dropped here rather than in Wrap, so the
// read in Render stays pure.
func (p *ToastProvider) Show(toast Toast) {
	duration := toast.Duration
	if duration <= 0 {
		duration = p.Duration
	}
	if duration <= 0 {
		duration = 3 * time.Second
	}
	now := time.Now()
	expires := now.Add(duration)
	p.toasts.Update(func(list *[]liveToast) {
		kept := (*list)[:0]
		for _, live := range *list {
			if now.Before(live.expires) {
				kept = append(kept, live)
			}
		}
		*list = append(kept, liveToast{Toast: toast, expires: expires})
	})
}

// Wrap paints the live toasts over child and asks the engine to wake once when
// the earliest toast expires. It returns child alone when no toast is live.
func (p *ToastProvider) Wrap(child ranch.Element) ranch.Element {
	now := time.Now()
	live := liveToasts(p.toasts.Use(), now)
	if len(live) == 0 {
		return child
	}
	// width and height are captured here because the overlay is measured during
	// paint, where TerminalSize is zero.
	width := ranch.TerminalSize().Width
	height := child.Measure(ranch.Constraints{MaxWidth: width}).Height
	expiry := live[0].expires
	for _, toast := range live[1:] {
		if toast.expires.Before(expiry) {
			expiry = toast.expires
		}
	}
	return toastLayer{
		overlay: p.overlay(child, live, width, height),
		expiry:  expiry,
	}
}

// toastLayer paints the overlay and schedules one frame at the earliest expiry,
// so the frame clock stays idle while the toasts simply sit on screen.
type toastLayer struct {
	overlay ranch.Element
	expiry  time.Time
}

// Measure implements ranch.Element.
func (l toastLayer) Measure(c ranch.Constraints) ranch.Size {
	if l.overlay == nil {
		return ranch.Size{}
	}
	return l.overlay.Measure(c)
}

// Paint implements ranch.Element and schedules the expiry wake.
func (l toastLayer) Paint(p *ranch.Painter) {
	if l.overlay == nil {
		return
	}
	size := p.Size()
	p.Child(l.overlay, ranch.Rect{Width: size.Width, Height: size.Height})
	element.RequestFrameAt(p, l.expiry)
}

// liveToasts returns the toasts that have not expired at now.
func liveToasts(all []liveToast, now time.Time) []liveToast {
	kept := make([]liveToast, 0, len(all))
	for _, live := range all {
		if now.Before(live.expires) {
			kept = append(kept, live)
		}
	}
	return kept
}

// overlay stacks the live toasts over child at the configured position.
func (p *ToastProvider) overlay(child ranch.Element, live []liveToast, width, height int) ranch.Element {
	if len(live) == 0 {
		return child
	}
	style := styleOrDefault(p.Style)
	constraints := ranch.Constraints{MaxWidth: max(width-4, 1)}
	limit := height * 4 / 5
	if limit <= 0 {
		limit = 1 << 30
	}
	rows := make([]ranch.Element, 0, len(live))
	used := 0
	// The newest toasts fill the stack first, so the oldest ones hide as soon
	// as the stack would pass the height limit.
	for i := len(live) - 1; i >= 0; i-- {
		box := p.toastBox(live[i].Toast, style, width)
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
	return ranch.Stack{Children: []ranch.Element{child, p.place(stack, width)}}
}

// alignment aligns the stack against the edge the position anchors.
func (p *ToastProvider) alignment() ranch.Align {
	if p.Position == ToastTopRight || p.Position == ToastBottomRight {
		return ranch.AlignEnd
	}
	if p.Position == ToastTopCenter || p.Position == ToastBottomCenter {
		return ranch.AlignCenter
	}
	return ranch.AlignStart
}

// place anchors the stack in the child. The center positions measure the stack
// against the terminal width.
func (p *ToastProvider) place(stack ranch.Element, width int) ranch.Element {
	size := stack.Measure(ranch.Constraints{MaxWidth: max(width-4, 1)})
	center := max((width-size.Width)/2, 0)
	if p.Position == ToastTopLeft {
		return ranch.Positioned{Left: 2, Top: 1, Child: stack}
	}
	if p.Position == ToastTopCenter {
		return ranch.Positioned{Left: center, Top: 1, Child: stack}
	}
	if p.Position == ToastTopRight {
		return ranch.Positioned{Right: 2, Top: 1, Child: stack}
	}
	if p.Position == ToastBottomLeft {
		return ranch.Positioned{Left: 2, Bottom: 1, Child: stack}
	}
	if p.Position == ToastBottomCenter {
		return ranch.Positioned{Left: center, Bottom: 1, Child: stack}
	}
	return ranch.Positioned{Right: 2, Bottom: 1, Child: stack}
}

// toastBox draws one toast: an accent border, the glyph, and the message.
func (p *ToastProvider) toastBox(toast Toast, style TextStyle, terminalWidth int) ranch.Element {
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
		if terminalWidth > 0 {
			width = min(text, max(terminalWidth-4, 8))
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
