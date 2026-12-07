package regress

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/regress/p1run"
	"github.com/ironsheep/PNut-Fusion/internal/regress/spinc"
)

// TestSpincBaselineNamesLegsOfTheCorpus requires every line of the committed
// baseline to name a leg that TestP1Spinc judges in the committed corpus: the
// top is a case's top, the leg is one of its default or unused compiles, and
// it has a golden. A line that names a leg that was renamed, removed or never
// existed could not be reported by the run.
func TestSpincBaselineNamesLegsOfTheCorpus(t *testing.T) {
	root := filepath.Join(repoRoot, filepath.FromSlash(TargetP1.Root))
	file := filepath.Join(root, spincBaselineName)
	f, err := os.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	baseline, err := spinc.ParseBaseline(file, f)
	_ = f.Close()
	if err != nil {
		t.Fatal(err)
	}
	if len(baseline) == 0 {
		t.Fatalf("%s has no line", file)
	}
	type leg struct{ top, label string }
	judged := map[leg]bool{}
	for _, suite := range P1Suites {
		area := filepath.Join(root, suite.Dir)
		m, err := p1corpus.Load(area)
		if err != nil {
			t.Fatal(err)
		}
		legs, _, _ := p1Legs(area, m, suite.Kind, p1SpincOutcome)
		for _, l := range legs {
			judged[leg{p1run.SpincTop(suite.Dir, l.c.Name, l.run), p1run.SpincLeg(l.run)}] = true
		}
	}
	for _, e := range baseline {
		if !judged[leg{e.Case, e.Leg}] {
			t.Errorf("%s [%s] (%s) is not a leg of the corpus that the spinc run judges", e.Case, e.Leg, e.Class)
		}
	}
	t.Logf("%d baseline lines over %d judged legs", len(baseline), len(judged))
}
