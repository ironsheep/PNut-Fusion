package compile

import (
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
)

// asmOperands are operands of every kind an instruction may be written with, and
// of kinds none may: each way of writing D, S and a third operand with the
// others plain, and the operands only one instruction takes. x is a register and
// here the line's own label.
var asmOperands = []string{
	"", "x", "#1", "##1", "#x", "##x", "#\\x", "@here+8", "ptra",
	"x,x", "x,#1", "x,##1", "#1,x", "##1,x", "#1,#1", "##1,##1",
	"x,#here", "x,##here", "#1,#here", "x,#\\here",
	"pa,#here", "pa,#\\here", "x,ptra++", "x,--ptrb[2]", "x,ptra[##2]", "#1,ptra",
	"@here+8,x", "@here+8,#1",
	"x,x,#1", "x,#1,#1", "x,##1,#1", "#1,x,#1", "x,x,#8", "x,x,x",
	"_clr", "_set,_set",
	"(\"a\")",
}

// asmEffects are what may follow the operands.
var asmEffects = []string{"", "wc", "wz", "wcz", "andc", "andz", "orc", "orz", "xorc", "xorz"}

// asmProgram is a program whose one instruction of interest is line.
func asmProgram(line string) string {
	return "DAT\n  org\nhere " + line + "\n  nop\n  nop\nx long 0\n"
}

// asmForms compiles the program src, in a build with DEBUG if debug is set, and
// returns the forms of the named instruction it recorded, with no name's use; ok
// is false when the program is refused.
func asmForms(t *testing.T, src, name string, debug bool) (forms []langform.Key, ok bool) {
	t.Helper()
	s, toks := debugSession(t, src)
	s.opts.Debug, s.opts.Forms = debug, true
	res, err := s.Compile(toks)
	if err != nil {
		return nil, false
	}
	return slices.DeleteFunc(res.Forms, func(k langform.Key) bool {
		return k.Form == "" || k.Kind != langform.Instruction || k.Name != name
	}), true
}

// instructionForms are the forms on the list of each instruction.
func instructionForms() map[string][]langform.Key {
	forms := make(map[string][]langform.Key)
	for _, k := range symbols.LanguageNames() {
		if k.Kind == langform.Instruction {
			forms[k.Name] = nil
		}
	}
	for _, k := range symbols.LanguageForms() {
		if k.Kind == langform.Instruction {
			forms[k.Name] = append(forms[k.Name], k)
		}
	}
	return forms
}

// What the compiler accepts is what the list has: every instruction is compiled
// with each of the operands and each of the effects, and the forms of the
// programs it accepts are the instruction's forms on the list, no more and no
// fewer.
func TestInstructionFormsAreWhatCompiles(t *testing.T) {
	// The forms the operands above do not give: no reference has the first, and
	// the others need more than the line.
	elsewhere := map[string][]string{
		"CALLD":  {symbols.CalldEffect},
		"ASMCLK": {symbols.AsmclkRC},
		"DEBUG":  {symbols.DebugCondition},
	}
	list := instructionForms()
	if len(list) != 359 {
		t.Errorf("%d instructions, want 359", len(list))
	}
	classes := make(map[spin2.Operand]bool)
	for _, name := range slices.Sorted(maps.Keys(list)) {
		b, _ := symbols.Lookup(name, spin2.MaxVersion)
		info, _ := symbols.InstructionFor(b.Type, b.Value)
		classes[info.Operand] = true
		var got []langform.Key
		for _, operands := range asmOperands {
			for _, effect := range asmEffects {
				forms, _ := asmForms(t, asmProgram(name+" "+operands+" "+effect), name, true)
				got = append(got, forms...)
			}
		}
		for _, form := range elsewhere[name] {
			got = append(got, langform.Key{Chip: langform.P2, Kind: langform.Instruction, Name: name, Form: form})
		}
		for _, k := range langform.Except(got, list[name]) {
			t.Errorf("%v compiles, and is not on the list", k)
		}
		for _, k := range langform.Except(list[name], got) {
			t.Errorf("%v is on the list, and nothing compiles to it", k)
		}
	}
	if len(classes) != int(spin2.OperandDebug)+1 {
		t.Errorf("%d operand classes have an instruction, want %d", len(classes), spin2.OperandDebug+1)
	}
}

