package linetable

import (
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/distill"
)

func anyLine(int, int) bool { return true }

// src is the record of a source line of file 1.
func src(line, offset, size int) Record {
	return Record{File: 1, Line: line, Offset: offset, Size: size, Cog: NoCog}
}

// A line's bytes are those written between its Begin and End; a line that
// writes nothing has no record, and a nested line splits the one around it.
func TestBeginEndNest(t *testing.T) {
	var tab Table
	tab.Begin(1, 2, 0) // a label: no bytes
	tab.End(0, 0x10)
	tab.Begin(1, 3, 0)
	tab.End(4, 0x10)
	tab.Begin(1, 5, 4) // a statement with a block
	tab.Begin(1, 6, 7)
	tab.End(9, NoCog)
	tab.BeginOther(MethodReturn, 9)
	tab.End(10, NoCog)
	tab.End(12, NoCog)
	want := []Record{
		{File: 1, Line: 3, Offset: 0, Size: 4, Cog: 0x10},
		src(5, 4, 3),
		src(6, 7, 2),
		{Kind: MethodReturn, Offset: 9, Size: 1, Cog: NoCog},
		src(5, 10, 2),
	}
	if got := tab.Records(); !slices.Equal(got, want) {
		t.Errorf("records\n%v\nwant\n%v", got, want)
	}
}

// Setting the offset back drops the records at and past it, cuts the one that
// runs past it, and starts an open line's run there.
func TestTruncate(t *testing.T) {
	var tab Table
	tab.Begin(1, 1, 0)
	tab.End(4, NoCog)
	tab.Begin(1, 2, 4)
	tab.Begin(1, 3, 6)
	tab.End(10, NoCog)
	tab.Truncate(5)
	tab.End(8, NoCog)
	want := []Record{src(1, 0, 4), src(2, 4, 1), src(2, 5, 3)}
	if got := tab.Records(); !slices.Equal(got, want) {
		t.Errorf("records\n%v\nwant\n%v", got, want)
	}
}

// Lines left open past bytes taken back are forgotten: the line open around
// them ends as if they had never begun.
func TestUnwind(t *testing.T) {
	var tab Table
	tab.Begin(1, 1, 0)
	tab.End(2, NoCog)
	tab.Begin(1, 2, 2) // the statement whose bytes are taken back
	depth := tab.Depth()
	tab.Begin(1, 3, 4)
	tab.Begin(1, 4, 6)
	if tab.Depth() != depth+2 {
		t.Fatalf("depth %d, want %d", tab.Depth(), depth+2)
	}
	tab.Truncate(2)
	tab.Unwind(depth)
	tab.Unwind(depth + 1) // deeper than open: nothing
	tab.End(2, NoCog)
	tab.Begin(1, 5, 2)
	tab.End(3, NoCog)
	if want := []Record{src(1, 0, 2), src(5, 2, 1)}; !slices.Equal(tab.Records(), want) || tab.Depth() != 0 {
		t.Errorf("records\n%v\nwant\n%v, depth %d", tab.Records(), want, tab.Depth())
	}
}

// A span taken from an offset replays at another, with the open line's run
// where it was relative to the span.
func TestSinceReplay(t *testing.T) {
	var tab Table
	tab.Begin(1, 1, 0) // the statement the block is in
	tab.Begin(1, 2, 3)
	tab.End(5, NoCog)
	span := tab.Since(2)
	want := Span{Records: []Record{src(1, 0, 1), src(2, 1, 2)}, Open: 3, HasOpen: true}
	if !span.Equal(want) {
		t.Fatalf("span %+v, want %+v", span, want)
	}
	var other Table
	other.Begin(1, 1, 10)
	other.Replay(span, 12)
	other.End(16, NoCog)
	got := other.Records()
	if w := []Record{src(1, 10, 2), src(1, 12, 1), src(2, 13, 2), src(1, 15, 1)}; !slices.Equal(got, w) {
		t.Errorf("replayed records\n%v\nwant\n%v", got, w)
	}
}

// Moving records splits one a move boundary crosses, drops a part in no
// move, and advances a part's cog address by where it starts in the record.
func TestMoved(t *testing.T) {
	recs := []Record{src(1, 0, 4), {File: 1, Line: 2, Offset: 4, Size: 8, Cog: 0x20}, src(3, 12, 4)}
	moves := []distill.Move{{From: 0, To: 0, Size: 8}, {From: 12, To: 8, Size: 4}}
	want := []Record{src(1, 0, 4), {File: 1, Line: 2, Offset: 4, Size: 4, Cog: 0x20}, src(3, 8, 4)}
	if got := Moved(recs, moves); !slices.Equal(got, want) {
		t.Errorf("moved\n%v\nwant\n%v", got, want)
	}
	moves = []distill.Move{{From: 8, To: 0, Size: 8}}
	want = []Record{{File: 1, Line: 2, Offset: 0, Size: 4, Cog: 0x24}, src(3, 4, 4)}
	if got := Moved(recs, moves); !slices.Equal(got, want) {
		t.Errorf("moved\n%v\nwant\n%v", got, want)
	}
}

