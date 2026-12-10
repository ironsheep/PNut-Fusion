// Package distill removes the duplicate child objects from a linked image of
// objects, as PNut and OpenSpin do.
//
// A parent's image holds a full copy of the program of each child instance
// declaration, and each of those copies holds its own children's. The
// distiller finds the objects whose bytes and children are the same and
// keeps one of each, then lays the survivors out again and points every
// child table at them. The order it works in decides which copy survives and
// so where each object lies in the result, which the image's bytes show.
//
// The algorithm is the same for every target. What differs is how an object's
// tables are laid out, which a target describes with a Layout.
package distill

import (
	"bytes"
	"errors"
	"fmt"
)

// ErrTruncated is an object that runs past the end of the image.
var ErrTruncated = errors.New("object runs past the end of the image")

// ErrOverflow is an image of more objects than Options.MaxWords lets the
// distiller list.
var ErrOverflow = errors.New("object distiller overflow")

// Options are the limits a target's distiller works within. The zero Options
// set none, which is the P2 distiller.
type Options struct {
	// MaxWords is the most words the list of objects may take: three for
	// each object, and one for each of its child instances. A longer list is
	// ErrOverflow. 0 means no limit. OpenSpin's list is 0x4000 words.
	MaxWords int
	// OffsetWrap, when not 0, is the modulus every offset into the image is
	// kept to, and so is the length of the image the distiller returns.
	// OpenSpin keeps its offsets in 16 bits, so with 0x10000 the distiller
	// does as OpenSpin does with an image of 64 KB or more: the children are
	// read from, and the survivors laid out at, offsets that have wrapped,
	// and the image comes out short. 0 keeps every offset whole. A target
	// that sets it should set MaxWords too, since a wrapped child offset can
	// point back up the tree.
	OffsetWrap int
}

// Object is what the distiller needs to know of one object in an image.
type Object struct {
	// Subs is the number of child instances the object holds.
	Subs int
	// Span is the bytes the object takes in the image, up to where the next
	// object may start: what is compared, and what is moved. A target pads
	// it to whatever its objects are aligned to.
	Span int
}

// Layout describes where a target keeps the tables the distiller reads and
// rewrites. The offset of an object is where its program part starts in the
// image; the offset of one of its children is relative to the object's own.
//
// A P2 layout reads longs: a table of child instances, a pair of longs each,
// leads the object, and the offset is the first of the pair (see
// internal/p2/objlayout). A P1 layout reads 16-bit words, as OpenSpin does:
// the object's length is the word at its start, which is its Span; the byte
// at 3 counts its child objects; the byte at 2 is the index, in longs, of the
// list of their offsets; and each offset is a word, in a long of its own.
type Layout interface {
	// Object reads the tables of the object at offset in img.
	Object(img []byte, offset int) (Object, error)
	// SubOffset reads the offset of the program of child i of the object at
	// offset, relative to the object.
	SubOffset(img []byte, offset, i int) (int, error)
	// SetSubOffset writes the offset of the program of child i of the object
	// at offset, relative to the object. The offset 0 clears it.
	SetSubOffset(img []byte, offset, i, rel int)
}

// complete marks, in a record's list of child ids, a child whose duplicates
// have all been found.
const complete = 0x80000000

// record is one object of the image.
type record struct {
	id     uint32
	offset int // where the object lies in the image being worked on
	span   int // the object's bytes
	subIDs []uint32
}

// Move is a run of an image's bytes that the distiller moved: the bytes at
// From of the image it was given are at To of the image it returned.
type Move struct {
	From, To, Size int
}

// Image returns img with its duplicate objects removed, and the number of
// bytes that saved. The root object starts at offset 0 of img, layout reads
// the objects, and opts are the limits of the target.
func Image(layout Layout, img []byte, opts Options) ([]byte, int, error) {
	out, _, err := Distill(layout, img, opts)
	if err != nil {
		return nil, 0, err
	}
	return out, len(img) - len(out), nil
}

