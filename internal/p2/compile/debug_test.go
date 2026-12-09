package compile_test

import (
	"encoding/binary"
	"slices"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p2/compile"
)

func withDebug(o *compile.Options) { o.Debug = true }

const debugClock = "CON\n  _clkfreq = 200_000_000\n  _xtlfreq = 20_000_000\n"

// checkSite fails the test unless the site of the object file obj holds its
// record's number.
func checkSite(t *testing.T, obj []byte, s compile.BrkSite) {
	t.Helper()
	switch s.Kind {
	case compile.BrkSpin:
		if s.Offset >= len(obj) || int(obj[s.Offset]) != s.Index {
			t.Errorf("site %+v: the byte there is not the record's number", s)
		}
	case compile.BrkPasm:
		if s.Offset+4 > len(obj) {
			t.Errorf("site %+v: past the object", s)
			return
		}
		l := binary.LittleEndian.Uint32(obj[s.Offset:])
		if int(l>>9&0xFF) != s.Index || l&(1<<18) == 0 {
			t.Errorf("site %+v: the instruction there is $%08X, not a BRK of the record", s, l)
		}
	}
}

// The break sites of an object's children are the object's: each child's
// sites, which are in its own file, are listed at their places in the
// object's, as its distiller leaves the children it keeps. The two copies of
// "mid" are one object once distilled, and so are their copies of "leaf".
func TestBreakSitesOfChildrenAreRelocated(t *testing.T) {
	res := mustCompile(t, files{
		"top.spin2":  debugClock + "OBJ\n  a : \"mid\"\n  b : \"mid\"\nPUB main() | y\n  a.go(1)\n  b.go(2)\n  debug(udec(y))\n",
		"mid.spin2":  "OBJ\n  leaf : \"leaf\"\nPUB go(x)\n  leaf.go(x)\n  debug(udec(x))\n",
		"leaf.spin2": "PUB go(x)\n  debug(uhex(x))\nDAT\n  org\n  debug(udec(cell))\ncell long 0\n",
	}, "top.spin2", withDebug)

	obj := res.Object()
	var spin, pasm int
	indexes := map[int]bool{}
	for _, s := range res.BrkSites {
		checkSite(t, obj, s)
		indexes[s.Index] = true
		if s.Kind == compile.BrkSpin {
			spin++
		} else {
			pasm++
		}
	}
	// The statement of top, of mid, and of leaf, and the instruction of leaf.
	if spin != 3 || pasm != 1 || len(indexes) != 4 {
		t.Errorf("%d method sites, %d instruction sites, %d records; want 3, 1 and 4: %+v", spin, pasm, len(indexes), res.BrkSites)
	}
}

// A program of DAT alone lists the places of its BRK instructions in its
// image. A DEBUG with no list is BRK #0, and has no record to list.
func TestBreakSitesOfAPASMProgram(t *testing.T) {
	res := mustCompile(t, files{
		"p.spin2": debugClock + "DAT\n  org\n  nop\n  debug(uhex_(#$1234), \"ab\")\n  if_z debug\n  debug()\n  debug(`text)\n",
	}, "p.spin2", withDebug)
	if len(res.BrkSites) != 3 {
		t.Fatalf("%d sites, want 3: %+v", len(res.BrkSites), res.BrkSites)
	}
	for _, s := range res.BrkSites {
		checkSite(t, res.Object(), s)
		if s.Kind != compile.BrkPasm {
			t.Errorf("site %+v is not an instruction", s)
		}
	}
}

// A build without DEBUG compiles no DEBUG statement, so lists no site.
func TestNoBreakSitesWithoutDebug(t *testing.T) {
	res := mustCompile(t, files{"p.spin2": debugClock + "PUB main()\n  debug(\"x\")\nDAT\n  org\n  debug(\"y\")\n"}, "p.spin2")
	if len(res.BrkSites) != 0 {
		t.Errorf("sites %+v in a build without DEBUG", res.BrkSites)
	}
	if res.Listing.Debug != nil || len(res.Listing.DebugData) != 0 {
		t.Error("a build without DEBUG lists DEBUG data")
	}
}

// A DEBUG statement in an included file carries the text of that file's line,
// though the including file has a line of the same number. Measured on
// pnut-ts 1.55.13 with -d -l for these two files: the DEBUG data holds the
// text of each statement's own line, "inchelp" and "topvar". Earlier releases
// held the includer's text, "topvar)" and "topvar", for both statements.
func TestDebugTextOfAnIncludedFile(t *testing.T) {
	res := mustCompile(t, files{
		"top.spin2": "CON\n#include \"inc.spin2\"\nPUB main() | topvar\n  debug(udec(topvar))\n",
		"inc.spin2": "CON _clkfreq = 200_000_000\n\nPUB helper() | inchelp\n  debug(udec(inchelp))\n",
	}, "top.spin2", withDebug)
	data := res.Listing.DebugData
	want := []string{"inchelp", "topvar"}
	if got := splitZero(data); !slices.Equal(got, want) {
		t.Errorf("the DEBUG records % X hold the texts %q, want %q", data, got, want)
	}
}

// splitZero returns the runs of printable bytes between the zeros and
// commands of DEBUG data that are words.
func splitZero(data []byte) []string {
	var words []string
	start := -1
	for i, b := range append(slices.Clone(data), 0) {
		switch {
		case b >= 'a' && b <= 'z':
			if start < 0 {
				start = i
			}
		case start >= 0:
			words = append(words, string(data[start:i]))
			start = -1
		}
	}
	return words
}
