package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p2/compile"
)

// The map explains a build and is not part of it. A map that cannot be made is
// a warning: the build goes on, and a map an earlier build left is removed, so
// that the map beside the new binary always describes it.
//
// A compile record that disagrees with its image is the only thing that stops a
// map, and no program makes one, so the test gives layoutReports a result whose
// record has no top object.

func TestAMapThatCannotBeMadeIsAWarning(t *testing.T) {
	for _, tc := range []struct {
		name         string
		source       string
		staleRemoved bool
	}{
		{"a stale map is removed", "g.spin2", true},
		{"a source is never removed, whatever it is called", "g.map", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			stale := filepath.Join(dir, "g.map")
			if err := os.WriteFile(stale, []byte("a map from an earlier build\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			var stdout, stderr bytes.Buffer
			s := &session{
				report:  &reporter{stdout: &stdout, stderr: &stderr},
				workDir: dir,
				source:  tc.source,
				outputs: outputFiles{mapFile: "g.map"},
			}
			s.opts.Map = true
			if got, tree := s.layoutReports((&compile.Result{}).Layout, "Spin2_v55"); got != nil || tree != nil {
				t.Errorf("a map was made: %q, a tree %q", got, tree)
			}
			const warning = "pnut-fusion: WARNING: memory map not written: Internal error: ObjectLayout: (top): no compiled variant recorded for the top object\r\n"
			if stdout.String() != warning {
				t.Errorf("stdout %q, want %q", stdout.String(), warning)
			}
			if stderr.Len() != 0 {
				t.Errorf("stderr %q", stderr.String())
			}
			_, err := os.Stat(stale)
			if removed := err != nil; removed != tc.staleRemoved {
				t.Errorf("stale map removed: %v, want %v (%v)", removed, tc.staleRemoved, strings.TrimSpace(tc.name))
			}
		})
	}
}

// A tree that cannot be made is a warning too.
func TestATreeThatCannotBeMadeIsAWarning(t *testing.T) {
	var stdout, stderr bytes.Buffer
	s := &session{report: &reporter{stdout: &stdout, stderr: &stderr}}
	s.opts.Tree = true
	if got, tree := s.layoutReports((&compile.Result{}).Layout, "Spin2_v55"); got != nil || tree != nil {
		t.Errorf("a map was made: %q, a tree %q", got, tree)
	}
	const warning = "pnut-fusion: WARNING: object tree not printed: Internal error: ObjectLayout: (top): no compiled variant recorded for the top object\r\n"
	if stdout.String() != warning || stderr.Len() != 0 {
		t.Errorf("stdout %q, stderr %q, want %q", stdout.String(), stderr.String(), warning)
	}
}
