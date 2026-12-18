package compile

import (
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
)

// names are the keys that are the use of a name, punctuation left out, as lines
// of text.
func names(keys []langform.Key) []string {
	return formLines(slices.DeleteFunc(slices.Clone(keys), func(k langform.Key) bool {
		return k.Form != "" || k.Kind == langform.Separator
	}))
}

// compileNames compiles src, in a build with DEBUG if debug is set, and returns
// the names it used, punctuation left out. Every one must be on the list of the
// language's names.
func compileNames(t *testing.T, src string, debug bool) []string {
	t.Helper()
	s, toks := debugSession(t, src)
	s.opts.Debug, s.opts.Forms = debug, true
	res, err := s.Compile(toks)
	if err != nil {
		t.Fatalf("%v\n%s", err, src)
	}
	for _, k := range langform.Except(res.Forms, symbols.LanguageNames()) {
		if k.Form == "" {
			t.Errorf("%v is recorded and is no name of the language", k)
		}
	}
	return names(res.Forms)
}

// Punctuation is recorded where it stands, as any name is, and not in the text of
// a DEBUG statement.
func TestSeparatorsUsed(t *testing.T) {
	s, toks := debugSession(t, "PUB main() | x[2]\n  x.byte[1] := lookup(x: 1..2)\n  debug(`a = # `udec(x))\nDAT\n  mov 0, #1\n")
	s.opts.Debug, s.opts.Forms = true, true
	res, err := s.Compile(toks)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, k := range res.Forms {
		if k.Kind == langform.Separator {
			got = append(got, k.Name)
		}
	}
	if want := []string{"#", "(", ")", ",", ".", "..", ":", "[", "]", "`"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// A program uses the names its code came from, each as the kind it is where it
// stands, and no other: not one the compile reads and writes nothing for, nor
// one that spells something else there.
func TestNamesUsed(t *testing.T) {
	for _, tc := range []struct {
		name, src string
		debug     bool
		want      string // the names, a comma between
	}{
		{name: "an instruction with a condition, a register and an effect",
			src:  "DAT\n  org\n  if_z add ptra,#1 wc\n",
			want: "instruction ADD, condition IF_Z, effect WC, directive ORG, register PTRA, keyword DAT"},
		{name: "pointer steps and an absolute address of PASM2",
			src:  "DAT\n  org\n  rdlong 1,ptra++\n  rdlong 1,--ptrb\n  jmp #\\0\n",
			want: "instruction JMP, instruction RDLONG, directive ORG, register PTRA, register PTRB, keyword DAT"},
		{name: "an instruction that is also an operator",
			src:  "DAT\n  abs 1,#abs 2\n",
			want: "instruction ABS, operator ABS, keyword DAT"},
		{name: "a method that is also an instruction",
			src:  "PUB main()\n  coginit(1,2,3)\n",
			want: "method COGINIT, keyword PUB"},
		{name: "an instruction that is also a method",
			src:  "DAT\n  coginit 1,#2\n",
			want: "instruction COGINIT, keyword DAT"},
		{name: "a local label and a constant of one name",
			src:  "CON\n  x = P_HIGH_FAST\nDAT\n  org\n.x jmp #.x\n   jmp #:x\n",
			want: "instruction JMP, directive ORG, keyword CON, keyword DAT"},
		{name: "a line that writes nothing",
			src:  "DAT\n  org 1+2\n  fit 4\n",
			want: "operator +, directive FIT, directive ORG, keyword DAT"},
		{name: "data",
			src:  "DAT\n  byte word 1, fvar 2\n",
			want: "keyword BYTE, keyword DAT, keyword FVAR, keyword WORD"},
		{name: "DITTO 0",
			src:  "DAT\n  org\n  add 0,#1\n  ditto 0\n  fit 4\n  mov 0,#pa\n  ditto end\n",
			want: "instruction ADD, directive DITTO, directive ORG, keyword DAT, keyword END"},
		{name: "a choice that DITTO makes both ways",
			src:  "DAT\n  org\n  ditto 2\n  mov 0,#$$ ? P_HIGH_FAST : P_LOW_FAST\n  ditto end\n",
			want: "instruction MOV, operator ?, constant P_HIGH_FAST, constant P_LOW_FAST, directive DITTO, directive ORG, keyword DAT, keyword END"},
		{name: "a string and a comment",
			src:  "PUB main() | x\n  x := string(\"abs\") ' abs\n",
			want: "operator :=, method STRING, keyword PUB"},
		{name: "a leading plus",
			src:  "PUB main(y) | x\n  x := +5\n  x := y - +y\n",
			want: "operator -, operator :=, keyword PUB"},
		{name: "pointers",
			src:  "PUB main(^byte p) | ^long q, x\n  x := p[++] + [--]q\n  x++\n",
			want: "operator +, operator ++, operator :=, keyword BYTE, keyword LONG, keyword PUB"},
		{name: "the size of a member",
			src:  "PUB main() | x\n  x.byte[1]~\n",
			want: "operator ~, keyword BYTE, keyword PUB"},
		{name: "a member and a constant of one name",
			src:  "CON\n  STRUCT pt(x, y)\n  y = P_HIGH_FAST\nVAR\n  pt p\nPUB main()\n  p.y~\n",
			want: "operator ~, keyword CON, keyword PUB, keyword STRUCT, keyword VAR"},
		{name: "a choice made by the compiler",
			src:  "PUB main() | x\n  x := 1 ? P_HIGH_FAST : P_LOW_FAST\n  x := 0 ? P_HIGH_1K5 : P_LOW_1K5\n",
			want: "operator :=, operator ?, constant P_HIGH_FAST, constant P_LOW_1K5, keyword PUB"},
		{name: "a choice made by the program",
			src:  "PUB main(y) | x\n  x := (1 ? 2 : 3) + y ? P_HIGH_FAST : P_LOW_FAST\n",
			want: "operator +, operator :=, operator ?, constant P_HIGH_FAST, constant P_LOW_FAST, keyword PUB"},
		{name: "a constant that is not used",
			src:  "CON\n  A = P_HIGH_FAST\n  B = A | P_LOW_FAST\nPUB main()\n",
			want: "keyword CON, keyword PUB"},
		{name: "a constant that is used",
			src:  "CON\n  B = A | P_LOW_FAST\n  A = P_HIGH_FAST\n  C = 1 ? A : P_HIGH_1K5\nPUB main() | x\n  x := B\n",
			want: "operator :=, operator |, constant P_HIGH_FAST, constant P_LOW_FAST, keyword CON, keyword PUB"},
		{name: "a constant whose value the compiler chose",
			src:  "CON\n  C = 1 ? P_HIGH_FAST : P_HIGH_1K5\nPUB main() | x\n  x := C\n",
			want: "operator :=, operator ?, constant P_HIGH_FAST, keyword CON, keyword PUB"},
		{name: "a block that is never run",
			src:  "PUB main() | x\n  repeat 0\n    x := P_HIGH_FAST\n",
			want: "keyword PUB"},
		{name: "declarations",
			src:  "CON\n  STRUCT pt(x, word y)\nVAR\n  byte a\n  alignl\n  long b[1+2]\nPRI draw(pt p)\nPUB main()\n  draw(1,2)\n",
			want: "operator +, directive ALIGNL, keyword BYTE, keyword CON, keyword LONG, keyword PRI, keyword PUB, keyword STRUCT, keyword VAR, keyword WORD"},
		{name: "an inline block",
			src:  "PUB main() | x\n  x := 1\n  org\n    abs x,#pa\n    getct x wc\n  end\n",
			want: "instruction ABS, instruction GETCT, operator :=, effect WC, directive ORG, register PA, keyword END, keyword PUB"},
		{name: "DEBUG in a build without it",
			src:  "PUB main() | x\n  debug(udec(x))\n  x := 1\nDAT\n  org\n  if_z debug(udec(1))\n",
			want: "operator :=, directive ORG, keyword DAT, keyword PUB"},
		{name: "DEBUG", debug: true,
			src:  "PUB main() | x\n  debug(if(x), udec(abs x), ifnot(x))\n  if x\n    debug()\n",
			want: "operator ABS, keyword DEBUG, keyword IF, keyword PUB, debug-command IF, debug-command IFNOT, debug-command UDEC"},
		{name: "DEBUG text", debug: true,
			src:  "PUB main() | x\n  debug(`abs not `udec(x) repeat `(x) ror `?(x) `if(x) case)\n",
			want: "keyword DEBUG, keyword PUB, debug-command IF, debug-command UDEC"},
		{name: "DEBUG text alone", debug: true,
			src:  "PUB main()\n  debug(`abs not repeat)\n  debug(`abs\n  not repeat)\n",
			want: "keyword DEBUG, keyword PUB"},
		{name: "DEBUG text over two lines", debug: true,
			src:  "PUB main() | x\n  debug(`abs\n  not `udec(x))\n  x := 1\n",
			want: "operator :=, keyword DEBUG, keyword PUB, debug-command UDEC"},
		{name: "DEBUG of PASM2", debug: true,
			src:  "DAT\n  org\n  if_z debug(uhex_long(pa))\n  debug\n",
			want: "instruction DEBUG, condition IF_Z, directive ORG, register PA, keyword DAT, debug-command UHEX_LONG"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := compileNames(t, tc.src, tc.debug)
			want := strings.Split(tc.want, ", ")
			slices.Sort(got)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("got  %q\nwant %q", got, want)
			}
		})
	}
}

