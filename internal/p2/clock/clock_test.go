package clock

import (
	"errors"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
)

// defs is a program's clock constants, name to integer value.
type defs map[string]uint32

func (d defs) lookup(name string) (Constant, bool) {
	v, ok := d[name]
	return Constant{Integer: true, Value: v}, ok
}

// TestDetermineMatchesPNut checks settings against the CLKMODE and CLKFREQ
// lines of the listings pnut-ts 1.55.13 writes (-l) for programs defining
// just these constants. The PLL cases have several settings of equal error,
// so each fails if the search takes the first rather than the last.
func TestDetermineMatchesPNut(t *testing.T) {
	for _, c := range []struct {
		name    string
		defs    defs
		debug   bool
		mode    uint32
		freq    uint32
		xinFreq uint32
	}{
		{"_CLKFREQ alone", defs{"_CLKFREQ": 200_000_000}, false, 0x010009FB, 200_000_000, 20_000_000},
		{"_XTLFREQ with _CLKFREQ", defs{"_XTLFREQ": 10_000_000, "_CLKFREQ": 250_000_000}, false, 0x010018FF, 250_000_000, 10_000_000},
		{"_XINFREQ with _CLKFREQ and _ERRFREQ", defs{"_XINFREQ": 12_000_000, "_CLKFREQ": 297_000_000, "_ERRFREQ": 500_000}, false, 0x010C62F7, 297_000_000, 12_000_000},
		{"a crystal over 16 MHz", defs{"_XTLFREQ": 25_000_000, "_CLKFREQ": 333_333_333, "_ERRFREQ": 2_000_000}, false, 0x010827FB, 333_333_333, 25_000_000},
		{"a crystal under 16 MHz", defs{"_XTLFREQ": 5_000_000, "_CLKFREQ": 320_000_000, "_ERRFREQ": 100_000}, false, 0x01003FFF, 320_000_000, 5_000_000},
		{"_XTLFREQ alone", defs{"_XTLFREQ": 15_000_000}, false, 0x0E, 15_000_000, 15_000_000},
		{"_XINFREQ alone", defs{"_XINFREQ": 6_000_000}, false, 0x06, 6_000_000, 6_000_000},
		{"_RCSLOW", defs{"_RCSLOW": 1}, false, 0x01, 20_000, 0},
		{"_RCFAST", defs{"_RCFAST": 1}, false, 0, 20_000_000, 0},
		{"nothing", defs{}, false, 0, 20_000_000, 0},
		{"only _ERRFREQ", defs{"_ERRFREQ": 5}, false, 0, 20_000_000, 0},
		{"nothing, DEBUG", defs{}, true, 0x0A, 20_000_000, 20_000_000},
	} {
		got, err := Determine(c.defs.lookup, c.debug)
		want := Config{Mode: c.mode, Freq: c.freq, XinFreq: c.xinFreq}
		if err != nil || got != want {
			t.Errorf("%s: %+v, %v; want %+v", c.name, got, err, want)
		}
	}
}

func TestDetermineErrors(t *testing.T) {
	notInteger := func(name string) Lookup {
		return func(n string) (Constant, bool) { return Constant{Integer: n != name, Value: 1}, n == name }
	}
	for _, c := range []struct {
		name   string
		lookup Lookup
		want   errtext.Error
	}{
		{"a float _CLKFREQ", notInteger("_CLKFREQ"), errtext.ClockNotInteger},
		{"a float CLKMODE_", notInteger("CLKMODE_"), errtext.ClockNotInteger},
		{"CLKFREQ_ declared", defs{"CLKFREQ_": 1}.lookup, errtext.ClockSetByCompiler},
		{"_RCFAST and _RCSLOW", defs{"_RCFAST": 1, "_RCSLOW": 1}.lookup, errtext.ClockConflict},
		{"_XTLFREQ and _XINFREQ", defs{"_XTLFREQ": 1, "_XINFREQ": 1}.lookup, errtext.ClockConflict},
		{"_XINFREQ too low", defs{"_XINFREQ": 249_999, "_CLKFREQ": 100_000_000}.lookup, errtext.XinFreqRange},
		{"_CLKFREQ too low", defs{"_CLKFREQ": 3_333_332}.lookup, errtext.ClkFreqRange},
		{"_CLKFREQ too high", defs{"_CLKFREQ": 500_000_001}.lookup, errtext.ClkFreqRange},
		{"no setting within _ERRFREQ", defs{"_CLKFREQ": 100_000_001, "_ERRFREQ": 0}.lookup, errtext.PLLNotAchievable},
	} {
		_, err := Determine(c.lookup, false)
		if !errors.Is(err, c.want) {
			t.Errorf("%s: error %v, want %q", c.name, err, c.want)
		}
	}
}

// TestPLLTakesTheLastOfEqualErrors pins the tie rule: of the settings with
// the least error, the one searched last wins. 200 MHz from 20 MHz is made
// exactly by many settings; the one PNut reports is the last, with the
// post-divider at its largest.
func TestPLLTakesTheLastOfEqualErrors(t *testing.T) {
	mode, freq, err := PLL(20_000_000, 200_000_000, 1_000_000)
	if err != nil || mode != 0x010009F0 || freq != 200_000_000 {
		t.Errorf("PLL = %#x, %d, %v; want 0x010009F0, 200000000", mode, freq, err)
	}
}

func TestJSRoundGoesHalvesUp(t *testing.T) {
	for _, c := range []struct{ in, want float64 }{
		{2.5, 3}, {3.5, 4}, {2.4999999999999996, 2}, {0.49999999999999994, 0}, {7.0 / 2, 4}, {0, 0},
	} {
		if got := jsRound(c.in); got != c.want {
			t.Errorf("jsRound(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestAutoClock(t *testing.T) {
	for _, c := range []struct {
		name   string
		lookup Lookup
		want   bool
		err    error
	}{
		{"undefined", defs{}.lookup, true, nil},
		{"zero", defs{"_AUTOCLK": 0}.lookup, false, nil},
		{"one", defs{"_AUTOCLK": 1}.lookup, true, nil},
		{"a float", func(string) (Constant, bool) { return Constant{Value: 1}, true }, false, errtext.AutoClockNotInteger},
	} {
		got, err := AutoClock(c.lookup)
		if got != c.want || !errors.Is(err, c.err) {
			t.Errorf("%s: %v, %v; want %v, %v", c.name, got, err, c.want, c.err)
		}
	}
}
