package distill_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"slices"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/distill"
)

// wordLayout is a layout of 16-bit words, the width a layout with a smaller
// word than P2's long reads. An object is its length in bytes, its count of
// children, the word offset of each child's program relative to the object,
// and its payload; the children's programs follow it.
type wordLayout struct{}

func (wordLayout) word(img []byte, at int) (int, error) {
	if at < 0 || at+2 > len(img) {
		return 0, errTables
	}
	return int(binary.LittleEndian.Uint16(img[at:])), nil
}

var errTables = errors.New("tables run past the image")

func (l wordLayout) Object(img []byte, offset int) (distill.Object, error) {
	span, err := l.word(img, offset)
	if err != nil {
		return distill.Object{}, err
	}
	subs, err := l.word(img, offset+2)
	if err != nil {
		return distill.Object{}, err
	}
	return distill.Object{Subs: subs, Span: span}, nil
}

func (l wordLayout) SubOffset(img []byte, offset, i int) (int, error) {
	return l.word(img, offset+4+i*2)
}

func (wordLayout) SetSubOffset(img []byte, offset, i, rel int) {
	binary.LittleEndian.PutUint16(img[offset+4+i*2:], uint16(rel))
}

// node is an object to build an image of: its payload, and the children it
// declares.
type node struct {
	payload string
	subs    []*node
}

func (n *node) own(ptrs []int) []byte {
	out := binary.LittleEndian.AppendUint16(nil, uint16(4+len(n.subs)*2+len(n.payload)))
	out = binary.LittleEndian.AppendUint16(out, uint16(len(n.subs)))
	for i := range n.subs {
		out = binary.LittleEndian.AppendUint16(out, uint16(ptrs[i]))
	}
	return append(out, n.payload...)
}

// image is the object's own part with a full copy of each child's image
// after it, as a parent is linked.
func (n *node) image() []byte {
	own := n.own(make([]int, len(n.subs)))
	ptrs := make([]int, len(n.subs))
	var kids []byte
	for i, s := range n.subs {
		ptrs[i] = len(own) + len(kids)
		kids = append(kids, s.image()...)
	}
	return append(n.own(ptrs), kids...)
}

func leaf(payload string) *node { return &node{payload: payload} }

// The distiller keeps the later of two identical children, and lays the
// survivors out in the order the image listed them, whatever the target's
// word size.
func TestImageKeepsTheLaterOfTwoIdenticalChildren(t *testing.T) {
	a, b := leaf("aa"), leaf("bb")
	root := &node{payload: "rr", subs: []*node{a, b, a}}
	got, saved, err := distill.Image(wordLayout{}, root.image(), distill.Options{})
	if err != nil {
		t.Fatal(err)
	}
	rootLen := len(root.own([]int{0, 0, 0}))
	bLen := len(b.image())
	want := bytes.Join([][]byte{root.own([]int{rootLen + bLen, rootLen, rootLen + bLen}), b.image(), a.image()}, nil)
	if !bytes.Equal(got, want) {
		t.Errorf("image\n got % x\nwant % x", got, want)
	}
	if saved != len(a.image()) {
		t.Errorf("saved %d bytes, want %d", saved, len(a.image()))
	}
}

