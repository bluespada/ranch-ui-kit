package components

import "github.com/bluespada/ranch"

// Follower pins a scroll store to the end of content that keeps growing. A
// wheel scroll leaves the offset above the end while the content height and
// the viewport stay the same, which releases the pin until the view reaches
// the end again or Pin is called.
type Follower struct {
	Offset   *ranch.Store[int]
	height   int
	viewport int
	pinned   bool
}

// NewFollower returns a follower pinned to the end of offset.
func NewFollower(offset *ranch.Store[int]) *Follower {
	return &Follower{Offset: offset, pinned: true}
}

// Pin moves the view to the end on the next Follow and keeps it following.
func (f *Follower) Pin() {
	f.pinned = true
	f.height, f.viewport = -1, -1
}

// Follow pins the offset to the end for a content height and viewport height,
// and releases the pin when a scroll moved the view above the end.
func (f *Follower) Follow(height, viewport int) {
	end := max(height-viewport, 0)
	if !f.pinned {
		f.pinned = f.Offset.Get() >= end
		return
	}
	if height == f.height && viewport == f.viewport && f.Offset.Get() < end {
		f.pinned = false
		return
	}
	f.height, f.viewport = height, viewport
	f.Offset.Set(end)
}
