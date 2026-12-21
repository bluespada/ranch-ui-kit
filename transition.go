package uikit

// Transition selects how a new page animates in over the page it covers. The
// provider stores the choice so pages built on the kit animate the same way;
// ranch.Push itself draws pages without an animation.
type Transition uint8

const (
	// TransitionNone swaps pages with no animation.
	TransitionNone Transition = iota
	// TransitionFade fades the new page in over the old one.
	TransitionFade
	// TransitionSlide slides the new page in from the right edge.
	TransitionSlide
	// TransitionZoom scales the new page up from the center.
	TransitionZoom
	// TransitionCupertino slides the new page over the old one while the old
	// page shifts slightly left, like a phone navigation stack.
	TransitionCupertino
)

// String returns the transition name used in labels and options.
func (t Transition) String() string {
	switch t {
	case TransitionFade:
		return "fade"
	case TransitionSlide:
		return "slide"
	case TransitionZoom:
		return "zoom"
	case TransitionCupertino:
		return "cupertino"
	default:
		return "none"
	}
}
