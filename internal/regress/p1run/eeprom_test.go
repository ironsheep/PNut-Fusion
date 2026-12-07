package p1run

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"
)

// program returns a binary image of n bytes with dbase as its header's
// dbase: every byte but the header is 0xAA.
func program(n, dbase int) []byte {
	p := bytes.Repeat([]byte{0xAA}, n)
	binary.LittleEndian.PutUint16(p[6:], 0x0010)
	binary.LittleEndian.PutUint16(p[8:], uint16(n))
	binary.LittleEndian.PutUint16(p[10:], uint16(dbase))
	return p
}

func TestDeriveEeprom(t *testing.T) {
	p := program(40, 60)
	e, err := DeriveEeprom(p, 128)
	if err != nil {
		t.Fatal(err)
	}
	want := make([]byte, 128)
	copy(want, p)
	copy(want[52:], []byte{0xFF, 0xFF, 0xF9, 0xFF, 0xFF, 0xFF, 0xF9, 0xFF})
	if !bytes.Equal(e, want) {
		t.Errorf("DeriveEeprom:\n got % X\nwant % X", e, want)
	}
	// A dbase of exactly vbase + 8 puts the marker right after the program.
	if e, err := DeriveEeprom(program(40, 48), 48); err != nil || !bytes.Equal(e[40:], eepromMarker) {
		t.Errorf("dbase = vbase + 8: % X, %v", e, err)
	}
}

func TestDeriveEepromRefusesAnImageTheRuleCannotJudge(t *testing.T) {
	for _, tc := range []struct {
		name    string
		program []byte
		size    int
		want    string
	}{
		{"no header", make([]byte, 12), 32768, "no 16-byte header"},
		{"vbase is not the length", program(40, 60)[:36], 32768, "vbase is 40"},
		{"dbase below vbase + 8", program(40, 47), 32768, "below vbase"},
		{"eeprom below dbase", program(40, 60), 59, "cannot hold dbase"},
	} {
		if _, err := DeriveEeprom(tc.program, tc.size); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v, want an error holding %q", tc.name, err, tc.want)
		}
	}
}

func TestProgramPart(t *testing.T) {
	p := program(44, 60)
	e, err := DeriveEeprom(p, 256)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ProgramPart(e)
	if err != nil || !bytes.Equal(got, p) {
		t.Errorf("ProgramPart = % X, %v; want % X", got, err, p)
	}
	for _, at := range []int{53, 100} { // a marker byte; a padding byte
		bad := bytes.Clone(e)
		bad[at] ^= 0x01
		if _, err := ProgramPart(bad); err == nil {
			t.Errorf("an eeprom with byte %d changed was accepted", at)
		}
	}
}
