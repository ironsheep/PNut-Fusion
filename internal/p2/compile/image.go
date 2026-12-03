package compile

import (
	"errors"

	"github.com/ironsheep/PNut-Fusion/internal/p2/clock"
	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
)

// determinePasmMode sets pasmMode: the object is PASM only when it has DAT
// blocks and no block but CON and DAT.
func (o *object) determinePasmMode() {
	o.pasmMode = false
	for _, t := range o.cur.toks {
		if t.Type != spin2.TypeBlock {
			continue
		}
		switch spin2.Block(t.Value) {
		case spin2.BlockCon:
		case spin2.BlockDat:
			o.pasmMode = true
		default:
			o.pasmMode = false
			return
		}
	}
}

// mainConstant is the constant name of the object's main table, as the clock
// setting reads it.
func (o *object) mainConstant(name string) (clock.Constant, bool) {
	s, ok := o.main.Lookup(name, symbols.Own)
	if !ok {
		return clock.Constant{}, false
	}
	return clock.Constant{Integer: s.Value.Type == spin2.TypeConInt, Value: s.Value.Value}, true
}

// clockSetting determines the clock mode and frequency the program's constants
// ask for, and defines CLKMODE_ and CLKFREQ_ as the setting. It comes after
// the first CON passes and before the child objects and the last CON passes.
// debug is whether the build is a DEBUG build.
func (o *object) clockSetting(debug bool) (clock.Config, error) {
	cfg, err := clock.Determine(o.mainConstant, debug)
	if err != nil {
		return clock.Config{}, o.clockError(err)
	}
	o.main.Add("CLKMODE_", symbols.Own, symbol{Type: spin2.TypeConInt, Value: cfg.Mode})
	o.main.Add("CLKFREQ_", symbols.Own, symbol{Type: spin2.TypeConInt, Value: cfg.Freq})
	return cfg, nil
}

// autoClock reports whether _AUTOCLK allows the clock setter.
func (o *object) autoClock() (bool, error) {
	ok, err := clock.AutoClock(o.mainConstant)
	if err != nil {
		return false, o.cur.at(err)
	}
	return ok, nil
}

// clockError gives a clock setting error its position. Most are reported at
// line 1 of the object's file, because PNut has cleared its source position
// by the time it sets the clock; the two range errors of the PLL search are
// reported at the last token read.
func (o *object) clockError(err error) error {
	if errors.Is(err, errtext.XinFreqRange) || errors.Is(err, errtext.ClkFreqRange) {
		return o.cur.at(err)
	}
	var file int
	if len(o.cur.toks) > 0 {
		file = o.cur.toks[0].Pos.File
	}
	return &Error{Msg: err.Error(), Pos: token.Pos{File: file, Line: 1}}
}
