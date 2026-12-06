package preproc_test

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// A document lists the files it kept with #include, nested ones included: the
// object cache needs them, because an include's text is in the includer's own
// key but not in the key of any object above it.
func TestDocumentListsTheFilesItKeptWithInclude(t *testing.T) {
	r := run(t, testkit.Files{
		"top.spin2":   "#include \"outer\"\nPUB main()\n",
		"outer.spin2": "#include \"inner\"\nCON A = 1\n",
		"inner.spin2": "CON B = 2\n",
	}, "top.spin2")
	if r.Err != nil {
		t.Fatal(r.Err)
	}
	want := []string{filepath.Join(r.Dir, "outer.spin2"), filepath.Join(r.Dir, "inner.spin2")}
	if !slices.Equal(r.Doc.Includes, want) {
		t.Errorf("includes %v, want %v", r.Doc.Includes, want)
	}
}

// A file included twice is listed each time, and one in a branch that is not in
// effect is not read and not listed.
func TestIncludesInEffectAreListedAndTheOthersAreNot(t *testing.T) {
	r := run(t, testkit.Files{
		"top.spin2": "#include \"a\"\n#include \"a\"\n#ifdef NOPE\n#include \"missing\"\n#endif\nPUB main()\n",
		"a.spin2":   "CON A = 1\n",
	}, "top.spin2")
	if r.Err != nil {
		t.Fatal(r.Err)
	}
	a := filepath.Join(r.Dir, "a.spin2")
	if want := []string{a, a}; !slices.Equal(r.Doc.Includes, want) {
		t.Errorf("includes %v, want %v", r.Doc.Includes, want)
	}
}

func TestADocumentWithNoIncludesListsNone(t *testing.T) {
	r := runText(t, "PUB main()\n")
	if len(r.Doc.Includes) != 0 {
		t.Errorf("includes %v", r.Doc.Includes)
	}
}
