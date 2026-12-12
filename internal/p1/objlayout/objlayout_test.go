package objlayout_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"slices"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/distill"
	"github.com/ironsheep/PNut-Fusion/internal/linetable"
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

// Objects reads the object at 0 and each object its instances reach, with
// where its methods start, in the order reached, an object two instances
// name once; Structure is the first long of each.
func TestObjectsAndStructure(t *testing.T) {
	a, b := &object{methods: 1, code: "aaaa"}, &object{code: "bbbbbb"}
	root := &object{methods: 2, code: "rr", subs: []*object{a, b, a}}
	// The distiller keeps one copy of a, after b, which both instances of a
	// name.
	img, _, err := distill.Image(objlayout.Layout{}, root.image(), distill.Options{MaxWords: 0x4000})
	if err != nil {
		t.Fatal(err)
	}
	ownLen := len(root.own([]int{0, 0, 0}))
	bAt, aAt := ownLen, ownLen+len(b.image())
	objs, err := objlayout.Objects(img)
	if err != nil {
		t.Fatal(err)
	}
	want := []objlayout.Object{
		{Offset: 0, Size: ownLen, Methods: []int{0, 1}},
		{Offset: aAt, Size: len(a.image()), Methods: []int{0}},
		{Offset: bAt, Size: len(b.image())},
	}
	if len(objs) != len(want) {
		t.Fatalf("objects %+v, want %+v", objs, want)
	}
	for i := range want {
		if objs[i].Offset != want[i].Offset || objs[i].Size != want[i].Size || !slices.Equal(objs[i].Methods, want[i].Methods) {
			t.Errorf("object %d: %+v, want %+v", i, objs[i], want[i])
		}
	}
	recs, err := objlayout.Structure(img)
	if err != nil {
		t.Fatal(err)
	}
	first := func(at int) linetable.Record {
		return linetable.Record{Kind: linetable.FirstLong, Offset: at, Size: 4, Cog: linetable.NoCog}
	}
	if w := []linetable.Record{first(0), first(aAt), first(bAt)}; !slices.Equal(recs, w) {
		t.Errorf("structure %v, want %v", recs, w)
	}
	if _, err := objlayout.Objects(img[:8]); !errors.Is(err, objlayout.ErrTruncated) {
		t.Errorf("an image cut short in its tables: %v", err)
	}
}

// An instance whose offset names an object past the end of the image is the
// error of reading that object, for Objects and for Structure, which gives no
// records.
func TestObjectsAndStructureRefuseAChildPastTheImage(t *testing.T) {
	root := &object{code: "rr", subs: []*object{{code: "a"}}}
	img := root.image()
	var l objlayout.Layout
	l.SetSubOffset(img, 0, 0, len(img)+8)
	if objs, err := objlayout.Objects(img); !errors.Is(err, objlayout.ErrTruncated) || objs != nil {
		t.Errorf("Objects = %v, %v; want no objects and ErrTruncated", objs, err)
	}
	if recs, err := objlayout.Structure(img); !errors.Is(err, objlayout.ErrTruncated) || recs != nil {
		t.Errorf("Structure = %v, %v; want no records and ErrTruncated", recs, err)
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
	if _, err := l.SubOffset(img, len(img), 0); !errors.Is(err, objlayout.ErrTruncated) {
		t.Errorf("a child of an object past the end: %v", err)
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
