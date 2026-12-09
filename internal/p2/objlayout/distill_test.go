package objlayout_test

import (
	"bytes"
	"encoding/binary"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/distill"
	"github.com/ironsheep/PNut-Fusion/internal/p2/objlayout"
)

// These tests distill P2 images: the object's tables are the ones the layout
// reads, and the bytes that come out are the ones PNut makes.

// node is an object to build an image of: its own bytes after the tables, and
// the child instances it declares, in order.
type node struct {
	body    string // a multiple of 4 bytes
	methods int    // the methods it has, at least 1: an object that has none has no end to its child table
	subs    []*node
}

func (n *node) count() int { return max(n.methods, 1) }

func put32(b []byte, v uint32) { binary.LittleEndian.PutUint32(b, v) }

// own is the object's own part: its tables and body, with each child
// instance's pointer to ptrs[i].
func (n *node) own(ptrs []uint32) []byte {
	table := len(n.subs)*8 + n.count()*4 + 4
	out := make([]byte, table+len(n.body))
	for i := range n.subs {
		put32(out[i*8:], ptrs[i])
		put32(out[i*8+4:], uint32(0x100+i*4)) // the child's variable offset
	}
	for m := range n.count() {
		put32(out[len(n.subs)*8+m*4:], 0x80000000|uint32(m))
	}
	put32(out[len(n.subs)*8+n.count()*4:], uint32(len(out)))
	copy(out[table:], n.body)
	return out
}

// image is the program as the compile links it: the object's own part, and a
// full copy of each child instance's program after it.
func (n *node) image() []byte {
	own := n.own(make([]uint32, len(n.subs)))
	own = append(own, make([]byte, -len(own)&3)...)
	var kids []byte
	ptrs := make([]uint32, len(n.subs))
	for i, s := range n.subs {
		ptrs[i] = uint32(len(own) + len(kids))
		kids = append(kids, s.image()...)
	}
	copy(own, n.own(ptrs))
	return append(own, kids...)
}

// leaf is an object with no children.
func leaf(body string) *node { return &node{body: body} }

// join lays out the parts of an expected image.
func join(parts ...[]byte) []byte { return bytes.Join(parts, nil) }

func distillP2(img []byte) ([]byte, int, error) {
	return distill.Image(objlayout.Layout{}, img, distill.Options{})
}

func TestDistillKeepsTheLaterOfTwoIdenticalChildren(t *testing.T) {
	a, b := leaf("aaaa"), leaf("bbbb")
	root := &node{body: "rrrr", subs: []*node{a, b, a}}
	got, saved, err := distillP2(root.image())
	if err != nil {
		t.Fatal(err)
	}
	// The first copy of a goes, the second stays: the survivors lie in the
	// order the image listed them, the root, b, and then a.
	rootLen := uint32(len(root.own(make([]uint32, 3))))
	bLen := uint32(len(b.image()))
	want := join(root.own([]uint32{rootLen + bLen, rootLen, rootLen + bLen}), b.image(), a.image())
	if !bytes.Equal(got, want) {
		t.Errorf("image\n got % x\nwant % x", got, want)
	}
	if saved != len(a.image()) {
		t.Errorf("saved %d bytes, want %d", saved, len(a.image()))
	}
}

// Objects are equal only when their children are the same objects, so two
// parents with equal children go in the order their leaves do: the leaf, then
// the parent whose children it settled.
func TestDistillRemovesEqualParentsOfEqualChildren(t *testing.T) {
	p := &node{body: "pppp", subs: []*node{leaf("llll")}}
	root := &node{body: "rrrr", subs: []*node{p, p}}
	got, saved, err := distillP2(root.image())
	if err != nil {
		t.Fatal(err)
	}
	// One copy of p and its leaf survive, the later copy of each.
	rootLen := uint32(len(root.own(make([]uint32, 2))))
	want := join(root.own([]uint32{rootLen, rootLen}), p.image())
	if !bytes.Equal(got, want) {
		t.Errorf("image\n got % x\nwant % x", got, want)
	}
	if saved != len(p.image()) {
		t.Errorf("saved %d bytes, want %d", saved, len(p.image()))
	}
}

// Objects that differ, in their bytes or in their children, are all kept,
// and the image is the one it was.
func TestDistillKeepsDistinctObjects(t *testing.T) {
	root := &node{body: "rrrr", methods: 2, subs: []*node{
		leaf("aaaa"),
		leaf("bbbb"),
		{body: "aaaa", subs: []*node{leaf("cccc")}}, // the body of the first, but a child of its own
		{body: "aaaa", methods: 2},                  // the body of the first, but a method more
	}}
	img := root.image()
	got, saved, err := distillP2(img)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, img) || saved != 0 {
		t.Errorf("distilled %d bytes of an image with no duplicates; image differs: %v", saved, !bytes.Equal(got, img))
	}
}

// Two copies are compared up to the end of the long their size ends in, not
// only up to their size: copies of 10 bytes that differ in the byte after
// them are different objects.
func TestDistillComparesTheBytesUpToTheLong(t *testing.T) {
	root := &node{body: "rrrr", subs: []*node{leaf("aaaa"), leaf("aaaa")}}
	img := root.image()
	first := int(binary.LittleEndian.Uint32(img[0:]))
	second := int(binary.LittleEndian.Uint32(img[8:]))
	const objsize = 4 // after the leaf's method long
	binary.LittleEndian.PutUint32(img[first+objsize:], 10)
	binary.LittleEndian.PutUint32(img[second+objsize:], 10)
	img[second+11] = 0xFF
	got, saved, err := distillP2(img)
	if err != nil {
		t.Fatal(err)
	}
	if saved != 0 || len(got) != len(img) {
		t.Errorf("saved %d bytes, want 0: the copies differ in the byte after their size", saved)
	}
}

func TestDistillOfAnImageWithNoChildrenIsIt(t *testing.T) {
	root := &node{body: "rrrrrrrr", methods: 3}
	got, saved, err := distillP2(root.image())
	if err != nil || saved != 0 || !bytes.Equal(got, root.image()) {
		t.Errorf("saved %d, err %v, same: %v", saved, err, bytes.Equal(got, root.image()))
	}
}

func TestDistillRefusesAnImageCutShort(t *testing.T) {
	root := &node{body: "rrrr", subs: []*node{leaf("aaaa")}}
	img := root.image()
	if _, _, err := distillP2(img[:len(img)-4]); err == nil {
		t.Error("an image missing the end of its child distilled")
	}
	if _, _, err := distillP2(img[:6]); err == nil {
		t.Error("an image cut inside its tables distilled")
	}
}
