// Package compose places a compiled object in hub RAM and returns the image
// the P2 is downloaded: the program preceded by the runtime that starts it.
//
// A Spin program runs under the Spin2 interpreter, so its image is the
// interpreter followed by the object's code, with the interpreter's
// parameters set to where the code, the variables and the stack lie and to
// the clock. A PASM-only program is its own image, preceded, when the clock
// is set, by the clock setter that sets it.
package compose

import (
	"encoding/binary"
	"fmt"

	"github.com/ironsheep/PNut-Fusion/internal/p2/clock"
	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/ext"
)

// Program is a compiled top object and what its image is composed from.
type Program struct {
	// Object is the object file as the compiler wrote it. A Spin object
	// starts with its variable size and its code size, then holds its code,
	// a checksum and its public constants; a PASM-only object is its code.
	Object []byte
	// Spin is set when the program has methods, so it runs under the
	// interpreter; it is clear for a program of PASM alone.
	Spin bool
	// Clock is the clock the program is set to.
	Clock clock.Config
	// ClockSetter is set when a PASM-only program may be given the clock
	// setter: when _AUTOCLK is not defined, or is not 0. A program with
	// the clock mode 0 (RCFAST) needs no setter whatever this says, and a
	// Spin program, which sets its clock through the interpreter, never has
	// one.
	ClockSetter bool
}

// Limits of the object buffer and of the hub.
const (
	objectLimit = 0x1800000 // largest object the compiler builds
	hubLimit    = 0x80000   // the P2's hub RAM
	stackBytes  = 0x400     // stack the interpreter is given past the variables
)

// Offsets of the longs the interpreter is parameterised by.
const (
	interpPBase    = 0x30  // where the object's code starts
	interpVBase    = 0x34  // where the variables start, with the first method's index above bit 20
	interpDBase    = 0x38  // where the stack starts
	interpVarLongs = 0x3C  // longs of variables and stack, less one
	interpClkMode  = 0x40  // the clock mode
	interpClkFreq  = 0x44  // the clock frequency
	interpNoDebug  = 0xF78 // three instructions a DEBUG build fills in and any other build clears
)

// Offsets of the longs the clock setter is parameterised by.
const (
	setterExt1      = 0x00 // the three instructions that set an external clock,
	setterExt2      = 0x04 // cleared when the clock is the slow RC oscillator
	setterExt3      = 0x08
	setterRCSlow    = 0x28 // the instruction that sets the slow RC oscillator, cleared otherwise
	setterClkMode1  = 0x34 // the clock mode with its source bits clear
	setterClkMode2  = 0x38 // the clock mode
	setterAppBlocks = 0x3C // the application's length in 512-byte blocks, rounded up
)

// modeRCSlow is the clock mode of the slow RC oscillator.
const modeRCSlow = 0b01

// Build composes the image of p from the embedded runtime. It is the image of
// a build without DEBUG.
func Build(p Program) ([]byte, error) {
	rt, err := ext.Get()
	if err != nil {
		return nil, err
	}
	return build(rt, p)
}

func build(rt *ext.Runtime, p Program) ([]byte, error) {
	if p.Spin {
		if err := mustCover("interpreter", rt.Interpreter, interpNoDebug+12); err != nil {
			return nil, err
		}
		return withInterpreter(rt.Interpreter, p)
	}
	if err := mustCover("clock setter", rt.ClockSetter, setterAppBlocks+4); err != nil {
		return nil, err
	}
	return withClockSetter(rt.ClockSetter, p)
}

// mustCover fails for a runtime image that does not reach the last place it
// is patched, so that a missing or truncated image is never composed into a
// program.
func mustCover(name string, img []byte, patchEnd int) error {
	if len(img) < patchEnd {
		return fmt.Errorf("the %s image is %d bytes, but is patched up to byte %d", name, len(img), patchEnd)
	}
	return nil
}

// long returns the long at offset off of b, which is 0 past its end.
func long(b []byte, off int) uint32 {
	if off < 0 || off+4 > len(b) {
		return 0
	}
	return binary.LittleEndian.Uint32(b[off:])
}

func putLong(b []byte, off int, v uint32) { binary.LittleEndian.PutUint32(b[off:], v) }

// withInterpreter returns the interpreter, its parameters set, followed by
// the code of the Spin object.
func withInterpreter(interp []byte, p Program) ([]byte, error) {
	varSize := int(long(p.Object, 0))
	codeSize := int(long(p.Object, 4))

	// The object table, which follows the two sizes, lists the object's
	// methods and child objects two longs at a time and ends with a long that
	// has its top bit set. The count of longs before the end is the index of
	// the first method.
	var firstMethod uint32
	zeros := 15
	for off := 8; ; off += 8 {
		entry := long(p.Object, off)
		if entry == 0 {
			if zeros--; zeros <= 0 {
				return nil, errtext.ObjectTableUnterminated
			}
		}
		if entry&0x8000_0000 != 0 {
			break
		}
		firstMethod += 2
	}

	// The code is moved up from where the scan left the object's write
	// position, which is just past the table's last long.
	if scanEnd := 8 + 4*(int(firstMethod)+1); scanEnd+codeSize > objectLimit {
		return nil, errtext.ObjectTooLargeMove
	}
	interpLen := len(interp)
	codeEnd := interpLen + codeSize
	if codeEnd+varSize+stackBytes > objectLimit {
		return nil, errtext.ObjectTooLargeInterpreter
	}
	if over := codeEnd + varSize + stackBytes - hubLimit; over > 0 {
		return nil, errtext.HubExceeded(over)
	}

	img := make([]byte, codeEnd)
	copy(img, interp)
	if len(p.Object) > 8 {
		copy(img[interpLen:], p.Object[8:min(len(p.Object), 8+codeSize)])
	}
	putLong(img, interpPBase, uint32(interpLen))
	putLong(img, interpVBase, firstMethod<<20|uint32(codeEnd))
	putLong(img, interpDBase, uint32(codeEnd+varSize))
	putLong(img, interpVarLongs, uint32((varSize+stackBytes)>>2-1))
	putLong(img, interpClkMode, p.Clock.Mode)
	putLong(img, interpClkFreq, p.Clock.Freq)
	for i := range 3 {
		putLong(img, interpNoDebug+4*i, 0)
	}
	return img, nil
}

// withClockSetter returns the image of a PASM-only program: the object, and
// before it, when the clock needs setting, the clock setter with its
// parameters set.
func withClockSetter(setter []byte, p Program) ([]byte, error) {
	if len(p.Object) > hubLimit {
		return nil, errtext.HubExceeded(len(p.Object) - hubLimit)
	}
	if p.Clock.Mode == 0 || !p.ClockSetter {
		return append([]byte(nil), p.Object...), nil
	}
	if 2*len(p.Object) > objectLimit {
		return nil, errtext.ObjectTooLargeMove
	}
	img := make([]byte, len(setter)+len(p.Object))
	copy(img, setter)
	copy(img[len(setter):], p.Object)
	if p.Clock.Mode == modeRCSlow {
		putLong(img, setterExt1, 0)
		putLong(img, setterExt2, 0)
		putLong(img, setterExt3, 0)
	} else {
		putLong(img, setterRCSlow, 0)
	}
	putLong(img, setterClkMode1, p.Clock.Mode&^3)
	putLong(img, setterClkMode2, p.Clock.Mode)
	putLong(img, setterAppBlocks, uint32(len(img)>>11+1))
	return img, nil
}