// Distill is Image, and returns, in place of the bytes saved, where each of
// the objects it kept moved to; the bytes of an object it removed are in no
// move. When offsets wrap, the bytes of an object that a later one was laid
// over, or that lie past the end of the image it returns, are in no move.
func Distill(layout Layout, img []byte, opts Options) ([]byte, []Move, error) {
	d := &distiller{layout: layout, opts: opts, work: append([]byte(nil), img...)}
	if _, err := d.build(0, 0, 1); err != nil {
		return nil, nil, err
	}
	d.scrub()
	for d.eliminate() {
	}
	buf, end, err := d.rebuild()
	if err != nil {
		return nil, nil, err
	}
	var seen map[int]bool
	if opts.OffsetWrap == 0 {
		seen = make(map[int]bool)
	}
	if err := d.reconnect(buf, 0, seen); err != nil {
		return nil, nil, err
	}
	moves := d.moves
	if opts.OffsetWrap != 0 {
		moves = kept(moves, end)
	}
	return buf[:end], moves, nil
}

// kept returns the parts of moves whose bytes the image of end bytes holds,
// when offsets wrap: a move laid later over an earlier one's bytes takes them,
// and the image ends at end, so the part of a move that a later move covers,
// or that lies at or past end, is not kept.
func kept(moves []Move, end int) []Move {
	var out []Move
	for i, m := range moves {
		parts := cut([]Move{m}, end, max(end, m.To+m.Size))
		for _, later := range moves[i+1:] {
			parts = cut(parts, later.To, later.To+later.Size)
		}
		out = append(out, parts...)
	}
	return out
}

// cut returns the parts of moves whose destination lies outside [lo, hi).
func cut(moves []Move, lo, hi int) []Move {
	var out []Move
	for _, m := range moves {
		if before := min(m.To+m.Size, lo) - m.To; before > 0 {
			out = append(out, Move{From: m.From, To: m.To, Size: before})
		}
		if start := max(m.To, hi); start < m.To+m.Size {
			out = append(out, Move{From: m.From + start - m.To, To: start, Size: m.To + m.Size - start})
		}
	}
	return out
}

type distiller struct {
	layout Layout
	opts   Options
	work   []byte
	list   []*record
	moves  []Move
	words  int // the words the list takes, as Options.MaxWords counts them
}

// wrap is offset as the target keeps it.
func (d *distiller) wrap(offset int) int {
	if d.opts.OffsetWrap == 0 {
		return offset
	}
	return offset % d.opts.OffsetWrap
}

// build lists the object at offset and, after it, the objects below it, each
// object before the objects it holds. id is the object's id and next the id
// the first of its children takes; build returns the next id to hand out.
func (d *distiller) build(id uint32, offset int, next uint32) (uint32, error) {
	o, err := d.layout.Object(d.work, offset)
	if err != nil {
		return 0, err
	}
	if o.Span < 0 || offset+o.Span > len(d.work) {
		return 0, ErrTruncated
	}
	if d.words += 3 + o.Subs; d.opts.MaxWords > 0 && d.words > d.opts.MaxWords {
		return 0, ErrOverflow
	}
	r := &record{id: id, offset: offset, span: o.Span}
	for i := range o.Subs {
		r.subIDs = append(r.subIDs, next+uint32(i))
	}
	d.list = append(d.list, r)
	next += uint32(o.Subs)
	for i := range o.Subs {
		rel, err := d.layout.SubOffset(d.work, offset, i)
		if err != nil {
			return 0, err
		}
		if next, err = d.build(r.subIDs[i], d.wrap(offset+rel), next); err != nil {
			return 0, err
		}
	}
	return next, nil
}

// scrub clears the child offsets of every object, so that two objects with
// the same bytes compare equal wherever their children lie. Whatever else a
// child table holds stays.
func (d *distiller) scrub() {
	for _, r := range d.list {
		for i := range r.subIDs {
			d.layout.SetSubOffset(d.work, r.offset, i, 0)
		}
	}
}

