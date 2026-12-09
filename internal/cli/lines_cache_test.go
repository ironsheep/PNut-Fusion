package cli_test

import (
	"regexp"
	"slices"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/linetable"
	"github.com/ironsheep/PNut-Fusion/internal/p2/compile"
	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// servedFrom matches the line of a build the object cache served an object.
var servedFrom = regexp.MustCompile(`Object cache: [1-9]\d* hit`)

// A build that records line tables is served nothing from the object cache,
// whose entries hold no table, so every object of it has its lines; it still
// keeps the objects it compiles in the cache, which serves the next build that
// records none.
func TestLineTablesAreNotServedFromTheCache(t *testing.T) {
	tree := testkit.StageCache(t, allCacheFixtures(t)...)
	const entry = "optblock_rewind_parent.spin2"
	var res *compile.Result
	inv := testkit.Invocation{Dir: tree.Dir, Inspect: func(r *compile.Result) { res = r }}
	cached := []string{"-q", "-l", "-m", "-O", "--cache", "--cache-dir", tree.CacheDir, "--", entry}
	for _, run := range [][]string{append([]string{"--cache-clear"}, cached...), cached} {
		r := inv.Run(run...)
		if r.Code != 0 {
			t.Fatalf("%v: exit %d\n%s", run, r.Code, r.Stderr)
		}
		if servedFrom.MatchString(r.Stdout) {
			t.Errorf("%v: a build that records lines was served from the cache:\n%s", run, r.Stdout)
		}
		if res == nil || res.Lines == nil {
			t.Fatalf("%v: no line table", run)
		}
		top := res.Lines.Sources[0].ID
		if !slices.ContainsFunc(res.Lines.Records, func(r linetable.Record) bool {
			return r.Kind == linetable.Source && r.File != top
		}) {
			t.Errorf("%v: no record of the child's lines", run)
		}
	}
	if warm := tree.Build(testkit.Warm, entry); warm.Hits < 1 {
		t.Errorf("a build that records no lines was served nothing the line-recording builds kept: %d hit(s)", warm.Hits)
	}
}
