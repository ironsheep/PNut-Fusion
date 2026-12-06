package cli_test

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// Behaviours of pnut-ts 1.55.13 that follow from how PNut names a symbol, a
// keyword and a place, pinned by the full text it prints.

// A STRUCT whose name is a label already declared is a second declaration of
// the name, reported at the STRUCT.
//
// Measured on pnut-ts 1.55.13: "top.spin2:8:error:Symbol is already defined
// (m540)".
func TestAStructReusingALabelIsAlreadyDefined(t *testing.T) {
	runAttribution(t, t.TempDir(), attributionCase{src: "top.spin2",
		files: testkit.Files{"top.spin2": "{Spin2_v55}\nCON\n  struct pt(long x, long y)\nPUB main()\nDAT\n  orgh\np long 0\np pt\n"},
		want:  "top.spin2:8:error:Symbol is already defined (m540)"})
}

// A keyword that a later language version added is named with the version
// that enables it, and a name that is no keyword gets the plain message.
//
// Measured on pnut-ts 1.55.13 with {Spin2_v43} and "CON / <word> 5": BYTESWAP,
// LONGCOMP, BOOL_ and SIZEOF each give `"<WORD>" requires {Spin2_v45} or
// later`, and notakeyword gives `Expected "=", "[" ",", or end of line`.
func TestAKeywordOfALaterVersionNamesTheVersionThatEnablesIt(t *testing.T) {
	for _, tc := range []struct{ word, want string }{
		{"byteswap", `"BYTESWAP" requires {Spin2_v45} or later`},
		{"longcomp", `"LONGCOMP" requires {Spin2_v45} or later`},
		{"bool_", `"BOOL_" requires {Spin2_v45} or later`},
		{"sizeof", `"SIZEOF" requires {Spin2_v45} or later`},
		{"notakeyword", `Expected "=", "[" ",", or end of line`},
	} {
		t.Run(tc.word, func(t *testing.T) {
			runAttribution(t, t.TempDir(), attributionCase{src: "top.spin2",
				files: testkit.Files{"top.spin2": "{Spin2_v43}\nCON\n  " + tc.word + " 5\n"},
				want:  "top.spin2:3:error:" + tc.want})
		})
	}
}

// The 256th DEBUG record is reported in the child that holds it, as an
// uncached build reports it, and a cached build that replays that child
// after compiling another does not name the other.
//
// Measured on pnut-ts 1.55.13, with and without --cache (the cache holding
// c2 alone from an earlier build): "c2.spin2:57:error:DEBUG data is too long
// (m153)".
func TestTheDebugRecordLimitNamesTheChildThatHoldsItCachedOrNot(t *testing.T) {
	child := func(tag string, count int) string {
		var b strings.Builder
		b.WriteString("PUB go()\n")
		for i := range count {
			fmt.Fprintf(&b, "  debug(\"%s%03d\")\n", tag, i)
		}
		return b.String()
	}
	dir := testkit.Dir(t, testkit.Files{
		"c1.spin2":    child("a", 200),
		"c2.spin2":    child("b", 100),
		"top.spin2":   "OBJ\n  c1 : \"c1\"\n  c2 : \"c2\"\nPUB main()\n  c1.go()\n  c2.go()\n",
		"only2.spin2": "OBJ\n  c2 : \"c2\"\nPUB main()\n  c2.go()\n",
	})
	const want = "c2.spin2:57:error:DEBUG data is too long (m153)\r\n"
	cacheFlags := []string{"--cache", "--cache-dir", filepath.Join(dir, "cache")}

	cold := testkit.Run(dir, "-q", "-d", "--", "top.spin2")
	if cold.Code != 1 || cold.Stderr != want {
		t.Errorf("uncached: exit %d, stderr %q, want %q", cold.Code, cold.Stderr, want)
	}
	// c2 alone fits, so this build stores it, and the next replays it after c1.
	warmUp := testkit.Run(dir, append([]string{"-q", "-d"}, append(cacheFlags, "--", "only2.spin2")...)...)
	if warmUp.Code != 0 {
		t.Fatalf("storing c2: exit %d\n%s", warmUp.Code, output(warmUp))
	}
	warm := testkit.Run(dir, append([]string{"-q", "-d"}, append(cacheFlags, "--", "top.spin2")...)...)
	if warm.Code != 1 || warm.Stderr != want {
		t.Errorf("cached: exit %d, stderr %q, want %q", warm.Code, warm.Stderr, want)
	}
}