// Distill says where the objects it kept moved to, and not where the ones it
// removed were: each byte of the image returned that came from the image given
// is in a move, and the moves tile the image returned.
func TestDistillMovesTileTheImageReturned(t *testing.T) {
	a, b := leaf("aa"), leaf("bb")
	root := &node{payload: "rr", subs: []*node{a, b, a}}
	img := root.image()
	got, moves, err := distill.Distill(wordLayout{}, img, distill.Options{})
	if err != nil {
		t.Fatal(err)
	}
	at := 0
	for _, m := range moves {
		if m.To != at {
			t.Fatalf("move %+v does not start where the one before ended, %d", m, at)
		}
		if !bytes.Equal(img[m.From:m.From+m.Size], got[m.To:m.To+m.Size]) && m.From != 0 {
			// Child offsets are rewritten; the payloads of the leaves are not.
			t.Errorf("move %+v: the bytes are not the same", m)
		}
		at += m.Size
	}
	if at != len(got) {
		t.Errorf("the moves end at %d, the image is %d bytes", at, len(got))
	}
	// The first of the two copies of a is removed, so its bytes are in no
	// move, and the later copy's are in one.
	rootLen := len(root.own([]int{0, 0, 0}))
	removed, kept := rootLen, rootLen+len(a.image())+len(b.image())
	covered := func(off int) bool {
		for _, m := range moves {
			if off >= m.From && off < m.From+m.Size {
				return true
			}
		}
		return false
	}
	if covered(removed) || !covered(kept) {
		t.Errorf("the removed copy at %d is in a move: %v; the kept copy at %d is in one: %v", removed, covered(removed), kept, covered(kept))
	}
}

// Objects are the same only when their children are the same objects.
func TestImageRemovesEqualParentsOfEqualChildren(t *testing.T) {
	p := &node{payload: "pp", subs: []*node{leaf("ll")}}
	root := &node{payload: "rr", subs: []*node{p, p}}
	got, saved, err := distill.Image(wordLayout{}, root.image(), distill.Options{})
	if err != nil {
		t.Fatal(err)
	}
	rootLen := len(root.own([]int{0, 0}))
	want := append(root.own([]int{rootLen, rootLen}), p.image()...)
	if !bytes.Equal(got, want) || saved != len(p.image()) {
		t.Errorf("saved %d bytes, want %d; image\n got % x\nwant % x", saved, len(p.image()), got, want)
	}
}

func TestImageKeepsDistinctObjects(t *testing.T) {
	root := &node{payload: "rr", subs: []*node{
		leaf("aa"),
		leaf("bb"),
		{payload: "aa", subs: []*node{leaf("cc")}}, // the payload of the first, but a child of its own
		leaf("aaaa"), // the payload of the first, and more
	}}
	img := root.image()
	got, saved, err := distill.Image(wordLayout{}, img, distill.Options{})
	if err != nil || saved != 0 || !bytes.Equal(got, img) {
		t.Errorf("saved %d, err %v, image kept: %v", saved, err, bytes.Equal(got, img))
	}
}

// The image given is not changed.
func TestImageLeavesItsInputAlone(t *testing.T) {
	root := &node{payload: "rr", subs: []*node{leaf("aa"), leaf("aa")}}
	img := root.image()
	before := bytes.Clone(img)
	if _, _, err := distill.Image(wordLayout{}, img, distill.Options{}); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(img, before) {
		t.Error("the image given was altered")
	}
}

func TestImageRefusesAnObjectPastTheImage(t *testing.T) {
	root := &node{payload: "rr", subs: []*node{leaf("aa")}}
	img := root.image()
	if _, _, err := distill.Image(wordLayout{}, img[:len(img)-1], distill.Options{}); !errors.Is(err, distill.ErrTruncated) {
		t.Errorf("an image missing the end of its child: error %v, want ErrTruncated", err)
	}
	if _, _, err := distill.Image(wordLayout{}, img[:3], distill.Options{}); !errors.Is(err, errTables) {
		t.Errorf("an image cut inside its tables: error %v, want the layout's", err)
	}
}

// The list takes three words for each object and one for each child instance.
// A list of exactly MaxWords words is distilled; one word more is
// ErrOverflow. A tree of n objects takes 4n-1 words, so the image of 7 words
// is both: within a MaxWords of 7, and one word over a MaxWords of 6.
func TestImageAtTheWordLimit(t *testing.T) {
	one := (&node{payload: "rr", subs: []*node{leaf("aa")}}).image()             // 2 objects: 7 words
	two := (&node{payload: "rr", subs: []*node{leaf("aa"), leaf("aa")}}).image() // 3 objects: 11 words
	for _, tc := range []struct {
		name     string
		img      []byte
		maxWords int
		over     bool
	}{
		{"7 words in 7", one, 7, false},
		{"7 words in 6", one, 6, true},
		{"11 words in 11", two, 11, false},
		{"11 words in 10", two, 10, true},
		{"no limit", two, 0, false},
	} {
		_, _, err := distill.Image(wordLayout{}, tc.img, distill.Options{MaxWords: tc.maxWords})
		if over := errors.Is(err, distill.ErrOverflow); over != tc.over || (!over && err != nil) {
			t.Errorf("%s: error %v, want overflow %v", tc.name, err, tc.over)
		}
	}
}

