// Package linetable records which source line put which bytes in an object's
// image, for a listing that shows what each line of the source became. The
// table is the same for both chips.
//
// A table holds positions, never bytes: a record names a line and a run of
// the image, and the bytes are read from the final image when they are shown,
// so a byte patched after it was written shows as patched.
//
// A compiler opens a line before compiling it and closes it after (Begin and
// End), and the bytes written between are the line's. Lines nest: a line
// opened while another is open takes the bytes from there on, and the outer
// line resumes when it closes, so a statement's bytes are split around the
// statements of its block. Bytes no source line writes, alignment fill and
// the parts of an object's structure that belong to no line, are opened as a
// Kind of their own (BeginOther). When the compiler sets its write offset
// back to write bytes again, Truncate drops what the table holds at and past
// the offset, so the table holds the last pass's lines.
//
// When an image's bytes move, as when an object's children are linked after
// it and duplicate objects are removed, the records move with them (Move,
// Place, Shift); a record that a move boundary crosses is split there, and a
// part in no move is dropped with the bytes it named.
package linetable

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/ironsheep/PNut-Fusion/internal/distill"
)

// NoCog is the cog address of a record of hub code or data. It is a value no
// cog address takes, so a table can hold any cog address, -1 among them,
// beside it.
const NoCog = math.MinInt

// Kind is what put a record's bytes in the image: a source line, or one of a
// closed list of things that are no line.
type Kind uint8

const (
	// Source is the bytes of a source line.
	Source Kind = iota
	// Fill is alignment padding between lines: zeros, fewer than four, that
	// end on a long.
	Fill
	// MethodTableEnd is the long that ends an object's table of methods,
	// which holds the end of the object's own bytes.
	MethodTableEnd
	// MethodReturn is the return a method's code ends with, which none of
	// its lines writes.
	MethodReturn
	// FirstLong is the long a P1 object starts with: the length of the
	// object's own bytes, and where its table of child instances is and how
	// many entries it has.
	FirstLong
)

var kindNames = [...]string{Source: "source", Fill: "fill", MethodTableEnd: "method table end", MethodReturn: "method return", FirstLong: "first long"}

func (k Kind) String() string {
	if int(k) < len(kindNames) {
		return kindNames[k]
	}
	return fmt.Sprintf("kind %d", k)
}

// Record is a run of an object's image that one source line, or one of the
// other kinds, put there.
type Record struct {
	Kind Kind
	// File is the ID of the source document the line is from, as
	// source.Line.File, and Line its number in that file, from 1. Both are 0
	// for a record of another kind.
	File, Line int
	// Offset is where the run starts in the image, and Size its length, at
	// least 1.
	Offset, Size int
	// Cog is the cog address, in bytes, the run's first byte is assembled
	// for, or NoCog for hub code and data.
	Cog int
}

// End is the offset just past the run.
func (r Record) End() int { return r.Offset + r.Size }

// String names the record by its line, or its kind, and its run.
func (r Record) String() string {
	if r.Kind != Source {
		return fmt.Sprintf("%s ($%05X, %d bytes)", r.Kind, r.Offset, r.Size)
	}
	return fmt.Sprintf("line %d of file %d ($%05X, %d bytes)", r.Line, r.File, r.Offset, r.Size)
}

// Table is the line table of one object's image. Its zero value is empty and
// ready to use.
type Table struct {
	// records are the runs closed so far, in the order of their offsets.
	records []Record
	// open are the lines open, innermost last. The Offset of each is where
	// the run it is writing began; its Size is unused.
	open []Record
}

// Begin opens the line numbered line of the document file, whose bytes start
// at offset at. The run of the line open around it, if any, ends at at.
func (t *Table) Begin(file, line, at int) {
	t.begin(Record{Kind: Source, File: file, Line: line, Offset: at, Cog: NoCog})
}

// BeginOther opens bytes of kind k, which is not Source, at offset at, as
// Begin opens a line's.
func (t *Table) BeginOther(k Kind, at int) {
	t.begin(Record{Kind: k, Offset: at, Cog: NoCog})
}

func (t *Table) begin(r Record) {
	if n := len(t.open); n > 0 {
		t.close(t.open[n-1], r.Offset)
	}
	t.open = append(t.open, r)
}

