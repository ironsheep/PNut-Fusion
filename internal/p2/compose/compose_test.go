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

// extClock is a clock a DEBUG build may have: an external one, of 200 MHz.
var extClock = clock.Config{Mode: 0x010009FB, Freq: 200_000_000}

// A DEBUG build puts the debugger first, then the DEBUG records, then the
// program as it is without DEBUG, whose interpreter is given the receive pin.
func TestDebugBuildIsTheDebuggerTheRecordsAndTheProgram(t *testing.T) {
	rt := runtime(t)
	obj := spinObject(0x34, 0x40, 1, 2, 0x8000_0005)
	data := []byte{0x0B, 0, 6, 0, 8, 0, 1, 0, 2, 3, 0}
	dbg := &Debug{Data: data, TxPin: 62, RxPin: 63, Baud: 2_000_000}
	img, err := Build(Program{Object: obj, Spin: true, Clock: extClock, Debug: dbg})
	if err != nil {
		t.Fatal(err)
	}
	plain, err := Build(Program{Object: obj, Spin: true, Clock: extClock})
	if err != nil {
		t.Fatal(err)
	}
	d := len(rt.Debugger)
	if len(img) != d+len(data)+len(plain) || !bytes.Equal(img[d:d+len(data)], data) {
		t.Fatalf("image of %d bytes, want the debugger (%d), the records (%d) and the program (%d)", len(img), d, len(data), len(plain))
	}
	app := img[d+len(data):]
	for off := 0; off < len(plain); off += 4 {
		switch off {
		case interpNoDebug, interpNoDebug + 4, interpNoDebug + 8:
			continue
		}
		if le(app, off) != le(plain, off) {
			t.Fatalf("program long at %#x is %#x, want %#x", off, le(app, off), le(plain, off))
		}
	}
	rx := uint32(63)
	for off, want := range map[int]uint32{
		interpNoDebug:     le(rt.Interpreter, interpNoDebug) | rx<<9,
		interpNoDebug + 4: le(rt.Interpreter, interpNoDebug+4) | rx,
		interpNoDebug + 8: le(rt.Interpreter, interpNoDebug+8) | rx<<9,
	} {
		if got := le(app, off); got != want {
			t.Errorf("interpreter long at %#x is %#x, want %#x", off, got, want)
		}
	}
	for off, want := range map[int]uint32{
		dbgAppSize: uint32(len(plain)), dbgClkFreq: extClock.Freq, dbgClkMode2: extClock.Mode,
		dbgClkMode1: extClock.Mode &^ 3, dbgBaud: 2_000_000,
	} {
		if got := le(img, off); got != want {
			t.Errorf("debugger long at %#x is %#x, want %#x", off, got, want)
		}
	}
	if img[dbgTxPin] != 62 || img[dbgRxPin] != 63 {
		t.Errorf("pins %d, %d; want 62, 63", img[dbgTxPin], img[dbgRxPin])
	}
	// What the program is not told leaves the debugger as it is.
	for off := 0; off < d; off++ {
		switch {
		case off >= dbgClkFreq && off < dbgAppSize+4, off == dbgHubset, off == dbgTxPin, off == dbgRxPin,
			off >= dbgBaud && off < dbgBaud+4:
			continue
		}
		if img[off] != rt.Debugger[off] {
			t.Fatalf("debugger byte at %#x changed to %#x", off, img[off])
		}
	}
}

// A PASM-only DEBUG build is the debugger, the records and the program, and
// has no clock setter.
func TestPASMDebugBuildHasNoClockSetter(t *testing.T) {
	rt := runtime(t)
	obj := bytes.Repeat([]byte{0xAB, 0xCD, 0xEF, 0x01}, 10)
	data := []byte{2, 0}
	img, err := Build(Program{Object: obj, Clock: extClock, ClockSetter: true, Debug: &Debug{Data: data, TxPin: 62, RxPin: 63, Baud: 1}})
	if err != nil {
		t.Fatal(err)
	}
	d := len(rt.Debugger)
	if len(img) != d+len(data)+len(obj) || !bytes.Equal(img[d+len(data):], obj) {
		t.Errorf("image of %d bytes, want the debugger, the records and the program of %d", len(img), len(obj))
	}
	if got := le(img, dbgAppSize); got != uint32(len(obj)) {
		t.Errorf("the debugger is told the program is %d bytes, want %d", got, len(obj))
	}
}

