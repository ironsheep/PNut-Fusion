package compile

import (
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
)

// compileNames compiles src, an object with a child c that has the method go and
// the constants rate and posx, and returns the names it used, punctuation left
// out. Every one must be on the list of the language's names.
func compileNames(t *testing.T, src string) []string {
	t.Helper()
	c := compileSpinWith(lexText(src), spinConfig{
		forms: true,
		files: func(string) ([]byte, bool) { return []byte{1}, true },
		children: func(syms *symbols.Table) int {
			syms.Add("C", symbols.Obj, 2, 0)
			syms.Add(symbols.ObjectName("GO", 0), symbols.ObjPub, 1, 0)
			syms.Add(symbols.ObjectName("RATE", 0), symbols.ObjCon, 9, 0)
			syms.Add(symbols.ObjectName("POSX", 0), symbols.ObjCon, 9, 0)
			return 1
		},
	})
	if c.err != nil {
		t.Fatalf("%s error: %s\n%s", c.stage, report(c.f, c.err), src)
	}
	all := symbols.LanguageNames()
	var used []string
	for _, k := range c.o.Image.Forms().Keys() {
		if k.Form != "" {
			continue
		}
		if !slices.Contains(all, k) {
			t.Errorf("%v is recorded and is no name of the language", k)
		}
		if k.Kind != langform.Separator {
			used = append(used, strings.TrimPrefix(k.String(), "p1 "))
		}
	}
	return used
}

// A program uses the names its code came from, each as the kind it is where it
// stands, and no other: not one the compile only reads, nor one that names
// something else there.
func TestNamesUsed(t *testing.T) {
	const main = "PUB main(y) | x\n"
	for _, tc := range []struct {
		name, src string
		want      string // the names, a comma between, besides PUB
	}{
		{"an instruction with a condition, a register and effects", main + "DAT\n  org\n  if_z add outa, #1 wz, nr\n",
			"keyword DAT, directive ORG, condition IF_Z, instruction ADD, register OUTA, effect WZ, effect NR"},
		{"an instruction that is also a method", main + "DAT\n  waitcnt 0, #1\n", "keyword DAT, instruction WAITCNT"},
		{"a method that is also an instruction", main + "  waitcnt(y)\n", "method WAITCNT"},
		{"an instruction that is also an operator", main + "DAT\n  and 0, #0 or 0\n",
			"keyword DAT, instruction AND, operator OR"},
		{"an operator that is also an instruction", main + "  x := y and 2\n", "operator AND, operator :="},
		{"a conditional instruction that is also a method", main + "DAT\n  if_c cogid 0\n",
			"keyword DAT, condition IF_C, instruction COGID"},
		{"NOP", main + "DAT\n  nop\n", "keyword DAT, instruction NOP"},
		{"data", main + "DAT\n  byte word 1, posx[2]\n  file \"f\"\n",
			"keyword DAT, keyword BYTE, keyword WORD, constant POSX, keyword FILE"},
		{"a local label", main + "DAT\nl\n:add jmp #:add\n", "keyword DAT, instruction JMP"},
		{"a local label and a constant of one name", "CON\n  n = posx\n" + main + "DAT\nl\n:n jmp #:n\n",
			"keyword CON, keyword DAT, instruction JMP"},
		{"a label's address", main + "DAT\nl long @l\n", "keyword DAT, keyword LONG, operator @"},
		{"DAT that ends with no bytes, before a block", main + "  repeat y\nDAT\n  long 0\n  res 1\n  fit $1F0\n",
			"keyword DAT, keyword LONG, directive RES, directive FIT, keyword REPEAT"},
		{"a leading plus", main + "  x := +y\n  x := y - +y\n  x := constant(+1)\n", "operator :=, operator -, method CONSTANT"},
		{"a leading plus in DAT", main + "DAT\n  long +1\n", "keyword DAT, keyword LONG"},
		{"variables and registers", main + "  x~\n  outa[1..2]~~\n  long[y]++\n  x := spr[1] + result + clkfreq\n",
			"operator ~, register OUTA, operator ~~, keyword LONG, operator ++, operator :=, keyword SPR, operator +, variable RESULT, variable CLKFREQ"},
		{"an assignment by an operator", main + "  x |= 1\n", "operator |"},
		{"a method's header", "PUB main(y) : result | x, z[rcslow]\nPRI p\n", "constant RCSLOW, keyword PRI"},
		{"a method's header before a block", "PUB main(y) | z[rcslow]\n  repeat y\n", "constant RCSLOW, keyword REPEAT"},
		{"a constant that is used", "CON\n  a = b + 1\n  b = posx\n" + main + "  x := a\n",
			"keyword CON, constant POSX, operator +, operator :="},
		{"a leading plus in a constant that is used", "CON\n  a = +posx\n" + main + "  x := a\n",
			"keyword CON, constant POSX, operator :="},
		{"a constant that is not used", "CON\n  a = posx + 1\n" + main, "keyword CON"},
		{"names of an enumeration", "CON\n  #negx, a, b[xtal1], c1\n" + main + "  x := c1\n", "keyword CON, operator :="},
		{"a child's constant and one of its name", "CON\n  rate = xtal1\n" + main + "  x := c#rate + constant(c#rate)\n",
			"keyword CON, operator :=, operator +, method CONSTANT"},
		{"a child's constant in DAT", "CON\n  rate = xtal1\n" + main + "DAT\n  long c#rate, c#posx\n",
			"keyword CON, keyword DAT, keyword LONG"},
		{"a child's method and a constant of its name", "CON\n  go = xtal1\n" + main + "  c.go\n  \\c.go\n",
			"keyword CON, operator \\"},
		{"a string and a comment", main + "  x := string(\"abort\", tab) ' reboot\n  { next }\nCON\n  tab = rcslow\n",
			"keyword CON, constant RCSLOW, operator :=, method STRING"},
		{"a launch, whose number is compiled last", main + "  coginit(y + xtal1, main(posx), @x)\n",
			"method COGINIT, operator +, constant XTAL1, constant POSX, operator @"},
		{"a list", main + "  x := lookdownz(y: 1..posx, negx)\n",
			"method LOOKDOWNZ, operator :=, constant POSX, constant NEGX"},
		{"variables", "VAR\n  byte b[xtal1], c1\n" + main, "keyword VAR, keyword BYTE, constant XTAL1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := compileNames(t, tc.src)
			want := append(strings.Split(tc.want, ", "), "keyword PUB")
			slices.Sort(got)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("got  %q\nwant %q", got, want)
			}
		})
	}
}

