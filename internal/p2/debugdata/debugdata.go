// Package debugdata holds the records of the DEBUG statements of a program.
//
// Each DEBUG statement compiles to a record that tells the debugger what to
// show; the statement's code holds the record's number. The records of all
// the objects of a program share one table, so a record that two statements
// share is kept once. The table is a word per record, which gives where the
// record starts, followed by the records themselves; the debugger is given
// both, the table collapsed to what it uses.
package debugdata

import (
	"bytes"
	"encoding/binary"
	"slices"

	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
)

// Limits of the records and of their table.
const (
	// MaxRecord is the bytes of a record, its terminator among them.
	MaxRecord = 255
	// MaxRecords is the records a program has, numbered from 1.
	MaxRecords = 255
	// MaxData is the bytes of the table: its index and the records.
	MaxData = 0x4000
	// MaxCollapsed is the bytes the debugger holds of the collapsed table.
	MaxCollapsed = 0x2A00

	// IndexBytes is the bytes of the table's index, a word for each of the
	// 256 places a record number can be. Word 0 is not a record's: it holds
	// where the next record goes.
	IndexBytes = 0x200
)

// Record is the record of the DEBUG statement being compiled.
type Record struct {
	b []byte
}

// Append adds a byte, which is the low eight bits of v, to the record.
func (r *Record) Append(v int) error {
	if len(r.b) >= MaxRecord {
		return errtext.DebugRecordTooLong
	}
	r.b = append(r.b, byte(v))
	return nil
}

// Len is the bytes in the record.
func (r *Record) Len() int { return len(r.b) }

// Bytes returns the record's bytes.
func (r *Record) Bytes() []byte { return r.b }

// Clear empties the record.
func (r *Record) Clear() { r.b = r.b[:0] }

// Table is the records of a program, in the order they were made. Its zero
// value is not usable; New returns a table.
type Table struct {
	img [MaxData]byte
	end int // where the next record goes: the table's length
}

// New returns a table with no records.
func New() *Table {
	t := &Table{end: IndexBytes}
	t.setWord(0, IndexBytes)
	return t
}

func (t *Table) word(at int) int { return int(binary.LittleEndian.Uint16(t.img[at:])) }

func (t *Table) setWord(at, v int) { binary.LittleEndian.PutUint16(t.img[at:], uint16(v)) }

// Len is the table's length as it is made: the index and the records.
func (t *Table) Len() int { return t.end }

// Count is the number of records.
func (t *Table) Count() int {
	n := 0
	for i := 1; i <= MaxRecords && t.word(i<<1) != 0; i++ {
		n++
	}
	return n
}

// Inject returns the number of the record rec, adding it when the table has
// no record that starts with its bytes. A record that is the first bytes of
// a longer record is that record: the comparison is of rec's length, as
// PNut's is.
func (t *Table) Inject(rec []byte) (int, error) {
	if len(rec) > MaxRecord {
		return 0, errtext.DebugRecordTooLong
	}
	n := 1
	for t.word(n<<1) != 0 {
		if t.matches(n, rec) {
			return n, nil
		}
		if n++; n > MaxRecords {
			return 0, errtext.DebugRecordsFull
		}
	}
	at := t.word(0)
	if at+len(rec) > MaxData {
		return 0, errtext.DebugDataFull
	}
	copy(t.img[at:], rec)
	t.end = at + len(rec)
	t.setWord(n<<1, at)
	t.setWord(0, t.end)
	return n, nil
}

// Record returns the bytes of record n, its terminator among them, or nil
// when the table has no record n. The records lie back to back, so a record
// ends where the next starts.
func (t *Table) Record(n int) []byte {
	if n < 1 || n > MaxRecords || t.word(n<<1) == 0 {
		return nil
	}
	end := t.word(0)
	if n < MaxRecords && t.word((n+1)<<1) != 0 {
		end = t.word((n + 1) << 1)
	}
	return slices.Clone(t.img[t.word(n<<1):end])
}

// Truncate takes the table back to the length it had, length, before the
// records after it were entered: they are dropped, and the table is as if
// they had never been entered. A length the table has not passed changes
// nothing.
func (t *Table) Truncate(length int) {
	if length >= t.end {
		return
	}
	for n := 1; n <= MaxRecords && t.word(n<<1) != 0; n++ {
		if t.word(n<<1) >= length {
			t.setWord(n<<1, 0)
		}
	}
	clear(t.img[length:t.end])
	t.end = length
	t.setWord(0, length)
}

// Snapshot is a copy of a table, to put it back as it was.
type Snapshot struct{ t Table }

// Snapshot returns a copy of the table.
func (t *Table) Snapshot() *Snapshot { return &Snapshot{t: *t} }

// Restore puts the table back as snap found it.
func (t *Table) Restore(snap *Snapshot) { *t = snap.t }

// matches reports whether the bytes from where record n starts begin with
// rec. A record that runs past the table does not match.
func (t *Table) matches(n int, rec []byte) bool {
	at := t.word(n << 1)
	if at+len(rec) > MaxData {
		return false
	}
	return bytes.Equal(t.img[at:at+len(rec)], rec)
}

// Collapse returns the table as the debugger is given it: the index cut to a
// word for the end of the records and a word for each record, each pointing
// to where its record now starts, followed by the records.
func (t *Table) Collapse() []byte {
	words := 0
	for at := 0; at < IndexBytes && t.word(at) != 0; at += 2 {
		words++
	}
	out := make([]byte, 0, words*2+t.end-IndexBytes)
	for i := range words {
		v := t.word(i<<1) - (IndexBytes - words*2)
		out = binary.LittleEndian.AppendUint16(out, uint16(v))
	}
	return append(out, t.img[IndexBytes:t.end]...)
}
