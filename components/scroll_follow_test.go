package components

import (
	"testing"

	"github.com/bluespada/ranch"
)

func TestFollowerPinsToTheEndAndReleasesOnScroll(t *testing.T) {
	offset := ranch.NewStore(0)
	follower := NewFollower(offset)
	follower.Follow(30, 10)
	if got := offset.Get(); got != 20 {
		t.Fatalf("offset = %d, want the first end 20", got)
	}
	follower.Follow(48, 10)
	if got := offset.Get(); got != 38 {
		t.Fatalf("offset = %d, want the new end 38 after growth", got)
	}
	offset.Set(30)
	follower.Follow(48, 10)
	if got := offset.Get(); got != 30 {
		t.Fatalf("offset = %d, want the wheel position 30 kept", got)
	}
	follower.Follow(60, 10)
	if got := offset.Get(); got != 30 {
		t.Fatalf("offset = %d, want the released view left at 30", got)
	}
	offset.Set(50)
	follower.Follow(60, 10)
	follower.Follow(70, 10)
	if got := offset.Get(); got != 60 {
		t.Fatalf("offset = %d, want 60 after scrolling back to the end", got)
	}
}

func TestFollowerPinResumesAtTheEnd(t *testing.T) {
	offset := ranch.NewStore(0)
	follower := NewFollower(offset)
	follower.Follow(40, 10)
	version := offset.Version()
	follower.Follow(40, 10)
	if offset.Version() != version {
		t.Fatalf("steady Follow wrote the offset again, version %d -> %d", version, offset.Version())
	}
	offset.Set(5)
	follower.Follow(40, 10)
	follower.Pin()
	follower.Follow(40, 10)
	if got := offset.Get(); got != 30 {
		t.Fatalf("offset = %d, want the end 30 after Pin", got)
	}
}
