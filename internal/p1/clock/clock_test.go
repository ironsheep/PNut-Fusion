package clock_test

import (
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1/clock"
	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/expr"
	"github.com/ironsheep/PNut-Fusion/internal/p1/preproc"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

const corpus = "../../../testdata/p1"

// lexCase preprocesses and lexes a case's top.spin as a default compile does.
func lexCase(t *testing.T, area, name string) *token.File {
	t.Helper()
	src, err := os.ReadFile(filepath.Join(corpus, area, name, "top.spin"))
	if err != nil {
		t.Fatal(err)
	}
	res, err := preproc.Run("top.spin", src, preproc.State{}, preproc.Env{Options: preproc.OpenSpin(false)})
	if err != nil {
		t.Fatal(err)
	}
	f := token.Lex("top.spin", token.FromUTF8(res.Text))
	if f.Err != nil {
		t.Fatalf("%s: lexical error %v", name, f.Err)
	}
	return f
}

// constants returns the symbols of f's CON blocks, defined as the compiler
// defines them, and then those of between.
func constants(t *testing.T, f *token.File, between func(*symbols.Table)) *symbols.Table {
	t.Helper()
	tab := symbols.NewTable()
	if _, err := expr.Constants(f, tab, expr.FirstPass); err != nil {
		t.Fatalf("first pass: %v", err.Msg)
	}
	if between != nil {
		between(tab)
	}
	if _, err := expr.Constants(f, tab, expr.SecondPass); err != nil {
		t.Fatalf("second pass: %v", err.Msg)
	}
	return tab
}

// with returns a table with the integer constants of vals.
func with(vals map[string]int32) *symbols.Table {
	tab := symbols.NewTable()
	for name, v := range vals {
		tab.Add(name, symbols.Con, v, 0)
	}
	return tab
}

// report is the error in the four lines OpenSpin prints.
func report(f *token.File, msg errtext.Error) string {
	start, end := clock.Where(f)
	pos := f.Position(start)
	s := f.Name + "(" + strconv.Itoa(pos.Line) + ":" + strconv.Itoa(pos.Col) + ") : error : " + string(msg) + "\n"
	if start == end && start >= len(f.Src) {
		return s + "Line:\nEnd Of File\nOffending Item: N/A\n"
	}
	line, item := "N/A", "N/A"
	if end > start {
		ls, le := f.LineBounds(start)
		line, item = string(f.Src[ls:le]), string(f.Src[start:end])
	}
	return s + "Line:\n" + line + "\nOffending Item: " + item + "\n"
}

// The clock the cases of the constant area settle on is the one its binary
// starts with: _CLKFREQ, four bytes low first, then _CLKMODE.
func TestClockGoldens(t *testing.T) {
	for _, name := range []string{
		"clk_rcfast_only", "clk_rcslow", "clk_xinput_clkfreq", "clk_xtal_pll_encodings", "debug_baud_const", "free_only",
	} {
		t.Run(name, func(t *testing.T) {
			golden, err := os.ReadFile(filepath.Join(corpus, "CON-tests", name, "top.binary.GOLD"))
			if err != nil {
				t.Fatal(err)
			}
			res, cerr := clock.Determine(constants(t, lexCase(t, "CON-tests", name), nil))
			if cerr != "" {
				t.Fatalf("error %q", cerr)
			}
			if got, want := res.ClkFreq, int32(binary.LittleEndian.Uint32(golden)); got != want {
				t.Errorf("ClkFreq = %d, want %d", got, want)
			}
			if got, want := res.ClkMode, golden[4]; got != want {
				t.Errorf("ClkMode = %#02x, want %#02x", got, want)
			}
		})
	}
}

// Each error of the clock, the stack and _DEBUG is the error, at the place, with
// the line and item, its golden shows.
func TestErrorGoldens(t *testing.T) {
	notConst := func(name string, typ symbols.Type) func(*symbols.Table) {
		return func(tab *symbols.Table) { tab.Add(name, typ, 0, 0) }
	}
	for _, tc := range []struct {
		name    string
		between func(*symbols.Table)
	}{
		{"clk_both_freqs", nil},
		{"clk_freq_float", nil},
		{"clk_freq_without_mode", nil},
		{"clk_mode_float", nil},
		{"clk_mode_zero", nil},
		{"clk_rc_with_freq", nil},
		{"clk_two_plls", nil},
		{"clk_two_xtals", nil},
		{"clk_xinfreq_float", nil},
		{"clk_xinfreq_without_mode", nil},
		{"clk_xtal_without_freq", nil},
		{"stack_too_big", nil},
		// The symbol is a variable or a method, which a CON pass does not read.
		{"stack_not_const", notConst("_STACK", symbols.VarLong)},
		{"free_not_const", notConst("_FREE", symbols.Sub)},
		{"debug_not_const", notConst("_DEBUG", symbols.VarLong)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want, err := os.ReadFile(filepath.Join(corpus, "EXCEPT-tests", tc.name, "top.errout.GOLD"))
			if err != nil {
				t.Fatal(err)
			}
			f := lexCase(t, "EXCEPT-tests", tc.name)
			_, cerr := clock.Determine(constants(t, f, tc.between))
			if cerr == "" {
				t.Fatalf("no error; golden:\n%s", want)
			}
			if got := report(f, cerr); got != string(want) {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

// CON/stack_negative's negative _STACK is refused (ledger entry 13), with the
// error its expected file shows: a sum compared as unsigned is over the limit.
// OpenSpin takes it as a size, and reports the runtime limit exceeded by a
// count that wrapped.
func TestStackNegativeCase(t *testing.T) {
	want, err := os.ReadFile(filepath.Join(corpus, "CON-tests", "stack_negative", "top.errout.EXPECT"))
	if err != nil {
		t.Fatal(err)
	}
	f := lexCase(t, "CON-tests", "stack_negative")
	_, cerr := clock.Determine(constants(t, f, nil))
	if cerr != errtext.StackFreeTooBig {
		t.Fatalf("error %q, want %q", cerr, errtext.StackFreeTooBig)
	}
	if got := report(f, cerr); got != string(want) {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// The error blames the first CON designator, none of whose bytes it blames,
// or the end of the text.
func TestWhere(t *testing.T) {
	for _, tc := range []struct {
		src        string
		start, end int
	}{
		{"CON\n  a = 1\n", 0, 0},
		{"{ c }\nCON\n  a = 1\n", 6, 6},
		{"PUB main\n  return 0\n\nCON\n  a = 1\nCON\n  b = 1\n", 21, 21},
		{"PUB main\n  return 0\n", 20, 20},
		{"VAR\n  long x\n", 13, 13},
		{"", 0, 0},
	} {
		f := token.Lex("top.spin", token.FromUTF8(tc.src))
		if start, end := clock.Where(f); start != tc.start || end != tc.end {
			t.Errorf("Where(%q) = %d, %d; want %d, %d", tc.src, start, end, tc.start, tc.end)
		}
	}
}

// The cause of an error is the definition of the constant to change, and not a
// use of it before.
func TestCause(t *testing.T) {
	for _, tc := range []struct {
		con  string
		msg  errtext.Error
		want string // the line of the constant, and its name
	}{
		{"a = 1\n_stack = 1.0", errtext.StackFreeNotInteger, "3 _stack"},
		{"_stack = 1\n_free = 1.0", errtext.StackFreeNotInteger, "3 _free"},
		{"_stack = 9000\n_free = 1", errtext.StackFreeTooBig, "2 _stack"},
		{"_stack = 1\n_free = 9000", errtext.StackFreeTooBig, "3 _free"},
		{"a = 1\n_free = 9000", errtext.StackFreeTooBig, "3 _free"},
		{"_clkmode = 1.0", errtext.ClockSymbolNotInteger, "2 _clkmode"},
		{"_clkmode = xtal1\n_xinfreq = 1.0", errtext.ClockSymbolNotInteger, "3 _xinfreq"},
		{"a = 1\n_clkfreq = 80_000_000", errtext.ClkFreqWithoutClkMode, "3 _clkfreq"},
		{"_xinfreq = 5_000_000", errtext.ClkFreqWithoutClkMode, "2 _xinfreq"},
		{"_clkmode = rcfast\n_xinfreq = 5_000_000", errtext.ClkFreqWithRC, "3 _xinfreq"},
		{"_clkmode = xtal1\n_clkfreq = 5_000_000\n_xinfreq = 5_000_000", errtext.ClkFreqAndXinFreq, "4 _xinfreq"},
		{"_clkmode = xtal1 + xtal2\n_xinfreq = 5_000_000", errtext.BadClkMode, "2 _clkmode"},
		{"b = _clkmode\n_clkmode = xtal1", errtext.ClkFreqRequired, "3 _clkmode"},
		{"a = 1\n_debug = 1.0", errtext.DebugSymbolNotInteger, "3 _debug"},
	} {
		f := token.Lex("top.spin", token.FromUTF8("CON\n"+tc.con+"\nPUB main\n"))
		syms := constants(t, f, nil)
		_, msg := clock.Determine(syms)
		if msg != tc.msg {
			t.Errorf("%q: error %q, want %q", tc.con, msg, tc.msg)
			continue
		}
		at := clock.Cause(f, syms, msg)
		if at == nil {
			t.Errorf("%q: no cause, want %s", tc.con, tc.want)
			continue
		}
		if got := strconv.Itoa(f.Position(at.Start).Line) + " " + string(f.Src[at.Start:at.End]); got != tc.want {
			t.Errorf("%q: the cause is %s, want %s", tc.con, got, tc.want)
		}
	}
	// A constant that the text does not define, and an error of no constant.
	f := token.Lex("top.spin", token.FromUTF8("PUB main\n"))
	if at := clock.Cause(f, with(map[string]int32{"_FREE": 9000}), errtext.StackFreeTooBig); at != nil {
		t.Errorf("a cause at %+v in a text without the constant", *at)
	}
	if at := clock.Cause(f, symbols.NewTable(), errtext.TooMuchVariableSpace); at != nil {
		t.Errorf("a cause at %+v for an error of no constant", *at)
	}
}

// The clock mode byte of every crystal and multiplier, and the frequency of a
// crystal times its multiplier.
func TestCrystalAndMultiplier(t *testing.T) {
	crystals := []struct {
		name string
		bits int32
	}{{"xinput", 0x004}, {"xtal1", 0x008}, {"xtal2", 0x010}, {"xtal3", 0x020}}
	plls := []struct {
		name string
		bits int32
	}{{"", 0}, {"pll1x", 0x040}, {"pll2x", 0x080}, {"pll4x", 0x100}, {"pll8x", 0x200}, {"pll16x", 0x400}}
	for ci, c := range crystals {
		for pi, p := range plls {
			// The byte is 0x22 and the crystal's number in bits 3 and 4, with the
			// multiplier's number and 0x41 added when there is one.
			want := uint8(0x22 + ci<<3)
			shift := 0
			if p.bits != 0 {
				shift = pi - 1
				want += uint8(shift + 0x41)
			}
			for _, viaXin := range []bool{true, false} {
				vals := map[string]int32{"_CLKMODE": c.bits | p.bits}
				wantFreq := int32(5_000_000)
				if viaXin {
					vals["_XINFREQ"] = 5_000_000
					wantFreq <<= shift
				} else {
					vals["_CLKFREQ"] = 5_000_000
				}
				res, err := clock.Determine(with(vals))
				if err != "" || res.ClkMode != want || res.ClkFreq != wantFreq {
					t.Errorf("%s+%s (xin %v): mode %#02x, freq %d, %q; want %#02x, %d",
						c.name, p.name, viaXin, res.ClkMode, res.ClkFreq, err, want, wantFreq)
				}
			}
		}
	}
	// The values OpenSpin's compiler gave for three of them.
	for _, tc := range []struct {
		mode, xin int32
		want      uint8
		freq      int32
	}{
		{0x008 | 0x400, 5_000_000, 0x6F, 80_000_000},
		{0x010 | 0x200, 10_000_000, 0x76, 80_000_000},
		{0x004, 0, 0x22, 6_250_000},
	} {
		vals := map[string]int32{"_CLKMODE": tc.mode, "_XINFREQ": tc.xin}
		if tc.xin == 0 {
			delete(vals, "_XINFREQ")
			vals["_CLKFREQ"] = tc.freq
		}
		if res, err := clock.Determine(with(vals)); err != "" || res.ClkMode != tc.want || res.ClkFreq != tc.freq {
			t.Errorf("mode %#x: %#02x, %d, %q; want %#02x, %d", tc.mode, res.ClkMode, res.ClkFreq, err, tc.want, tc.freq)
		}
	}
	// A crystal frequency times the multiplier wraps in 32 bits.
	vals := map[string]int32{"_CLKMODE": 0x008 | 0x400, "_XINFREQ": 0x20000000}
	if res, err := clock.Determine(with(vals)); err != "" || res.ClkFreq != 0 {
		t.Errorf("a wrapping frequency: %d, %q", res.ClkFreq, err)
	}
}

func TestDefaultsAndRC(t *testing.T) {
	for _, tc := range []struct {
		name string
		vals map[string]int32
		mode uint8
		freq int32
	}{
		{"no clock", nil, 0, 12_000_000},
		{"rcfast", map[string]int32{"_CLKMODE": 1}, 0, 12_000_000},
		{"rcslow", map[string]int32{"_CLKMODE": 2}, 1, 20_000},
		{"both RC bits", map[string]int32{"_CLKMODE": 3}, 0, 12_000_000},
	} {
		res, err := clock.Determine(with(tc.vals))
		if err != "" || res.ClkMode != tc.mode || res.ClkFreq != tc.freq || res.StackRequirement != 16 {
			t.Errorf("%s: %+v, %q; want mode %d, freq %d, stack 16", tc.name, res, err, tc.mode, tc.freq)
		}
	}
}

// _CLKMODE of a crystal needs a frequency, and a frequency needs a mode.
func TestFrequencyRules(t *testing.T) {
	xtal1pll16 := int32(0x008 | 0x400)
	for _, tc := range []struct {
		name string
		vals map[string]int32
		want errtext.Error
	}{
		{"_clkmode without _xinfreq", map[string]int32{"_CLKMODE": xtal1pll16}, errtext.ClkFreqRequired},
		{"_clkmode without _clkfreq", map[string]int32{"_CLKMODE": 0x004}, errtext.ClkFreqRequired},
		{"_xinfreq without _clkmode", map[string]int32{"_XINFREQ": 5_000_000}, errtext.ClkFreqWithoutClkMode},
		{"_clkfreq without _clkmode", map[string]int32{"_CLKFREQ": 80_000_000}, errtext.ClkFreqWithoutClkMode},
		{"both frequencies", map[string]int32{"_CLKMODE": xtal1pll16, "_CLKFREQ": 1, "_XINFREQ": 1}, errtext.ClkFreqAndXinFreq},
		{"RC with _clkfreq", map[string]int32{"_CLKMODE": 1, "_CLKFREQ": 1}, errtext.ClkFreqWithRC},
		{"RC with _xinfreq", map[string]int32{"_CLKMODE": 2, "_XINFREQ": 1}, errtext.ClkFreqWithRC},
		{"mode 0", map[string]int32{"_CLKMODE": 0}, errtext.BadClkMode},
		{"mode beyond 11 bits", map[string]int32{"_CLKMODE": 0x800 | 8, "_XINFREQ": 1}, errtext.BadClkMode},
		{"mode negative", map[string]int32{"_CLKMODE": -1, "_XINFREQ": 1}, errtext.BadClkMode},
		{"RC with a crystal", map[string]int32{"_CLKMODE": 1 | 8}, errtext.BadClkMode},
		{"RC with a multiplier", map[string]int32{"_CLKMODE": 1 | 0x40}, errtext.BadClkMode},
		{"two crystals", map[string]int32{"_CLKMODE": 8 | 0x10 | 0x40, "_XINFREQ": 1}, errtext.BadClkMode},
		{"no crystal", map[string]int32{"_CLKMODE": 0x400, "_XINFREQ": 1}, errtext.BadClkMode},
		{"two multipliers", map[string]int32{"_CLKMODE": 8 | 0x40 | 0x80, "_XINFREQ": 1}, errtext.BadClkMode},
		// The mode is checked before the frequency is missed.
		{"two multipliers and no frequency", map[string]int32{"_CLKMODE": 8 | 0x40 | 0x80}, errtext.BadClkMode},
		// Both frequencies are refused before the mode is looked at.
		{"both frequencies and mode 0", map[string]int32{"_CLKMODE": 0, "_CLKFREQ": 1, "_XINFREQ": 1}, errtext.ClkFreqAndXinFreq},
		// And the mode is checked before an RC mode meets its frequency.
		{"RC and a crystal with a frequency", map[string]int32{"_CLKMODE": 1 | 8, "_CLKFREQ": 1}, errtext.BadClkMode},
	} {
		if _, err := clock.Determine(with(tc.vals)); err != tc.want {
			t.Errorf("%s: error %q, want %q", tc.name, err, tc.want)
		}
	}
}

// A symbol of the clock, the stack or _DEBUG that is not an integer constant is
// an error, and the symbols are checked in OpenSpin's order, the stack's first.
func TestSymbolKinds(t *testing.T) {
	bits := int32(math.Float32bits(1.5))
	flt := func(names ...string) func(*symbols.Table) {
		return func(tab *symbols.Table) {
			for _, n := range names {
				tab.Add(n, symbols.ConFloat, bits, 0)
			}
		}
	}
	method := func(name string) func(*symbols.Table) {
		return func(tab *symbols.Table) { tab.Add(name, symbols.Sub, 0, 0) }
	}
	integer := func(name string, v int32) func(*symbols.Table) {
		return func(tab *symbols.Table) { tab.Add(name, symbols.Con, v, 0) }
	}
	for _, tc := range []struct {
		name string
		add  []func(*symbols.Table)
		want errtext.Error
	}{
		{"_STACK float", []func(*symbols.Table){flt("_STACK")}, errtext.StackFreeNotInteger},
		{"_FREE float", []func(*symbols.Table){flt("_FREE")}, errtext.StackFreeNotInteger},
		{"_FREE method", []func(*symbols.Table){method("_FREE")}, errtext.StackFreeNotInteger},
		{"_CLKMODE float", []func(*symbols.Table){flt("_CLKMODE")}, errtext.ClockSymbolNotInteger},
		{"_CLKFREQ float", []func(*symbols.Table){flt("_CLKFREQ")}, errtext.ClockSymbolNotInteger},
		{"_XINFREQ float", []func(*symbols.Table){flt("_XINFREQ")}, errtext.ClockSymbolNotInteger},
		{"_DEBUG float", []func(*symbols.Table){flt("_DEBUG")}, errtext.DebugSymbolNotInteger},
		{"_DEBUG method", []func(*symbols.Table){method("_DEBUG")}, errtext.DebugSymbolNotInteger},
		{"stack before clock", []func(*symbols.Table){flt("_CLKMODE"), flt("_FREE")}, errtext.StackFreeNotInteger},
		{"clock before debug", []func(*symbols.Table){flt("_DEBUG"), flt("_XINFREQ")}, errtext.ClockSymbolNotInteger},
		{"stack sum before clock", []func(*symbols.Table){flt("_CLKMODE"), integer("_STACK", 0x2001)}, errtext.StackFreeTooBig},
		// A float is not read, so it cannot start the frequency rules.
		{"float mode with both frequencies", []func(*symbols.Table){flt("_CLKMODE", "_CLKFREQ")}, errtext.ClockSymbolNotInteger},
	} {
		tab := symbols.NewTable()
		for _, add := range tc.add {
			add(tab)
		}
		if _, err := clock.Determine(tab); err != tc.want {
			t.Errorf("%s: error %q, want %q", tc.name, err, tc.want)
		}
	}
	// _DEBUG as an integer constant is accepted.
	if _, err := clock.Determine(with(map[string]int32{"_DEBUG": 115200})); err != "" {
		t.Errorf("_DEBUG = 115200: error %q", err)
	}
}

// The room for the stack: 16 longs, or _STACK in their place, with _FREE added.
func TestStackRequirement(t *testing.T) {
	for _, tc := range []struct {
		name string
		vals map[string]int32
		want int32
		err  errtext.Error
	}{
		{"neither", nil, 16, ""},
		{"_STACK", map[string]int32{"_STACK": 100}, 100, ""},
		{"_FREE", map[string]int32{"_FREE": 100}, 116, ""},
		{"both", map[string]int32{"_STACK": 100, "_FREE": 20}, 120, ""},
		{"_STACK of 0", map[string]int32{"_STACK": 0}, 0, ""},
		// A negative sum is a size over the limit, compared as unsigned.
		{"_STACK below 0", map[string]int32{"_STACK": -1000}, 0, errtext.StackFreeTooBig},
		{"_FREE below 0", map[string]int32{"_FREE": -1}, 16 - 1, ""},
		{"_FREE below the default _STACK", map[string]int32{"_FREE": -17}, 0, errtext.StackFreeTooBig},
		{"a negative _STACK and a larger _FREE", map[string]int32{"_STACK": -10, "_FREE": 20}, 10, ""},
		{"_FREE below 0 under a big _STACK", map[string]int32{"_STACK": 0x1F00, "_FREE": -0x100}, 0x1E00, ""},
		{"_STACK below 0 with a big _FREE", map[string]int32{"_STACK": -1, "_FREE": 0x2000}, 0x1FFF, ""},
		{"a sum of -1", map[string]int32{"_STACK": -10, "_FREE": 9}, 0, errtext.StackFreeTooBig},
		{"the most", map[string]int32{"_STACK": 0x1F00, "_FREE": 0x100}, 0x2000, ""},
		{"one more", map[string]int32{"_STACK": 0x1F00, "_FREE": 0x101}, 0, errtext.StackFreeTooBig},
		{"too big", map[string]int32{"_STACK": 8000, "_FREE": 200}, 0, errtext.StackFreeTooBig},
		{"_FREE alone too big", map[string]int32{"_FREE": 0x2000}, 0, errtext.StackFreeTooBig},
		{"_STACK alone", map[string]int32{"_STACK": 0x2000}, 0x2000, ""},
	} {
		res, err := clock.Determine(with(tc.vals))
		if err != tc.err || (err == "" && res.StackRequirement != tc.want) {
			t.Errorf("%s: %d, %q; want %d, %q", tc.name, res.StackRequirement, err, tc.want, tc.err)
		}
	}
}

// A constant is found whichever scope of the table it is in.
func TestFindsConstantsInTheTable(t *testing.T) {
	f := lexCase(t, "CON-tests", "debug_baud_const")
	tab := constants(t, f, nil)
	res, err := clock.Determine(tab)
	if err != "" || res.StackRequirement != 120 || res.ClkMode != 0x6F || res.ClkFreq != 80_000_000 {
		t.Errorf("debug_baud_const: %+v, %q", res, err)
	}
}
