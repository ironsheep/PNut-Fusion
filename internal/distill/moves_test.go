package distill

import (
	"slices"
	"testing"
)

// When offsets wrap, an object laid out over an earlier one's bytes takes
// them: the earlier move keeps only what lies outside the later, in as many
// parts as that leaves, and nothing at or past the end of the image.
func TestKeptCutsWhatALaterMoveCovers(t *testing.T) {
	moves := []Move{
		{From: 0, To: 0, Size: 12},  // the root
		{From: 12, To: 12, Size: 6}, // ends at 18, past the end at 10
		{From: 30, To: 4, Size: 3},  // laid over the middle of the root
		{From: 40, To: 9, Size: 4},  // over the root's end, and past the image's
	}
	want := []Move{
		{From: 0, To: 0, Size: 4},
		{From: 7, To: 7, Size: 2},
		{From: 30, To: 4, Size: 3},
		{From: 40, To: 9, Size: 1},
	}
	if got := kept(moves, 10); !slices.Equal(got, want) {
		t.Errorf("kept\n got %v\nwant %v", got, want)
	}
}
