package compose

import (
	"bytes"
	"encoding/binary"
	"errors"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p2/clock"
	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/ext"
)

func runtime(t *testing.T) *ext.Runtime {
	t.Helper()
	rt, err := ext.Get()
	if err != nil {
		t.Fatal(err)
	}
	return rt
}

func le(b []byte, off int) uint32 { return binary.LittleEndian.Uint32(b[off:]) }

// spinObject is the object file of a Spin program of two methods: the two
// sizes, an object table of one pair of longs and its end, and filler.
func spinObject(varSize, codeSize uint32, table ...uint32) []byte {
	obj := make([]byte, 8+codeSize+8)
	binary.LittleEndian.PutUint32(obj[0:], varSize)
	binary.LittleEndian.PutUint32(obj[4:], codeSize)
	for i, v := range table {
		binary.LittleEndian.PutUint32(obj[8+4*i:], v)
	}
	for i := 8 + 4*len(table); i < len(obj); i++ {
		obj[i] = byte(i)
	}
	return obj
}

func TestPASMOnlyIsComposedWithoutTheInterpreter(t *testing.T) {
	rt := runtime(t)
	obj := bytes.Repeat([]byte{0xAB, 0xCD, 0xEF, 0x01}, 10)

	// The default clock needs no setting: the image is the object.
	img, err := Build(Program{Object: obj, Clock: clock.Config{Freq: 20_000_000}})
	if err != nil || !bytes.Equal(img, obj) {
		t.Fatalf("RCFAST: %d bytes, %v; want the object, %d bytes", len(img), err, len(obj))
	}
	if bytes.Contains(img, rt.Interpreter[:64]) {
		t.Error("a PASM-only image holds the interpreter")
	}

	// A set clock puts the clock setter in front, its parameters patched.
	cfg := clock.Config{Mode: 0x010009FB, Freq: 200_000_000}
	img, err = Build(Program{Object: obj, Clock: cfg, ClockSetter: true})
	if err != nil {
		t.Fatal(err)
	}
	setter := rt.ClockSetter
	if len(img) != len(setter)+len(obj) || !bytes.Equal(img[len(setter):], obj) {
		t.Fatalf("image of %d bytes, want the setter (%d) and the object (%d)", len(img), len(setter), len(obj))
	}
	if le(img, 0x34) != cfg.Mode&^3 || le(img, 0x38) != cfg.Mode || le(img, 0x3C) != uint32(len(img)>>11+1) {
		t.Errorf("setter parameters %#x, %#x, %#x", le(img, 0x34), le(img, 0x38), le(img, 0x3C))
	}
	if le(img, 0x28) != 0 {
		t.Errorf("the RC slow instruction at 0x28 is %#x, want it cleared for an external clock", le(img, 0x28))
	}
	// Everything of the setter outside its patched longs is the embedded setter.
	for off := 0; off < len(setter); off += 4 {
		patched := off == 0x28 || off == 0x34 || off == 0x38 || off == 0x3C
		if !patched && le(img, off) != le(setter, off) {
			t.Errorf("setter long at %#x changed to %#x", off, le(img, off))
		}
	}

	// _AUTOCLK = 0 keeps the setter out.
	img, err = Build(Program{Object: obj, Clock: cfg, ClockSetter: false})
	if err != nil || !bytes.Equal(img, obj) {
		t.Errorf("_AUTOCLK 0: %d bytes, %v; want the object", len(img), err)
	}
}

