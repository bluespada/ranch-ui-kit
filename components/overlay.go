package components

import "github.com/bluespada/ranch"

// Overlay paints Child through a painter overlay. The overlay fills any
// foreground or background a cell leaves unset and adds its attributes, so a
// page can be muted behind a dialog without rebuilding its child styles.
type Overlay struct {
	// Child is the content painted under the overlay.
	Child ranch.Element
	// Style is the overlay. Zero paints Child unchanged.
	Style ranch.Style
}

// Measure implements ranch.Element by measuring the child.
func (o Overlay) Measure(c ranch.Constraints) ranch.Size {
	if o.Child == nil {
		return ranch.Size{}
	}
	return o.Child.Measure(c)
}

// Paint implements ranch.Element by painting the child under the overlay.
func (o Overlay) Paint(p *ranch.Painter) {
	if o.Child == nil {
		return
	}
	previous := p.Advanced().Overlay()
	p.Advanced().SetOverlay(o.Style)
	defer p.Advanced().SetOverlay(previous)
	p.Child(o.Child, ranch.Rect{Width: p.Size().Width, Height: p.Size().Height})
}
