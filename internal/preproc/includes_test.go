package preproc_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/preproc"
	"github.com/ironsheep/PNut-Fusion/internal/source"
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
	// Includes are listed with links followed; the temporary folder may itself
	// be reached through one (macOS).
	dir := source.RealPath(r.Dir)
	want := []string{filepath.Join(dir, "outer.spin2"), filepath.Join(dir, "inner.spin2")}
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
	a := filepath.Join(source.RealPath(r.Dir), "a.spin2")
	if want := []string{a, a}; !slices.Equal(r.Doc.Includes, want) {
		t.Errorf("includes %v, want %v", r.Doc.Includes, want)
	}
}

// A file reached through a symbolic link is listed as the file it links to.
func TestAnIncludeReachedThroughALinkIsListedAsItsTarget(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"top.spin2":  "#include \"alias\"\nPUB main()\n",
		"real.spin2": "CON R = 1\n",
	})
	if err := os.Symlink("real.spin2", filepath.Join(dir, "alias.spin2")); err != nil {
		t.Skipf("no symbolic links here: %v", err)
	}
	tree := source.Tree{Root: dir}
	lines, err := tree.Load("top.spin2")
	if err != nil {
		t.Fatal(err)
	}
	res := preproc.Run(lines, preproc.Env{File: "top.spin2", Tree: tree, Registry: &source.Registry{}, Version: "1.2.3"})
	if res.Err != nil {
		t.Fatal(res.Err)
	}
	target, err := filepath.EvalSymlinks(filepath.Join(dir, "real.spin2"))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{target}; !slices.Equal(res.Doc.Includes, want) {
		t.Errorf("includes %v, want %v", res.Doc.Includes, want)
	}
}

func TestADocumentWithNoIncludesListsNone(t *testing.T) {
	r := runText(t, "PUB main()\n")
	if len(r.Doc.Includes) != 0 {
		t.Errorf("includes %v", r.Doc.Includes)
	}
}