// A cog address of -1 is a cog address and not NoCog: a part of its record
// that a move splits off,
// and a span taken from inside it, advance it as they advance any other.
func TestCogAddressMinusOneIsACogAddress(t *testing.T) {
	var tab Table
	tab.Begin(1, 1, 0)
	tab.End(4, -1)
	rec := Record{File: 1, Line: 1, Offset: 0, Size: 4, Cog: -1}
	if got := tab.Records(); !slices.Equal(got, []Record{rec}) {
		t.Fatalf("records %v, want %v", got, rec)
	}
	moves := []distill.Move{{From: 0, To: 0, Size: 2}, {From: 2, To: 8, Size: 2}}
	want := []Record{{File: 1, Line: 1, Offset: 0, Size: 2, Cog: -1}, {File: 1, Line: 1, Offset: 8, Size: 2, Cog: 1}}
	if got := Moved([]Record{rec}, moves); !slices.Equal(got, want) {
		t.Errorf("moved\n%v\nwant\n%v", got, want)
	}
	span := tab.Since(1)
	if len(span.Records) != 1 || span.Records[0].Cog != 0 {
		t.Errorf("span from the second byte %+v, want its cog address 0", span.Records)
	}
}

// A line that is ended with none open records nothing.
func TestEndWithNoLineOpen(t *testing.T) {
	var tab Table
	tab.End(4, NoCog)
	if got := tab.Records(); len(got) != 0 {
		t.Errorf("records %v, want none", got)
	}
	tab.Begin(1, 1, 0)
	tab.End(2, NoCog)
	tab.End(4, NoCog)
	if got := tab.Records(); len(got) != 1 {
		t.Errorf("records %v, want the one line's", got)
	}
}

func TestCheck(t *testing.T) {
	object := []byte{1, 2, 3, 4, 5, 0, 0, 0, 9, 8, 7, 6}
	loaded := append([]byte{0xEE, 0xEE}, object...)
	end := Record{Kind: MethodTableEnd, Offset: 8, Size: 4, Cog: NoCog}
	full := []Record{src(1, 0, 4), src(2, 4, 1), {Kind: Fill, Offset: 5, Size: 3, Cog: NoCog}, end}
	structure := []Record{end}
	if err := Check(full, object, loaded, 2, anyLine, structure); err != nil {
		t.Fatalf("a complete table fails: %v", err)
	}
	for _, c := range []struct {
		name      string
		recs      []Record
		loaded    []byte
		exists    func(int, int) bool
		structure []Record
		want      string
	}{
		{"a record omitted", slices.Delete(slices.Clone(full), 1, 2), loaded, anyLine, structure, "bytes $00004-$00004 are in no record"},
		{"the last record omitted", full[:3], loaded, anyLine, structure, "bytes $00008-$0000B are in no record"},
		{"records that overlap", append(slices.Clone(full), src(4, 3, 2)), loaded, anyLine, structure, "overlaps"},
		{"a record of no byte", append(slices.Clone(full), src(4, 6, 0)), loaded, anyLine, structure, "holds no byte"},
		{"a record past the end", append(slices.Clone(full), src(4, 12, 1)), loaded, anyLine, structure, "past the end"},
		{"a record before the image", append([]Record{src(4, -1, 1)}, full...), loaded, anyLine, structure, "starts before the image"},
		{"fill that is not zero", []Record{full[0], {Kind: Fill, Offset: 4, Size: 4}, end}, loaded, anyLine, structure, "not alignment fill"},
		{"a line no document has", full, loaded, func(_, line int) bool { return line != 2 }, structure, "names a line no document has"},
		{"bytes not where the hub address is", full, object, anyLine, structure, "does not hold the image's bytes"},
		{"structure the tables do not put there", full, loaded, anyLine, nil, "is not where the image's tables put one"},
		{"structure the table lacks", full, loaded, anyLine, append(slices.Clone(structure), Record{Kind: MethodReturn, Offset: 4, Size: 1}), "which no record holds"},
	} {
		err := Check(c.recs, object, c.loaded, 2, c.exists, c.structure)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want an error containing %q", c.name, err, c.want)
		}
	}
}
