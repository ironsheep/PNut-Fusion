package compile_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/p2/compile"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// compileCorpusCase compiles the case as a build of it does, in a session of
// its own, and returns the result with the session. A non-nil verify makes the
// compile check each replay of a kept block compile against a real compile.
func compileCorpusCase(c corpusCase, verify *compile.ReplayCheck) (*compile.Result, *compile.Session, error) {
	toks, doc, err := c.lex()
	if err != nil {
		return nil, nil, err
	}
	s := compile.NewSession()
	s.Configure(compile.Options{
		Debug:   slices.Contains(c.args, "-d"),
		Source:  doc,
		Defined: upper(c.option("-D")),

		VerifyReplays: verify,
		DataFile: func(name string) (compile.DataFile, error) {
			for _, dir := range append([]string{c.dir}, c.option("-I")...) {
				path := filepath.Join(dir, name)
				if data, err := os.ReadFile(path); err == nil {
					return compile.DataFile{Path: path, Data: data, Readable: true}, nil
				}
			}
			return compile.DataFile{}, source.ErrNotFound
		},
	})
	res, err := s.Compile(toks)
	return res, s, err
}

// checkObject compiles the case and compares its object file with the
// golden one, returning the first difference.
func checkObject(c corpusCase, verify *compile.ReplayCheck) (*compile.Session, error) {
	res, s, err := compileCorpusCase(c, verify)
	if err != nil {
		return s, err
	}
	want, err := os.ReadFile(c.path(".obj.GOLD"))
	if err != nil {
		return s, err
	}
	got := res.Object()
	if bytes.Equal(got, want) {
		return s, nil
	}
	at := 0
	for at < len(got) && at < len(want) && got[at] == want[at] {
		at++
	}
	return s, fmt.Errorf("object differs from .obj.GOLD at byte %#x (%d bytes, want %d)", at, len(got), len(want))
}

// spinCase is a case of the SPIN suite, built with no options.
func spinCase(base string) corpusCase {
	return corpusCase{suite: "SPIN", dir: filepath.Join(corpusRoot, "SPIN-tests"), base: base}
}

// Deeply nested blocks compile in well under the time a compile without
// kept block compiles would take, which grows as a power of the depth.
// Measured on pnut-ts 1.55.13 with "--log resolver": the 16 nested IFs of
// gen_acc_beyond_pnut_block_stack log 136 "* optimizeBlock(OM_If" lines,
// one per block compiled until stable (16 + 15 + ... + 1), each taking 3
// passes; the 17 nested REPEATs of gen_acc_beyond_pnut_nested_blocks log
// 17, each taking 2.
func TestDeepBlocksCompileQuickly(t *testing.T) {
	for _, tc := range []struct {
		base     string
		compiles int
	}{
		{"gen_acc_beyond_pnut_block_stack", 136},
		{"gen_acc_beyond_pnut_nested_blocks", 17},
	} {
		t.Run(tc.base, func(t *testing.T) {
			type outcome struct {
				s   *compile.Session
				err error
			}
			done := make(chan outcome, 1)
			go func() {
				s, err := checkObject(spinCase(tc.base), nil)
				done <- outcome{s, err}
			}()
			select {
			case r := <-done:
				if r.err != nil {
					t.Fatal(r.err)
				}
				if n := r.s.BlockCompiles(); n != tc.compiles {
					t.Errorf("%d blocks compiled until stable, want %d", n, tc.compiles)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("the compile took more than 5 s")
			}
		})
	}
}

// The kept compiles of blocks are replayed as faithfully in a DEBUG build,
// where a block's compile holds DEBUG bytecode and break sites: every case of
// the corpus built with DEBUG and no child objects compiles with each replay
// checked against a real compile, and gives its golden object file.
func TestReplaysVerifiedWithDebug(t *testing.T) {
	cases := debugCases(t)
	if len(cases) < 30 {
		t.Fatalf("%d DEBUG cases found", len(cases))
	}
	verify := &compile.ReplayCheck{}
	for _, c := range cases {
		t.Run(c.name(), func(t *testing.T) {
			if _, err := checkObject(c, verify); err != nil {
				t.Error(err)
			}
		})
	}
	if verify.Checked() == 0 {
		t.Error("no replay was checked against a real compile")
	}
}

// TestReplaysVerifiedOverTheCorpus compiles every case of the corpus that
// has methods and no child objects, DEBUG or flash, with each replay of a
// kept block compile checked against a real compile, and requires each
// golden object file.
func TestReplaysVerifiedOverTheCorpus(t *testing.T) {
	var spin int
	verify := &compile.ReplayCheck{}
	for _, c := range imageCases(t) {
		if stage, _ := c.imageStage(); stage != 8 {
			continue
		}
		spin++
		t.Run(c.name(), func(t *testing.T) {
			if _, err := checkObject(c, verify); err != nil {
				t.Error(err)
			}
		})
	}
	if spin < 100 {
		t.Fatalf("%d Spin cases found", spin)
	}
	if verify.Checked() == 0 {
		t.Error("no replay was checked against a real compile")
	}
}