// End closes the innermost open line, whose bytes end at offset at. cog is
// the cog address the line's bytes were assembled from, or NoCog for hub
// code and data: the mode a line ends in is the mode its bytes are in, since
// the line that changes it puts no bytes before the change. The line open
// around it, if any, resumes at at. Lines nest only in methods, whose code
// is hub code: a run a line ends before a nested line begins has no cog
// address.
func (t *Table) End(at, cog int) {
	n := len(t.open)
	if n == 0 {
		return
	}
	r := t.open[n-1]
	r.Cog = cog
	t.close(r, at)
	t.open = t.open[:n-1]
	if n > 1 {
		t.open[n-2].Offset = at
	}
}

// close records the run of the open line r that ends at offset at, if it
// holds a byte.
func (t *Table) close(r Record, at int) {
	if at > r.Offset {
		r.Size = at - r.Offset
		t.records = append(t.records, r)
	}
}

// Truncate drops the bytes at and past offset at, which the compiler is
// about to write again: the records that start there go, a record that runs
// past it is cut short, and an open line's run starts there at the latest.
func (t *Table) Truncate(at int) {
	keep := len(t.records)
	for keep > 0 && t.records[keep-1].Offset >= at {
		keep--
	}
	t.records = t.records[:keep]
	if keep > 0 && t.records[keep-1].End() > at {
		t.records[keep-1].Size = at - t.records[keep-1].Offset
	}
	for i := range t.open {
		t.open[i].Offset = min(t.open[i].Offset, at)
	}
}

// Depth is the number of lines open.
func (t *Table) Depth() int { return len(t.open) }

// Unwind forgets the lines opened after the first depth, which are left open
// by a compile that took their bytes back (Truncate) and will not end them.
func (t *Table) Unwind(depth int) {
	if depth < len(t.open) {
		t.open = t.open[:depth]
	}
}

// Records returns the records of the table, in the order of their offsets.
func (t *Table) Records() []Record { return slices.Clone(t.records) }

// Span is what a table recorded from an offset on, kept to be replayed where
// the same bytes are written again: the records, and where the innermost open
// line's run began, each relative to the offset.
type Span struct {
	Records []Record
	// Open is where the innermost open line's run began; HasOpen is false
	// when no line was open.
	Open    int
	HasOpen bool
}

// Since returns what the table recorded from offset at on: a record that
// began before at is in it from at on.
func (t *Table) Since(at int) Span {
	var s Span
	i := len(t.records) - 1
	for ; i >= 0 && t.records[i].Offset >= at; i-- {
		r := t.records[i]
		r.Offset -= at
		s.Records = append(s.Records, r)
	}
	if i >= 0 && t.records[i].End() > at {
		r := t.records[i]
		if r.Cog != NoCog {
			r.Cog += at - r.Offset
		}
		r.Offset, r.Size = 0, r.End()-at
		s.Records = append(s.Records, r)
	}
	slices.Reverse(s.Records)
	if n := len(t.open); n > 0 {
		s.Open, s.HasOpen = t.open[n-1].Offset-at, true
	}
	return s
}

// Replay records s again at offset at, where the bytes it was recorded with
// have been written again, and moves the innermost open line's run to where
// it began in s. The run of that line up to at is closed first, as the
// records of s take the bytes from at on.
func (t *Table) Replay(s Span, at int) {
	if n := len(t.open); n > 0 && len(s.Records) > 0 {
		t.close(t.open[n-1], at)
	}
	for _, r := range s.Records {
		r.Offset += at
		t.records = append(t.records, r)
	}
	if n := len(t.open); n > 0 && s.HasOpen {
		t.open[n-1].Offset = s.Open + at
	}
}

// Equal reports whether two spans hold the same records and open line.
func (s Span) Equal(o Span) bool {
	return slices.Equal(s.Records, o.Records) && s.Open == o.Open && s.HasOpen == o.HasOpen
}

// Moved returns records with their bytes moved by moves, in the order of
// their new offsets: each part of a record that lies in a move is at the
// move's destination, a record a move boundary crosses is split there, and a
// part that lies in no move is dropped.
func Moved(records []Record, moves []distill.Move) []Record {
	var out []Record
	for _, r := range records {
		for _, m := range moves {
			lo, hi := max(r.Offset, m.From), min(r.End(), m.From+m.Size)
			if lo >= hi {
				continue
			}
			part := r
			part.Offset, part.Size = m.To+lo-m.From, hi-lo
			if r.Cog != NoCog {
				part.Cog = r.Cog + lo - r.Offset
			}
			out = append(out, part)
		}
	}
	slices.SortStableFunc(out, func(a, b Record) int { return cmp.Compare(a.Offset, b.Offset) })
	return out
}

