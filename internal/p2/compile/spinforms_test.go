package compile

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p2/fold"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
)

// isSpinForm reports whether k is a form the bank of programs covers: one of
// Spin2, or of DEBUG, and not one of PASM2 or of a DAT block's data.
func isSpinForm(k langform.Key) bool {
	switch k.Kind {
	case langform.Operator, langform.Method, langform.Separator, langform.Variable, langform.Literal,
		langform.Declaration, langform.Constant:
		return true
	case langform.Keyword:
		dataForms := []string{symbols.DataValue, symbols.DataNone, symbols.DataOverride, symbols.DataCount, symbols.DataString,
			symbols.DataFloat, symbols.DataLowest, symbols.DataHighest, symbols.DataStruct}
		return !strings.HasPrefix(k.Name, "FVAR") && !slices.Contains(dataForms, k.Form)
	case langform.Directive:
		return k.Form == symbols.PaddedVar || k.Form == symbols.PaddedLocal
	case langform.Instruction:
		return k.Name == "DEBUG"
	}
	return false
}

// spinDeclarations declare variables of every holder, for the programs of the
// tests of forms. The first of the VAR and the local variables are longs at the
// start, and those named with a b after the holder's letter are bytes, which no
// setup of one byte reaches.
const spinDeclarations = `CON
  struct pt(x, y)
  struct arr(z[3], w[4])
  struct two(arr m[3])
  struct three(two n[2])
  struct large(a[20])
  struct bits(long f.low[3..0].high[20..10])
VAR
  long va, vl[4]
  byte vb, vbs[4]
  pt vp, vp2
  arr vr[3]
  two vt[3]
  three vh[2]
  large vg, vg2
  bits vf
DAT
da long 0
db byte 0, 0, 0
dp pt
dr two
  org
dc long 0
`

// spinProgram is a program whose one statement of interest is line.
func spinProgram(line string) string {
	return spinDeclarations + `PUB main(i, j, k) : r | la, ll[4], byte lb, byte lbs[4], pt lp, arr lr[3], ^long pl, ^pt pp, ^large pg
  ` + line + "\nPRI one(x) : r\n"
}

// constantProgram is a program that uses the constant expression e, which is
// evaluated as a CON value is. A method evaluates its own expressions otherwise:
// it folds a float as the integer its long is, and never folds FLOAT.
func constantProgram(e string) string {
	return "CON\n  value = " + e + "\nPUB main() : r\n  r := value\n"
}

// spinBankProgram is a program of the bank, with the keys it is to record of
// the names those keys have, compiled in a build with DEBUG if debug is set.
type spinBankProgram struct {
	src   string
	want  []langform.Key
	debug bool
}

func operatorKeys(name string, forms ...string) []langform.Key {
	var keys []langform.Key
	for _, form := range forms {
		keys = append(keys, formKey(langform.Operator, name, form))
	}
	return keys
}

// operatorSource is the operation op of a and b, or of b alone.
func operatorSource(op symbols.OpInfo, a, b string) string {
	name := symbols.Spelling(op.Op)
	if op.Unary {
		return strings.TrimSuffix(name, "x") + " " + b
	}
	return a + " " + name + " " + b
}

// operatorPrograms are the programs of each operator, by the operator table.
func operatorPrograms() []spinBankProgram {
	var all []spinBankProgram
	add := func(line, name string, forms ...string) {
		all = append(all, spinBankProgram{src: spinProgram(line), want: operatorKeys(name, forms...)})
	}
	for oc := symbols.Opcode(0); oc <= symbols.OcTernary; oc++ {
		op := oc.Info()
		if op.Alias {
			continue
		}
		name := symbols.Spelling(op.Op)
		if op.Ternary {
			add("r := i ? j : k", name, symbols.OpRunTime)
			add("r := 1 ? 2 : 3", name, symbols.OpFolded)
			continue
		}
		add("r := "+operatorSource(op, "i", "j"), name, symbols.OpRunTime)
		if op.Float && symbols.FoldForm(op.Op, true) != symbols.OpFolded {
			add("r := "+operatorSource(op, "5", "(7)"), name, symbols.OpFoldedInteger)
			all = append(all,
				spinBankProgram{src: constantProgram(operatorSource(op, "5", "(7)")), want: operatorKeys(name, symbols.OpFoldedInteger)},
				spinBankProgram{src: constantProgram(operatorSource(op, "1.5", "(2.5)")), want: operatorKeys(name, symbols.OpFoldedFloat)})
		} else {
			add("r := "+operatorSource(op, "5", "(7)"), name, symbols.OpFolded)
		}
		if op.Assign {
			assign := "i " + name + "= j"
			if op.Unary {
				assign = strings.TrimSuffix(name, "x") + "= i"
			}
			add(assign, name, symbols.AssignOpStatement)
			add("r := "+assign, name, symbols.AssignOpTerm)
		}
	}
	return all
}

