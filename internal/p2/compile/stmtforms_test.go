package compile

import (
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// leaf is the child object of the programs of the bank that have one, whatever
// file they name.
const leaf = `CON
  SIZE = 4
  RATE = 1.5
  struct pt(x, y)
PUB one(x) : r
  r := SIZE
PUB two() : a, b
`

// leafObjects is the objects of a program whose every child is leaf.
type leafObjects struct{}

func (leafObjects) Find(name string) (string, error) { return name, nil }

func (leafObjects) Load(spec string) (ObjectSource, error) {
	d := &source.Document{ID: testFile + 1, Version: spin2.MaxVersion}
	for i, text := range strings.Split(leaf, "\n") {
		d.Lines = append(d.Lines, source.Line{Text: text, Num: i + 1, File: d.ID})
	}
	return ObjectSource{Name: spec, Source: d, Lex: func() ([]token.Token, error) { return token.Lex(d) }}, nil
}

// statementProgram is a program whose method has the statements of body, each
// line of which is indented past the method.
func statementProgram(body string) string {
	return "PUB main(i, j) : r | x, y\n  " + strings.ReplaceAll(body, "\n", "\n  ") + "\n"
}

// callProgram is a program whose method has the statement line, and which has
// methods of its own and those of a child and of an array of them to call.
func callProgram(line string) string {
	return "OBJ\n  a : \"leaf\"\n  b[2] : \"leaf\"\nVAR\n  long stack[20], p\nPUB main(i, j) : r\n  " + line +
		"\nPRI one(x) : r\nPRI two() : r1, r2\nPRI none()\n"
}

// bank makes programs of the bank, each of a source and the forms it is to have
// (formOf), with a ; between them.
func bank(t *testing.T, debug bool, program func(string) string, rows [][2]string) []spinBankProgram {
	t.Helper()
	var all []spinBankProgram
	for _, row := range rows {
		var want []langform.Key
		for text := range strings.SplitSeq(row[1], "; ") {
			want = append(want, formOf(t, text))
		}
		all = append(all, spinBankProgram{src: program(row[0]), want: want, debug: debug})
	}
	return all
}

// whole is the program that is its source.
func whole(src string) string { return src }

// statementPrograms are the programs of the statements and the calls.
func statementPrograms(t *testing.T) []spinBankProgram {
	long := strings.Repeat("\n  x := $1234_5678", 20)
	rows := [][2]string{
		{"repeat\n  x++", "keyword REPEAT endless; literal branch-distance 1 byte"},
		{"repeat while i\n  x++", "keyword REPEAT WHILE before the block"},
		{"repeat until i\n  x++", "keyword REPEAT UNTIL before the block"},
		{"repeat\n  x++\nwhile i", "keyword REPEAT WHILE after the block"},
		{"repeat\n  x++\nuntil i", "keyword REPEAT UNTIL after the block"},
		{"repeat 5\n  x++", "keyword REPEAT constant count"},
		{"repeat 0\n  x++", "keyword REPEAT constant count of 0"},
		// What follows a block that writes nothing is compiled from where it is.
		{"repeat 0\n  x++\nrepeat i\n  x++", "keyword REPEAT constant count of 0; keyword REPEAT run-time count"},
		{"if i\n  repeat 0\n    x++" + long, "keyword REPEAT constant count of 0"},
		{"repeat i\n  x++", "keyword REPEAT run-time count"},
		{"repeat 5 with y\n  x++", "keyword REPEAT count WITH variable; literal block-address 1 byte"},
		{"repeat y from 1 to 5\n  x++", "keyword REPEAT variable FROM TO; literal block-address 1 byte"},
		{"repeat y from 1 to 5 step 2\n  x++", "keyword REPEAT variable FROM TO STEP"},

		{"case i\n  1: x++", "keyword CASE value; literal block-address 1 byte"},
		{"case i\n  1..5: x++", "keyword CASE range"},
		{"case i\n  1, 2: x++", "keyword CASE value; keyword CASE several in one case"},
		{"case i\n  1: x++\n  other: y++", "keyword CASE value; keyword CASE with OTHER"},
		{"case_fast i\n  1: x++", "keyword CASE_FAST value; literal block-address 1 byte"},
		{"case_fast i\n  1..5: x++", "keyword CASE_FAST range"},
		{"case_fast i\n  5..1: x++", "keyword CASE_FAST range, high value first"},
		{"case_fast i\n  1, 2: x++", "keyword CASE_FAST value; keyword CASE_FAST several in one case"},
		{"case_fast i\n  1: x++\n  other: y++", "keyword CASE_FAST value; keyword CASE_FAST with OTHER"},

		// The blocks' sizes settle only after some passes, whose distances are
		// not those of the program.
		{"repeat" + long, "keyword REPEAT endless; literal branch-distance 2 bytes"},
		{"repeat" + strings.Repeat(long, 100), "keyword REPEAT endless; literal branch-distance 3 bytes"},
		{"case i\n  1: x++" + strings.ReplaceAll(strings.Repeat(long, 3), "\n", "\n  "), "keyword CASE value; literal block-address 2 bytes"},

		{"return", "keyword RETURN no value"},
		{"return 5", "keyword RETURN with a value"},
		{"abort", "keyword ABORT no value"},
		{"abort 5", "keyword ABORT with a value"},
	}
	for _, name := range []string{"IF", "IFNOT"} {
		for _, r := range [][2]string{
			{"", "alone"},
			{"\nelse\n  y++", "with ELSE"},
			{"\nelseif j\n  y++", "with ELSEIF or ELSEIFNOT"},
			{"\nelseifnot j\n  y++", "with ELSEIF or ELSEIFNOT"},
			{"\nelseif j\n  y++\nelse\n  y--", "with ELSEIF or ELSEIFNOT, and ELSE"},
		} {
			rows = append(rows, [2]string{name + " i\n  x++" + r[0], "keyword " + name + " " + r[1]})
		}
	}
	for _, name := range []string{"NEXT", "QUIT"} {
		for _, r := range []struct{ before, levels, want string }{
			{"repeat\n  ", "", "of REPEAT"},
			{"repeat 5\n  ", "", "of REPEAT with a count"},
			{"repeat 5 with y\n  ", "", "of REPEAT with a variable"},
			{"repeat y from 1 to 5\n  ", "", "of REPEAT with a variable"},
			{"repeat\n  if i\n    ", "", "leaving IF; of REPEAT"},
			{"repeat\n  case i\n    1: ", "", "leaving CASE; of REPEAT"},
			{"repeat\n  case_fast i\n    1: ", "", "leaving CASE_FAST; of REPEAT"},
			{"repeat 5\n  repeat\n    ", " 1", "leaving REPEAT; of REPEAT with a count"},
			{"repeat\n  repeat 5\n    ", " 1", "leaving REPEAT with a count; of REPEAT"},
			{"repeat\n  repeat y from 1 to 5\n    ", " 1", "leaving REPEAT with a variable; of REPEAT"},
			{"repeat\n  repeat 5\n    if i\n      ", " 1", "leaving IF; leaving REPEAT with a count; of REPEAT"},
			{"if i\n  repeat\n    ", "", "of REPEAT"},
		} {
			want := "keyword " + name + " " + strings.ReplaceAll(r.want, "; ", "; keyword "+name+" ")
			rows = append(rows, [2]string{r.before + name + r.levels, want})
		}
	}
	all := bank(t, false, statementProgram, rows)

	rows = [][2]string{
		{"send(1, 2)", "variable SEND several constant bytes"},
		{"send(1)", "variable SEND value"},
		{"send(i, 1, 2)", "variable SEND several constant bytes; variable SEND value"},
		{"send(none())", "variable SEND method that returns none; method method statement"},
		{"send(one(1))", "variable SEND value; method method in an expression"},
	}
	for callee, name := range map[string]string{"": "method", "a.": "object.method", "b[i].": "object[index].method"} {
		rows = append(rows, [][2]string{
			{callee + "one(1)", "method " + name + " statement"},
			{"r := " + callee + "one(1)", "method " + name + " in an expression"},
			{"i, j := " + callee + "two()", "method " + name + " several results"},
			{`\` + callee + "one(1)", "method " + name + ` with \, statement`},
			{`r := \` + callee + "one(1)", "method " + name + ` with \, in an expression`},
			{"cogspin(1, " + callee + "one(1), @stack)", "method " + name + " started by COGSPIN or TASKSPIN"},
			{"r := taskspin(1, " + callee + "one(1), @stack)", "method " + name + " started by COGSPIN or TASKSPIN"},
		}...)
	}
	rows = append(rows, [][2]string{
		{"p(1)", "method method-pointer statement"},
		{"r := p(1):1", "method method-pointer in an expression"},
		{"i, j := p():2", "method method-pointer several results"},
		{`\p(1)`, `method method-pointer with \, statement`},
		{`r := \p(1):1`, `method method-pointer with \, in an expression`},
		{"cogspin(1, p(1), @stack)", "method method-pointer started by COGSPIN or TASKSPIN"},

		{"r := @a.one", "operator @ method of an object"},
		{"r := @b.one", "operator @ method of an object"},
		{"r := @b[i].one", "operator @ method of an object of an array"},
	}...)
	// A block after 64 KB of data has addresses of more than a word.
	all = append(all, bank(t, false, whole, [][2]string{
		{"DAT\n  long 0[$4000]\nPUB main(i)\n  case i\n    1: i++\n", "keyword CASE value; literal block-address 4 bytes"},
	})...)
	return append(all, bank(t, false, callProgram, rows)...)
}

// debugPrograms are the programs of DEBUG with a list, in a method and as an
// instruction. A V stands for a variable of the method, or for a register.
func debugPrograms(t *testing.T) []spinBankProgram {
	list := func(r [2]string, kind string) [2]string {
		return [2]string{r[0], kind + " DEBUG " + strings.ReplaceAll(r[1], "; ", "; "+kind+" DEBUG ")}
	}
	rows := [][2]string{
		{"()", "empty list"},
		{"(V)", "value with no command"},
		{`("ab")`, "string"},
		{`(if(V), "a")`, "IF or IFNOT first; string"},
		{`("a", ifnot(V), V)`, "string; IF or IFNOT after another item; value with no command"},
		{"(udec(V))", "UDEC and its like"},
		{"(udec_(V))", "UDEC_ and its like"},
		{"(udec_reg_array(V, V))", "UDEC_REG_ARRAY and its like"},
		{"(udec_reg_array_(V, V))", "UDEC_REG_ARRAY_ and its like"},
		{"(dly(V))", "DLY, PC_KEY or PC_MOUSE"},
		{"(udec(V, V))", "UDEC and its like; value after another"},
		{"(udec(V), sdec(V))", "UDEC and its like; value after another"},
		{`(udec(V), "a", sdec(V))`, "UDEC and its like; string"},
		{"[1](V)", "[bit]; value with no command"},
		{"(`plot)", "` string"},
		{"(`plot `udec_(V))", "` string; `command(...); UDEC_ and its like"},
		{"(`plot `if(V)`(V))", "` string; `IF or `IFNOT; `(...); UDEC_ and its like"},
		{"(`plot `ifnot(V)`(V))", "` string; `IF or `IFNOT; `(...); UDEC_ and its like"},
		{"(`plot `?(V))", "` string; `?(...); UDEC_ and its like"},
		{"(`plot `.(V))", "` string; `.(...); UDEC_ and its like"},
		{"(`plot `(V))", "` string; `(...); UDEC_ and its like"},
		{"(`plot `$(V))", "` string; `$(...); UDEC_ and its like"},
		{"(`plot `%(V))", "` string; `%(...); UDEC_ and its like"},
		{"(`plot `#(V))", "` string; `#(...)"},
		{"(`plot `(V) 1, 2)", "` string; `(...); UDEC_ and its like; string after a ` command"},
	}
	var inMethod, inCode [][2]string
	for _, r := range rows {
		withV := func(s string) [2]string { return [2]string{strings.ReplaceAll(r[0], "V", s), r[1]} }
		inMethod = append(inMethod, list(withV("i"), "keyword"))
		m := withV("x")
		m[1] += "; with a list"
		if strings.Contains(r[0], "V") {
			m[1] += "; register"
		}
		inCode = append(inCode, list(m, "instruction"))
	}
	inMethod = append(inMethod,
		[2]string{"", "keyword DEBUG alone"},
		list([2]string{"[1]", "alone; [bit]"}, "keyword"),
		[2]string{"(`plot\n  size)", "keyword DEBUG ` string of several lines"},
		[2]string{"(c_z)", "keyword DEBUG C_Z"},
		list([2]string{"(udec(two()))", "UDEC and its like; parameter of several results; value after another"}, "keyword"))
	inCode = append(inCode,
		[2]string{"", "instruction DEBUG alone"},
		// The lines a string runs through are assembled as well.
		list([2]string{"(`plot\n  nop ')", "with a list; ` string of several lines"}, "instruction"),
		list([2]string{"(udec(#$3FFF))", "with a list; UDEC and its like; #constant of 14 bits"}, "instruction"),
		list([2]string{"(udec(#$4000))", "with a list; UDEC and its like; #constant of more bits"}, "instruction"))
	const mask = "CON\n  DEBUG_MASK = 2\n"
	code := func(condition string) func(string) string {
		return func(s string) string { return mask + "DAT\n  org\n  " + condition + "debug" + s + "\nx long 0\n" }
	}
	return slices.Concat(
		bank(t, true, func(s string) string {
			return mask + "PUB main(i)\n  debug" + s + "\nPRI two() : a, b\n"
		}, inMethod),
		bank(t, true, code(""), inCode),
		bank(t, true, code("if_always "), [][2]string{{"", "instruction DEBUG alone"}}),
		bank(t, true, code("if_c "), [][2]string{
			list([2]string{`("a")`, "under a condition; with a list; string"}, "instruction"),
		}))
}

// declarationPrograms are the programs of the declarations.
func declarationPrograms(t *testing.T) []spinBankProgram {
	constants := func(con string) string { return "CON\n  " + con + "\nPUB main() : r\n  r := K\n" }
	all := bank(t, false, constants, [][2]string{
		{"K = 5", "declaration CON integer value"},
		{"K = 1.5", "declaration CON float value"},
		{"J\n  K", "declaration CON enumerated"},
		{"#5, K", "declaration CON enumerated from #start"},
		{"#5[2], K", "declaration CON enumerated from #start[step]"},
		{"#5, K[3]", "declaration CON enumerated from #start; declaration CON enumerated, with a count"},
		{"K = J\n  J = 5", "declaration CON integer value; declaration CON value found by pass 2"},
		{"K = a.SIZE\nOBJ\n  a : \"leaf\"", "declaration CON integer value; declaration CON value found by pass 3; constant object.constant integer"},
		{"K = J\n  J = I\n  I = H\n  H = 5", "declaration CON integer value; declaration CON value found by pass 2; " +
			"declaration CON value found by pass 3; declaration CON value found by pass 4"},
	})
	all = append(all, bank(t, false, whole, [][2]string{
		{"OBJ\n  a : \"leaf\" | SIZE = 5\nPUB main()\n  a.one(1)\n", "declaration OBJ one; declaration OBJ sets an integer constant; " +
			"declaration CON set by the parent"},
		{"OBJ\n  a : \"leaf\" | RATE = 2.5\nPUB main()\n  a.one(1)\n", "declaration OBJ one; declaration OBJ sets a float constant"},
		{"OBJ\n  a[1] : \"leaf\"\nPUB main()\n  a.one(1)\n", "declaration OBJ array"},
		{"OBJ\n  a : \"leaf.spin2\"\nPUB main()\n  a.one(1)\n", "declaration OBJ one; declaration OBJ file name with its extension"},
		{"OBJ\n  a : \"leaf\"\n  b : \"LEAF\"\nPUB main()\n  a.one(1)\n", "declaration OBJ one; declaration OBJ file of a line before"},
		{"OBJ\n  a : \"leaf\"\nPUB main() : r\n  r := a.RATE\n", "constant object.constant float"},
		{"OBJ\n  a : \"leaf\"\nVAR\n  a.pt v\nPUB main()\n  v.x := 1\n", "keyword STRUCT of another object; declaration VAR structure"},

		{"CON\n  struct s(a)\nPUB main()\n", "declaration STRUCT no size"},
		{"CON\n  struct s(byte a, word b, long c)\nPUB main()\n", "declaration STRUCT BYTE; declaration STRUCT WORD; declaration STRUCT LONG"},
		{"CON\n  struct s(a)\n  struct u(s b[2])\nPUB main()\n", "declaration STRUCT no size; declaration STRUCT structure; " +
			"declaration STRUCT with a count"},
		{"CON\n  struct s(a)\n  struct u = s\nPUB main()\n", "declaration STRUCT no size; declaration STRUCT = another"},
		{"CON\n  struct s(byte)\nPUB main()\n", "declaration STRUCT BYTE; declaration STRUCT member with no name"},
		{"CON\n  struct s(a.b[1])\nPUB main()\n", "declaration STRUCT no size; declaration STRUCT bitfield of one bit"},
		{"CON\n  struct s(a.b[3..1].c[4])\nPUB main()\n", "declaration STRUCT no size; declaration STRUCT bitfield of a range; " +
			"declaration STRUCT bitfield of one bit; declaration STRUCT several bitfields of a member"},

		{"VAR\n  byte b\n  alignw\n  word w\nPUB main()\n", "directive ALIGNW VAR, with padding; declaration VAR BYTE; declaration VAR WORD"},
		{"VAR\n  byte b\n  alignl\n  long w\nPUB main()\n", "directive ALIGNL VAR, with padding; declaration VAR BYTE; declaration VAR LONG"},
		{"VAR\n  alignl, v\nPUB main()\n", "declaration VAR no size"},
		{"VAR\n  a, b[4]\nPUB main()\n", "declaration VAR no size; declaration VAR with a count"},
		{"VAR\n  byte a, b\nPUB main()\n", "declaration VAR BYTE; declaration VAR type of the variable before"},
	})...)

	const structure = "CON\n  struct s(a)\n"
	var types [][2]string
	for text, form := range map[string]string{
		"": "no size", "s ": "structure", "^byte ": "^BYTE", "^word ": "^WORD", "^long ": "^LONG", "^s ": "^structure",
	} {
		types = append(types,
			[2]string{"VAR\n  " + text + "v\nPUB main()\n", "declaration VAR " + form},
			[2]string{"PUB main() | " + text + "v\n", "declaration local " + form},
			[2]string{"PUB main()\nPRI p(" + text + "v)\n", "declaration parameter " + form},
			[2]string{"PUB main() : " + text + "v\n", "declaration result " + form})
	}
	for _, size := range symbols.SizeNames {
		types = append(types, [2]string{"PUB main() | " + size + " v\n", "declaration local " + size})
	}
	types = append(types,
		[2]string{"PUB main() | v[4]\n", "declaration local no size; declaration local with a count"},
		[2]string{"PUB main() | byte b, alignw word w\n", "directive ALIGNW local, with padding; declaration local BYTE; declaration local WORD"},
		[2]string{"PUB main() | byte b, alignl long w\n", "directive ALIGNL local, with padding; declaration local BYTE; declaration local LONG"})
	return append(all, bank(t, false, func(s string) string { return structure + s }, types)...)
}

// settingPrograms are the programs of the constants that set the clock and the
// debugger.
func settingPrograms(t *testing.T) []spinBankProgram {
	withCon := func(con string) string { return "CON\n  " + con + "\nPUB main()\n" }
	all := bank(t, false, withCon, [][2]string{
		{"_clkfreq = 100_000_000", "constant _CLKFREQ alone"},
		{"_xtlfreq = 12_000_000, _clkfreq = 100_000_000", "constant _CLKFREQ with _XTLFREQ below 16 MHz"},
		{"_xtlfreq = 16_000_000, _clkfreq = 100_000_000", "constant _CLKFREQ with _XTLFREQ of 16 MHz or more"},
		{"_xinfreq = 16_000_000, _clkfreq = 100_000_000", "constant _CLKFREQ with _XINFREQ"},
		{"_errfreq = 0, _clkfreq = 100_000_000", "constant _CLKFREQ alone; constant _ERRFREQ set"},
		{"_xtlfreq = 15_999_999", "constant _XTLFREQ below 16 MHz"},
		{"_xtlfreq = 16_000_000", "constant _XTLFREQ 16 MHz or more"},
		{"_xinfreq = 16_000_000", "constant _XINFREQ alone"},
		{"_rcfast", "constant _RCFAST set"},
		{"_rcslow", "constant _RCSLOW set"},
		{"other_name = 1", "constant CLKMODE_ no clock set"},
	})
	all = append(all, bank(t, false, whole, [][2]string{
		{"CON\n  _clkfreq = 100_000_000\n  _autoclk = 0\nDAT\n  org\n  nop\n", "constant _CLKFREQ alone; constant _AUTOCLK 0"},
		{"CON\n  _clkfreq = 100_000_000\n  _autoclk = 1\nDAT\n  org\n  nop\n", "constant _CLKFREQ alone; constant _AUTOCLK not 0"},
		// The clock is set before the child's constants are known.
		{"OBJ\n  a : \"leaf\"\nCON\n  _xtlfreq = a.SIZE\nPUB main()\n", "constant CLKMODE_ no clock set"},
	})...)
	rows := [][2]string{{"other_name = 1", "constant CLKMODE_ no clock set, DEBUG"}}
	for _, name := range symbols.DebugSettings {
		rows = append(rows, [2]string{name + " = 1", "constant " + name + " set"})
	}
	return append(all, bank(t, true, withCon, rows)...)
}

// What a program writes and its output does not depend on is no form of it.
func TestFormsWithNoEffect(t *testing.T) {
	for _, tc := range []struct {
		name, src string
		debug     bool
		not       string // the start of the forms the program is not to have
	}{
		{"a constant no code uses", "CON\n  K = 5\nPUB main()\n", false, "declaration CON"},
		{"_AUTOCLK with a method", "CON\n  _clkfreq = 100_000_000\n  _autoclk = 0\nPUB main()\n", false, "constant _AUTOCLK"},
		{"_AUTOCLK with no clock", "CON\n  _autoclk = 0\nDAT\n  org\n  nop\n", false, "constant _AUTOCLK"},
		{"_AUTOCLK in a DEBUG build", "CON\n  _clkfreq = 100_000_000\n  _autoclk = 0\nDAT\n  org\n  nop\n", true, "constant _AUTOCLK"},
		{"a DEBUG setting in a plain build", "CON\n  DEBUG_PIN = 1\nPUB main()\n", false, "constant DEBUG_PIN"},
		{"DEBUG in a plain build", "PUB main(i)\n  debug(udec(i))\n", false, "keyword DEBUG"},
		{"a VAR already aligned", "VAR\n  long a\n  alignl\n  long b\nPUB main()\n", false, "directive"},
		{"a local already aligned", "PUB main() | long b, alignl long w\n", false, "directive"},
		{"a REPEAT 0's block", "PUB main(i)\n  repeat 0\n    return\n", false, "keyword RETURN"},
		{"a REPEAT with a block", "PUB main(i)\n  repeat 1\n    i++\n", false, "keyword REPEAT constant count of 0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			forms, err := spinForms(t, tc.src, tc.debug)
			if err != nil {
				t.Fatal(err)
			}
			for _, line := range formLines(forms) {
				if strings.HasPrefix(line, tc.not) {
					t.Errorf("it has %q", line)
				}
			}
		})
	}
}
