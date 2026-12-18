// Package clock works out the clock setting of a program from the
// constants it defines: the CLKMODE_ value the P2 is started with, the
// frequency CLKFREQ_ that results, and the crystal or input frequency it is
// made from.
package clock

import (
	"math"

	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
)

// Config is a clock setting.
type Config struct {
	Mode    uint32 // the clock mode, as the HUBSET instruction takes it
	Freq    uint32 // the clock frequency in Hz
	XinFreq uint32 // the crystal or input frequency in Hz; 0 for an RC oscillator
}

// Constant is a symbol of the program as the clock setting reads it.
type Constant struct {
	Integer bool // an integer constant; the other kinds are refused
	Value   uint32
}

// Lookup returns the constant the program defines under name, if it does.
type Lookup func(name string) (Constant, bool)

// The clock constants, each with the bit it sets in the set of those found.
const (
	bitClkMode = 0x80
	bitClkFreq = 0x40
	bitErrFreq = 0x20
	bitCLKFREQ = 0x10
	bitXtlFreq = 0x08
	bitXinFreq = 0x04
	bitRCFast  = 0x02
	bitRCSlow  = 0x01

	// critical is the set of constants that choose the clock source; the
	// others take no part in the choice.
	critical = bitCLKFREQ | bitXtlFreq | bitXinFreq | bitRCFast | bitRCSlow
)

// Fields of a clock mode: the oscillator's pin capacitance and its source.
const (
	modeXI15pf  = 0b1010 // 15 pF per pin, source XI
	modeXI30pf  = 0b1110 // 30 pF per pin, source XI
	modeXINoCap = 0b0110 // no capacitance, source XI
	modePLL15pf = 0b1011 // 15 pF per pin, source PLL
	modePLL30pf = 0b1111 // 30 pF per pin, source PLL
	modePLLNoCp = 0b0111 // no capacitance, source PLL
	modeRCSlow  = 0b0001

	rcFastFreq  = 20_000_000
	rcSlowFreq  = 20_000
	defaultXin  = 20_000_000 // the crystal _CLKFREQ alone, and DEBUG alone, assume
	pllCapSplit = 16_000_000 // crystals from this frequency use the smaller capacitance
)

// defaultErrFreq is the error a PLL setting may have when _ERRFREQ is not
// defined.
const defaultErrFreq = 1_000_000

// Determine returns the clock setting the constants name. With none of the
// clock constants defined a build is set to RCFAST, and a DEBUG build to a
// 20 MHz crystal.
func Determine(lookup Lookup, debug bool) (Config, error) {
	var found uint
	errFreq := float64(defaultErrFreq)
	var clk, xtl, xin float64
	for _, c := range []struct {
		name string
		bit  uint
	}{
		{"CLKMODE_", bitClkMode},
		{"CLKFREQ_", bitClkFreq},
		{"_ERRFREQ", bitErrFreq},
		{"_CLKFREQ", bitCLKFREQ},
		{"_XTLFREQ", bitXtlFreq},
		{"_XINFREQ", bitXinFreq},
		{"_RCFAST", bitRCFast},
		{"_RCSLOW", bitRCSlow},
	} {
		sym, ok := lookup(c.name)
		if !ok {
			continue
		}
		if !sym.Integer {
			return Config{}, errtext.ClockNotInteger
		}
		found |= c.bit
		v := float64(sym.Value)
		switch c.bit {
		case bitErrFreq:
			errFreq = v
		case bitCLKFREQ:
			clk = v
		case bitXtlFreq:
			xtl = v
		case bitXinFreq:
			xin = v
		}
	}
	if found&(bitClkMode|bitClkFreq) != 0 {
		return Config{}, errtext.ClockSetByCompiler
	}

	sources := found & critical
	if sources == 0 {
		if debug {
			sources, xtl = bitXtlFreq, defaultXin
		} else {
			sources = bitRCFast
		}
	}

	var cfg Config
	switch sources {
	case bitCLKFREQ:
		mode, freq, err := PLL(defaultXin, clk, errFreq)
		if err != nil {
			return Config{}, err
		}
		cfg = Config{Mode: mode | modePLL15pf, Freq: freq, XinFreq: defaultXin}
	case bitCLKFREQ | bitXtlFreq:
		mode, freq, err := PLL(xtl, clk, errFreq)
		if err != nil {
			return Config{}, err
		}
		caps := uint32(modePLL15pf)
		if SlowCrystal(xtl) {
			caps = modePLL30pf
		}
		cfg = Config{Mode: mode | caps, Freq: freq, XinFreq: uint32(xtl)}
	case bitCLKFREQ | bitXinFreq:
		mode, freq, err := PLL(xin, clk, errFreq)
		if err != nil {
			return Config{}, err
		}
		cfg = Config{Mode: mode | modePLLNoCp, Freq: freq, XinFreq: uint32(xin)}
	case bitXtlFreq:
		mode := uint32(modeXI15pf)
		if SlowCrystal(xtl) {
			mode = modeXI30pf
		}
		cfg = Config{Mode: mode, Freq: uint32(xtl), XinFreq: uint32(xtl)}
	case bitXinFreq:
		cfg = Config{Mode: modeXINoCap, Freq: uint32(xin), XinFreq: uint32(xin)}
	case bitRCFast:
		cfg = Config{Freq: rcFastFreq}
	case bitRCSlow:
		cfg = Config{Mode: modeRCSlow, Freq: rcSlowFreq}
	default:
		return Config{}, errtext.ClockConflict
	}
	return cfg, nil
}

