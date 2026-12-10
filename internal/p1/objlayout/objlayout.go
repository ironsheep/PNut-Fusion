// Package objlayout reads the structure of a linked P1 object image, as
// OpenSpin lays it out: the bytes of an object and, after them, the objects
// of its children.
//
// An object starts with a long: a 16-bit word that is the length of the
// object's own bytes, a multiple of four that does not count its children;
// a byte that is the index, in longs, of the table of its child instances;
// and a byte that counts them. The method table follows the first long, and
// the table of child instances follows the methods, a long for each instance:
// a 16-bit word, the offset of the child's object relative to this object's
// start, and a 16-bit word, the child's offset in the object's variables.
// Every instance of an array of objects is an entry, and the entries of one
// file share one copy of it. The object's code and data follow the tables,
// and the children's objects follow the object's own bytes.
//
// Layout is how the distiller reads and rewrites those tables. Its words are
// 16 bits, as OpenSpin's are: an offset written into one keeps only its low
// 16 bits. Objects reads the tables of every object of an image, and
// Structure the parts of them a line table holds as no line's.
package objlayout

import (
	"encoding/binary"
	"errors"

	"github.com/ironsheep/PNut-Fusion/internal/distill"
	"github.com/ironsheep/PNut-Fusion/internal/linetable"
)

// ErrTruncated is an image that ends inside an object's tables.
var ErrTruncated = errors.New("object tables run past the end of the image")

// Layout is the P1 object layout the distiller reads.
type Layout struct{}

var _ distill.Layout = Layout{}

// Object reads the header of the object at offset: its own length, which is
// its span, and the count of its child instances. The table of instances
// must lie within img.
func (Layout) Object(img []byte, offset int) (distill.Object, error) {
	if offset < 0 || offset+4 > len(img) {
		return distill.Object{}, ErrTruncated
	}
	subs := int(img[offset+3])
	if entry(img, offset, subs) > len(img) {
		return distill.Object{}, ErrTruncated
	}
	return distill.Object{Subs: subs, Span: int(binary.LittleEndian.Uint16(img[offset:]))}, nil
}

// SubOffset reads the offset of child instance i's object, relative to the
// object at offset, from the first word of the instance's entry.
func (Layout) SubOffset(img []byte, offset, i int) (int, error) {
	if offset < 0 || offset+4 > len(img) {
		return 0, ErrTruncated
	}
	at := entry(img, offset, i)
	if at+2 > len(img) {
		return 0, ErrTruncated
	}
	return int(binary.LittleEndian.Uint16(img[at:])), nil
}

// SetSubOffset writes the low 16 bits of rel as the offset of child instance
// i's object. The word beside it, the instance's variable offset, is left as
// it is.
func (Layout) SetSubOffset(img []byte, offset, i, rel int) {
	binary.LittleEndian.PutUint16(img[entry(img, offset, i):], uint16(rel))
}

// entry is where the entry of child instance i of the object at offset starts.
func entry(img []byte, offset, i int) int {
	return offset + (int(img[offset+2])+i)*4
}

// Object is the tables of one object of a linked image.
type Object struct {
	// Offset is where the object starts in the image, and Size the length of
	// its own bytes, which its first word gives.
	Offset, Size int
	// Methods are where the code of each of its methods starts, relative to
	// the object, in the order of its method table.
	Methods []int
}

// Objects reads the tables of the object at offset 0 of a linked image and of
// every object its tables of child instances reach, each read once however
// many instances name it, in the order they are reached.
func Objects(img []byte) ([]Object, error) {
	var l Layout
	var out []Object
	seen := map[int]bool{}
	queue := []int{0}
	for len(queue) > 0 {
		at := queue[0]
		queue = queue[1:]
		if seen[at] {
			continue
		}
		seen[at] = true
		o, err := l.Object(img, at)
		if err != nil {
			return nil, err
		}
		obj := Object{Offset: at, Size: o.Span}
		for i := 1; i < int(img[at+2]); i++ {
			if at+4*i+4 > len(img) {
				return nil, ErrTruncated
			}
			obj.Methods = append(obj.Methods, int(binary.LittleEndian.Uint16(img[at+4*i:])))
		}
		out = append(out, obj)
		for i := range o.Subs {
			rel, err := l.SubOffset(img, at, i)
			if err != nil {
				return nil, err
			}
			queue = append(queue, at+rel)
		}
	}
	return out, nil
}

// Structure returns the parts of a linked image's objects that no source line
// writes and the image's own tables place: the first long of each object
// Objects reads.
func Structure(img []byte) ([]linetable.Record, error) {
	objs, err := Objects(img)
	if err != nil {
		return nil, err
	}
	return FirstLongs(objs), nil
}

// FirstLongs returns the first long of each of objs, as a record of no line.
func FirstLongs(objs []Object) []linetable.Record {
	out := make([]linetable.Record, len(objs))
	for i, o := range objs {
		out[i] = linetable.Record{Kind: linetable.FirstLong, Offset: o.Offset, Size: 4, Cog: linetable.NoCog}
	}
	return out
}