// Move moves the table's records by moves (Moved).
func (t *Table) Move(moves []distill.Move) { t.records = Moved(t.records, moves) }

// Place adds records of another image, moved by moves into this one: a
// child object's, by the place its program takes in its parent's image.
func (t *Table) Place(records []Record, moves []distill.Move) {
	t.records = append(t.records, Moved(records, moves)...)
	slices.SortStableFunc(t.records, func(a, b Record) int { return cmp.Compare(a.Offset, b.Offset) })
}

// Shift moves every record by delta bytes, as when a header is put before
// the image.
func (t *Table) Shift(delta int) {
	for i := range t.records {
		t.records[i].Offset += delta
	}
}

// Check reports how records fail to account for an object's image, or nil if
// they account for it exactly. object is the image the records' offsets are
// in, and loaded is the image as it is downloaded, which holds the object
// from hub address base on. The bytes of the records, read from loaded at
// their hub addresses, must reproduce object: every byte is in exactly one
// record, and no record runs outside it.
//
// A Source record must name a line that exists reports a document has. A
// Fill record must be zeros, fewer than four, that end on a long. The
// records of the other kinds must be exactly structure, which the target
// reads from the image's own tables: each where it says and of the size it
// says, and no other.
func Check(records []Record, object, loaded []byte, base int, exists func(file, line int) bool, structure []Record) error {
	recs := slices.Clone(records)
	slices.SortStableFunc(recs, func(a, b Record) int { return cmp.Compare(a.Offset, b.Offset) })
	var errs []error
	var structural []Record
	next := 0
	for _, r := range recs {
		switch {
		case r.Size < 1:
			errs = append(errs, fmt.Errorf("%s holds no byte", r))
			continue
		case r.Offset < 0:
			errs = append(errs, fmt.Errorf("%s starts before the image", r))
			next = max(next, r.End())
			continue
		case r.Offset < next:
			errs = append(errs, fmt.Errorf("%s overlaps the record before it, which ends at $%05X", r, next))
		case r.Offset > next:
			errs = append(errs, fmt.Errorf("bytes $%05X-$%05X are in no record", next, r.Offset-1))
		}
		next = max(next, r.End())
		if r.End() > len(object) {
			errs = append(errs, fmt.Errorf("%s runs past the end of the image, at $%05X", r, len(object)))
			continue
		}
		hub := base + r.Offset
		if hub < 0 || base+r.End() > len(loaded) {
			errs = append(errs, fmt.Errorf("%s is outside the downloaded image", r))
			continue
		}
		run := loaded[hub : base+r.End()]
		if !bytes.Equal(run, object[r.Offset:r.End()]) {
			errs = append(errs, fmt.Errorf("%s at hub $%05X does not hold the image's bytes", r, hub))
		}
		switch r.Kind {
		case Source:
			if r.Line < 1 || !exists(r.File, r.Line) {
				errs = append(errs, fmt.Errorf("%s names a line no document has", r))
			}
		case Fill:
			if r.Size > 3 || r.End()%4 != 0 || slices.ContainsFunc(run, func(c byte) bool { return c != 0 }) {
				errs = append(errs, fmt.Errorf("%s is not alignment fill", r))
			}
		default:
			structural = append(structural, Record{Kind: r.Kind, Offset: r.Offset, Size: r.Size, Cog: NoCog})
		}
	}
	if next < len(object) {
		errs = append(errs, fmt.Errorf("bytes $%05X-$%05X are in no record", next, len(object)-1))
	}
	return errors.Join(append(errs, checkStructure(structural, structure)...)...)
}

// checkStructure reports the structural records got that are not in want,
// and those of want that got lacks.
func checkStructure(got, want []Record) []error {
	key := func(r Record) Record { return Record{Kind: r.Kind, Offset: r.Offset, Size: r.Size, Cog: NoCog} }
	wanted := map[Record]bool{}
	for _, r := range want {
		wanted[key(r)] = true
	}
	var errs []error
	for _, r := range got {
		if !wanted[r] {
			errs = append(errs, fmt.Errorf("%s is not where the image's tables put one", r))
		}
		delete(wanted, r)
	}
	for _, r := range want {
		if wanted[key(r)] {
			errs = append(errs, fmt.Errorf("the image's tables put a %s at $%05X, %d bytes, which no record holds", r.Kind, r.Offset, r.Size))
		}
	}
	return errs
}
