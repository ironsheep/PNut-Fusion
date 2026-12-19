package program

import (
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
)

// bankProgram is a program of the bank, with the keys it is to record of the
// names those keys have.
type bankProgram struct {
	src  string
	want []langform.Key
}

// formOf is the key on the list whose line of text, without the chip, is text.
func formOf(t *testing.T, text string) langform.Key {
	t.Helper()
	for _, k := range symbols.LanguageForms() {
		if k.String() == "p1 "+text {
			return k
		}
	}
	t.Fatalf("%q is not on the list", text)
	return langform.Key{}
}

// bank makes programs of the bank, each of a source and the forms it is to have
// (formOf), with a ; between them.
func bank(t *testing.T, program func(string) string, rows [][2]string) []bankProgram {
	t.Helper()
	var all []bankProgram
	for _, row := range rows {
		var want []langform.Key
		for text := range strings.SplitSeq(row[1], "; ") {
			want = append(want, formOf(t, text))
		}
		all = append(all, bankProgram{src: program(row[0]), want: want})
	}
	return all
}

// whole is the program that is its source.
func whole(src string) string { return src }

// bankLeaf is the child the programs of the bank name.
const bankLeaf = "CON\n  _clkmode = rcslow\n  rate = 9\n  ratio = 1.5\nPUB go(p) : q\n"

// declarations declare variables of every size, at an offset of each number of
// bytes, for the programs that have a statement.
const declarations = `OBJ
  c : "leaf"
  a[2] : "leaf"
VAR
  long v0, v[8], v9, gap[40], far
  word w0
  byte b0, stack[80]
DAT
d0 byte 0
d byte 0[200]
dfar byte 0
`

// statements is a program whose method main has the statements of body, with
// each line indented past the method.
func statements(body string) string {
	return declarations + "PUB main(i, j) : r | x, l[8], l9\n  " + strings.ReplaceAll(body, "\n", "\n  ") +
		"\nPRI one(p) : q\nPRI none\n"
}

// constant is a program that uses the constant expression e, as a CON value.
func constant(e string) string {
	return "CON\n  value = " + e + "\nPUB main : r\n  r := value\n"
}

// assembly is a program whose DAT block has the lines of body.
func assembly(body string) string { return "PUB main\nDAT\n  org 0\n" + body + "\n" }

// instructionPrograms are the programs of each form of each instruction, by the
// list, which is made from the table of the built-in names.
func instructionPrograms() []bankProgram {
	operands := map[string]string{
		symbols.DRegister: "x", symbols.SRegister: "x, y", symbols.SImmediate: "x, #5", symbols.CallAddress: "#go",
	}
	var all []bankProgram
	for _, k := range symbols.LanguageForms() {
		if k.Kind != langform.Instruction {
			continue
		}
		operand := operands[k.Form]
		if k.Name == "JMP" {
			operand = strings.TrimPrefix(operand, "x, ")
		}
		all = append(all, bankProgram{
			src:  assembly("  " + k.Name + " " + operand + "\ngo\ngo_ret ret\nx long 0\ny long 0"),
			want: []langform.Key{k},
		})
	}
	return all
}

// operatorPrograms are the programs of each operator of an expression.
func operatorPrograms() []bankProgram {
	var all []bankProgram
	for op := symbols.OpRor; op <= symbols.OpLogNot; op++ {
		name := symbols.Spelling(op)
		add := func(src string, forms ...string) {
			var want []langform.Key
			for _, form := range forms {
				want = append(want, langform.Key{Chip: langform.P1, Kind: langform.Operator, Name: name, Form: form})
			}
			all = append(all, bankProgram{src: src, want: want})
		}
		_, form := symbols.ChangeForm(0x40 | byte(op))
		unary := form == symbols.UnaryStatement
		operation := func(a, b string) string {
			if unary {
				return strings.TrimSuffix(name, "x") + " " + b
			}
			return a + " " + name + " " + b
		}
		add(statements("r := "+operation("i", "j")), symbols.OpRunTime)
		add(statements("r := constant("+operation("9", "(5)")+")"), symbols.FoldForm(op, false))
		add(constant(operation("9", "(5)")), symbols.FoldForm(op, false))
		if !op.IntegerOnly() {
			add(constant(operation("9.5", "(1.5)")), symbols.FoldForm(op, true))
		}
		if unary {
			add(statements(operation("", "x")), symbols.UnaryStatement)
			continue
		}
		add(statements("x "+name+"= j"), symbols.AssignOpStatement)
		add(statements("r := x "+name+"= j"), symbols.AssignOpTerm)
	}
	return all
}

