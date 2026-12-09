package p1run

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

// eepromMarker is what OpenSpin writes in the eight bytes below dbase in an
// eeprom image.
var eepromMarker = []byte{0xFF, 0xFF, 0xF9, 0xFF, 0xFF, 0xFF, 0xF9, 0xFF}

// maxDerivable is the length at which a binary image stops being one whose
// eeprom the derivation rule can judge.
const maxDerivable = 1 << 16

// EepromDerivable reports whether the eeprom image of a default compile can be
// judged by DeriveEeprom from its binary golden. The header keeps only the low
// 16 bits of vbase and dbase (PropellerCompiler/CompileSpin.cpp:437) while the
// eeprom marker uses the full dbase, so the rule holds only for a binary
// shorter than 65,536 bytes. A longer one is an image OpenSpin truncates
// silently with exit code 0 (entry 8 of testdata/p1/OPENSPIN-DEFECTS.md): its
// binary is a golden like any other, but its eeprom is neither captured nor
// judged. The capture and the harness both ask this, and an eeprom-format run
// or a raw eeprom output that falls outside the range is not excused by it.
func EepromDerivable(binary []byte) bool { return len(binary) < maxDerivable }

// DeriveEeprom returns the eeprom image of size bytes that OpenSpin writes
// for the program whose binary image is program.
//
// The rule is OpenSpin's own composition (PropellerCompiler/CompileSpin.cpp
// :388-450): ComposeRAM fills a zeroed buffer either of vbase bytes (the
// binary) or of the eeprom size, puts FF FF F9 FF FF FF F9 FF at dbase-8
// through dbase-1 in the eeprom only (:420-427), and writes the same header,
// code and checksum into both. So the eeprom is the binary, zero-filled to
// the eeprom size, with the marker at dbase-8, where dbase is the header word
// at 0x0A. The P1 harness holds the rule to OpenSpin's own eeprom image after
// every default compile that succeeds with an image the rule can judge
// (EepromDerivable), so a reference run that breaks it fails.
//
// The header keeps only the low 16 bits of vbase and dbase (:436-437) while
// the marker uses the full dbase, so the rule holds only while dbase is
// below 65,536. DeriveEeprom refuses an image whose header cannot be the
// full value: a binary whose length is not the header's vbase, a dbase below
// vbase + 8, or an eeprom size below dbase.
func DeriveEeprom(program []byte, size int) ([]byte, error) {
	if len(program) < 16 {
		return nil, fmt.Errorf("a program image of %d bytes has no 16-byte header", len(program))
	}
	vbase := int(binary.LittleEndian.Uint16(program[8:]))
	dbase := int(binary.LittleEndian.Uint16(program[10:]))
	switch {
	case vbase != len(program):
		return nil, fmt.Errorf("the header's vbase is %d but the program image is %d bytes", vbase, len(program))
	case dbase < vbase+len(eepromMarker):
		return nil, fmt.Errorf("the header's dbase %d is below vbase %d + 8, so it is not the full value", dbase, vbase)
	case size < dbase:
		return nil, fmt.Errorf("an eeprom of %d bytes cannot hold dbase %d", size, dbase)
	}
	eeprom := make([]byte, size)
	copy(eeprom, program)
	copy(eeprom[dbase-len(eepromMarker):], eepromMarker)
	return eeprom, nil
}

// ProgramPart returns the program image an eeprom image holds: its first
// vbase bytes, vbase being the header word at 0x08. It refuses an eeprom
// image that is not DeriveEeprom of that program part at its own size, so a
// golden written from it lets the whole image be derived again.
func ProgramPart(eeprom []byte) ([]byte, error) {
	if len(eeprom) < 16 {
		return nil, fmt.Errorf("an eeprom image of %d bytes has no 16-byte header", len(eeprom))
	}
	vbase := int(binary.LittleEndian.Uint16(eeprom[8:]))
	if vbase > len(eeprom) {
		return nil, fmt.Errorf("the header's vbase %d lies beyond the %d-byte eeprom image", vbase, len(eeprom))
	}
	program := eeprom[:vbase]
	derived, err := DeriveEeprom(program, len(eeprom))
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(derived, eeprom) {
		return nil, fmt.Errorf("the eeprom image is not its program part composed by the eeprom rule")
	}
	return bytes.Clone(program), nil
}
