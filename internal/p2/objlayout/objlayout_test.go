package objlayout_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"slices"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/distill"
	"github.com/ironsheep/PNut-Fusion/internal/linetable"
	"github.com/ironsheep/PNut-Fusion/internal/p2/objlayout"
)

func image(longs ...uint32) []byte {
	var b []byte
	for _, l := range longs {
		b = binary.LittleEndian.AppendUint32(b, l)
	}
	return b
}

// An object's tables: pairs for its child instances, a long with bit 31 set
// for each method, and the long that ends them.
func TestReadCountsTheTables(t *testing.T) {
	img := image(
		99, 0, // the program of the first child instance, and its variables
		0, 4, // the second
		0x80000030, 0x81000040, 0x80000050, // three methods
		0x60, // the end of the object's own bytes
	)
	o, err := objlayout.Read(img, 0)
	if err != nil {
		t.Fatal(err)
	}
	if want := (objlayout.Object{Offset: 0, Subs: 2, Methods: 3, Size: 0x60}); o != want {
		t.Errorf("object %+v, want %+v", o, want)
	}
	if rel, ok := o.SubOffset(img, 0); !ok || rel != 99 {
		t.Errorf("first child at %d, %v; want 99", rel, ok)
	}
}

// The structure of an image is each object's method table end and its
// methods' last bytes, the objects reached through the child tables, each
// once however many instances name it.
func TestStructure(t *testing.T) {
	// Two instances of one child, whose program is at $18; one method, from
	// $14 to the end of the object's own bytes at $16. The child has two
	// methods, at $10 and $12 of it, and ends at $14 of it.
	img := image(
		0x18, 0, 0x18, 0,
		0x80000014, 0x16,
		0x80000010, 0x80000012, 0x14,
		0, 0,
	)
	got, err := objlayout.Structure(img)
	if err != nil {
		t.Fatal(err)
	}
	rec := func(k linetable.Kind, at, size int) linetable.Record {
		return linetable.Record{Kind: k, Offset: at, Size: size, Cog: linetable.NoCog}
	}
	want := []linetable.Record{
		rec(linetable.MethodTableEnd, 0x14, 4), rec(linetable.MethodReturn, 0x15, 1),
		rec(linetable.MethodTableEnd, 0x20, 4), rec(linetable.MethodReturn, 0x18+0x11, 1), rec(linetable.MethodReturn, 0x18+0x13, 1),
	}
	if !slices.Equal(got, want) {
		t.Errorf("structure\n%v\nwant\n%v", got, want)
	}
}

func TestReadAtAnOffset(t *testing.T) {
	img := append(image(0xDEAD, 0xBEEF), image(0x80000001, 0x10)...)
	o, err := objlayout.Read(img, 8)
	if err != nil || o.Subs != 0 || o.Methods != 1 || o.Size != 0x10 || o.Offset != 8 {
		t.Errorf("object %+v, %v", o, err)
	}
}

func TestReadRefusesTablesThatRunOffTheImage(t *testing.T) {
	for _, tc := range []struct {
		name string
		img  []byte
	}{
		{"no method long after the child pairs", image(1, 0, 2, 0)},
		{"no end long after the methods", image(0x80000001, 0x80000002)},
		{"an offset past the image", image(0x80000001)[:2]},
	} {
		if _, err := objlayout.Read(tc.img, 0); !errors.Is(err, objlayout.ErrTruncated) {
			t.Errorf("%s: error %v, want ErrTruncated", tc.name, err)
		}
	}
	if _, err := objlayout.Read(image(0x80000001, 4), -4); !errors.Is(err, objlayout.ErrTruncated) {
		t.Errorf("a negative offset: error %v", err)
	}
}

// The structure of an image whose child table names a program the image does
// not hold is refused.
func TestStructureRefusesAChildOffTheImage(t *testing.T) {
	img := image(
		0x100, 0, // a child instance far past the end
		0x80000010, 0x14, // one method, and the end of the object's own bytes
	)
	if _, err := objlayout.Structure(img); !errors.Is(err, objlayout.ErrTruncated) {
		t.Errorf("error %v, want ErrTruncated", err)
	}
}

// The distiller moves an object by its size rounded up to a long, and reads
// and writes its child offsets through the table.
func TestLayoutGivesTheDistillerItsView(t *testing.T) {
	img := image(
		0x20, 0x100, // a child instance at +0x20, with its variable offset
		0x80000000, // one method
		0x1D,       // the object's own bytes: not a whole number of longs
		0, 0, 0, 0,
	)
	var l objlayout.Layout
	o, err := l.Object(img, 0)
	if err != nil || o != (distill.Object{Subs: 1, Span: 0x20}) {
		t.Fatalf("object %+v, %v; want 1 child, span 0x20", o, err)
	}
	if rel, err := l.SubOffset(img, 0, 0); err != nil || rel != 0x20 {
		t.Errorf("child at %d, %v; want 0x20", rel, err)
	}
	l.SetSubOffset(img, 0, 0, 0)
	if !bytes.Equal(img[:8], image(0, 0x100)) {
		t.Errorf("table % x after clearing the offset: the variable offset must stay", img[:8])
	}
	l.SetSubOffset(img, 0, 0, 0x90)
	l.SetSubOffset(img, 0, 0, -1) // bit 31 is the method marker: it never reaches the table
	if got := binary.LittleEndian.Uint32(img); got != 0x7FFFFFFF {
		t.Errorf("offset long %#x, want bit 31 clear", got)
	}
	if _, err := l.SubOffset(img, 0, 9); !errors.Is(err, objlayout.ErrTruncated) {
		t.Errorf("a child past the image: error %v", err)
	}
}
