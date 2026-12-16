package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1/preproc"
	"github.com/ironsheep/PNut-Fusion/internal/source"
	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// TestP1IntermediateIsThePreprocessorsOutput checks that -i on a P1 compile
// writes, for every case of the P1 preprocessor suite, the text the
// preprocessor itself makes of the case's top.spin as a compile runs it, as a
// source file (preproc.Result.Source). A case whose preprocess ends in an
// error writes none, as a P2 run writes none.
func TestP1IntermediateIsThePreprocessorsOutput(t *testing.T) {
	area := testkit.StageCorpus(t, "p1/PREPROC-tests")
	cases, err := filepath.Glob(filepath.Join(area, "*", "top.spin"))
	if err != nil || len(cases) == 0 {
		t.Fatalf("no cases in %s (%v)", area, err)
	}
	for _, top := range cases {
		dir := filepath.Dir(top)
		t.Run(filepath.Base(dir), func(t *testing.T) {
			data, err := os.ReadFile(top)
			if err != nil {
				t.Fatal(err)
			}
			res, perr := preproc.Run("top.spin", data, preproc.State{Defs: preproc.Defs{}.WithBuiltins()},
				preproc.Env{Files: source.Tree{Root: dir}, Options: preproc.Unified()})
			testkit.Run(dir, "-q", "-i", "top.spin")
			got, rerr := os.ReadFile(filepath.Join(dir, "top__pre.spin"))
			if perr != nil || res.Stop {
				if rerr == nil {
					t.Errorf("top__pre.spin written for a source whose preprocess ends in an error")
				}
				return
			}
			if rerr != nil {
				t.Fatal(rerr)
			}
			if want := res.Source(); !bytes.Equal(got, want) {
				t.Errorf("top__pre.spin\n got %q\nwant %q", got, want)
			}
		})
	}
}

// TestP1IntermediateCompilesToTheSameImage checks that the file -i writes for
// a source with an #include, #define directives and a conditional, compiled
// on its own, gives the image of the source, and that an object the source
// names gets its own file.
func TestP1IntermediateCompilesToTheSameImage(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"top.spin": "CON\n#define LIMIT 7\n  _clkmode = xtal1 + pll16x\n  _xinfreq = 5_000_000\n" +
			"OBJ\n  kid : \"kid\"\n" +
			"#ifdef LIMIT\nPUB main\n  return LIMIT + kid.get\n#else\nPUB main\n  return 0\n#endif\n" +
			"#include \"extra.spin\"\n",
		"extra.spin": "PUB extra\n  return LIMIT\n",
		"kid.spin":   "#define K 3\nPUB get\n  return K\n",
	})
	if r := testkit.Run(dir, "-q", "-i", "top.spin"); r.Code != 0 || r.Stderr != "" {
		t.Fatalf("-i: exit %d, stderr %q", r.Code, r.Stderr)
	}
	for _, name := range []string{"top__pre.spin", "kid__pre.spin"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "extra__pre.spin")); err == nil {
		t.Error("extra__pre.spin written for an #include: its text is in top__pre.spin")
	}
	// The text of the included file joins the source with no byte order mark of
	// its own: the written file has one, at its start.
	written, err := os.ReadFile(filepath.Join(dir, "top__pre.spin"))
	if err != nil {
		t.Fatal(err)
	}
	if bom := []byte("\xEF\xBB\xBF"); !bytes.HasPrefix(written, bom) || bytes.Count(written, bom) != 1 {
		t.Errorf("top__pre.spin has %d byte order marks, and must have one, at its start: %q", bytes.Count(written, bom), written)
	}
	original, err := os.ReadFile(filepath.Join(dir, "top.binary"))
	if err != nil {
		t.Fatal(err)
	}
	// The written file stands alone: the included file is not there to read.
	if err := os.Remove(filepath.Join(dir, "extra.spin")); err != nil {
		t.Fatal(err)
	}
	if r := testkit.Run(dir, "-q", "top__pre.spin"); r.Code != 0 || r.Stderr != "" {
		t.Fatalf("compile of top__pre.spin: exit %d, stderr %q", r.Code, r.Stderr)
	}
	preprocessed, err := os.ReadFile(filepath.Join(dir, "top__pre.binary"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(original, preprocessed) {
		t.Errorf("image of top__pre.spin is %d bytes, not the %d bytes of the source's, or differs", len(preprocessed), len(original))
	}
}

// TestP1IntermediateWriteFailure checks that a file -i cannot write is
// reported as P2 reports the preprocessed source of its top file: an "ERROR-"
// line in Node's wording, and exit code 1.
func TestP1IntermediateWriteFailure(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"top.spin":              "PUB main\n  return 1\n",
		"top__pre.spin/keep.me": "",
	})
	r := testkit.Run(dir, "-q", "-i", "top.spin")
	want := "pnuts: ERROR- EISDIR: illegal operation on a directory, open 'top__pre.spin'\r\n"
	if r.Code != 1 || r.Stderr != want {
		t.Errorf("exit %d, stderr %q, want exit 1, stderr %q", r.Code, r.Stderr, want)
	}
}