// Two ways of writing one instruction long are two forms.
func TestFormsOfTheSameLong(t *testing.T) {
	for _, tc := range []struct{ line, want string }{
		{"not x", "S none"},
		{"not x,x", "S register"},
		{"altd x", "S none"},
		{"altd x,#0", "S #"},
	} {
		name := strings.ToUpper(strings.Fields(tc.line)[0])
		forms, ok := asmForms(t, asmProgram(tc.line), name, true)
		key := langform.Key{Chip: langform.P2, Kind: langform.Instruction, Name: name, Form: tc.want}
		if !ok || !slices.Contains(forms, key) || len(forms) > 3 {
			t.Errorf("%s: %v, want %v among them", tc.line, forms, key)
		}
	}
}

// The forms of operands, directives and data, each from a program that has it
// and from none of the others of its name that the program does not have.
func TestAssemblyForms(t *testing.T) {
	const (
		org  = "DAT\n  org\n"
		orgh = "DAT\n  orgh $400\n"
		pub  = "PUB main()\n"
	)
	nops := func(n int) string { return strings.Repeat("  nop\n", n) }
	operand := func(name string, forms ...string) []string {
		for i, f := range forms {
			forms[i] = "operand " + name + " " + f
		}
		return forms
	}
	relative := func(forms ...string) []string { return operand(symbols.RelativeOperand, forms...) }
	calld := func(forms ...string) []string { return operand(symbols.CalldOperand, forms...) }
	loc := func(forms ...string) []string { return operand(symbols.LocOperand, forms...) }
	address := func(forms ...string) []string { return operand(symbols.AddressOperand, forms...) }
	rep := func(forms ...string) []string { return operand(symbols.RepOperand, forms...) }
	pointer := func(forms ...string) []string { return operand(symbols.PointerOperand, forms...) }
	of := func(name string, forms ...string) []string {
		for i, f := range forms {
			forms[i] = name + " " + f
		}
		return forms
	}

	covered := make(map[string]bool)
	for _, tc := range []struct {
		src  string
		want []string
	}{
		{org + "  _ret_ add 1,##2\n", []string{"condition _RET_ with ##"}},
		{org + "  add 1,##2\n", nil},

		{org + "a djnz 1,#a\n", relative(symbols.InCog)},
		{orgh + "a djnz 1,#a\n", relative(symbols.InHub)},
		{org + "a " + nops(255) + "  djnz 1,#a\n", relative(symbols.InCog, symbols.Lowest9)},
		{org + "  djnz 1,#a\n" + nops(255) + "a nop\n", relative(symbols.InCog, symbols.Highest9)},
		{org + "a djnz 1,##a\n", operand(symbols.LongRelativeOperand, symbols.InCog)},
		{orgh + "a djnz 1,##a\n", operand(symbols.LongRelativeOperand, symbols.InHub)},

		{org + "  jmp #0\n", address(symbols.RelativeInCog)},
		{orgh + "  jmp #$400\n", address(symbols.RelativeInHub)},
		{org + "  jmp #$400\n", address(symbols.AbsoluteFromCog)},
		{orgh + "  jmp #0\n", address(symbols.AbsoluteFromHub)},
		{org + "  jmp #\\0\n", address(symbols.AbsoluteForced)},

		{org + "  calld 1,#0\n", calld(symbols.NearInCog)},
		{orgh + "a calld 1,#a\n", calld(symbols.NearInHub)},
		{org + nops(255) + "  calld 1,#0\n", calld(symbols.NearInCog, symbols.Lowest9)},
		{org + "  calld 1,#256\n", calld(symbols.NearInCog, symbols.Highest9)},
		{org + "  calld pa,#300\n", calld(symbols.FarInCog)},
		{orgh + "  calld pa,#$2000\n", calld(symbols.FarInHub)},
		{orgh + "  calld pa,#$2001\n", calld(symbols.FarUnaligned)},
		{org + "  calld pa,#$400\n", calld(symbols.AbsoluteFromCog)},
		{orgh + "  calld pa,#0\n", calld(symbols.AbsoluteFromHub)},
		{org + "  calld pa,#\\0\n", calld(symbols.AbsoluteForced)},

		{org + "  loc pa,#0\n", loc(symbols.RelativeInCog)},
		{orgh + "  loc pa,#$400\n", loc(symbols.RelativeInHub)},
		{org + "  loc pa,#$400\n", loc(symbols.AbsoluteFromCog)},
		{orgh + "  loc pa,#0\n", loc(symbols.AbsoluteFromHub)},
		{org + "  loc pa,#\\0\n", loc(symbols.AbsoluteForced)},
		{"DAT\n  orgh\na nop\n  org\n  loc pa,#a\n", loc(symbols.AbsoluteFromCog, symbols.HubLabelLow)},

		{org + "  rep @a,#2\n  nop\n  nop\na\n", rep(symbols.InCog)},
		{orgh + "  rep @a,#2\n  nop\n  nop\na\n", rep(symbols.InHub)},
		{org + "  rep @a,#2\na\n", rep(symbols.InCog, symbols.RepShortest)},
		{orgh + "  rep @a,#2\n" + nops(511) + "a\n", rep(symbols.InHub, symbols.RepLongest)},

		{org + "  mov 0,#$1FF\n", operand(symbols.ConstantOperand, symbols.ConstantHighest)},
		{org + "  mov 0,#$1FE\n", nil},
		{org + "  rdlong 0,#$FF\n", operand(symbols.ConstantOperand, symbols.ConstantHighestPt)},
		{org + "  wrpin ##1,##1\n", operand(symbols.LongOperand, symbols.LongBoth)},
		{org + "  setword 0,0,#1\n", operand(symbols.SelectorOperand, "#1")},
		{org + "  getbyte 0,0,#3\n", operand(symbols.SelectorOperand, "#3")},
		{org + "  setnib 0,0,#7\n", operand(symbols.SelectorOperand, "#7")},
		{org + "  setnib 0,0,#3\n", nil},

		{org + "  rdlong 0,ptra\n", pointer("PTRx")},
		{org + "  rdlong 0,ptra[1]\n", pointer("PTRx[index]")},
		{org + "  rdlong 0,ptra[##1]\n", pointer("PTRx[##index]")},
		{org + "  rdlong 0,++ptra\n", pointer("++PTRx")},
		{org + "  rdlong 0,++ptra[1]\n", pointer("++PTRx[index]")},
		{org + "  rdlong 0,++ptra[##1]\n", pointer("++PTRx[##index]")},
		{org + "  rdlong 0,--ptra\n", pointer("--PTRx")},
		{org + "  rdlong 0,--ptra[1]\n", pointer("--PTRx[index]")},
		{org + "  rdlong 0,--ptra[##1]\n", pointer("--PTRx[##index]")},
		{org + "  rdlong 0,ptra++\n", pointer("PTRx++")},
		{org + "  rdlong 0,ptra++[1]\n", pointer("PTRx++[index]")},
		{org + "  rdlong 0,ptra++[##1]\n", pointer("PTRx++[##index]")},
		{org + "  rdlong 0,ptra--\n", pointer("PTRx--")},
		{org + "  rdlong 0,ptra--[1]\n", pointer("PTRx--[index]")},
		{org + "  rdlong 0,ptra--[##1]\n", pointer("PTRx--[##index]")},
		{org + "  rdlong 0,ptrb\n", pointer("PTRx", symbols.PointerB)},
		{org + "  rdlong 0,ptra[-32]\n", pointer("PTRx[index]", symbols.PointerIndexLow)},
		{org + "  rdlong 0,ptra[31]\n", pointer("PTRx[index]", symbols.PointerIndexHigh)},
		{org + "  rdlong 0,ptra[16]\n", pointer("PTRx[index]")},
		{org + "  rdlong 0,ptra++[16]\n", pointer("PTRx++[index]", symbols.PointerStepHigh)},

		{"DAT\n  org\n  nop\n", of("directive ORG", symbols.OrgAlone)},
		{"DAT\n  org $1FF\n", of("directive ORG", symbols.OrgAddress)},
		{"DAT\n  org $200\n", of("directive ORG", symbols.OrgLUT)},
		{"DAT\n  org 0,$10\n", of("directive ORG", symbols.OrgLimit)},
		{pub + "  org\n    nop\n  end\n", of("directive ORG", symbols.InlineAlone)},
		{pub + "  org 16\n    nop\n  end\n", of("directive ORG", symbols.InlineAddress)},
		{pub + "  org 16,20\n    nop\n  end\n", of("directive ORG", symbols.InlineLimit)},
		{"DAT\n  orgh\n", of("directive ORGH", symbols.OrgAlone)},
		{"DAT\n  orgh 0\n", of("directive ORGH", symbols.OrgAddress)},
		{"DAT\n  orgh 0,16\n", of("directive ORGH", symbols.OrgLimit)},
		{"DAT\n  orgh 16\n", of("directive ORGH", symbols.OrgAddress, symbols.OrghFill)},
		{pub + "DAT\n  orgh $500\n", of("directive ORGH", symbols.OrgAddress)},
		{pub + "  orgh\n    nop\n  end\n", of("directive ORGH", symbols.InlineAlone)},
		{org + "  fit 1\n", of("directive FIT", symbols.InCog)},
		{"DAT\n  orgh\n  fit 1\n", of("directive FIT", symbols.InHub)},
		{org + "  ditto 2\n  nop\n  ditto end\n", of("directive DITTO", symbols.DittoRepeated)},
		{org + "  ditto 1\n  nop\n  ditto end\n", nil},
		{org + "  ditto 0\n  mov $$,#1\n  ditto end\n", of("directive DITTO", symbols.DittoZero)},
		{org + "  ditto 1\n  mov $$,#1\n  ditto end\n", of("directive DITTO", symbols.DittoIndex)},
		{"DAT\n  file \"c.bin\"\n  alignw\n", of("directive ALIGNW", symbols.AlignPadded)},
		{"DAT\n  file \"c.bin\"\na alignl\n", of("directive ALIGNL", symbols.AlignPadded)},
		{"DAT\n  alignl\n  alignw\n", nil},

		{"DAT\n  byte 1\n", of("keyword BYTE", symbols.DataValue)},
		{"DAT\na byte\n", of("keyword BYTE", symbols.DataNone)},
		{"DAT\n  word 1\n", of("keyword WORD", symbols.DataValue)},
		{"DAT\na word\n", of("keyword WORD", symbols.DataNone)},
		{"DAT\n  long 1\n", of("keyword LONG", symbols.DataValue)},
		{"DAT\na long\n", of("keyword LONG", symbols.DataNone)},
		{"DAT\n  byte word 1\n", of("keyword WORD", symbols.DataOverride)},
		{"DAT\n  byte long 1\n", of("keyword LONG", symbols.DataOverride)},
		{"DAT\n  long byte 1\n", of("keyword BYTE", symbols.DataOverride)},
		{"DAT\n  byte 1[2]\n", of("keyword BYTE", symbols.DataValue, symbols.DataCount)},
		{"DAT\n  word 1[2]\n", of("keyword WORD", symbols.DataValue, symbols.DataCount)},
		{"DAT\n  long 1[2]\n", of("keyword LONG", symbols.DataValue, symbols.DataCount)},
		{"DAT\n  byte \"ab\"\n", of("keyword BYTE", symbols.DataValue, symbols.DataString)},
		{"DAT\n  word \"ab\"\n", of("keyword WORD", symbols.DataValue, symbols.DataString)},
		{"DAT\n  long \"ab\"\n", of("keyword LONG", symbols.DataValue, symbols.DataString)},
		{"DAT\n  long 1.5\n", of("keyword LONG", symbols.DataValue, symbols.DataFloat)},
		{"DAT\n  bytefit 1\n", of("keyword BYTEFIT", symbols.DataValue)},
		{"DAT\n  bytefit -128\n", of("keyword BYTEFIT", symbols.DataValue, symbols.DataLowest)},
		{"DAT\n  bytefit 255\n", of("keyword BYTEFIT", symbols.DataValue, symbols.DataHighest)},
		{"DAT\na bytefit\n", of("keyword BYTEFIT", symbols.DataNone)},
		{"DAT\n  bytefit 1[2]\n", of("keyword BYTEFIT", symbols.DataValue, symbols.DataCount)},
		{"DAT\n  bytefit \"ab\"\n", of("keyword BYTEFIT", symbols.DataValue, symbols.DataString)},
		{"DAT\n  bytefit byte -128\n", of("keyword BYTE", symbols.DataOverride)},
		{"DAT\na wordfit\n", of("keyword WORDFIT", symbols.DataNone)},
		{"DAT\n  wordfit 1[2]\n", of("keyword WORDFIT", symbols.DataValue, symbols.DataCount)},
		{"DAT\n  wordfit \"ab\"\n", of("keyword WORDFIT", symbols.DataValue, symbols.DataString)},
		{"DAT\n  wordfit -128, 255\n", of("keyword WORDFIT", symbols.DataValue)},
		{"DAT\n  wordfit -32768\n", of("keyword WORDFIT", symbols.DataValue, symbols.DataLowest)},
		{"DAT\n  wordfit $FFFF\n", of("keyword WORDFIT", symbols.DataValue, symbols.DataHighest)},
		{"DAT\n  byte fvar $7F\n", of("keyword FVAR", symbols.FvarForm(1))},
		{"DAT\n  byte fvar $80\n", of("keyword FVAR", symbols.FvarForm(2))},
		{"DAT\n  byte fvar $4000\n", of("keyword FVAR", symbols.FvarForm(3))},
		{"DAT\n  byte fvar $200000\n", of("keyword FVAR", symbols.FvarForm(4))},
		{"DAT\n  byte fvars -$40\n", of("keyword FVARS", symbols.FvarForm(1))},
		{"DAT\n  byte fvars -$41\n", of("keyword FVARS", symbols.FvarForm(2))},
		{"DAT\n  byte fvars -$2001\n", of("keyword FVARS", symbols.FvarForm(3))},
		{"DAT\n  byte fvars $100000\n", of("keyword FVARS", symbols.FvarForm(4))},
		{"CON\n  struct pt(x, y)\nDAT\n  orgh\np pt\n", of("keyword STRUCT", symbols.DataStruct)},
	} {
		s, toks := debugSession(t, tc.src)
		s.opts.Forms = true
		s.opts.DataFile = func(name string) (DataFile, error) {
			return DataFile{Name: name, Data: []byte{1}, Readable: true}, nil
		}
		res, err := s.Compile(toks)
		if err != nil {
			t.Errorf("%v\n%s", err, tc.src)
			continue
		}
		// The ORG or ORGH a program starts with is looked at only where it is
		// what the program is for.
		ofOrigin := len(tc.want) > 0 && strings.HasPrefix(tc.want[0], "directive ORG")
		got := formLines(slices.DeleteFunc(res.Forms, func(k langform.Key) bool {
			return k.Form == "" || k.Kind == langform.Instruction || isSpinForm(k) ||
				!ofOrigin && (k.Name == "ORG" || k.Name == "ORGH")
		}))
		slices.Sort(tc.want)
		slices.Sort(got)
		if !slices.Equal(got, tc.want) {
			t.Errorf("got %q, want %q\n%s", got, tc.want, tc.src)
		}
		for _, line := range got {
			covered[line] = true
		}
	}
	for _, k := range symbols.LanguageForms() {
		if k.Kind == langform.Instruction || isSpinForm(k) {
			continue
		}
		line := strings.TrimPrefix(k.String(), "p2 ")
		if !covered[line] {
			t.Errorf("%q is on the list and no program here has it", line)
		}
		delete(covered, line)
	}
	for line := range covered {
		t.Errorf("a program here has %q, which is not on the list", line)
	}
}