// changePrograms are the programs of the operators that change a variable.
func changePrograms(t *testing.T) []bankProgram {
	var rows [][2]string
	for _, op := range []string{"?", "~", "~~", "++", "--"} {
		rows = append(rows,
			[2]string{op + "x", "operator " + op + " before, statement"},
			[2]string{"r := " + op + "x", "operator " + op + " before, in an expression"},
			[2]string{"x" + op, "operator " + op + " after, statement"},
			[2]string{"r := x" + op, "operator " + op + " after, in an expression"})
	}
	return bank(t, statements, append(rows, [][2]string{
		{"x := 1", "operator := statement"},
		{"one(x := 1)", "operator := in an expression"},
		{"r := @b0", "operator @ variable"},
		{"r := constant(@d + 1)", "operator @ DAT symbol, in a constant expression"},
		{"r := constant(d + 1)", "operand term label, in a constant expression of a method"},
	}...))
}

// variablePrograms are the programs of each way to each kind of variable.
func variablePrograms(t *testing.T) []bankProgram {
	var rows [][2]string
	for _, v := range []struct{ source, form, other string }{
		{"v0", "VAR first 8 longs", "x"}, {"v9", "VAR offset", "x"}, {"v[x]", "VAR offset and index", "x"},
		{"b0", "VAR offset", "x"}, {"v0.word[x]", "VAR offset and index", "x"},
		{"d", "DAT offset", "x"}, {"d[x]", "DAT offset and index", "x"},
		{"x", "local first 8 longs", "v0"}, {"l9", "local offset", "v0"}, {"l[v0]", "local offset and index", "v0"},
		{"byte[x]", "BYTE[address] alone", "x"}, {"long[x][i]", "BYTE[address] with an index", "x"},
		{"spr[x]", "SPR[number] alone", "x"},
		{"outa", "register whole", "x"}, {"outa[x]", "register one bit", "x"}, {"outa[x..i]", "register range of bits", "x"},
	} {
		rows = append(rows,
			[2]string{v.other + " := " + v.source, "variable " + v.form + ", read"},
			[2]string{v.source + " := " + v.other, "variable " + v.form + ", written"},
			[2]string{v.source + "~", "variable " + v.form + ", modified"})
		if holder, _, _ := strings.Cut(v.form, " "); holder != symbols.SprHolder && holder != symbols.RegisterHolder {
			rows = append(rows, [2]string{v.other + " := @" + v.source, "variable " + v.form + ", address"})
		}
	}
	return bank(t, statements, append(rows, [][2]string{
		{"x := b0", "variable access-size BYTE; variable offset 2 bytes"},
		{"x := w0", "variable access-size WORD; variable offset 2 bytes"},
		{"x := v9", "variable access-size LONG; variable offset 1 byte"},
		{"x := d0", "variable offset 1 byte"},
		{"x := dfar", "variable offset 2 bytes"},
		{"x := v9.byte", "variable size-override BYTE; variable access-size BYTE"},
		{"x := v9.word", "variable size-override WORD; variable access-size WORD"},
		{"x := v0.long", "variable size-override LONG"},
		{"b0++", "variable increment-size BYTE"},
		{"w0--", "variable increment-size WORD"},
		{"++x", "variable increment-size LONG"},
		{"outa[1..2]++", "variable increment-size bits of a register"},
	}...))
}