func TestClockSetterForTheSlowRCOscillator(t *testing.T) {
	rt := runtime(t)
	obj := make([]byte, 100)
	img, err := Build(Program{Object: obj, Clock: clock.Config{Mode: 1, Freq: 20_000}, ClockSetter: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, off := range []int{0, 4, 8} {
		if le(img, off) != 0 {
			t.Errorf("long at %#x is %#x, want it cleared", off, le(img, off))
		}
	}
	if le(img, 0x28) != le(rt.ClockSetter, 0x28) {
		t.Errorf("the RC slow instruction at 0x28 is %#x, want %#x", le(img, 0x28), le(rt.ClockSetter, 0x28))
	}
	if le(img, 0x34) != 0 || le(img, 0x38) != 1 {
		t.Errorf("setter modes %#x, %#x; want 0, 1", le(img, 0x34), le(img, 0x38))
	}
}

func TestSpinImageIsTheInterpreterAndTheCode(t *testing.T) {
	rt := runtime(t)
	// An object table of one method and one child object (two pairs of
	// longs) puts the first method at index 4.
	obj := spinObject(0x34, 0x40, 1, 2, 3, 4, 0x8000_0005)
	cfg := clock.Config{Mode: 0x1234_5678, Freq: 0x0ABC_DEF0}
	img, err := Build(Program{Object: obj, Spin: true, Clock: cfg})
	if err != nil {
		t.Fatal(err)
	}
	n := len(rt.Interpreter)
	if len(img) != n+0x40 || !bytes.Equal(img[n:], obj[8:8+0x40]) {
		t.Fatalf("image of %d bytes, want the interpreter (%d) and 0x40 bytes of code", len(img), n)
	}
	for off, want := range map[int]uint32{
		0x30:  uint32(n),
		0x34:  4<<20 | uint32(n+0x40),
		0x38:  uint32(n + 0x40 + 0x34),
		0x3C:  (0x34+0x400)>>2 - 1,
		0x40:  cfg.Mode,
		0x44:  cfg.Freq,
		0xF78: 0, 0xF7C: 0, 0xF80: 0,
	} {
		if got := le(img, off); got != want {
			t.Errorf("long at %#x is %#x, want %#x", off, got, want)
		}
	}
	// The rest of the interpreter is untouched.
	for off := 0; off < n; off += 4 {
		switch off {
		case 0x30, 0x34, 0x38, 0x3C, 0x40, 0x44, 0xF78, 0xF7C, 0xF80:
			continue
		}
		if le(img, off) != le(rt.Interpreter, off) {
			t.Fatalf("interpreter long at %#x changed to %#x", off, le(img, off))
		}
	}
}

func TestComposeFailures(t *testing.T) {
	for _, c := range []struct {
		name string
		prog Program
		want errtext.Error
	}{
		{"an object table with no end", Program{Object: make([]byte, 200), Spin: true}, errtext.ObjectTableUnterminated},
		{"a program past the hub", Program{Object: spinObject(0x80000, 0x10, 0x8000_0000), Spin: true}, errtext.HubExceeded(0x80000 + 0x10 + 6280 + 0x400 - 0x80000)},
		{"a PASM program past the hub", Program{Object: make([]byte, 0x80004)}, errtext.HubExceeded(4)},
		{"a program past the object buffer", Program{Object: spinObject(0x1800000, 0x10, 0x8000_0000), Spin: true}, errtext.ObjectTooLargeInterpreter},
	} {
		_, err := Build(c.prog)
		if !errors.Is(err, c.want) {
			t.Errorf("%s: error %v, want %q", c.name, err, c.want)
		}
	}
}

// TestBuildRefusesAShortRuntime requires a runtime image that does not reach
// its patch sites, as a missing one does not, to be an error and not an
// image without a runtime.
func TestBuildRefusesAShortRuntime(t *testing.T) {
	good := runtime(t)
	for _, c := range []struct {
		name string
		rt   ext.Runtime
		prog Program
	}{
		{"no interpreter", ext.Runtime{ClockSetter: good.ClockSetter}, Program{Object: spinObject(0, 8, 0x8000_0000), Spin: true}},
		{"a truncated interpreter", ext.Runtime{Interpreter: good.Interpreter[:0xF00]}, Program{Object: spinObject(0, 8, 0x8000_0000), Spin: true}},
		{"no clock setter", ext.Runtime{Interpreter: good.Interpreter}, Program{Object: make([]byte, 16)}},
	} {
		img, err := build(&c.rt, c.prog)
		if err == nil || img != nil {
			t.Errorf("%s: composed %d bytes, error %v", c.name, len(img), err)
		}
	}
}
