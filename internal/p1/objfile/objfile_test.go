package objfile

import (
	"bytes"
	"testing"
)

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