// statementPrograms are the programs of the statements, the calls and the
// built-in methods.
func statementPrograms(t *testing.T) []bankProgram {
	long := strings.Repeat("\n  x := $1234_5678", 20)
	rows := [][2]string{
		{"repeat\n  x := 1", "keyword REPEAT endless"},
		{"repeat while x\n  x := 1", "keyword REPEAT WHILE before the block"},
		{"repeat until x\n  x := 1", "keyword REPEAT UNTIL before the block"},
		{"repeat\n  x := 1\nwhile x", "keyword REPEAT WHILE after the block"},
		{"repeat\n  x := 1\nuntil x", "keyword REPEAT UNTIL after the block"},
		{"repeat 5\n  x := 1", "keyword REPEAT count; literal branch-distance 1 byte"},
		{"repeat 5" + long, "keyword REPEAT count; literal branch-distance 2 bytes"},
		{"repeat x from 1 to 5", "keyword REPEAT variable FROM TO"},
		{"repeat x from 1 to 5 step 2", "keyword REPEAT variable FROM TO STEP"},

		{"if x\n  x := 1", "keyword IF alone"},
		{"if x\n  x := 1\nelse\n  x := 2", "keyword IF with ELSE"},
		{"if x\n  x := 1\nelseif i\n  x := 2", "keyword IF with ELSEIF or ELSEIFNOT"},
		{"if x\n  x := 1\nelseifnot i\n  x := 2\nelse\n  x := 3", "keyword IF with ELSEIF or ELSEIFNOT, and ELSE"},
		{"ifnot x\n  x := 1", "keyword IFNOT alone"},
		{"ifnot x\n  x := 1\nelse\n  x := 2", "keyword IFNOT with ELSE"},
		{"ifnot x\n  x := 1\nelseifnot i\n  x := 2", "keyword IFNOT with ELSEIF or ELSEIFNOT"},
		{"ifnot x\n  x := 1\nelseif i\n  x := 2\nelse\n  x := 3", "keyword IFNOT with ELSEIF or ELSEIFNOT, and ELSE"},
		// An ELSE of an IF in another is not the outer's.
		{"if x\n  ifnot i\n    x := 1\n  else\n    x := 2", "keyword IF alone; keyword IFNOT with ELSE"},

		{"case x\n  1: x := 2", "keyword CASE value; literal block-address 1 byte"},
		{"case x\n  1..5: x := 2", "keyword CASE range"},
		{"case x\n  1, 5: x := 2", "keyword CASE value; keyword CASE several in one case"},
		{"case x\n  1..2, i: x := 2\n  other: x := 3", "keyword CASE range; keyword CASE value; keyword CASE several in one case; keyword CASE with OTHER"},
		{"case x\n  1:" + strings.ReplaceAll(long, "\n", "\n  "), "keyword CASE value; literal block-address 2 bytes"},

		{"repeat\n  next", "keyword NEXT of REPEAT"},
		{"repeat 5\n  next", "keyword NEXT of REPEAT"},
		{"repeat\n  case x\n    1: next", "keyword NEXT of REPEAT; keyword NEXT leaving CASE"},
		{"repeat\n  quit", "keyword QUIT of REPEAT"},
		{"repeat 5\n  quit", "keyword QUIT of REPEAT with a count"},
		{"repeat 5\n  case x\n    1: quit", "keyword QUIT of REPEAT with a count; keyword QUIT leaving CASE"},
		{"return", "keyword RETURN no value"},
		{"return 5", "keyword RETURN with a value"},
		{"abort", "keyword ABORT no value"},
		{"abort 5", "keyword ABORT with a value"},

		{"one(1)", "method method statement"},
		{"x := one(1)", "method method in an expression"},
		{`\one(1)`, `method method with \, statement`},
		{`x := \one(1)`, `method method with \, in an expression`},
		{"c.go(1)", "method object.method statement"},
		{"x := c.go(1)", "method object.method in an expression"},
		{`\c.go(1)`, `method object.method with \, statement`},
		{`x := \c.go(1)`, `method object.method with \, in an expression`},
		{"a[x].go(1)", "method object[index].method statement"},
		{"x := a[x].go(1)", "method object[index].method in an expression"},
		{`\a[x].go(1)`, `method object[index].method with \, statement`},
		{`x := \a[x].go(1)`, `method object[index].method with \, in an expression`},

		{"cognew(one(1), @stack)", "method COGNEW statement; method COGNEW Spin method; method method started by COGNEW or COGINIT"},
		{"x := cognew(none, @stack)", "method COGNEW in an expression; method COGNEW Spin method; method method started by COGNEW or COGINIT"},
		{"cognew(@d, 0)", "method COGNEW statement; method COGNEW PASM at an address"},
		{"x := cognew(@d, 0)", "method COGNEW in an expression; method COGNEW PASM at an address"},
		{"coginit(1, one(1), @stack)", "method COGINIT Spin method; method method started by COGNEW or COGINIT"},
		{"coginit(1, @d, 0)", "method COGINIT PASM at an address"},

		{"x := c#rate", "constant object#constant integer, in an expression that runs"},
		{"x := c#ratio", "constant object#constant float, in an expression that runs"},
		{"x := constant(c#rate + 1)", "constant object#constant integer, in a constant expression"},
		{"x := constant(c#ratio + 1.0)", "constant object#constant float, in a constant expression"},
	}
	for _, name := range []string{"LOCKNEW", "LOCKSET(1)", "LOCKCLR(1)"} {
		method, _, _ := strings.Cut(name, "(")
		rows = append(rows, [2]string{name, "method " + method + " statement"},
			[2]string{"x := " + name, "method " + method + " in an expression"})
	}
	for _, name := range []string{"LOOKUP", "LOOKUPZ", "LOOKDOWN", "LOOKDOWNZ"} {
		rows = append(rows, [2]string{"x := " + name + "(x: 1, 2)", "method " + name + " value"},
			[2]string{"x := " + name + "(x: 1..2)", "method " + name + " range"},
			[2]string{"x := " + name + "(x: 1, 2..i)", "method " + name + " value; method " + name + " range"})
	}
	return bank(t, statements, rows)
}

