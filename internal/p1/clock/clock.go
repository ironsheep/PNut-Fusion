// Package clock works out, from the constants an object defines, the clock the
// program starts with and the stack it leaves room for: the rules for _CLKMODE,
// _CLKFREQ, _XINFREQ, _STACK, _FREE and _DEBUG (OpenSpin d1991aa
// PropellerCompiler.cpp:1628-1852).
//
// The rules read the constants of the top object only after the whole object
// has compiled, so an error here comes after every error of the object's code.
package clock

import (
	"slices"

	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// Defaults of a program that sets no clock: the internal oscillator at its
// fast setting.
const (
	rcFastMode = 0
	rcFastFreq = 12_000_000
	rcSlowMode = 1
	rcSlowFreq = 20_000
)

// defaultStack is the room, in longs, a program leaves for its stack when it
// sets none.
const defaultStack = 16

// maxStack is the most longs _STACK and _FREE may add up to.
const maxStack = 0x2000

// Names are the constants the rules read, in upper case.
var Names = []string{"_STACK", "_FREE", "_CLKMODE", "_CLKFREQ", "_XINFREQ", "_DEBUG"}

// Symbols is what the rules read: the symbols of the object, any scope. A
// *symbols.Table is one.
type Symbols interface {
	Find(name string) (symbols.Entry, bool)
}

// Result is what the rules settle.
type Result struct {
	// StackRequirement is the room for the stack and the free space, in longs.
	StackRequirement int32
	// ClkMode is the byte the program's clock mode setting is stored as.
	ClkMode uint8
	// ClkFreq is the clock frequency, in hertz, as stored.
	ClkFreq int32
}

// Determine applies the rules to the symbols of an object, in OpenSpin's
// order: the stack, then the clock, then _DEBUG. The error is the first rule
// the symbols break.
func Determine(syms Symbols) (Result, errtext.Error) {
	var res Result
	var err errtext.Error
	if res.StackRequirement, err = stack(syms); err != "" {
		return res, err
	}
	if res.ClkMode, res.ClkFreq, err = clock(syms); err != "" {
		return res, err
	}
	return res, debug(syms)
}

// Cause returns the bytes of f the mistake behind msg, an error of Determine,
// is in: the name of the constant to change, where the text defines it. It is
// nil when the text has no such name.
func Cause(f *token.File, syms Symbols, msg errtext.Error) *token.Span {
	name := blamed(syms, msg)
	if name == "" {
		return nil
	}
	var first *token.Span
	for i, t := range f.Tokens {
		if t.Name != name {
			continue
		}
		at := &token.Span{Start: t.Start, End: t.End}
		if i+1 < len(f.Tokens) && f.Tokens[i+1].Type == symbols.Equal {
			return at
		}
		if first == nil {
			first = at
		}
	}
	return first
}

// blamed names the constant msg is about. Where a rule is broken by two
// constants together it is the one that is there without the other it needs,
// the second of two that exclude each other, or the larger of two whose sum is
// too large.
func blamed(syms Symbols, msg errtext.Error) string {
	defined := func(name string) bool {
		e, ok := syms.Find(name)
		return ok && e.Type != symbols.Undefined
	}
	notInteger := func(name string) bool {
		e, _ := syms.Find(name)
		return defined(name) && e.Type != symbols.Con
	}
	first := func(is func(string) bool, names ...string) string {
		if i := slices.IndexFunc(names, is); i >= 0 {
			return names[i]
		}
		return ""
	}
	switch msg {
	case errtext.StackFreeNotInteger, errtext.ClockSymbolNotInteger, errtext.DebugSymbolNotInteger:
		return first(notInteger, Names...)
	case errtext.StackFreeTooBig:
		stack, _ := syms.Find("_STACK")
		free, _ := syms.Find("_FREE")
		if !defined("_STACK") || defined("_FREE") && uint32(free.Value) > uint32(stack.Value) {
			return "_FREE"
		}
		return "_STACK"
	case errtext.ClkFreqWithoutClkMode, errtext.ClkFreqWithRC:
		return first(defined, "_CLKFREQ", "_XINFREQ")
	case errtext.ClkFreqAndXinFreq:
		return "_XINFREQ"
	case errtext.BadClkMode, errtext.ClkFreqRequired:
		return "_CLKMODE"
	}
	return ""
}

// Where returns the bytes an error of Determine blames: the first CON
// designator of the text, with none of its bytes, or the end of the text when
// it has no CON block.
func Where(f *token.File) (start, end int) {
	for _, t := range f.Tokens {
		if t.Type == symbols.Block && t.Value == symbols.BlockCon {
			return t.Start, t.Start
		}
	}
	last := f.Tokens[len(f.Tokens)-1]
	return last.Start, last.End
}

// integer returns the value of the constant called name. found is false when
// the symbols have no such name. A name that is anything but an integer
// constant is the error notInteger.
func integer(syms Symbols, name string, notInteger errtext.Error) (value int32, found bool, err errtext.Error) {
	e, ok := syms.Find(name)
	switch {
	case !ok || e.Type == symbols.Undefined:
		return 0, false, ""
	case e.Type != symbols.Con:
		return 0, false, notInteger
	}
	return e.Value, true, ""
}

// stack is the room for the stack: the 16 longs of the default, or _STACK in
// their place, with _FREE added. The sum may be 0x2000 longs, and no more,
// though the message says "under 8k". The sum is compared as an unsigned
// number: a negative one is over the limit, and refused with the same message,
// while a negative _STACK or _FREE that a positive one cancels is accepted
// (ledger entry 13).
func stack(syms Symbols) (int32, errtext.Error) {
	stack, haveStack, err := integer(syms, "_STACK", errtext.StackFreeNotInteger)
	if err != "" {
		return 0, err
	}
	free, _, err := integer(syms, "_FREE", errtext.StackFreeNotInteger)
	if err != "" {
		return 0, err
	}
	required := int32(defaultStack)
	if haveStack {
		required = stack
	}
	required += free
	if uint32(required) > maxStack {
		return 0, errtext.StackFreeTooBig
	}
	return required, ""
}

// bitPosition returns the position of the one bit set in v, which has 32 bits
// to look in. It is false when v has no bit set, or more than one.
func bitPosition(v int32) (int, bool) {
	pos, count := 0, 0
	for i := range 32 {
		if v&1 != 0 {
			pos = i
			count++
		}
		v >>= 1
	}
	return pos, count == 1
}

// clock works out the clock mode byte and the frequency from _CLKMODE and
// _CLKFREQ or _XINFREQ.
//
// The mode is the sum of constants that name one setting of each part of the
// clock: the oscillator, the crystal's drive and the phase-locked loop's
// multiplier. The rules check, in order, that the three symbols are integers,
// that a frequency has a mode, that both frequencies are not given, that the
// mode is a possible one, that an RC mode has no frequency, that a crystal
// mode has exactly one crystal setting and at most one multiplier, and that it
// has a frequency.
func clock(syms Symbols) (mode uint8, freq int32, err errtext.Error) {
	mode, freq = rcFastMode, rcFastFreq

	setting, haveMode, err := integer(syms, "_CLKMODE", errtext.ClockSymbolNotInteger)
	if err != "" {
		return 0, 0, err
	}
	clkFreq, haveFreq, err := integer(syms, "_CLKFREQ", errtext.ClockSymbolNotInteger)
	if err != "" {
		return 0, 0, err
	}
	xinFreq, haveXin, err := integer(syms, "_XINFREQ", errtext.ClockSymbolNotInteger)
	if err != "" {
		return 0, 0, err
	}

	switch {
	case !haveMode && !haveFreq && !haveXin:
		return mode, freq, ""
	case !haveMode:
		return 0, 0, errtext.ClkFreqWithoutClkMode
	case haveFreq && haveXin:
		return 0, 0, errtext.ClkFreqAndXinFreq
	}

	const (
		rcBits       = 0x003 // RCFAST or RCSLOW
		crystalBits  = 0x03C // XINPUT, XTAL1, XTAL2 and XTAL3
		multiplyBits = 0x7C0 // PLL1X to PLL16X
		validBits    = 0x7FF
	)
	if setting == 0 || uint32(setting)&^validBits != 0 || (setting&rcBits != 0 && setting&(crystalBits|multiplyBits) != 0) {
		return 0, 0, errtext.BadClkMode
	}

	if setting&rcBits != 0 {
		if haveFreq || haveXin {
			return 0, 0, errtext.ClkFreqWithRC
		}
		if setting == 2 {
			return rcSlowMode, rcSlowFreq, ""
		}
		return mode, freq, ""
	}

	crystal, ok := bitPosition(setting >> 2 & 0xF)
	if !ok {
		return 0, 0, errtext.BadClkMode
	}
	mode = uint8(crystal<<3 | 0x22)
	shift := 0
	if setting&multiplyBits != 0 {
		if shift, ok = bitPosition(setting >> 6); !ok {
			return 0, 0, errtext.BadClkMode
		}
		mode += uint8(shift + 0x41)
	}

	switch {
	case !haveFreq && !haveXin:
		return 0, 0, errtext.ClkFreqRequired
	case haveFreq:
		return mode, clkFreq, ""
	}
	return mode, xinFreq << shift, ""
}

// debug checks that _DEBUG, when it is defined, is an integer constant.
func debug(syms Symbols) errtext.Error {
	_, _, err := integer(syms, "_DEBUG", errtext.DebugSymbolNotInteger)
	return err
}
