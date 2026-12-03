package debugdata

import (
	"bytes"
	"errors"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
)

func mustInject(t *testing.T, tab *Table, rec ...byte) int {
	t.Helper()
	n, err := tab.Inject(rec)
	if err != nil {
		t.Fatalf("Inject(% X): %v", rec, err)
	}
	return n
}

// A record the table has is the record it gives back, and a new record is
// the next number.
func TestInjectSharesIdenticalRecords(t *testing.T) {
	tab := New()
	a := mustInject(t, tab, 4, 0x41, 'x', 0, 0)
	b := mustInject(t, tab, 4, 0x41, 'y', 0, 0)
	again := mustInject(t, tab, 4, 0x41, 'x', 0, 0)
	if a != 1 || b != 2 || again != 1 || tab.Count() != 2 {
		t.Errorf("numbers %d, %d, %d of %d records; want 1, 2, 1 of 2", a, b, again, tab.Count())
	}
	if tab.Len() != 0x200+10 {
		t.Errorf("length %#x, want %#x", tab.Len(), 0x200+10)
	}
}

// The table's records and index as the debugger is given them, from the
// listing pnut-ts 1.55.12 writes with -d -l for
//
//	debug(udec(x))
//	debug(udec("a"))
//	debug(udec(1,2))
//	debug(udec(x), "a")
//	debug(`(x) `uhex(x))
//
// (the DEBUG data dump: the index, then the five records).
func TestCollapseMatchesPnutTS(t *testing.T) {
	tab := New()
	for _, rec := range [][]byte{
		{0x04, 0x41, 0x78, 0x00, 0x00},
		{0x04, 0x41, 0x00, 0x00},
		{0x04, 0x41, 0x31, 0x00, 0x40, 0x32, 0x00, 0x00},
		{0x04, 0x41, 0x78, 0x00, 0x06, 0x61, 0x00, 0x00},
		{0x06, 0x60, 0x28, 0x78, 0x29, 0x20, 0x00, 0x81, 0x78, 0x00, 0x00},
	} {
		mustInject(t, tab, rec...)
	}
	want := []byte{
		0x30, 0x00, 0x0C, 0x00, 0x11, 0x00, 0x15, 0x00, 0x1D, 0x00, 0x25, 0x00,
		0x04, 0x41, 0x78, 0x00, 0x00,
		0x04, 0x41, 0x00, 0x00,
		0x04, 0x41, 0x31, 0x00, 0x40, 0x32, 0x00, 0x00,
		0x04, 0x41, 0x78, 0x00, 0x06, 0x61, 0x00, 0x00,
		0x06, 0x60, 0x28, 0x78, 0x29, 0x20, 0x00, 0x81, 0x78, 0x00, 0x00,
	}
	if got := tab.Collapse(); !bytes.Equal(got, want) {
		t.Errorf("collapsed\n got % X\nwant % X", got, want)
	}
}

// With no record the collapsed table is its end marker alone.
func TestCollapseOfNothing(t *testing.T) {
	if got := New().Collapse(); !bytes.Equal(got, []byte{2, 0}) {
		t.Errorf("collapsed % X, want 02 00", got)
	}
}

// The comparison of a record with those of the table is of the new record's
// length: a record that is the first bytes of a longer one is the longer one.
// PNut compares so (p2com.asm:13465-13478) and so does PNut-TS
// (debugData.ts:117-130). The comparison also reads on past the end of a
// record, into the record that follows it.
func TestInjectComparesOnlyTheNewRecordsLength(t *testing.T) {
	tab := New()
	long := mustInject(t, tab, 1, 2, 0, 3, 0)
	next := mustInject(t, tab, 9, 8, 0, 0)
	if long != 1 || next != 2 {
		t.Fatalf("setup: numbers %d, %d", long, next)
	}
	if got := mustInject(t, tab, 1, 2, 0); got != long {
		t.Errorf("a prefix of record 1 is record %d, want 1", got)
	}
	if got := mustInject(t, tab, 1, 2, 0, 3, 0, 9, 8, 0); got != long {
		t.Errorf("record 1 and the start of record 2 is record %d, want 1", got)
	}
	if tab.Count() != 2 {
		t.Errorf("%d records, want the 2 of the setup", tab.Count())
	}
	if got := mustInject(t, tab, 1, 2, 1); got != 3 {
		t.Errorf("a record that differs is record %d, want 3", got)
	}
}

// A record that does not fit what is left of the table is refused, and
// leaves the table as it was.
func TestInjectRefusesARecordThatDoesNotFit(t *testing.T) {
	tab := New()
	filler := bytes.Repeat([]byte{7}, MaxRecord)
	filler[MaxRecord-1] = 0
	for i := 0; tab.Len()+MaxRecord <= MaxData; i++ {
		filler[0] = byte(i + 1)
		mustInject(t, tab, filler...)
	}
	last := tab.Count()
	probe := bytes.Clone(filler)
	probe[1] = 99
	if _, err := tab.Inject(probe); !errors.Is(err, errtext.DebugDataFull) {
		t.Errorf("a record past the table's end: %v, want %q", err, errtext.DebugDataFull)
	}
	if tab.Count() != last {
		t.Errorf("%d records after a refused one, want %d", tab.Count(), last)
	}
}

func TestInjectLimits(t *testing.T) {
	tab := New()
	for i := 1; i <= MaxRecords; i++ {
		if got := mustInject(t, tab, byte(i), 0); got != i {
			t.Fatalf("record %d numbered %d", i, got)
		}
	}
	if _, err := tab.Inject([]byte{0, 0, 7}); !errors.Is(err, errtext.DebugRecordsFull) {
		t.Errorf("256th record: %v, want %q", err, errtext.DebugRecordsFull)
	}
	if _, err := New().Inject(make([]byte, MaxRecord+1)); !errors.Is(err, errtext.DebugRecordTooLong) {
		t.Errorf("a record of 256 bytes: %v, want %q", err, errtext.DebugRecordTooLong)
	}
}

func TestRecordHoldsTheMostItMay(t *testing.T) {
	var r Record
	for i := range MaxRecord {
		if err := r.Append(i + 0x100); err != nil {
			t.Fatalf("byte %d: %v", i, err)
		}
	}
	if r.Len() != MaxRecord || r.Bytes()[3] != 3 {
		t.Errorf("record of %d bytes, byte 3 is %d; want %d and the low eight bits, 3", r.Len(), r.Bytes()[3], MaxRecord)
	}
	if err := r.Append(0); !errors.Is(err, errtext.DebugRecordTooLong) {
		t.Errorf("256th byte: %v, want %q", err, errtext.DebugRecordTooLong)
	}
	r.Clear()
	if r.Len() != 0 || r.Append(1) != nil {
		t.Error("a cleared record does not take bytes")
	}
}