// literalPrograms are the programs of the numbers and strings, and of the
// bytecode that pushes a constant.
func literalPrograms(t *testing.T) []bankProgram {
	rows := [][2]string{
		{"x := 12", "literal decimal plain"},
		{"x := $1f", "literal hexadecimal plain"},
		{"x := $1_F", "literal hexadecimal with _"},
		{"x := %101", "literal binary plain"},
		{"x := %1_01", "literal binary with _"},
		{"x := %%123", "literal quaternary plain"},
		{"x := %%1_23", "literal quaternary with _"},
		{"x := 1.5", "literal float point"},
		{"x := 1e3", "literal float exponent"},
		{"x := 1e+3", "literal float exponent with +"},
		{"x := 1.5e-3", "literal float point; literal float exponent with -"},
		{"x := 1_0.5", "literal float point; literal float with _"},
		{"x := \"a\"", "literal string one character"},
		{"x := string(\"ab\", 13)", "literal string several characters; literal decimal plain"},
		{"x := string(\"a\", \"b\")", "literal string one character"},
		{"x := -5", "literal negative integer, in an expression that runs"},
		{"x := -5.5", "literal negative float, in an expression that runs"},

		{"x := 0", "literal constant-bytecode in the bytecode"},
		{"x := 8", "literal constant-bytecode one bit"},
		{"x := 7", "literal constant-bytecode low bits"},
		{"x := $FFFF_FFEF", "literal constant-bytecode one bit, inverted"},
		{"x := $FFFF_FFF0", "literal constant-bytecode low bits, inverted"},
		{"x := 77", "literal constant-bytecode 1 byte"},
		{"x := 777", "literal constant-bytecode 2 bytes"},
		{"x := 77777", "literal constant-bytecode 3 bytes"},
		{"x := 77777777", "literal constant-bytecode 4 bytes"},
		{"x := -77", "literal constant-bytecode 1 byte, inverted"},
		{"x := -777", "literal constant-bytecode 2 bytes, inverted"},
	}
	for _, k := range symbols.LanguageForms() {
		if k.Name == symbols.ConstantEdge {
			rows = append(rows, [2]string{"x := " + k.Form, "literal constant-limit " + k.Form})
		}
	}
	return append(bank(t, statements, rows), bank(t, constant, [][2]string{
		{"12", "literal decimal plain"},
		{"1_2", "literal decimal with _"},
	})...)
}

