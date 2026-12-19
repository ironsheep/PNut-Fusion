package compile

import (
	"slices"
	"strconv"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// operatorForms are the forms of the operators c's object emitted, := aside, as
// "name form".
func operatorForms(c *compiled) []string {
	var lines []string
	for _, k := range c.o.Image.Forms().Keys() {
		if k.Form != "" && k.Kind == langform.Operator && k.Name != ":=" {
			lines = append(lines, k.Name+" "+k.Form)
		}
	}
	return lines
}

// A form is recorded when the image holds it: not one a later pass wrote over,
// nor one whose bytes were taken back; and one that wrote no byte of its own is
// recorded when what it folded to was used.
func TestFormsEmitted(t *testing.T) {
	const add = "+ folded integer"
	for _, tc := range []struct {
		name, src string
		want      []string
	}{
		{"blocks compiled in several passes", "PUB main(y) | x\n  repeat y\n    x := y - 1\n    if x\n      x := y + 2\n",
			[]string{"+ run time", "- run time"}},
		{"a CASE range, read out of sequence", "PUB main(y) | x\n  case y\n    1..y+2: x := y * 3\n    other: x := y / 2\n",
			[]string{"* run time", "+ run time", "/ run time"}},
		{"a unary operator", "PUB main(y) | x\n  x := ||y\n", []string{"|| run time"}},
		{"CONSTANT()", "PUB main(y) | x\n  x := constant(1 + 2)\n", []string{add}},
		{"CONSTANT() in a loop", "PUB main(y) | x\n  repeat\n    x := constant(1 + 2)\n", []string{add}},
		{"STRING()", "PUB main(y)\n  y := string(\"a\", 1 + 2)\n", []string{add}},
		{"a DAT count", "PUB main\nDAT\n  long 1[2+1]\n", []string{add}},
		{"a DAT name defined after its use", "PUB main\nDAT\n  org 0\n  mov a, #b + 1\na long 0\nb long 0\n",
			[]string{add}},
		{"a FIT before a method that starts with a block", "PUB main(y)\n  repeat y\nDAT\n  long 0\n  fit 1 + 2\n", []string{add}},
		{"a local's count before a block", "PUB main(y) | x[2+1]\n  repeat y\n", []string{add}},
		{"a local's count", "PUB main | x[2+1]\n", []string{add}},
		{"a VAR count", "VAR\n  long v[2+1]\nPUB main\n", []string{add}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := compileSpinWith(lexText(tc.src), spinConfig{forms: true})
			if c.err != nil {
				t.Fatalf("%s error: %s", c.stage, report(c.f, c.err))
			}
			if got := operatorForms(c); !slices.Equal(got, tc.want) {
				t.Errorf("got %q\nwant %q", got, tc.want)
			}
		})
	}
}

// A statement passed over after an error leaves no form: the object has those
// of the source with the statement blank. The second statement fails before it
// writes a byte.
func TestFormsOfAFailedStatement(t *testing.T) {
	for _, failing := range []string{"x := y * constant(3 - 1) / nosuch", "x := string(3 - 1, nosuch)"} {
		src := "PUB main(y) | x\n  x := y + 1\n  " + failing + "\n"
		failed := 0
		c := compileSpinWith(lexText(src), spinConfig{forms: true, report: func(*token.Error) bool { failed++; return true }})
		if c.err != nil || failed != 1 {
			t.Fatalf("%s: %v, %d errors reported; want one and no end of the compile", failing, c.err, failed)
		}
		if got, want := operatorForms(c), []string{"+ run time"}; !slices.Equal(got, want) {
			t.Errorf("%s: got %q, want %q", failing, got, want)
		}
	}
}

// The constants on the list are those beside which another bytecode pushes the
// constant, powers of two and their like aside, whose bytecode pushes them
// wherever they are.
func TestConstantLimits(t *testing.T) {
	mask := func(form string) bool { return slices.Contains(maskForms[:], form) }
	var got []int32
	for _, step := range []int32{1, -1} {
		last, lastForm := int32(0), symbols.ConstantInCode
		for v := step; v > -1<<17 && v < 1<<24+16; v += step {
			if v == 1<<17 {
				v = 1<<24 - 16 // three bytes push every constant between
			}
			_, form := constantCode(v)
			if mask(form) {
				continue
			}
			if form != lastForm {
				got = append(got, last, v)
			}
			last, lastForm = v, form
		}
	}
	var want []int32
	for _, k := range symbols.LanguageForms() {
		if k.Name == symbols.ConstantEdge {
			v, err := strconv.Atoi(k.Form)
			if err != nil {
				t.Fatal(err)
			}
			want = append(want, int32(v))
		}
	}
	slices.Sort(want)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("limits %v, on the list %v", got, want)
	}
}

// A compile not asked for its forms has none.
func TestFormsNotAskedFor(t *testing.T) {
	c := mustCompileSpin(t, "PUB main | x\n  x := constant(1 + 2)\n", nil)
	if got := c.o.Image.Forms().Keys(); got != nil {
		t.Errorf("got %v, want none", got)
	}
}
