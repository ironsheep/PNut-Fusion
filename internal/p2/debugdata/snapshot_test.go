package debugdata

import (
	"bytes"
	"testing"
)

// A record is read back whole, from where it starts to where the next starts,
// and the last ends where the table does.
func TestRecordReadsBackWhatWasInjected(t *testing.T) {
	tab := New()
	first := []byte{4, 6, 'h', 'i', 0, 0x83, 0}
	second := []byte{4, 6, 'l', 'o', 'o', 'p', 0, 0x43, 0}
	mustInject(t, tab, first...)
	mustInject(t, tab, second...)
	if got := tab.Record(1); !bytes.Equal(got, first) {
		t.Errorf("record 1 % X, want % X", got, first)
	}
	if got := tab.Record(2); !bytes.Equal(got, second) {
		t.Errorf("record 2 % X, want % X", got, second)
	}
	for _, n := range []int{0, 3, -1, MaxRecords + 1} {
		if got := tab.Record(n); got != nil {
			t.Errorf("record %d is % X, want none", n, got)
		}
	}
}

// What Record returns is a copy: changing it leaves the table as it was.
func TestRecordIsACopy(t *testing.T) {
	tab := New()
	mustInject(t, tab, 1, 2, 0)
	tab.Record(1)[0] = 99
	if got := tab.Record(1); got[0] != 1 {
		t.Errorf("% X", got)
	}
}

// Records read back and entered in another table, in order, make that table.
func TestRecordsReplayedInOrderMakeTheSameTable(t *testing.T) {
	a := New()
	for i := byte(1); i <= 5; i++ {
		mustInject(t, a, 4, i, 'x', 0)
	}
	b := New()
	for n := 1; n <= a.Count(); n++ {
		mustInject(t, b, a.Record(n)...)
	}
	if !bytes.Equal(a.Collapse(), b.Collapse()) {
		t.Error("the replayed table differs")
	}
}

func TestRestorePutsTheTableBack(t *testing.T) {
	tab := New()
	mustInject(t, tab, 1, 1, 0)
	snap := tab.Snapshot()
	before := tab.Collapse()
	mustInject(t, tab, 2, 2, 0)
	mustInject(t, tab, 3, 3, 0)
	if tab.Count() != 3 {
		t.Fatalf("%d records", tab.Count())
	}
	tab.Restore(snap)
	if tab.Count() != 1 || !bytes.Equal(tab.Collapse(), before) {
		t.Errorf("%d records after the restore", tab.Count())
	}
	// A table put back goes on from where it was.
	if n := mustInject(t, tab, 9, 9, 0); n != 2 {
		t.Errorf("the next record is %d", n)
	}
}