// assemblyPrograms are the programs of PASM and of data, instructions aside.
func assemblyPrograms(t *testing.T) []bankProgram {
	return append(bank(t, assembly, [][2]string{
		{"  add 0, #1 wz", "effect WZ first or only"},
		{"  add 0, #1 wc, wz", "effect WC first or only; effect WZ after another"},
		{"  add 0, #1 wz, wc", "effect WZ first or only; effect WC after another"},
		{"  rdlong 0, #1 wz, wc", "effect WZ first or only; effect WC after another; " +
			"effect WZ of an instruction that reads or writes hub memory; effect WC of an instruction that reads or writes hub memory"},
		{"  add 0, #1 nr", "effect NR first or only; effect NR of an instruction that writes its result"},
		{"  add 0, #1 wr, nr", "effect WR first or only; effect WR of an instruction that writes its result; " +
			"effect NR after another; effect NR of an instruction that writes its result"},
		{"  test 0, #1 nr, wr", "effect NR first or only; effect NR of an instruction that does not write its result; " +
			"effect WR after another; effect WR of an instruction that does not write its result"},

		{"  add outa, #1", "operand term register"},
		{"  jmp #$", "operand term $"},
		{"x jmp #x", "operand term label"},
		{"x\n:y jmp #:y", "operand term local label; declaration DAT-label alone on its line; declaration DAT-label of a line; declaration DAT-label local"},
		{"x res 1", "declaration DAT-label of a line; declaration DAT-label of RES; directive RES with an operand"},
		{"  res", "directive RES no operand"},
		{"  fit", "directive FIT no operand"},
		{"  fit 9", "directive FIT with an operand"},

		{"  byte 1, 2", "keyword BYTE DAT, value"},
		{"  byte 1[2]", "keyword BYTE DAT, value; keyword BYTE DAT, repeat count"},
		{"  byte", "keyword BYTE DAT, no value"},
		{"  byte byte 1", "keyword BYTE DAT, value; keyword BYTE DAT, size of one value"},
		{"  byte word 1", "keyword WORD DAT, value; keyword WORD DAT, size of one value"},
		{"  byte long 1.5", "keyword LONG DAT, value; keyword LONG DAT, size of one value; keyword LONG DAT, float"},
		{"  word 1", "keyword WORD DAT, value"},
		{"  word 1[2]", "keyword WORD DAT, value; keyword WORD DAT, repeat count"},
		{"  byte 1\n  word", "keyword WORD DAT, no value; keyword WORD DAT, with padding"},
		{"  long 1", "keyword LONG DAT, value"},
		{"  long 1.5[2]", "keyword LONG DAT, value; keyword LONG DAT, repeat count; keyword LONG DAT, float"},
		{"  byte 1\n  long", "keyword LONG DAT, no value; keyword LONG DAT, with padding"},
	}), bank(t, whole, [][2]string{
		{"PUB main\nDAT\n  org\n", "directive ORG no operand"},
		{"PUB main\nDAT\n  org 9\n", "directive ORG with an operand"},
	})...)
}

// declarationPrograms are the programs of the declarations and of the settings
// of the clock and the stack.
func declarationPrograms(t *testing.T) []bankProgram {
	const use = "PUB main : r\n  r := a\n"
	const xtal = "CON\n  _clkmode = xtal1"
	return bank(t, whole, [][2]string{
		{"CON\n  a = 5\n" + use, "declaration CON integer value"},
		{"CON\n  a = 5.5\n" + use, "declaration CON float value"},
		{"CON\n  a\n" + use, "declaration CON enumerated"},
		{"CON\n  z, a\n" + use, "declaration CON enumerated"},
		{"CON\n  #5, a\n" + use, "declaration CON enumerated from #start"},
		{"CON\n  #5, z\nCON\n  a\n" + use, "declaration CON enumerated"},
		{"CON\n  z[2], a\n" + use, "declaration CON enumerated; declaration CON enumerated, after a [step]"},
		{"CON\n  a = b\n  b = 5\n" + use, "declaration CON integer value; declaration CON value found by the second pass"},

		{"VAR\n  byte a\n" + use, "declaration VAR BYTE"},
		{"VAR\n  word a\n" + use, "declaration VAR WORD"},
		{"VAR\n  long a, b[2]\n" + use, "declaration VAR LONG; declaration VAR with a count"},

		{"OBJ\n  a : \"leaf\"\nPUB main\n", "declaration OBJ one"},
		{"OBJ\n  a[2] : \"leaf\"\nPUB main\n", "declaration OBJ array"},
		{"OBJ\n  a : \"leaf.spin\"\nPUB main\n", "declaration OBJ one; declaration OBJ file name with its extension"},
		{"OBJ\n  a : \"leaf\"\n  b[2] : \"leaf\"\nPUB main\n",
			"declaration OBJ one; declaration OBJ array; declaration OBJ file of a line before"},

		{"PUB main(i)\n", "declaration method parameters"},
		{"PUB main : r\n", "declaration method result with a name"},
		{"PUB main | x\n", "declaration method locals"},
		{"PUB main | x[2]\n", "declaration method locals; declaration method with a count"},
		{"PUB main | x[1 + 1]\n  repeat\n", "declaration method locals; declaration method with a count; operator + folded integer"},

		{"PUB main\n", "constant _CLKMODE not set"},
		{"CON\n  _clkmode = rcfast\nPUB main\n", "constant _CLKMODE RCFAST"},
		{"CON\n  _clkmode = rcslow\nPUB main\n", "constant _CLKMODE RCSLOW"},
		{xtal + "\n  _xinfreq = 5_000_000\nPUB main\n", "constant _CLKMODE crystal; constant _XINFREQ set"},
		{xtal + " + pll16x\n  _clkfreq = 80_000_000\nPUB main\n", "constant _CLKMODE crystal and PLL; constant _CLKFREQ set"},
		{"CON\n  _stack = 5\nPUB main\n", "constant _STACK set"},
		{"CON\n  _free = 5\nPUB main\n", "constant _FREE set"},
	})
}