// Each word of a flow-control statement is recorded, with the constants of its
// expressions, wherever it is in a program: alone, or in another block.
func TestNamesOfBlocks(t *testing.T) {
	const c1, c2, c3, c4 = "XTAL1", "XTAL2", "XTAL3", "XINPUT"
	for _, tc := range []struct{ src, want string }{
		{"if y + " + c1 + "\n  x := 1\n", "IF " + c1},
		{"ifnot y + " + c1 + "\n  x := 1\nelseif y + " + c2 + "\n  x := 2\nelseifnot y + " + c3 + "\n  x := 3\nelse\n  x := " + c4 + "\n",
			"IFNOT ELSEIF ELSEIFNOT ELSE " + c1 + " " + c2 + " " + c3 + " " + c4},
		{"case y + " + c1 + "\n  " + c2 + ", y + " + c3 + "..9: x := 1\n  other: x := " + c4 + "\n",
			"CASE OTHER " + c1 + " " + c2 + " " + c3 + " " + c4},
		{"case y\n  " + c1 + ":\n", "CASE " + c1},
		{"repeat\n  x := " + c1 + "\n", "REPEAT " + c1},
		{"repeat\n  x := 1\nwhile y + " + c1 + "\n", "REPEAT WHILE " + c1},
		{"repeat\n  x := 1\nuntil y + " + c1 + "\n", "REPEAT UNTIL " + c1},
		{"repeat while y + " + c1 + "\n  x := 1\n", "REPEAT WHILE " + c1},
		{"repeat until y + " + c1 + "\n  x := 1\n", "REPEAT UNTIL " + c1},
		{"repeat y + " + c1 + "\n  next\n", "REPEAT NEXT " + c1},
		{"repeat x from " + c1 + " to y + " + c2 + "\n  quit\n", "REPEAT FROM TO QUIT " + c1 + " " + c2},
		{"repeat x from " + c1 + " to y + " + c2 + " step " + c3 + "\n  return\n", "REPEAT FROM TO STEP RETURN " + c1 + " " + c2 + " " + c3},
	} {
		for _, at := range []struct{ name, open, indent, word string }{
			{"alone", "PUB main(y) | x\n", "  ", ""},
			{"in a block", "PUB main(y) | x\n  repeat y\n    if y\n", "      ", "REPEAT IF"},
			{"in a CASE", "PUB main(y) | x\n  case y\n    1:\n", "      ", "CASE"},
			{"in an OTHER", "PUB main(y) | x\n  case y\n    1:\n    other:\n", "      ", "CASE OTHER"},
		} {
			line := strings.SplitN(tc.src, "\n", 2)[0]
			t.Run(at.name+": "+line, func(t *testing.T) {
				src := at.open + at.indent + strings.ReplaceAll(strings.TrimSuffix(tc.src, "\n"), "\n", "\n"+at.indent) + "\n"
				var got []string
				for _, name := range compileNames(t, src) {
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

// Punctuation is recorded where it stands, as any name is.
func TestSeparatorsUsed(t *testing.T) {
	for _, tc := range []struct{ src, want string }{
		{"PUB main(y) | x[2], z\n  x.byte[1] += lookup(y: 1..2)\nDAT\n  mov 0, #1\n", "# ( ) , . .. : = [ ]"},
		{"PUB main | x\n  case x\n    1:\n", ":"},
	} {
		c := compileSpinWith(lexText(tc.src), spinConfig{forms: true})
		if c.err != nil {
			t.Fatal(report(c.f, c.err))
		}
		var got []string
		for _, k := range c.o.Image.Forms().Keys() {
			if k.Kind == langform.Separator {
				got = append(got, k.Name)
			}
		}
		if want := strings.Fields(tc.want); !slices.Equal(got, want) {
			t.Errorf("got %q, want %q\n%s", got, want, tc.src)
		}
	}
}
