// Package objlayout reads the structure of a linked P2 object image: the
// program part of an object and, after it, the programs of its children.
//
// An object's program part starts with a table of its child instances, a
// pair of longs each: the offset of the child's program, relative to this
// object's, and the child's variable offset. The method table follows, a
// long for each method with bit 31 set, and then a long, with bit 31 clear,
// that holds the end of the object's own bytes. The object's code and data
// follow that, and then the children's programs.
//
// Layout is how the distiller reads and rewrites those tables.
package objlayout

import (
	"encoding/binary"
	"errors"
	"slices"

	"github.com/ironsheep/PNut-Fusion/internal/distill"
	"github.com/ironsheep/PNut-Fusion/internal/linetable"
)

// ErrTruncated is an image that ends inside an object's tables.
var ErrTruncated = errors.New("object tables run past the end of the image")

// Object is the tables of one object in an image.
type Object struct {
	// Offset is where the object's program part starts in the image.
	Offset int
	// Subs is the number of child instances.
	Subs int
	// Methods is the number of methods, PUB and PRI.
	Methods int
	// Size is the object's own bytes, up to the padding that follows them.
	Size int
}

// Read reads the tables of the object whose program part starts at offset.
func Read(img []byte, offset int) (Object, error) {
	o := Object{Offset: offset}
	for {
		l, ok := long(img, offset+o.Subs*8)
		if !ok {
			return Object{}, ErrTruncated
		}
		if l&0x80000000 != 0 {
			break
		}
		o.Subs++
	}
	for {
		l, ok := long(img, offset+o.Subs*8+o.Methods*4)
		if !ok {
			return Object{}, ErrTruncated
		}
		if l&0x80000000 == 0 {
			o.Size = int(l)
			return o, nil
		}
		o.Methods++
	}
}

// SubOffset is the offset, relative to the object, of the program of its
// child instance i.
func (o Object) SubOffset(img []byte, i int) (uint32, bool) {
	return long(img, o.Offset+i*8)
}

// Structure returns the parts of a linked image's objects that no source line
// writes, as its own tables give them: the long that ends each object's
// method table, and the return each method's code ends with, which is the
// byte before the next method's code, or before the end of the object's own
// bytes. The objects are the one at offset 0 and those its child tables
// reach, each read once however many instances name it.
func Structure(img []byte) ([]linetable.Record, error) {
	var out []linetable.Record
	seen := map[int]bool{}
	queue := []int{0}
	for len(queue) > 0 {
		at := queue[0]
		queue = queue[1:]
		if seen[at] {
			continue
		}
		seen[at] = true
		o, err := Read(img, at)
		if err != nil {
			return nil, err
		}
		table := at + o.Subs*8
		out = append(out, linetable.Record{Kind: linetable.MethodTableEnd, Offset: table + o.Methods*4, Size: 4, Cog: linetable.NoCog})
		starts := make([]int, 0, o.Methods+1)
		for i := range o.Methods {
			l, _ := long(img, table+i*4)
			starts = append(starts, int(l&0xFFFFF))
		}
		slices.Sort(starts)
		starts = append(starts, o.Size)
		for _, end := range starts[1:] {
			out = append(out, linetable.Record{Kind: linetable.MethodReturn, Offset: at + end - 1, Size: 1, Cog: linetable.NoCog})
		}
		for i := range o.Subs {
			rel, _ := o.SubOffset(img, i)
			queue = append(queue, at+int(rel))
		}
	}
	return out, nil
}

func long(img []byte, at int) (uint32, bool) {
	if at < 0 || at+4 > len(img) {
		return 0, false
	}
	return binary.LittleEndian.Uint32(img[at:]), true
}

// Layout is the P2 object layout the distiller reads: an object is its own
// bytes up to the end of the long its size ends in.
type Layout struct{}

var _ distill.Layout = Layout{}

// Object reads the tables of the object at offset.
func (Layout) Object(img []byte, offset int) (distill.Object, error) {
	o, err := Read(img, offset)
	if err != nil {
		return distill.Object{}, err
	}
	return distill.Object{Subs: o.Subs, Span: (o.Size + 3) &^ 3}, nil
}

// SubOffset reads the offset of child i's program from the object's table.
func (Layout) SubOffset(img []byte, offset, i int) (int, error) {
	rel, ok := long(img, offset+i*8)
	if !ok {
		return 0, ErrTruncated
	}
	return int(rel), nil
}

// SetSubOffset writes the offset of child i's program into the object's
// table. Bit 31 of the long is what marks a method in the table that follows,
// so it is left clear.
func (Layout) SetSubOffset(img []byte, offset, i, rel int) {
	binary.LittleEndian.PutUint32(img[offset+i*8:], uint32(rel)&0x7FFFFFFF)
}