// compileBank compiles src, whose child leaf is bankLeaf, and returns the forms
// it recorded.
func compileBank(t *testing.T, src string) ([]langform.Key, error) {
	t.Helper()
	res, err := compileIn(writeFiles(t, map[string]string{"top.spin": src, "leaf.spin": bankLeaf}), "top.spin", Config{Forms: true})
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(res.Forms, func(k langform.Key) bool { return k.Form == "" }), nil
}

// What an expression or a block is read past, tried or compiled again for leaves
// no form that the program does not have.
func TestFormsNotEmitted(t *testing.T) {
	for _, tc := range []struct {
		name, src string
		absent    []string // each a kind and a name, or those and a form
	}{
		{"a constant and a file nothing uses", "CON\n  a = 9.5 * 5.0\n  b = $F << 2\nDEV\n  archive \"ab\"\nOBJ\n  c : \"leaf\"\nPUB main\n",
			[]string{"operator *", "operator <<", "literal", "declaration CON"}},
		{"a leading plus", statements("x := +5\nx := constant(+5)"), []string{"operator + "}},
		{"a step no operator writes", statements("repeat x from 1 to 5"),
			[]string{"operator ++", "operator :=", "variable increment-size"}},
		{"a case line, read again for the bodies", statements("case x\n  1: x := 2\n  other: x := 3"),
			[]string{"keyword CASE range", "keyword CASE several in one case"}},
		{"a block that fits after its first pass", statements("repeat 5\n  if x\n    x := 1"),
			[]string{"literal branch-distance 2 bytes"}},
		{"a name laid out by the first pass", assembly("  jmp #x\nx long 0"), []string{"declaration DAT-label alone on its line"}},
		{"a child's clock", "OBJ\n  c : \"leaf\"\nPUB main\n", []string{"constant _CLKMODE RCSLOW"}},
		{"settings a program does not make", "PUB main\n",
			[]string{"constant _CLKFREQ", "constant _XINFREQ", "constant _STACK", "constant _FREE"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := compileBank(t, tc.src)
			if err != nil {
				t.Fatal(err)
			}
			for _, line := range formLines(got) {
				if slices.ContainsFunc(tc.absent, func(a string) bool { return strings.HasPrefix(line, a) }) {
					t.Errorf("recorded %q", line)
				}
			}
		})
	}
}

// Every form on the list is what a program records, and nothing is recorded that
// is not on the list. Of the names a program is for, it records the forms it is
// for and no others.
func TestLanguageForms(t *testing.T) {
	programs := slices.Concat(instructionPrograms(), operatorPrograms(), changePrograms(t), variablePrograms(t),
		statementPrograms(t), literalPrograms(t), assemblyPrograms(t), declarationPrograms(t))
	covered := make(map[langform.Key]bool)
	for _, p := range programs {
		got, err := compileBank(t, p.src)
		if err != nil {
			t.Errorf("%v\n%s", err, strings.TrimPrefix(p.src, declarations))
			continue
		}
		for _, k := range got {
			covered[k] = true
		}
		ofNames := slices.DeleteFunc(got, func(k langform.Key) bool {
			return !slices.ContainsFunc(p.want, func(w langform.Key) bool { return w.Kind == k.Kind && w.Name == k.Name })
		})
		slices.SortFunc(p.want, langform.Compare)
		if !slices.Equal(ofNames, p.want) {
			t.Errorf("got %q, want %q\n%s", formLines(ofNames), formLines(p.want), strings.TrimPrefix(p.src, declarations))
		}
	}
	for _, k := range symbols.LanguageForms() {
		if !covered[k] {
			t.Errorf("%q is on the list and no program here has it", k)
		}
		delete(covered, k)
	}
	for k := range covered {
		t.Errorf("a program here has %q, which is not on the list", k)
	}
}