// The constants the debugger is set from.
func TestDebugSettings(t *testing.T) {
	obj := spinObject(0, 8, 0x8000_0000)
	build := func(d Debug) []byte {
		t.Helper()
		d.Data, d.TxPin, d.RxPin = []byte{2, 0}, 62, 63
		img, err := Build(Program{Object: obj, Spin: true, Clock: extClock, Debug: &d})
		if err != nil {
			t.Fatal(err)
		}
		return img
	}
	defined := func(v uint32) Setting { return Setting{Defined: true, Integer: true, Value: v} }

	if img := build(Debug{Cogs: defined(0x1AB)}); img[dbgHubset] != 0xAB {
		t.Errorf("DEBUG_COGS $1AB sets the byte to $%02X, want $AB", img[dbgHubset])
	}
	if got := le(build(Debug{CogInit: Setting{Defined: true}}), dbgBrkCond); got != 0x110 {
		t.Errorf("DEBUG_COGINIT, of any kind, sets the break condition to $%X, want $110", got)
	}
	if got := le(build(Debug{CogInit: defined(1), Main: Setting{Defined: true}}), dbgBrkCond); got != 1 {
		t.Errorf("DEBUG_MAIN and DEBUG_COGINIT set the break condition to $%X, want $1: main wins", got)
	}
	if img := build(Debug{Timestamp: Setting{Defined: true}, RxPin: 63}); img[dbgRxPin+3] != 0x80 {
		t.Errorf("DEBUG_TIMESTAMP sets byte $%02X, want $80", img[dbgRxPin+3])
	}
	// The delay is in milliseconds of the clock, and no more than a long.
	for _, c := range []struct{ ms, want uint32 }{{10, 2_000_000}, {0, 0}, {0x6000, 0xFFFFFFFF}, {0xFFFF_FFFF, 0xFFFFFFFF}} {
		if got := le(build(Debug{Delay: defined(c.ms)}), dbgDelay); got != c.want {
			t.Errorf("DEBUG_DELAY %d at 200 MHz gives $%X, want $%X", c.ms, got, c.want)
		}
	}
	// The kilohertz are whole: 12.345 MHz is 12345 of them.
	fractional := Program{Object: obj, Spin: true, Clock: clock.Config{Mode: 0x010009FB, Freq: 12_345_678},
		Debug: &Debug{Data: []byte{2, 0}, Delay: defined(3)}}
	img, err := Build(fractional)
	if err != nil || le(img, dbgDelay) != 3*12_345 {
		t.Errorf("DEBUG_DELAY 3 at 12,345,678 Hz gives $%X, %v; want %d", le(img, dbgDelay), err, 3*12_345)
	}
}

func TestDebugBuildFailures(t *testing.T) {
	obj := spinObject(0, 8, 0x8000_0000)
	notInt := Setting{Defined: true}
	const interp, code = 6280, 8 // the interpreter, and the code of the objects below
	for _, c := range []struct {
		name string
		prog Program
		want errtext.Error
	}{
		{"an internal clock", Program{Object: obj, Spin: true, Clock: clock.Config{Mode: 1, Freq: 200_000_000}, Debug: &Debug{}}, errtext.DebugClock},
		{"no clock set", Program{Object: obj, Spin: true, Debug: &Debug{}}, errtext.DebugClock},
		{"a clock under 10 MHz", Program{Object: obj, Spin: true, Clock: clock.Config{Mode: 0x010009FB, Freq: 9_999_999}, Debug: &Debug{}}, errtext.DebugClock},
		{"DEBUG_COGS a float", Program{Object: obj, Spin: true, Clock: extClock, Debug: &Debug{Cogs: notInt}}, errtext.DebugCogsNotInteger},
		{"DEBUG_DELAY a float", Program{Object: obj, Spin: true, Clock: extClock, Debug: &Debug{Delay: notInt}}, errtext.DebugDelayNotInteger},
		// Five bytes over the hub with the debugger's room, and under it
		// without.
		{"a Spin program past the hub with the debugger", Program{
			Object: spinObject(hubLimit-interp-code-stackBytes-debugReserve+5, code, 0x8000_0000), Spin: true, Clock: extClock, Debug: &Debug{},
		}, errtext.HubExceeded(5)},
		{"a PASM program past the hub with the debugger", Program{Object: make([]byte, hubLimit-debugReserve+4), Clock: extClock, Debug: &Debug{}}, errtext.HubExceeded(4)},
		{"a Spin program past the object buffer with the debugger", Program{
			Object: spinObject(objectLimit-interp-code-stackBytes-debugReserve+1, code, 0x8000_0000), Spin: true, Clock: extClock, Debug: &Debug{},
		}, errtext.ObjectTooLargeInterpreter},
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