// variablePrograms are the programs of each way to each holder's variables.
func variablePrograms() []spinBankProgram {
	var all []spinBankProgram
	add := func(line, name string, forms ...string) {
		var keys []langform.Key
		for _, form := range forms {
			keys = append(keys, formKey(langform.Variable, name, form))
		}
		all = append(all, spinBankProgram{src: spinProgram(line), want: keys})
	}
	for _, v := range []struct{ text, holder, way string }{
		{"va", symbols.VarHolder, symbols.First16},
		{"vl[2]", symbols.VarHolder, symbols.AtOffset},
		{"vb", symbols.VarHolder, symbols.AtOffset},
		{"vbs[k]", symbols.VarHolder, symbols.OffsetAndIndex},
		{"vr[k].z[j]", symbols.VarHolder, symbols.IndexedMember},
		{"da", symbols.DatHolder, symbols.AtOffset},
		{"db[k]", symbols.DatHolder, symbols.OffsetAndIndex},
		{"dr.m[k].z[j]", symbols.DatHolder, symbols.IndexedMember},
		{"la", symbols.LocalHolder, symbols.First16},
		{"lb", symbols.LocalHolder, symbols.AtOffset},
		{"lbs[va]", symbols.LocalHolder, symbols.OffsetAndIndex},
		{"lr[va].z[va]", symbols.LocalHolder, symbols.IndexedMember},
		{"pl", symbols.TargetHolder, symbols.Unindexed},
		{"pl[k]", symbols.TargetHolder, symbols.Indexed},
		{"pp.y", symbols.TargetHolder, symbols.Member},
		{"word[k]", symbols.AddressHolder, symbols.Unindexed},
		{"word[k][j]", symbols.AddressHolder, symbols.Indexed},
		{"pt[k].y", symbols.AddressHolder, symbols.Member},
		{"field[k]", symbols.FieldHolder, symbols.Unindexed},
		{"field[k][j]", symbols.FieldHolder, symbols.Indexed},
		{"clkfreq", symbols.HubHolder, symbols.Unindexed},
		{"clkfreq[k]", symbols.HubHolder, symbols.Indexed},
		{"pr3", symbols.RegisterHolder, symbols.RegisterPR},
		{"dira", symbols.RegisterHolder, symbols.RegisterSpecial},
		{"reg[$20]", symbols.RegisterHolder, symbols.RegisterNumber},
		{"reg[$20][k]", symbols.RegisterHolder, symbols.Indexed},
	} {
		// The statements' other variable is one of another holder.
		other := "i"
		if v.holder == symbols.LocalHolder {
			other = "va"
		}
		add(other+" := "+v.text, v.holder, symbols.VariableForm(v.way, symbols.Read))
		add(v.text+" := "+other, v.holder, symbols.VariableForm(v.way, symbols.Written))
		add(v.text+"++", v.holder, symbols.VariableForm(v.way, symbols.Modified))
	}
	for _, v := range []struct{ text, holder string }{
		{"vp", symbols.VarHolder}, {"dp", symbols.DatHolder}, {"lp", symbols.LocalHolder},
		{"pp", symbols.TargetHolder}, {"pt[k]", symbols.AddressHolder},
	} {
		other := "lp"
		if v.holder == symbols.LocalHolder {
			other = "vp"
		}
		add(other+" := "+v.text, v.holder, symbols.VariableForm(symbols.WholeStructure, symbols.Read))
		add(v.text+" := "+other, v.holder, symbols.VariableForm(symbols.WholeStructure, symbols.Written))
		add(v.text+"~", v.holder, symbols.VariableForm(symbols.WholeStructure, symbols.Address))
	}
	for _, b := range []struct{ text, way string }{
		{"31", symbols.BitfieldShort}, {"3..0", symbols.BitfieldLong}, {"j", symbols.BitfieldRunTime},
	} {
		add("r := va.["+b.text+"]", symbols.Bitfield, symbols.VariableForm(b.way, symbols.Read))
		add("va.["+b.text+"] := 1", symbols.Bitfield, symbols.VariableForm(b.way, symbols.Written))
		add("va.["+b.text+"] ^= 1", symbols.Bitfield, symbols.VariableForm(b.way, symbols.Modified))
	}
	add("r := va.[j..k]", symbols.Bitfield, symbols.BitfieldRange, symbols.VariableForm(symbols.BitfieldRunTime, symbols.Read))
	add("r := vf.f.high", symbols.Bitfield, symbols.BitfieldMember, symbols.VariableForm(symbols.BitfieldLong, symbols.Read))
	number := symbols.VariableForm(symbols.RegisterNumber, symbols.Read)
	add("r := reg[$FF]", symbols.RegisterHolder, number)
	add("r := reg[$100]", symbols.RegisterHolder, number, symbols.RegisterHigh)
	add("r := reg[$FF][1]", symbols.RegisterHolder, number, symbols.RegisterHigh)

	add("r := vt[j].m[k].w[1]", symbols.StructureIndexes, symbols.IndexesForm(2))
	add("r := vr[j].w[1]", symbols.StructureIndexes, symbols.IndexesForm(1))
	add("r := vt[i].m[j].w[k]", symbols.StructureIndexes, symbols.IndexesForm(3))

	add("r := [pl]", symbols.PointerValue, symbols.Read)
	add("[pl] := k", symbols.PointerValue, symbols.Written)
	add("[pl] += k", symbols.PointerValue, symbols.Modified)
	add("[pl]++", symbols.PointerValue, symbols.Modified, symbols.StepShort)
	add("r := pl[++]", symbols.PointerValue, symbols.Modified, symbols.StepShort)
	add("pg[++].a[1]~", symbols.PointerValue, symbols.Modified, symbols.StepLong)
	all = append(all, spinBankProgram{src: "PUB main(^byte q)\n  [q]++\n", want: []langform.Key{
		formKey(langform.Variable, symbols.PointerValue, symbols.Modified),
		formKey(langform.Variable, symbols.PointerValue, symbols.StepOne),
	}})
	add("r := [++]pl", symbols.PointerUpdate, symbols.UpdatePreInc)
	add("r := [--]pl", symbols.PointerUpdate, symbols.UpdatePreDec)
	add("r := pl[++]", symbols.PointerUpdate, symbols.UpdatePostInc)
	add("r := pl[--]", symbols.PointerUpdate, symbols.UpdatePostDec)
	add("r := [++]pp.x", symbols.PointerUpdate, symbols.UpdatePreInc)
	add("r := va.byte", symbols.SizeOverride, "BYTE")
	add("va.word[1] := k", symbols.SizeOverride, "WORD")
	add("vb.long++", symbols.SizeOverride, "LONG")
	return all
}

