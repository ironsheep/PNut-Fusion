package compile

import (
	"errors"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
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
//
// In a compile that goes on past its errors, a constant the setting reads whose
// definition failed makes the setting unknown, and it is not checked. A
// setting made while a constant it reads has no value yet is in doubt until
// the last CON pass, which settles it (settleClock): when it fails, it is
// unknown, and its error waits; when it does not, the errors of the constants
// that read it wait.
func (o *object) clockSetting(debug bool) (clock.Config, error) {
	if o.s.errs != nil && o.clockSettingFailed() {
		o.clockNotKnown()
		return clock.Config{}, nil
	}
	cfg, err := clock.Determine(o.mainConstant, debug)
	if err != nil {
		err = o.clockError(err)
		if o.s.errs != nil && o.clockSettingPending() {
			o.clockDoubt = err
			o.clockNotKnown()
			return clock.Config{}, nil
		}
		return clock.Config{}, err
	}
	if o.image.forms != nil {
		o.clockKeys = o.clockForms(debug)
	}
	o.main.Add("CLKMODE_", symbols.Own, symbol{Type: spin2.TypeConInt, Value: cfg.Mode})
	o.main.Add("CLKFREQ_", symbols.Own, symbol{Type: spin2.TypeConInt, Value: cfg.Freq})
	o.clockPending = o.s.errs != nil && o.clockSettingPending()
	return cfg, nil
}

// debugSettings are the download and DEBUG settings an object's constants
// make, which the debugger and the loader are given.
type debugSettings struct {
	pinTx, pinRx uint32
	baud         uint32
	disable      bool
	mask         uint32
	maskDefined  bool
}

// integerSetting reads the constant name: whether the object defines it,
// and its value. A definition that is not an integer constant is the error
// notInt.
func (o *object) integerSetting(name string, notInt errtext.Error) (uint32, bool, error) {
	c, ok := o.mainConstant(name)
	switch {
	case !ok:
		return 0, false, nil
	case !c.Integer:
		return 0, true, o.cur.at(notInt)
	}
	return c.Value, true, nil
}

// bauds reads the download baud, the DEBUG pins and the DEBUG baud from
// the constants that set them. DOWNLOAD_BAUD outlives the object: an object
// that does not define it, and the DEBUG baud by default, take it from the
// last object compiled that did, as PNut keeps it in a global it never
// resets.
func (o *object) bauds() error {
	if v, ok, err := o.integerSetting("DOWNLOAD_BAUD", errtext.DownloadBaudNotInteger); err != nil {
		return err
	} else if ok {
		o.s.downloadBaud = v
		o.s.baudSets++
		o.rec.setsBaud()
	}
	d := &o.debug
	d.pinTx = 62
	for _, name := range []struct {
		sym    string
		notInt errtext.Error
	}{{"DEBUG_PIN", errtext.DebugPinNotInteger}, {"DEBUG_PIN_TX", errtext.DebugPinTxNotInteger}} {
		if v, ok, err := o.integerSetting(name.sym, name.notInt); err != nil {
			return err
		} else if ok {
			d.pinTx = v & 0x3F
		}
	}
	d.pinRx = 63
	if v, ok, err := o.integerSetting("DEBUG_PIN_RX", errtext.DebugPinRxNotInteger); err != nil {
		return err
	} else if ok {
		d.pinRx = v & 0x3F
	}
	d.baud = o.s.downloadBaud
	if v, ok, err := o.integerSetting("DEBUG_BAUD", errtext.DebugBaudNotInteger); err != nil {
		return err
	} else if ok {
		d.baud = v
	}
	return nil
}

// debugEnables reads DEBUG_DISABLE and DEBUG_MASK.
func (o *object) debugEnables() error {
	d := &o.debug
	v, ok, err := o.integerSetting("DEBUG_DISABLE", errtext.DebugDisableNotInteger)
	if err != nil {
		return err
	}
	d.disable = ok && v != 0
	if d.mask, d.maskDefined, err = o.integerSetting("DEBUG_MASK", errtext.DebugMaskNotInteger); err != nil {
		return err
	}
	return nil
}

// clockForms are the forms of the constants a clock setting is made from, as
// they are when it is made: one whose value a later CON pass finds has no part
// in it.
func (o *object) clockForms(debug bool) []langform.Key {
	defined := func(name string) bool {
		_, ok := o.mainConstant(name)
		return ok
	}
	key := func(name, form string) []langform.Key { return []langform.Key{formKey(langform.Constant, name, form)} }
	xtl, hasXtl := o.mainConstant("_XTLFREQ")
	slow := hasXtl && clock.SlowCrystal(float64(xtl.Value))
	switch {
	case defined("_CLKFREQ"):
		form := symbols.ClockAlone
		switch {
		case slow:
			form = symbols.ClockLowXtl
		case hasXtl:
			form = symbols.ClockHighXtl
		case defined("_XINFREQ"):
			form = symbols.ClockXin
		}
		keys := key("_CLKFREQ", form)
		if defined("_ERRFREQ") {
			keys = append(keys, key("_ERRFREQ", symbols.SettingSet)...)
		}
		return keys
	case slow:
		return key("_XTLFREQ", symbols.ClockXtlLow)
	case hasXtl:
		return key("_XTLFREQ", symbols.ClockXtlHigh)
	case defined("_XINFREQ"):
		return key("_XINFREQ", symbols.ClockAlone)
	case defined("_RCFAST"):
		return key("_RCFAST", symbols.SettingSet)
	case defined("_RCSLOW"):
		return key("_RCSLOW", symbols.SettingSet)
	case debug:
		return key("CLKMODE_", symbols.ClockDefaultDebug)
	}
	return key("CLKMODE_", symbols.ClockDefault)
}

// noteSettings records the constants of the top object that set the program's
// clock and, in a DEBUG build, its debugger.
func (o *object) noteSettings() {
	if o.image.forms == nil {
		return
	}
	for _, k := range o.clockKeys {
		o.image.forms.Declare(k)
	}
	set := func(name, form string) { o.image.forms.Declare(formKey(langform.Constant, name, form)) }
	if o.s.opts.Debug {
		for _, name := range symbols.DebugSettings {
			if _, ok := o.mainConstant(name); ok {
				set(name, symbols.SettingSet)
			}
		}
		return
	}
	// Only a program without methods has a clock setter to leave out.
	if auto, ok := o.mainConstant("_AUTOCLK"); ok && o.pasmMode && o.clock.Mode != 0 {
		form := symbols.AutoClockOn
		if auto.Value == 0 {
			form = symbols.AutoClockOff
		}
		set("_AUTOCLK", form)
	}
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
