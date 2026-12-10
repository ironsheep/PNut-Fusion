// Package compose makes the image a P1 program is loaded as from the compile
// of its top object, as OpenSpin composes it (OpenSpin d1991aa
// CompileSpin.cpp:388-466).
//
// The image starts with a header of 16 bytes: the clock frequency, the clock
// mode, a checksum, and five words that set up the Spin interpreter: where
// the program starts (pbase, always 16), where its variables start (vbase),
// where the stack starts (dbase), the first PUB method's code (pcurr) and
// its first free stack long (dcurr). The program follows, to vbase. Each word
// keeps the low 16 bits of its value.
package compose

import (
	"encoding/binary"
	"slices"
	"strconv"
)

// Program is what a program's image is made from: what the compile of its
// top object left.
type Program struct {
	// Code is the top object's program: its own bytes and its children's
	// programs after them.
	Code []byte
	// Tail is the rest of the top object's file after Code: its checksum and its
	// interface. OpenSpin reads the first method's address and locals from the
	// file's bytes 8 to 11, which are Code's bytes 4 to 7 unless Code is shorter
	// than 8 bytes, and then are Tail's (a program the 16-bit size of the file
	// cuts short is one). Bytes past the end of the file read as 0.
	Tail []byte
	// VarSize is the bytes the variables of the top object and of every child
	// instance take.
	VarSize int
	// FirstPubParams is the parameter count of the top object's first PUB
	// method, which the program starts in.
	FirstPubParams int
	// ClkFreq and ClkMode are the clock the program sets.
	ClkFreq int32
	ClkMode uint8
}

// pbase is where the program starts in the image.
const pbase = 0x10

// markerSum is the sum of the eight bytes an EEPROM image holds below dbase,
// two stack frames of FF FF F9 FF, which the checksum counts though the RAM
// image has none of them.
const markerSum = 2028

// RAM returns the program's RAM image: the header and the program, vbase
// bytes in all. Its bytes, with the two stack frames of an EEPROM image, sum
// to 0 mod 256.
func RAM(p Program) []byte {
	vbase := pbase + len(p.Code)
	img := make([]byte, vbase)
	header(img, p)
	var sum byte
	for _, b := range img {
		sum += b
	}
	img[5] = byte(-(int(sum) + markerSum))
	return img
}

// SizeError is an EEPROM too small for a program's image.
type SizeError struct {
	// Longs is how many longs the image, with the two stack frames above
	// it, is over the EEPROM's size.
	Longs int
}

func (e *SizeError) Error() string {
	return "eeprom size exceeded by " + strconv.Itoa(e.Longs) + " longs."
}

// Eeprom returns the program's EEPROM image of size bytes: the RAM image,
// then zeros, with the two stack frames FF FF F9 FF in the eight bytes below
// dbase. dbase is the full value, though the header keeps its low 16 bits
// alone. An image and its stack frames that do not fit size are a
// *SizeError. A stack frame byte past the end of the image, which only
// variables that fill the EEPROM to its end leave there, is not written.
func Eeprom(p Program, size int) ([]byte, error) {
	vbase := pbase + len(p.Code)
	if vbase+len(stackFrames) > size {
		return nil, &SizeError{Longs: (vbase + len(stackFrames) - size) >> 2}
	}
	img := make([]byte, size)
	copy(img, RAM(p))
	dbase := vbase + p.VarSize + len(stackFrames)
	for i, b := range stackFrames {
		if at := dbase - len(stackFrames) + i; at < size {
			img[at] = b
		}
	}
	return img, nil
}

// stackFrames are the bytes an EEPROM image holds in the eight bytes below
// dbase, which sum to markerSum.
var stackFrames = [8]byte{0xFF, 0xFF, 0xF9, 0xFF, 0xFF, 0xFF, 0xF9, 0xFF}

// Dat returns the image of a compile of the DAT blocks alone, from the top
// object's program: the bytes after its first long and its object table, to
// the end the program's first word gives, or to the end of a program of more
// than 65535 bytes, whose first word keeps the low 16 bits of its size. An
// end before the object table gives no bytes.
func Dat(program []byte) []byte {
	if len(program) < 4 {
		return nil
	}
	start, end := DatSpan(program)
	if end <= start {
		return []byte{}
	}
	return slices.Clone(program[start:end])
}

// DatSpan returns where the bytes Dat takes of program start and end in it.
// An end at or before the start takes none, and so does a program of fewer
// than 4 bytes.
func DatSpan(program []byte) (start, end int) {
	if len(program) < 4 {
		return 0, 0
	}
	size := int(binary.LittleEndian.Uint16(program))
	if len(program) > 0xFFFF {
		size = len(program)
	}
	return 4 + 4*int(program[3]), min(size, len(program))
}

// header writes the image's header and copies the program after it. The
// checksum byte is left 0.
func header(img []byte, p Program) {
	var first [4]byte
	for i := range first {
		switch k := 4 + i; {
		case k < len(p.Code):
			first[i] = p.Code[k]
		case k-len(p.Code) < len(p.Tail):
			first[i] = p.Tail[k-len(p.Code)]
		}
	}
	pubaddr := int(binary.LittleEndian.Uint16(first[0:]))
	publocs := int(binary.LittleEndian.Uint16(first[2:]))
	vbase := pbase + len(p.Code)
	dbase := vbase + p.VarSize + 8
	pcurr := pbase + pubaddr
	dcurr := dbase + 4 + p.FirstPubParams<<2 + publocs
	binary.LittleEndian.PutUint32(img[0:], uint32(p.ClkFreq))
	img[4] = p.ClkMode
	binary.LittleEndian.PutUint16(img[6:], pbase)
	binary.LittleEndian.PutUint16(img[8:], uint16(vbase))
	binary.LittleEndian.PutUint16(img[10:], uint16(dbase))
	binary.LittleEndian.PutUint16(img[12:], uint16(pcurr))
	binary.LittleEndian.PutUint16(img[14:], uint16(dcurr))
	copy(img[pbase:], p.Code)
}
