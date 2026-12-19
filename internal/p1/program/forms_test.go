package program

import (
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/errlist"
	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
)

// formsTree is a top object with two children, one of which names the other.
var formsTree = map[string]string{
	"top.spin": "CON\n  A = B * 2\n  B = 4\n  F = 1.5 / 0.5\nOBJ\n  m : \"mid\"\n  l : \"leaf\"\n" +
		"PUB main | x\n  x := a - f\n  m.go\nDAT\n  org 0\n  mov 0, #1 + 2\n",
	"mid.spin":  "OBJ\n  l : \"leaf\"\nPUB go | x\n  x := x ^ 2\n",
	"leaf.spin": "PUB go | x\n  x := x & 2\nDAT\n  add 0, #1 << 2\n",
}

// formLines are the keys of forms among keys, those of names left out, as their
// lines of text, without the chip.
func formLines(keys []langform.Key) []string {
	var lines []string
	for _, k := range keys {
		if k.Form != "" {
			lines = append(lines, strings.TrimPrefix(k.String(), "p1 "))
		}
	}
	return lines
}

// operatorForms are the forms of the operators among keys, := aside, as "name
// form".
func operatorForms(keys []langform.Key) []string {
	var lines []string
	for _, k := range keys {
		if k.Form != "" && k.Kind == langform.Operator && k.Name != ":=" {
			lines = append(lines, k.Name+" "+k.Form)
		}
	}
	return lines
}

// nameLines are the names among keys, punctuation left out, as "kind name".
func nameLines(keys []langform.Key) []string {
	var lines []string
	for _, k := range keys {
		if k.Form == "" && k.Kind != langform.Separator {
			lines = append(lines, strings.TrimPrefix(k.String(), "p1 "))
		}
	}
	return lines
}

// The names of a program are those its objects use, with the ones the clock of
// its header and its stack were made of: the top object's, not a child's, and
// none in a compile of DAT blocks alone, which makes no header. A line the
// preprocessor leaves out uses none.
func TestNamesOfAProgram(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"top.spin": "CON\n  _clkmode = xtal1 + pll16x\n  _xinfreq = 5_000_000 * rcfast\n  _stack = posx & 7\nDEV\n  precompile \"p\"\n  archive \"a\"\n" +
			"OBJ\n  l[xinput >> 2] : \"leaf\"\nPUB main\n  l.go\n#ifdef NOSUCH\n  waitcnt(0)\n#endif\nDAT\n  org 0\n  fit\n  nop\n  res 1\n",
		"leaf.spin": "CON\n  _clkmode = rcslow\nPUB go\n  reboot\n",
		"freq.spin": "CON\n  _clkmode = xtal1\n  _clkfreq = 5_000_000 * rcfast\nPUB main\n",
	})
	whole := []string{
		"constant PLL16X", "constant POSX", "constant RCFAST", "constant XINPUT", "constant XTAL1", "directive FIT", "directive ORG", "directive RES", "instruction NOP",
		"keyword ARCHIVE", "keyword CON", "keyword DAT", "keyword DEV", "keyword OBJ", "keyword PRECOMPILE", "keyword PUB",
		"method REBOOT", "operator &", "operator *", "operator +", "operator >>",
	}
	for _, tc := range []struct {
		name, top string
		cfg       Config
		want      []string
	}{
		{"whole program", "top.spin", Config{Forms: true}, whole},
		{"a clock given by its frequency", "freq.spin", Config{Forms: true},
			[]string{"constant RCFAST", "constant XTAL1", "keyword CON", "keyword PUB", "operator *"}},
		{"DAT blocks alone", "top.spin", Config{Forms: true, DatOnly: true},
			[]string{"directive FIT", "directive ORG", "directive RES", "instruction NOP"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res, err := compileIn(dir, tc.top, tc.cfg)
			if err != nil {
				t.Fatal(err)
			}
			got := nameLines(res.Forms)
			slices.Sort(got)
			if !slices.Equal(got, tc.want) {
				t.Errorf("got  %q\nwant %q", got, tc.want)
			}
			if extra := langform.Except(res.Forms, symbols.LanguageNames()); len(formLines(extra)) != len(extra) {
				t.Errorf("recorded and on no list: %v", extra)
			}
		})
	}
}

// The forms of a program are those of every object linked in it and of their
// declarations, each once however many parents an object has. Those of a
// compile of DAT blocks alone are the ones in the bytes it makes: the top
// object's DAT blocks.
func TestFormsOfAProgram(t *testing.T) {
	dir := writeFiles(t, formsTree)
	dat := []string{"+ folded integer"}
	for _, tc := range []struct {
		name string
		cfg  Config
		want []string
	}{
		{"whole program", Config{Forms: true}, []string{
			"& run time", "* folded integer", "+ folded integer", "- run time", "/ folded float", "<< folded", "^ run time",
		}},
		{"DAT blocks alone", Config{Forms: true, DatOnly: true}, dat},
		{"objects loaded again", Config{Forms: true, DatOnly: true, ReloadParents: true}, dat},
		{"not asked for", Config{}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res, err := compileIn(dir, "top.spin", tc.cfg)
			if err != nil {
				t.Fatal(err)
			}
			if got := operatorForms(res.Forms); !slices.Equal(got, tc.want) {
				t.Errorf("got %q\nwant %q", got, tc.want)
			}
			if tc.want == nil && res.Forms != nil {
				t.Errorf("got %q, want none", formLines(res.Forms))
			}
		})
	}
}

// A compile that fails makes no program, and has no forms.
func TestFormsOfAFailedProgram(t *testing.T) {
	dir := writeFiles(t, map[string]string{"top.spin": "PUB main | x\n  x := constant(1 + 2)\n  x := nosuch\n"})
	res, err := compileIn(dir, "top.spin", Config{Forms: true, Errors: &errlist.Policy{}})
	if err == nil || res.Forms != nil {
		t.Errorf("forms %v, error %v; want no forms and an error", res.Forms, err)
	}
}

// A compile that records forms is served no object from the cache, whose
// entries hold none, and keeps the objects it compiles there.
func TestFormsAreNotServedFromTheCache(t *testing.T) {
	dir := writeFiles(t, formsTree)
	store := openStore(t)
	for run := range 2 {
		out := compileCached(dir, "top.spin", Config{Forms: true}, store)
		if out.err != nil {
			t.Fatal(out.err)
		}
		if !slices.Contains(formLines(out.res.Forms), "operator & run time") {
			t.Errorf("run %d: the child's forms are missing: %q", run, formLines(out.res.Forms))
		}
	}
	if hits, _ := store.Stats(); hits != 0 {
		t.Errorf("%d hits, want none", hits)
	}
	out := compileCached(dir, "top.spin", Config{}, store)
	if hits, _ := store.Stats(); out.err != nil || hits == 0 {
		t.Errorf("a compile that records no forms: %v, %d hits; want some", out.err, hits)
	}
}