// SlowCrystal reports whether a crystal of freq Hz has the larger capacitance,
// as one below 16 MHz has.
func SlowCrystal(freq float64) bool { return freq < pllCapSplit }

// The limits of the PLL's input and output, and of what a setting may
// ask of the VCO.
const (
	xinMin, xinMax = 250_000, 500_000_000
	clkMin, clkMax = 3_333_333, 500_000_000

	pfdMin   = 250_000
	multMax  = 1024
	vcoMin   = 99_000_000
	vcoSoft  = 201_000_000
	divdMax  = 64
	postBits = 16
)

// PLL searches the PLL settings that make about clk Hz from an input of xin
// Hz, and returns the one with the least error, or, of several with the
// same error, the last the search reaches. The error of a setting is the
// distance of its frequency from clk, and may not exceed allowedError. The
// mode returned has the PLL enabled and its crystal and source fields clear.
//
// The search is PNut's, in float64 and in its order, so that a tie goes the
// way PNut breaks it.
func PLL(xin, clk, allowedError float64) (mode, freq uint32, err error) {
	if xin < xinMin || xin > xinMax {
		return 0, 0, errtext.XinFreqRange
	}
	if clk < clkMin || clk > clkMax {
		return 0, 0, errtext.ClkFreqRange
	}
	found := false
	best := allowedError
	for pppp := range postBits {
		post := float64(max(2*pppp, 1))
		for divd := divdMax; divd > 0; divd-- {
			d := float64(divd)
			fpfd := jsRound(xin / d)
			mult := jsRound(post * d * clk / xin)
			fvco := jsRound(xin * mult / d)
			fout := jsRound(fvco / post)
			abse := math.Abs(fout - clk)
			if abse <= best && fpfd >= pfdMin && mult <= multMax && fvco >= vcoMin &&
				(fvco <= vcoSoft || fvco <= clk+allowedError) {
				found = true
				best = abse
				mode = 1<<24 | uint32(divd-1)<<18 | uint32(mult-1)<<8 | uint32((pppp-1)&0b1111)<<4
				freq = uint32(uint64(fout))
			}
		}
	}
	if !found {
		return 0, 0, errtext.PLLNotAchievable
	}
	return mode, freq, nil
}

// jsRound rounds as JavaScript's Math.round does: halves go up. For the
// non-negative values of the PLL search this is floor(x + 0.5) evaluated
// exactly.
func jsRound(x float64) float64 {
	f := math.Floor(x)
	if x-f >= 0.5 {
		return f + 1
	}
	return f
}

// AutoClock reports whether a PASM-only program is given the clock setter:
// when _AUTOCLK is not defined, or is not 0.
func AutoClock(lookup Lookup) (bool, error) {
	sym, ok := lookup("_AUTOCLK")
	switch {
	case !ok:
		return true, nil
	case !sym.Integer:
		return false, errtext.AutoClockNotInteger
	}
	return sym.Value != 0, nil
}
