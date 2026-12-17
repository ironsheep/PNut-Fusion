package cli_test

import (
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// docRemovalChips are one top object for each chip: a root that calls nothing,
// a PUB removal drops, and a PUB a keep marker keeps, each with doc comments.
var docRemovalChips = []struct {
	name, source, text string
}{
	{"P2", "top.spin2", "'' The top object.\n\nPUB main()\n'' Runs the program.\n  pinlow(1)\n\n" +
		"PUB dropped() : r\n'' Never called.\n  r := 2\n\n" +
		"PUB marked() : r  '' Spin2_Keep\n'' Kept by its marker.\n  r := 3\n"},
	{"P1", "top.spin", "'' The top object.\n\nPUB main\n'' Runs the program.\n  return 1\n\n" +
		"PUB dropped : r\n'' Never called.\n  r := 2\n\n" +
		"PUB marked : r  '' Spin2_Keep\n'' Kept by its marker.\n  r := 3\n"},
}

// Under -u the --doc document is the program the emit pass compiled: a PUB
// method removal dropped is not listed and states none of its doc comments, and
// one a marker keeps is documented as it is without -u. Without -u the document
// names every method.
func TestDocUnderUnusedDescribesThePrunedProgram(t *testing.T) {
	for _, c := range docRemovalChips {
		t.Run(c.name, func(t *testing.T) {
			dir := testkit.Dir(t, testkit.Files{c.source: c.text})
			doc := strings.TrimSuffix(c.source, c.source[strings.LastIndex(c.source, "."):]) + ".txt"
			if r := testkit.Run(dir, "-q", "--doc", c.source); r.Code != 0 {
				t.Fatalf("exit %d\n%s", r.Code, output(r))
			}
			plain := string(readFile(t, dir, doc))
			for _, want := range []string{"PUB dropped", "Never called.", "PUB main", "Runs the program.", "PUB marked", "Kept by its marker."} {
				if !strings.Contains(plain, want) {
					t.Errorf("the document without -u lacks %q:\n%s", want, plain)
				}
			}
			if r := testkit.Run(dir, "-q", "-u", "--doc", c.source); r.Code != 0 {
				t.Fatalf("-u: exit %d\n%s", r.Code, output(r))
			}
			pruned := string(readFile(t, dir, doc))
			for _, gone := range []string{"dropped", "Never called."} {
				if strings.Contains(pruned, gone) {
					t.Errorf("the -u document still holds %q:\n%s", gone, pruned)
				}
			}
			for _, want := range []string{"PUB main", "Runs the program.", "PUB marked", "Kept by its marker.", "The top object."} {
				if !strings.Contains(pruned, want) {
					t.Errorf("the -u document lacks %q:\n%s", want, pruned)
				}
			}
		})
	}
}

// The OpenSpin command line's -d prints the same top object's document in
// OpenSpin's form: under -u it too leaves out a PUB removal dropped and the doc
// comments under it, keeps the marked PUB and the doc comments of the others,
// and without -u it lists every method. Only the text from the document on is
// judged: the removal report before it names the dropped method.
func TestOpenSpinDocUnderUnused(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"top.spin": docRemovalChips[1].text})
	document := func(args ...string) string {
		t.Helper()
		r := testkit.Run(dir, append(append([]string{"--openspin"}, args...), "-v", "-d", "top.spin")...)
		if r.Code != 0 {
			t.Fatalf("exit %d\n%s", r.Code, output(r))
		}
		_, doc, ok := strings.Cut(r.Stdout, "Object \"top\" Interface:")
		if !ok {
			t.Fatalf("no document in\n%s", r.Stdout)
		}
		return doc
	}
	plain := document()
	for _, want := range []string{"PUB  dropped : r", "Never called.", "PUB  main", "Runs the program.", "PUB  marked : r", "Kept by its marker."} {
		if !strings.Contains(plain, want) {
			t.Errorf("the document without -u lacks %q:\n%s", want, plain)
		}
	}
	pruned := document("-u")
	for _, gone := range []string{"dropped", "Never called."} {
		if strings.Contains(pruned, gone) {
			t.Errorf("the -u document still holds %q:\n%s", gone, pruned)
		}
	}
	for _, want := range []string{"PUB  main", "Runs the program.", "PUB  marked : r", "Kept by its marker."} {
		if !strings.Contains(pruned, want) {
			t.Errorf("the -u document lacks %q:\n%s", want, pruned)
		}
	}
}

// A program removal leaves alone documents what a build without -u does,
// byte for byte, whichever chip built it.
func TestDocUnderUnusedWithNothingRemoved(t *testing.T) {
	for _, c := range []struct{ source, text string }{
		{"top.spin2", "' The top object.\n\nPUB main()\n'' Runs the program.\n  pinlow(1)\n"},
		{"top.spin", "' The top object.\n\nPUB main\n'' Runs the program.\n  return 1\n"},
	} {
		t.Run(c.source, func(t *testing.T) {
			dir := testkit.Dir(t, testkit.Files{c.source: c.text})
			doc := c.source[:strings.LastIndex(c.source, ".")] + ".txt"
			testkit.Run(dir, "-q", "--doc", c.source)
			plain := string(readFile(t, dir, doc))
			testkit.Run(dir, "-q", "-u", "--doc", c.source)
			if got := string(readFile(t, dir, doc)); got != plain {
				t.Errorf("-u document\n%s\nwithout -u\n%s", got, plain)
			}
		})
	}
}