// constantPrograms are the programs of each way of a constant in a method, and
// of each constant at a limit of one.
func constantPrograms() []spinBankProgram {
	var all []spinBankProgram
	for _, c := range []struct {
		v    string
		form string
	}{
		{"5", "in the bytecode"}, {"$63", "byte"}, {"!$63", "byte, inverted"}, {"$1000", "one bit"}, {"!$1000", "one bit, inverted"},
		{"$FFF", "low bits"}, {"!$FFF", "low bits, inverted"}, {"$1234", "word"}, {"!$1234", "word, inverted"}, {"$1234_5678", "long"},
	} {
		all = append(all, spinBankProgram{src: spinProgram("r := " + c.v), want: []langform.Key{formKey(langform.Literal, symbols.ConstantCode, c.form)}})
	}
	for _, v := range []string{"-1", "14", "15", "255", "257", "65534", "-2", "-256", "-258", "-65535"} {
		all = append(all, spinBankProgram{src: spinProgram("r := " + v), want: []langform.Key{formKey(langform.Literal, symbols.ConstantEdge, v)}})
	}
	return all
}

// otherPrograms are the programs of the forms no table gives.
func otherPrograms(t *testing.T) []spinBankProgram {
	t.Helper()
	var all []spinBankProgram
	for _, p := range []struct{ line, want string }{
		{"i++", "operator ++ after, statement"},
		{"++i", "operator ++ before, statement"},
		{"r := i++", "operator ++ after, in an expression"},
		{"r := ++i", "operator ++ before, in an expression"},
		{"i--", "operator -- after, statement"},
		{"--i", "operator -- before, statement"},
		{"r := i--", "operator -- after, in an expression"},
		{"r := --i", "operator -- before, in an expression"},
		{"??i", "operator ?? before, statement"},
		{"r := ??i", "operator ?? before, in an expression"},
		{"i!!", "operator !! after, statement"},
		{"r := i!!", "operator !! after, in an expression"},
		{"i!", "operator ! after, statement"},
		{"r := i!", "operator ! after, in an expression"},
		{"i~", "operator ~ statement"},
		{"r := i~", "operator ~ in an expression"},
		{"vg~", "operator ~ structure"},
		{"i~~", "operator ~~ statement"},
		{"r := i~~", "operator ~~ in an expression"},
		{"vg~~", "operator ~~ structure"},
		{`r := i \ j`, `operator \ swap`},
		{"r := i", "operator := statement"},
		{"i, j := k, r", "operator := several variables"},
		{"r := i := j", "operator := statement; operator := in an expression"},
		{"vg := vg2", "operator := structure of more than 15 longs"},
		// Structures are swapped by the code that copies them.
		{"CON\n  struct large(a[20])\nVAR\n  large a, b\nPUB main() | x\n  x := 1\n  a :=: b\n", "operator := statement"},
		// The address of a variable is not an access to it.
		{"r := @va + va", "variable VAR first 16 longs, read"},
		{"r := ^@va + va", "variable VAR first 16 longs, read"},
		// The bytecode that steps a pointer goes before the change to it.
		{"PUB main(^long q)\n  [q]++\n", "variable local first 16 longs, modified"},
		{"r := vg == vg2", "operator == two structures"},
		{"r := vg <> vg2", "operator <> two structures"},
		{`r := @"abc"`, "operator @ string"},
		{`r := @\"a\n"`, `operator @ string with \ escapes`},
		{"r := @one", "operator @ method"},
		{"r := @va", "operator @ variable"},
		{"r := #dc", "separator # DAT symbol, in a method"},
		{"r := #pr0", "separator # register, in a method"},
		{"pinlow(3..0)", "separator .. pin field, constant"},
		{"pinlow(i..j)", "separator .. pin field, run time"},

		{"coginit(1, @da, 0)", "method COGINIT statement"},
		{"r := coginit(1, @da, 0)", "method COGINIT in an expression"},
		{"PUB main() : r\n  r := coginit(1, 2, 3)\n  waitms(1)\n", "method COGINIT in an expression"},
		{"cogspin(1, one(2), @vl)", "method COGSPIN statement"},
		{"r := cogspin(1, one(2), @vl)", "method COGSPIN in an expression"},
		{"taskspin(1, one(2), @vl)", "method TASKSPIN statement"},
		{"r := taskspin(1, one(2), @vl)", "method TASKSPIN in an expression"},
		{"r := lookup(i : 5, 6)", "method LOOKUP value"},
		{"r := lookup(i : 5..6)", "method LOOKUP range"},
		{"r := lookupz(i : 5, 6)", "method LOOKUPZ value"},
		{"r := lookupz(i : 5..6)", "method LOOKUPZ range"},
		{"r := lookdown(i : 5, 6)", "method LOOKDOWN value"},
		{"r := lookdown(i : 5..6)", "method LOOKDOWN range"},
		{"r := lookdownz(i : 5, 6)", "method LOOKDOWNZ value"},
		{"r := lookdownz(i : 5..6)", "method LOOKDOWNZ range"},
		{"r := float(i)", "method FLOAT in a method"},
		{"r := float(5)", "method FLOAT in a method"},
		{"r := round(i)", "method ROUND in a method"},
		{"r := trunc(i)", "method TRUNC in a method"},
		{"r := sizeof(vp)", "method SIZEOF in a method"},
		{"r := offsetof(pt.y)", "method OFFSETOF in a method"},
		{constantProgram("float(5)"), "method FLOAT in a constant expression"},
		{constantProgram("round(1.5)"), "method ROUND in a constant expression"},
		{constantProgram("trunc(1.5)"), "method TRUNC in a constant expression"},
		{"CON\n  struct pt(x, y)\nDAT\n  long sizeof(pt)\n", "method SIZEOF in a constant expression"},
		{"CON\n  struct pt(x, y)\nDAT\n  long offsetof(pt.y)\n", "method OFFSETOF in a constant expression"},

		{"_, r := i, j", "keyword _ one value"},
		{"_[3], r := 1, 2, 3, 4", "keyword _ several values"},
		{"r := byte(1, 2)", "keyword BYTE in an expression, value"},
		{"r := word(1, byte 2)", "keyword WORD in an expression, value; keyword BYTE in an expression, size of one value"},
		{"r := byte(1, word 2)", "keyword BYTE in an expression, value; keyword WORD in an expression, size of one value"},
		{"r := long(1)", "keyword LONG in an expression, value"},
		{"r := long(1.5)", "keyword LONG in an expression, value; keyword LONG in an expression, float"},
		{"r := byte(1, long 2)", "keyword LONG in an expression, size of one value"},

		{"r := 12", "literal decimal plain"},
		{"r := 1_2", "literal decimal with _"},
		{"r := $1E", "literal hexadecimal plain"},
		{"r := $1_2", "literal hexadecimal with _"},
		{"r := %10", "literal binary plain"},
		{"r := %1_0", "literal binary with _"},
		{"r := %%3", "literal quaternary plain"},
		{"r := %%3_2", "literal quaternary with _"},
		{"r := 1.5", "literal float point"},
		{"r := 1e5", "literal float exponent"},
		{"r := 1.5e+5", "literal float point; literal float exponent with +"},
		{"r := 1e-5", "literal float exponent with -"},
		{"r := 1_0.5", "literal float point; literal float with _"},
		{`r := %"a"`, "literal characters 1"},
		{`r := %"ab"`, "literal characters 2"},
		{`r := %"abc"`, "literal characters 3"},
		{`r := %"abcd"`, "literal characters 4"},
		{`r := "a"`, "literal string one character"},
		{`r := @"ab"`, "literal string several characters"},
		{"r := -5", "literal negative integer, in a constant expression"},
		{"r := -1.5", "literal negative float, in a constant expression"},
		{"r := i * -5", "literal negative integer, in an expression that runs"},
		{"r := i *. -1.5", "literal negative float, in an expression that runs"},
	} {
		var want []langform.Key
		for text := range strings.SplitSeq(p.want, "; ") {
			want = append(want, formOf(t, text))
		}
		src := spinProgram(p.line)
		switch {
		case strings.Contains(p.line, "\n"):
			src = p.line // a program of its own
		case want[0].Kind == langform.Literal:
			src = "PUB main(i) : r\n  " + p.line + "\n" // with no other number
		}
		all = append(all, spinBankProgram{src: src, want: want})
	}
	return all
}

