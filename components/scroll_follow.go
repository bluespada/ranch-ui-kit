package components

import "github.com/bluespada/ranch"

// followState is the follower's remembered content height, viewport height,
// and whether it stays pinned to the end.
type followState struct {
	height   int
	viewport int
	pinned   bool
}

// Follower pins a scroll store to the end of content that keeps growing. A
// wheel scroll leaves the offset above the end while the content height and
// the viewport stay the same, which releases the pin until the view reaches
// the end again or Pin is called.
type Follower struct {
	Offset *ranch.Store[int]
	state  *ranch.Store[followState]
}

// NewFollower returns a follower pinned to the end of offset.
func NewFollower(offset *ranch.Store[int]) *Follower {
	return &Follower{
		Offset: offset,
		state:  ranch.NewStore(followState{pinned: true, height: -1, viewport: -1}),
	}
}

// Pin moves the view to the end on the next Follow and keeps it following.
func (f *Follower) Pin() {
	if f == nil || f.state == nil {
		return
	}
	f.state.Update(func(state *followState) {
		state.pinned = true
		state.height, state.viewport = -1, -1
	})
}

// Follow pins the offset to the end for a content height and viewport height,
// and releases the pin when a scroll moved the view above the end.
func (f *Follower) Follow(height, viewport int) {
	if f == nil || f.state == nil {
		return
	}
	end := max(height-viewport, 0)
	state := f.state.Get()
	if !state.pinned {
		if f.Offset.Get() >= end {
			f.state.Update(func(state *followState) { state.pinned = true })
		}
		return
	}
	if height == state.height && viewport == state.viewport {
		if f.Offset.Get() < end {
			f.state.Update(func(state *followState) { state.pinned = false })
		}
		return
	}
	f.state.Update(func(state *followState) {
		state.height, state.viewport = height, viewport
	})
	if f.Offset.Get() != end {
		f.Offset.Set(end)
	}
}
