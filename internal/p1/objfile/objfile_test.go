package objfile

import (
	"bytes"
	"errors"
	"slices"
	"testing"
)

// A file a parent refuses is refused: one with no room for its header, one
// whose checksum slot is past its end, and one whose interface is damaged, by a
// character a name cannot hold, by a name that is empty, or by a constant cut
// short. Of a file of DAT blocks alone, whose checksum is not checked, the
// interface is still read.
func TestParseRefusesADamagedFile(t *testing.T) {
	header := []byte{0, 0, 0, 0, 0}
	for _, tc := range []struct {
		name string
		data []byte
	}{
		{"short header", []byte{0, 0, 0}},
		{"no checksum slot", []byte{0, 0, 0, 0}},
		{"bad name character", append(slices.Clone(header), 'm')},
		{"empty name", append(slices.Clone(header), 0)},
		{"name with no end", append(slices.Clone(header), 'M')},
		{"constant cut short", append(slices.Clone(header), 'K', endCon, 1, 2)},
	} {
		if _, err := Parse(tc.data, true); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: Parse = %v, want ErrInvalid", tc.name, err)
		}
	}
	if _, err := Parse(append(slices.Clone(header), 'K', endCon, 1, 0, 0, 0), true); err != nil {
		t.Errorf("a whole constant: %v", err)
	}
	if _, err := Parse(append(slices.Clone(header), 'K', endCon, 1, 0, 0, 0), false); !errors.Is(err, ErrInvalid) {
		t.Errorf("a file with the wrong checksum: %v", err)
	}
}

// A file whose program is 32 KiB or more is read whole, its size word
// unsigned (ledger entry 9), as a smaller one is: the file Encode makes reads
// back as the file it was made from.
func TestParseReadsTheProgramSizeUnsigned(t *testing.T) {
	for _, size := range []int{0x7FFC, 0x8000, 40000, 0xFFFC} {
		f := File{VarSize: 8, Program: bytes.Repeat([]byte{0x5A}, size), Interface: Interface{{Kind: Pub, Name: "MAIN"}}}
		got, err := Parse(f.Encode(), false)
		if err != nil {
			t.Fatalf("a program of %d bytes: %v", size, err)
		}
		if got.VarSize != f.VarSize || !bytes.Equal(got.Program, f.Program) || len(got.Interface) != 1 || got.Interface[0] != f.Interface[0] {
			t.Errorf("a program of %d bytes reads back as %d bytes, %d of variables, interface %+v", size, len(got.Program), got.VarSize, got.Interface)
		}
	}
}