// formOf is the key on the list whose line of text, without the chip, is text.
func formOf(t *testing.T, text string) langform.Key {
	t.Helper()
	for _, k := range symbols.LanguageForms() {
		if k.String() == "p2 "+text {
			return k
		}
	}
	t.Fatalf("%q is not on the list", text)
	return langform.Key{}
}

// spinForms compiles src, in a build with DEBUG if debug is set, and returns the
// forms of the bank it recorded.
func spinForms(t *testing.T, src string, debug bool) ([]langform.Key, error) {
	t.Helper()
	s, toks := debugSession(t, src)
	s.opts.Debug, s.opts.Forms, s.opts.Objects = debug, true, leafObjects{}
	res, err := s.Compile(toks)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(res.Forms, func(k langform.Key) bool { return k.Form == "" || !isSpinForm(k) }), nil
}

// Every Spin2 form on the list is what a program records, and nothing is
// recorded that is not on the list. Of the names a program is for, it records
// the forms it is for and no others.
func TestSpinForms(t *testing.T) {
	programs := slices.Concat(operatorPrograms(), variablePrograms(), constantPrograms(), otherPrograms(t),
		statementPrograms(t), debugPrograms(t), declarationPrograms(t), settingPrograms(t))
	covered := make(map[langform.Key]bool)
	for _, p := range programs {
		got, err := spinForms(t, p.src, p.debug)
		if err != nil {
			t.Errorf("%v\n%s", err, strings.TrimPrefix(p.src, spinDeclarations))
			continue
		}
		for _, k := range got {
			covered[k] = true
		}
		names := func(k langform.Key) bool {
			return slices.ContainsFunc(p.want, func(w langform.Key) bool { return w.Kind == k.Kind && w.Name == k.Name })
		}
		ofNames := slices.DeleteFunc(slices.Clone(got), func(k langform.Key) bool { return !names(k) })
		slices.SortFunc(p.want, langform.Compare)
		if !slices.Equal(ofNames, p.want) {
			t.Errorf("got %q, want %q\n%s", formLines(ofNames), formLines(p.want), strings.TrimPrefix(p.src, spinDeclarations))
		}
	}
	for _, k := range symbols.LanguageForms() {
		if isSpinForm(k) && !covered[k] {
			t.Errorf("%q is on the list and no program here has it", k)
		}
		delete(covered, k)
	}
	for k := range covered {
		t.Errorf("a program here has %q, which is not on the list", k)
	}
}

