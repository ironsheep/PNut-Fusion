package program

import (
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/errlist"
	"github.com/ironsheep/PNut-Fusion/internal/langform"
)

// formsTree is a top object with two children, one of which names the other.
var formsTree = map[string]string{
	"top.spin": "CON\n  A = B * 2\n  B = 4\n  F = 1.5 / 0.5\nOBJ\n  m : \"mid\"\n  l : \"leaf\"\n" +
		"PUB main | x\n  x := main - 1\n  m.go\nDAT\n  org 0\n  mov 0, #1 + 2\n",
	"mid.spin":  "OBJ\n  l : \"leaf\"\nPUB go | x\n  x := x ^ 2\n",
	"leaf.spin": "PUB go | x\n  x := x & 2\nDAT\n  add 0, #1 << 2\n",
}

// formLines are keys as their lines of text, without the chip.
func formLines(keys []langform.Key) []string {
	var lines []string
	for _, k := range keys {
		lines = append(lines, strings.TrimPrefix(k.String(), "p1 "))
	}
	return lines
}

// The forms of a program are those of every object linked in it and of their
// declarations, each once however many parents an object has. Those of a
// compile of DAT blocks alone are the ones in the bytes it makes: the top
// object's DAT blocks.
func TestFormsOfAProgram(t *testing.T) {
	dir := writeFiles(t, formsTree)
	dat := []string{"instruction MOV", "operator add folded integer"}
	for _, tc := range []struct {
		name string
		cfg  Config
		want []string
	}{
		{"whole program", Config{Forms: true}, []string{
			"instruction ADD", "instruction MOV", "operator add folded integer", "operator and run time",
			"operator div folded float", "operator mul folded integer", "operator shl folded integer",
			"operator sub run time", "operator xor run time",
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
			if got := formLines(res.Forms); !slices.Equal(got, tc.want) {
				t.Errorf("got %q\nwant %q", got, tc.want)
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
		if !slices.Contains(formLines(out.res.Forms), "operator and run time") {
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
