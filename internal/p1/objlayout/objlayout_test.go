package objlayout_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/distill"
	"github.com/ironsheep/PNut-Fusion/internal/p1/objlayout"
)

// object is a P1 object to build an image of: its methods, its code, and the
// child instances it declares.
type object struct {
	methods int
	code    string
	subs    []*object
}

// own is the object's own bytes, with the child offsets given and each
// instance's variable offset its index times 0x10.
func (o *object) own(offsets []int) []byte {
	index := 1 + o.methods
	size := (index+len(o.subs))*4 + len(o.code)
	size = (size + 3) &^ 3
	out := make([]byte, 0, size)
	out = binary.LittleEndian.AppendUint16(out, uint16(size))
	out = append(out, byte(index), byte(len(o.subs)))
	for m := range o.methods {
		out = binary.LittleEndian.AppendUint32(out, uint32(0x00080000+m))
	}
	for i := range o.subs {
		out = binary.LittleEndian.AppendUint16(out, uint16(offsets[i]))
		out = binary.LittleEndian.AppendUint16(out, uint16(i*0x10))
	}
	out = append(out, o.code...)
	return append(out, make([]byte, size-len(out))...)
}

// image is the object's own bytes and, after them, a full copy of each
// child's image, as a parent is linked.
func (o *object) image() []byte {
	own := o.own(make([]int, len(o.subs)))
	offsets := make([]int, len(o.subs))
	var kids []byte
	for i, s := range o.subs {
		offsets[i] = len(own) + len(kids)
		kids = append(kids, s.image()...)
	}
	return append(o.own(offsets), kids...)
}

func TestLayoutReadsTheHeaderAndTheTable(t *testing.T) {
	a, b := &object{code: "aaaa"}, &object{code: "bbbbbb"}
	root := &object{methods: 2, code: "rr", subs: []*object{a, b, a}}
	img := root.image()
	var l objlayout.Layout
	o, err := l.Object(img, 0)
	ownLen := len(root.own([]int{0, 0, 0}))
	if err != nil || o != (distill.Object{Subs: 3, Span: ownLen}) {
		t.Fatalf("Object = %+v, %v; want 3 subs over %d bytes", o, err, ownLen)
	}
	want := []int{ownLen, ownLen + len(a.image()), ownLen + len(a.image()) + len(b.image())}
	for i, w := range want {
		if got, err := l.SubOffset(img, 0, i); err != nil || got != w {
			t.Errorf("SubOffset(%d) = %d, %v; want %d", i, got, err, w)
		}
	}
}

// Writing an offset changes its word only: the variable offset beside it
// stays, and an offset keeps its low 16 bits.
func TestSetSubOffsetWritesOneWord(t *testing.T) {
	root := &object{code: "rr", subs: []*object{{code: "a"}, {code: "b"}}}
	img := root.image()
	before := bytes.Clone(img)
	var l objlayout.Layout
	l.SetSubOffset(img, 0, 1, 0x12345)
	if got, _ := l.SubOffset(img, 0, 1); got != 0x2345 {
		t.Errorf("SubOffset = %#x, want 0x2345", got)
	}
	at := 4 + 4 // the entry of instance 1, after the header and instance 0
	if !bytes.Equal(img[:at], before[:at]) || !bytes.Equal(img[at+2:], before[at+2:]) {
		t.Errorf("bytes other than the offset word changed:\n got % x\nwas  % x", img, before)
	}
}

func TestLayoutRefusesTablesPastTheImage(t *testing.T) {
	root := &object{code: "rr", subs: []*object{{code: "a"}, {code: "b"}}}
	img := root.image()
	var l objlayout.Layout
	if _, err := l.Object(img[:3], 0); !errors.Is(err, objlayout.ErrTruncated) {
		t.Errorf("a header cut short: %v", err)
	}
	if _, err := l.Object(img[:8], 0); !errors.Is(err, objlayout.ErrTruncated) {
		t.Errorf("a table cut short: %v", err)
	}
	if _, err := l.SubOffset(img[:9], 0, 1); !errors.Is(err, objlayout.ErrTruncated) {
		t.Errorf("an entry cut short: %v", err)
	}
	if _, err := l.Object(img, len(img)); !errors.Is(err, objlayout.ErrTruncated) {
		t.Errorf("an object past the end: %v", err)
	}
}

// The distiller over the P1 layout keeps the later of two copies of a child,
// and points every instance of it at the copy kept.
func TestDistillOverTheP1Layout(t *testing.T) {
	a, b := &object{code: "aaaa"}, &object{code: "bbbb"}
	root := &object{code: "rr", subs: []*object{a, b, a}}
	got, saved, err := distill.Image(objlayout.Layout{}, root.image(), distill.Options{MaxWords: 0x4000})
	if err != nil {
		t.Fatal(err)
	}
	ownLen := len(root.own([]int{0, 0, 0}))
	bLen := len(b.image())
	want := bytes.Join([][]byte{root.own([]int{ownLen + bLen, ownLen, ownLen + bLen}), b.image(), a.image()}, nil)
	if !bytes.Equal(got, want) || saved != len(a.image()) {
		t.Errorf("saved %d, want %d; image\n got % x\nwant % x", saved, len(a.image()), got, want)
	}
}