// The forms of DEBUG and ASMCLK that a condition and a clock setting make.
func TestFormsOfDebugAndAsmclk(t *testing.T) {
	for _, tc := range []struct {
		src, name string
		want      []string
	}{
		{"DAT\n  org\n  debug\n", "DEBUG", []string{symbols.DebugAlone}},
		{"DAT\n  org\n  if_c debug(\"a\")\n", "DEBUG", []string{symbols.DebugCondition, symbols.DebugList}},
		{"DAT\n  org\n  if_always debug\n", "DEBUG", []string{symbols.DebugAlone}},
		{"CON\n  _clkfreq = 100_000_000\nDAT\n  org\n  asmclk\n", "ASMCLK", []string{symbols.AsmclkPLL}},
		{"CON\n  _rcfast\nDAT\n  org\n  asmclk\n", "ASMCLK", []string{symbols.AsmclkRC}},
	} {
		// A build with DEBUG has no RCFAST clock.
		keys, ok := asmForms(t, tc.src, tc.name, tc.name == "DEBUG")
		var got []string
		for _, k := range keys {
			got = append(got, k.Form)
		}
		slices.Sort(tc.want)
		if !ok || !slices.Equal(got, tc.want) {
			t.Errorf("%q, want %q\n%s", got, tc.want, tc.src)
		}
	}
}

// CALLD with an address and an effect, which the chip has, is refused as the
// reference refuses it.
func TestCalldEffectIsRefused(t *testing.T) {
	for _, effect := range asmEffects[1:] {
		s := NewSession()
		_, err := s.Compile(lexV(t, spin2.MaxVersion, asmProgram("calld x,#here "+effect)))
		if err == nil || errors.Is(err, errNotConstant) {
			t.Errorf("%s: %v, want it refused", effect, err)
		}
	}
}
