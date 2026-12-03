package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/regress"
	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// TestPreprocessCorpus runs every source of the preprocessor suite as far as
// the preprocessor, with the options the suite gives it, and compares what
// the preprocessor wrote with the golden files: the report (.pre) of each,
// and the messages of the two that warn.
//
// The suite itself goes on to the listing and the binary, so a case is not
// complete there until the compiler is; this holds the part that is
// complete.
func TestPreprocessCorpus(t *testing.T) {
	var suite regress.Suite
	for _, s := range regress.P2Suites {
		if s.Name == "PREPROC" {
			suite = s
		}
	}
	dir := testkit.StageCorpus(t, "p2/PREPROC-tests")
	files, err := filepath.Glob(filepath.Join(dir, "*.spin2"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no sources in %s (%v)", dir, err)
	}
	for _, file := range files {
		stem := strings.TrimSuffix(file, ".spin2")
		base := filepath.Base(stem)
		if !suite.Select(base) {
			continue
		}
		t.Run(base, func(t *testing.T) {
			args := append(suite.Args(base, dir), "--pass", "preprocess", "--", file)
			r := testkit.Run(dir, args...)
			if r.Code != 0 {
				t.Fatalf("exit %d\n%s", r.Code, output(r))
			}
			if err := regress.CompareListing(stem+".pre", stem+".pre.GOLD", []string{"' Run:"}); err != nil {
				t.Errorf(".pre: %v", err)
			}
			if _, err := os.Stat(stem + ".errout.GOLD"); err == nil {
				if err := os.WriteFile(stem+".errout", []byte(r.Stderr), 0o644); err != nil {
					t.Fatal(err)
				}
				if err := regress.CompareException(stem+".errout", stem+".errout.GOLD"); err != nil {
					t.Errorf(".errout: %v", err)
				}
			}
		})
	}
}
