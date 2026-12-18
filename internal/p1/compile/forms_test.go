package compile

import (
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// formLines are the forms c's object emitted, as their lines of text, without
// the chip. The names it used are not among them.
func formLines(c *compiled) []string {
	var lines []string
	for _, k := range c.o.Image.Forms().Keys() {
		if k.Form != "" {
			lines = append(lines, strings.TrimPrefix(k.String(), "p1 "))
		}
	}
	return lines
}

// A form is recorded when the image holds it: not one a later pass wrote over,
// nor one whose bytes were taken back; and one that wrote no byte of its own is
// recorded when what it folded to was used.
func TestFormsEmitted(t *testing.T) {
	const add = "operator add folded integer"
	for _, tc := range []struct {
		name, src string
		want      []string
	}{
		{"blocks compiled in several passes", "PUB main(y) | x\n  repeat y\n    x := y - 1\n    if x\n      x := y + 2\n",
			[]string{"operator add run time", "operator sub run time"}},
		{"a CASE range, read out of sequence", "PUB main(y) | x\n  case y\n    1..y+2: x := y * 3\n    other: x := y / 2\n",
			[]string{"operator add run time", "operator div run time", "operator mul run time"}},
		{"a unary operator", "PUB main(y) | x\n  x := ||y\n", []string{"operator abs run time"}},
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
			if got := formLines(c); !slices.Equal(got, tc.want) {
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
		if got, want := formLines(c), []string{"operator add run time"}; !slices.Equal(got, want) {
			t.Errorf("%s: got %q, want %q", failing, got, want)
		}
	}
}

// A compile not asked for its forms has none.
func TestFormsNotAskedFor(t *testing.T) {
	c := mustCompileSpin(t, "PUB main | x\n  x := constant(1 + 2)\n", nil)
	if got := formLines(c); got != nil {
		t.Errorf("got %q, want none", got)
	}
}
