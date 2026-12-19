package program

import (
	"slices"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/errlist"
	"github.com/ironsheep/PNut-Fusion/internal/p1/preproc"
)

// A child that cannot be begun, one that declares an object it is declared
// under, leaves the preprocessor's defines as a child that compiled would: the
// defines of the sibling begun before it are in force for the next sibling,
// whose own error is then found.
func TestAChildThatCannotBeBegunLeavesTheWalkWhereItStood(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"top.spin": "' top\nOBJ\n  a : \"a\"\n  b : \"b\"\nPUB main\n  a.go\n  b.go\n",
		"a.spin":   "' a\n#define LEAK 1\nOBJ\n  t : \"top\"\nPUB go\n",
		"b.spin":   "' b\n#ifdef LEAK\nCON\n  K = 5 *\n#endif\nPUB go\n",
	})
	cfg := Config{Preprocess: preproc.Unified(), Errors: &errlist.Policy{}}
	_, reached, err := compileWatched(dir, "top.spin", cfg)
	if want := []reach{{1, "a.spin"}, {2, "top.spin"}, {1, "b.spin"}}; !slices.Equal(reached, want) {
		t.Errorf("reached %v, want %v", reached, want)
	}
	// The circular declaration is blamed on the file whose OBJ line makes it.
	if got := listFiles(t, err); !slices.Equal(got, []string{"a.spin", "b.spin"}) {
		t.Errorf("errors in %q, want the circular declaration's and b's", got)
	}
}