// Each word of a flow-control statement is recorded, with the names of its
// expressions, wherever it is in a program: alone, in a block, or after a
// statement of its own line.
func TestNamesOfBlocks(t *testing.T) {
	const c1, c2, c3, c4 = "P_HIGH_FAST", "P_HIGH_1K5", "P_HIGH_15K", "P_HIGH_150K"
	for _, tc := range []struct{ src, want string }{
		{"if y + " + c1 + "\n  x := 1\n", "IF " + c1},
		{"ifnot y + " + c1 + "\n  x := 1\nelseif y + " + c2 + "\n  x := 2\nelseifnot y + " + c3 + "\n  x := 3\nelse\n  x := " + c4 + "\n",
			"IFNOT ELSEIF ELSEIFNOT ELSE " + c1 + " " + c2 + " " + c3 + " " + c4},
		{"case y + " + c1 + "\n  " + c2 + ", y + " + c3 + "..9: x := 1\n  other: x := " + c4 + "\n",
			"CASE OTHER " + c1 + " " + c2 + " " + c3 + " " + c4},
		{"case y\n  " + c1 + ":\n", "CASE " + c1},
		{"case_fast y + " + c1 + "\n  " + c2 + ".." + c2 + "+1: x := 1\n  " + c2 + "+3: x := " + c3 + "\n  other:\n    x := " + c4 + "\n",
			"CASE_FAST OTHER " + c1 + " " + c2 + " " + c3 + " " + c4},
		{"repeat\n  x := " + c1 + "\n", "REPEAT " + c1},
		{"repeat\n  x := 1\nwhile y + " + c1 + "\n", "REPEAT WHILE " + c1},
		{"repeat\n  x := 1\nuntil y + " + c1 + "\n", "REPEAT UNTIL " + c1},
		{"repeat while y + " + c1 + "\n  x := 1\n", "REPEAT WHILE " + c1},
		{"repeat until y + " + c1 + "\n  x := 1\n", "REPEAT UNTIL " + c1},
		{"repeat " + c2 + "\n  x := 1\n", "REPEAT " + c2},
		{"repeat y + " + c1 + "\n  x := 1\n", "REPEAT " + c1},
		{"repeat y + " + c1 + " with x\n  next\n", "REPEAT WITH NEXT " + c1},
		{"repeat x from " + c1 + " to y + " + c2 + "\n  quit\n", "REPEAT FROM TO QUIT " + c1 + " " + c2},
		{"repeat x from " + c1 + " to y + " + c2 + " step " + c3 + "\n  return\n", "REPEAT FROM TO STEP RETURN " + c1 + " " + c2 + " " + c3},
	} {
		for _, at := range []struct{ name, open, indent, word string }{
			{"alone", "PUB main(y) | x\n", "  ", ""},
			{"in a block", "PUB main(y) | x\n  repeat y\n    if y\n", "      ", "REPEAT IF"},
			{"in a CASE", "PUB main(y) | x\n  case y\n    1:\n", "      ", "CASE"},
			{"in a CASE_FAST", "PUB main(y) | x\n  case_fast y\n    1:\n", "      ", "CASE_FAST"},
		} {
			line := strings.SplitN(tc.src, "\n", 2)[0]
			t.Run(at.name+": "+line, func(t *testing.T) {
				src := at.open + at.indent + strings.ReplaceAll(strings.TrimSuffix(tc.src, "\n"), "\n", "\n"+at.indent) + "\n"
				var got []string
				for _, name := range compileNames(t, src, false) {
					kind, word, _ := strings.Cut(name, " ")
					if (kind == "keyword" || kind == "constant") && word != "PUB" {
						got = append(got, word)
					}
				}
				want := strings.Fields(tc.want + " " + at.word)
				slices.Sort(want)
				slices.Sort(got)
				if want = slices.Compact(want); !slices.Equal(got, want) {
					t.Errorf("got  %q\nwant %q\n%s", got, want, src)
				}
			})
		}
	}
}

// A name a later version of the language adds is a name like any other to a
// program of an earlier one, which uses no name of the language by it.
func TestNamesOfALaterVersion(t *testing.T) {
	const src = "PUB main() | lstring\n  lstring := 1\n"
	s := NewSession()
	s.Configure(Options{Forms: true})
	res, err := s.Compile(lexV(t, spin2.MinVersion, src))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := names(res.Forms), []string{"operator :=", "keyword PUB"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