// An operator has two folded forms when folding floats is not folding the same
// longs as integers, and one otherwise.
func TestFoldFormsAreWhatFoldDoes(t *testing.T) {
	samples := []uint32{0, 1, 5, 0x80000000, 0xFFFFFFFB, 0x3FC00000, 0xBFC00000, 0x40200000}
	result := func(op spin2.Op, a, b uint32, float bool) string {
		v, err := fold.Fold(op, a, b, float)
		return fmt.Sprint(v, err)
	}
	for oc := symbols.Opcode(0); oc <= symbols.OcTernary; oc++ {
		op := oc.Info()
		if op.Ternary || op.Alias {
			continue
		}
		differs := false
		for _, a := range samples {
			for _, b := range samples {
				differs = differs || result(op.Op, a, b, false) != result(op.Op, a, b, true)
			}
		}
		if two := symbols.FoldForm(op.Op, true) != symbols.FoldForm(op.Op, false); two != differs {
			t.Errorf("%s: two forms %v; folded two ways %v", symbols.Spelling(op.Op), two, differs)
		}
	}
}

// The constants on the list are those beside which another bytecode pushes the
// constant, powers of two and their like aside, whose bytecodes push them
// wherever they are.
func TestConstantLimits(t *testing.T) {
	form := func(v int32) string { return symbols.ConstantForm(spin2.ByteCode(constantBytes(uint32(v))[0])) }
	var got []int32
	last, lastForm := int32(0), form(0)
	for v := int32(1); v < 1<<17; v++ {
		if f := form(v); !strings.HasPrefix(f, "one bit") && !strings.HasPrefix(f, "low bits") {
			if f != lastForm {
				got = append(got, last, v)
			}
			last, lastForm = v, f
		}
	}
	last, lastForm = 0, form(0)
	for v := int32(-1); v > -1<<17; v-- {
		if f := form(v); !strings.HasPrefix(f, "one bit") && !strings.HasPrefix(f, "low bits") {
			if f != lastForm {
				got = append(got, last, v)
			}
			last, lastForm = v, f
		}
	}
	// The lowest and the highest long have no limit of their own on the list.
	got = slices.DeleteFunc(got, func(v int32) bool { return form(v) == "long" })
	for v := int32(-1 << 17); v < 1<<17; v++ {
		_, listed := symbols.ConstantEdgeForm(v)
		if want := slices.Contains(got, v); listed != want {
			t.Errorf("%d: listed %v, a limit %v", v, listed, want)
		}
	}
}

// An expression that is tried as a constant first, and is none, leaves no
// folded form of the part that was read; and one that is one, with its value
// used by other code, has no form of the push of a constant.
func TestFormsOfTriedConstants(t *testing.T) {
	for _, tc := range []struct {
		line string
		want []string
	}{
		{"r := (1 + 2) * i", []string{"operator * run time", "operator + run time", "operator := statement"}},
		{"r := (1 + 2) * 3", []string{"operator * folded integer", "operator + folded integer", "operator := statement"}},
		{"r := -(i)", []string{"operator -x run time", "operator := statement"}},
	} {
		forms, err := spinForms(t, spinProgram(tc.line), false)
		if err != nil {
			t.Fatal(err)
		}
		got := formLines(slices.DeleteFunc(forms, func(k langform.Key) bool { return k.Kind != langform.Operator }))
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: got %q, want %q", tc.line, got, tc.want)
		}
	}
	forms, err := spinForms(t, spinProgram("vl[1 + 1] := i"), false)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range forms {
		// The PRI's and the method's end push no constant of this line.
		if k.Name == symbols.ConstantCode || k.Name == symbols.ConstantEdge {
			t.Errorf("an index known to the compiler has %q", k)
		}
	}
}
