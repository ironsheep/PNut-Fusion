package compose_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1/compose"
	"github.com/ironsheep/PNut-Fusion/internal/regress/p1run"
)

// The EEPROM image is the RAM image composed by the rule the P1 harness
// derives OpenSpin's EEPROM image by: the RAM image zero-filled to the
// EEPROM's size, with the two stack frames at the eight bytes below dbase.
func TestEepromIsTheDerivedImage(t *testing.T) {
	programs := []compose.Program{
		{Code: []byte{0x08, 0x00, 0x02, 0x00, 0x08, 0x00, 0x00, 0x00, 0x32, 0x00, 0x00, 0x00}},
		{Code: []byte{0x0C, 0x00, 0x02, 0x00, 0x08, 0x00, 0x04, 0x00, 0x40, 0x33, 0x32, 0x00}, VarSize: 40, FirstPubParams: 2,
			ClkFreq: 80_000_000, ClkMode: 0x6F},
	}
	for _, size := range []int{32768, 65536, 100} {
		for _, p := range programs {
			got, err := compose.Eeprom(p, size)
			if err != nil {
				t.Fatal(err)
			}
			want, err := p1run.DeriveEeprom(compose.RAM(p), size)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, want) {
				t.Errorf("%d bytes, var size %d: the image is not the derived one", size, p.VarSize)
			}
		}
	}
}

// An EEPROM that cannot hold the RAM image and the two stack frames above it
// is refused with the longs it is short by, as OpenSpin counts them.
func TestEepromTooSmall(t *testing.T) {
	p := compose.Program{Code: make([]byte, 12)}
	_, err := compose.Eeprom(p, 28)
	var se *compose.SizeError
	if !errors.As(err, &se) || err.Error() != "eeprom size exceeded by 2 longs." {
		t.Errorf("error %v, want eeprom size exceeded by 2 longs", err)
	}
}

// A compile of the DAT blocks alone is the program's bytes after its first
// long and its object table, to the end its first word gives.
func TestDat(t *testing.T) {
	program := []byte{0x0C, 0x00, 0x01, 0x00, 0x05, 0x00, 0x00, 0x00, 0x06, 0x00, 0x00, 0x00, 0xAA}
	if got, want := compose.Dat(program), []byte{5, 0, 0, 0, 6, 0, 0, 0}; !bytes.Equal(got, want) {
		t.Errorf("Dat = % X, want % X", got, want)
	}
}

// A program of fewer than 4 bytes has no DAT bytes at all.
func TestDatOfAProgramTooShortForAFirstLong(t *testing.T) {
	if got := compose.Dat([]byte{0x0C, 0x00, 0x01}); got != nil {
		t.Errorf("Dat of 3 bytes = % X, want none", got)
	}
}

// The first method's address and locals are read from the bytes after the
// program when the program is shorter than 8 bytes, as they are in the file.
func TestRAMReadsTheFirstMethodFromTheTailOfAShortProgram(t *testing.T) {
	p := compose.Program{Code: []byte{0x04, 0x00, 0x00, 0x00}, Tail: []byte{0x0A, 0x00, 0x03, 0x00}}
	img := compose.RAM(p)
	// vbase is 20 and dbase 28: pcurr is the program's start, 16, plus 10, and
	// dcurr is dbase and the first frame's 4 bytes, plus the locals, 3.
	if got, want := img[12:16], []byte{26, 0, 35, 0}; !bytes.Equal(got, want) {
		t.Errorf("pcurr and dcurr % X, want % X", got, want)
	}
}

// A program of fewer than 4 bytes has no first long to read the end from, so
// the span of its DAT bytes is empty.
func TestDatSpanOfAProgramTooShortForAFirstLong(t *testing.T) {
	for _, program := range [][]byte{nil, {0x0C, 0x00, 0x01}} {
		if start, end := compose.DatSpan(program); start != 0 || end != 0 {
			t.Errorf("DatSpan of %d bytes = %d, %d, want 0, 0", len(program), start, end)
		}
	}
}