// eliminate removes one object that a later object duplicates, and reports
// whether it found one. The earliest object whose children are all settled
// is taken, and the first later object equal to it kept in its place.
func (d *distiller) eliminate() bool {
	for m, match := range d.list {
		if !match.settled() {
			continue
		}
		for _, search := range d.list[m+1:] {
			if !d.equivalent(match, search) {
				continue
			}
			d.replace(match.id, search.id)
			d.list = append(d.list[:m], d.list[m+1:]...)
			return true
		}
	}
	return false
}

// settled reports whether every child of the object is flagged complete.
// An object with no children is.
func (r *record) settled() bool {
	for _, id := range r.subIDs {
		if id&complete == 0 {
			return false
		}
	}
	return true
}

// equivalent reports whether two objects have the same span, the same
// children, and the same bytes over it.
func (d *distiller) equivalent(a, b *record) bool {
	if a.span != b.span || len(a.subIDs) != len(b.subIDs) {
		return false
	}
	for i := range a.subIDs {
		if a.subIDs[i] != b.subIDs[i] {
			return false
		}
	}
	return bytes.Equal(d.work[a.offset:a.offset+a.span], d.work[b.offset:b.offset+b.span])
}

// replace points every child reference to oldID, or to newID, at newID,
// flagged complete.
func (d *distiller) replace(oldID, newID uint32) {
	for _, r := range d.list {
		for i, id := range r.subIDs {
			if id&^complete == oldID || id&^complete == newID {
				r.subIDs[i] = newID | complete
			}
		}
	}
}

// rebuild lays the surviving objects out in list order, and moves each
// record to its new place. It returns the buffer they are laid out in and
// where the image in it ends: the buffer's end, unless offsets wrap, when an
// object is laid at the wrapped offset over whatever lay there, and the image
// ends at the wrapped offset after the last.
func (d *distiller) rebuild() ([]byte, int, error) {
	var buf []byte
	at := 0
	for _, r := range d.list {
		if r.offset+r.span > len(d.work) {
			return nil, 0, fmt.Errorf("ERROR[INTERNAL] object at %d runs past the end of the image", r.offset)
		}
		if grow := at + r.span - len(buf); grow > 0 {
			buf = append(buf, make([]byte, grow)...)
		}
		copy(buf[at:], d.work[r.offset:r.offset+r.span])
		d.moves = append(d.moves, Move{From: r.offset, To: at, Size: r.span})
		r.offset = at
		at = d.wrap(at + r.span)
	}
	if d.opts.OffsetWrap == 0 {
		at = len(buf)
	}
	return buf, at, nil
}

// reconnect writes, into the child table of the object at list index i and,
// below it, of each of its children, the offset of each child's program
// relative to the object. An object shared by several parents is visited
// from each. That writes the same bytes again, so with seen, it is visited
// once; with seen nil, as when offsets wrap and objects may lie over each
// other, it is visited from each, and the last write is the one that stays.
func (d *distiller) reconnect(out []byte, i int, seen map[int]bool) error {
	if seen != nil {
		if seen[i] {
			return nil
		}
		seen[i] = true
	}
	r := d.list[i]
	for s, sub := range r.subIDs {
		at := d.index(sub &^ complete)
		if at < 0 {
			return fmt.Errorf("ERROR[INTERNAL] failed to locate Object Id %d in list", sub&^complete)
		}
		d.layout.SetSubOffset(out, r.offset, s, d.list[at].offset-r.offset)
		if err := d.reconnect(out, at, seen); err != nil {
			return err
		}
	}
	return nil
}

// index is the list index of the object with the given id, or -1.
func (d *distiller) index(id uint32) int {
	for i, r := range d.list {
		if r.id&^complete == id {
			return i
		}
	}
	return -1
}