// With offsets kept to a modulus, as OpenSpin keeps them to 16 bits, an
// object laid out past the modulus wraps, and the image is cut at the wrapped
// end of the last object.
func TestImageWrapsItsOffsets(t *testing.T) {
	a := leaf("aa")
	root := &node{payload: "rrrrrr", subs: []*node{a}} // own part 12 bytes, a 6
	img := root.image()
	if len(img) != 18 {
		t.Fatalf("the image is %d bytes; the test wants 18", len(img))
	}
	// Whole offsets: nothing to remove, and the image is kept.
	got, saved, err := distill.Image(wordLayout{}, img, distill.Options{OffsetWrap: 0x10000})
	if err != nil || saved != 0 || !bytes.Equal(got, img) {
		t.Errorf("under a modulus the image reaches no offset of: % x, saved %d, %v", got, saved, err)
	}
	// Kept to 16: a is laid out at 12, and ends at 18, which is 2. The image
	// is the first 2 bytes of what was laid out, the root's length word.
	got, saved, err = distill.Image(wordLayout{}, img, distill.Options{OffsetWrap: 16})
	if want := img[:2]; err != nil || !bytes.Equal(got, want) || saved != 16 {
		t.Errorf("wrapped at 16: % x, saved %d, %v; want % x, saved 16", got, saved, err, want)
	}
	// Kept to 14: a ends at 18, which is 4.
	got, _, err = distill.Image(wordLayout{}, img, distill.Options{OffsetWrap: 14})
	if want := img[:4]; err != nil || !bytes.Equal(got, want) {
		t.Errorf("wrapped at 14: % x, %v; want % x", got, err, want)
	}
}

// With offsets kept to a modulus, the moves hold only the bytes of the image
// returned: the part of an object past its end is in no move.
func TestDistillMovesOfAWrappedImage(t *testing.T) {
	root := &node{payload: "rrrrrr", subs: []*node{leaf("aa")}} // own part 12 bytes, a 6
	got, moves, err := distill.Distill(wordLayout{}, root.image(), distill.Options{OffsetWrap: 14})
	if err != nil {
		t.Fatal(err)
	}
	// a ends at 18, which is 4: the image is the root's first 4 bytes.
	if want := []distill.Move{{From: 0, To: 0, Size: 4}}; len(got) != 4 || !slices.Equal(moves, want) {
		t.Errorf("%d bytes, moves %v; want 4 bytes, moves %v", len(got), moves, want)
	}
}

// With offsets kept to a modulus, a child whose offset reaches past it is
// read from the wrapped offset, as OpenSpin reads it: here, from the root
// itself, whose table then names a child at the wrapped offset again, without
// end, until the list is longer than MaxWords.
func TestImageReadsAChildAtItsWrappedOffset(t *testing.T) {
	root := &node{payload: "rr", subs: []*node{leaf("aaaaaaaaaa"), leaf("bb")}} // own part 10, a 14, b 6
	img := root.image()
	// b is at 24, which kept to 24 is 0: the root again.
	_, _, err := distill.Image(wordLayout{}, img, distill.Options{OffsetWrap: 24, MaxWords: 0x4000})
	if !errors.Is(err, distill.ErrOverflow) {
		t.Errorf("error %v, want ErrOverflow", err)
	}
	if _, _, err := distill.Image(wordLayout{}, img, distill.Options{MaxWords: 0x4000}); err != nil {
		t.Errorf("with whole offsets: %v", err)
	}
}
