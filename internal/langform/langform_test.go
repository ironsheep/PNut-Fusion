package langform

import (
	"slices"
	"testing"
)

// add and friends are forms the tests record.
var (
	add = Key{Chip: P2, Kind: Instruction, Name: "ADD", Form: "S register"}
	sum = Key{Chip: P2, Kind: Operator, Name: "add", Form: "folded integer"}
	neg = Key{Chip: P1, Kind: Operator, Name: "neg"}
)

func TestKeyString(t *testing.T) {
	for _, tc := range []struct {
		key  Key
		want string
	}{
		{add, "p2 instruction ADD S register"},
		{neg, "p1 operator neg"},
		{Key{Chip: P1, Kind: 200, Name: "X"}, "p1 kind(200) X"},
	} {
		if got := tc.key.String(); got != tc.want {
			t.Errorf("got %q, want %q", got, tc.want)
		}
	}
}

func TestParse(t *testing.T) {
	for _, k := range []Key{add, sum, neg, {Chip: P2, Kind: Separator, Name: "("}} {
		if got, err := Parse(k.String()); err != nil || got != k {
			t.Errorf("Parse(%q) = %v, %v", k, got, err)
		}
	}
	for _, s := range []string{"", "p1 operator", "p3 operator neg", "p1 operators neg", "p1 operator  x"} {
		if k, err := Parse(s); err == nil {
			t.Errorf("Parse(%q) = %v, want an error", s, k)
		}
	}
}

func TestExcept(t *testing.T) {
	if got, want := Except([]Key{sum, neg, add, sum}, []Key{neg}), []Key{add, sum}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := Except([]Key{neg}, []Key{add, neg}); len(got) != 0 {
		t.Errorf("got %v, want none", got)
	}
}

func TestTruncate(t *testing.T) {
	for _, tc := range []struct {
		name string
		at   int
		want []Key
	}{
		{"past every form", 9, []Key{neg, add, sum}},
		{"at a form that wrote no byte", 8, []Key{neg, add}},
		{"over the last byte of a form", 7, []Key{neg}},
		{"at the start", 0, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := &Record{}
			r.Place(neg, 3)
			r.Place(add, 7) // the last byte of four
			r.Place(sum, 8)
			r.Truncate(tc.at)
			if got := r.Keys(); !slices.Equal(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

// TestPlaceInOrder records a form that wrote no byte after one whose place is
// the next byte: it is dropped with the form before it.
func TestPlaceInOrder(t *testing.T) {
	r := &Record{}
	r.Place(sum, 8)
	r.Place(add, 7)
	r.Truncate(8)
	if got := r.Keys(); len(got) != 0 {
		t.Errorf("got %v, want none", got)
	}
}

// A form that wrote no byte is kept, once settled, by a compiler that goes back
// to where it was recorded.
func TestSettle(t *testing.T) {
	r := &Record{}
	r.Place(add, 3)
	r.Place(sum, 4)
	r.Settle(4)
	r.Place(neg, 4)
	r.Truncate(4)
	if got, want := r.Keys(), []Key{add, sum}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestReplay(t *testing.T) {
	r := &Record{}
	r.Place(neg, 3)
	r.Place(add, 7)
	kept := r.Since(4)
	r.Truncate(4)
	r.Place(sum, 4)
	if want := []Placed{{add, 7}}; !slices.Equal(kept, want) {
		t.Fatalf("Since: got %v, want %v", kept, want)
	}
	r.Replay(kept)
	if got, want := r.Keys(), []Key{neg, add, sum}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestDeclaredOutlivesTruncate(t *testing.T) {
	r := &Record{}
	r.Declare(sum)
	r.Place(sum, 0)
	r.Place(add, 3)
	r.Truncate(0)
	if got, want := r.Keys(), []Key{sum}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestWithin(t *testing.T) {
	r := &Record{}
	r.Declare(neg)
	r.Place(neg, 3)
	r.Place(add, 7)
	r.Place(add, 7)
	r.Place(sum, 8)
	if got, want := r.Within(4, 8), []Key{add}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestNilRecord(t *testing.T) {
	var r *Record
	r.Place(add, 1)
	r.Declare(add)
	r.Truncate(0)
	r.Settle(0)
	r.Replay(nil)
	if r.Since(0) != nil || r.Keys() != nil || r.Within(0, 9) != nil {
		t.Error("a nil Record holds a form")
	}
}
