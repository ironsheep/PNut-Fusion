package cli_test

import (
	"bytes"
	"regexp"
	"slices"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/linetable"
	"github.com/ironsheep/PNut-Fusion/internal/p1/program"
	"github.com/ironsheep/PNut-Fusion/internal/p2/compile"
	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// servedFrom matches the line of a build the object cache served an object.
var servedFrom = regexp.MustCompile(`Object cache: [1-9]\d* hit`)

// A P1 build through the ordinary command line, with the inspection hook set,
// gives the hook the compile's result with its line table, and the image the
// result holds is the .binary written.
func TestP1InspectHookIsGivenTheResultWithItsLines(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"hook.spin": "PUB main\n  return 1\n"})
	var res *program.Result
	calls := 0
	inv := testkit.Invocation{Dir: dir, InspectP1: func(r *program.Result) { res, calls = r, calls+1 }}
	if r := inv.Run("-q", "hook.spin"); r.Code != 0 {
		t.Fatalf("exit %d\n%s", r.Code, r.Stderr)
	}
	if calls != 1 {
		t.Fatalf("the hook was called %d times, want once", calls)
	}
	if res.Lines == nil {
		t.Fatal("the result has no line table")
	}
	if written := readFile(t, dir, "hook.binary"); !bytes.Equal(res.Image, written) {
		t.Errorf("the result's image is % X, the .binary written % X", res.Image, written)
	}
}

// A P2 build that records forms gives them to the inspection hook, and is served
// nothing from the object cache, whose entries hold none. The hook alone keeps
// the cache from serving, so the cache is tried without it, after a build that
// records nothing has shown the cache has something to serve.
func TestFormsAreNotServedFromTheCache(t *testing.T) {
	tree := testkit.StageCache(t, allCacheFixtures(t)...)
	const entry = "optblock_rewind_parent.spin2"
	var forms []langform.Key
	build := func(inv testkit.Invocation) (served bool) {
		inv.Dir = tree.Dir
		r := inv.Run("-q", "-l", "-m", "-O", "--cache", "--cache-dir", tree.CacheDir, "--", entry)
		if r.Code != 0 {
			t.Fatalf("exit %d\n%s", r.Code, r.Stderr)
		}
		return servedFrom.MatchString(r.Stdout)
	}
	build(testkit.Invocation{Forms: true, Inspect: func(r *compile.Result) { forms = r.Forms }})
	if len(forms) == 0 {
		t.Error("the hook was given no forms")
	}
	if !build(testkit.Invocation{}) {
		t.Error("a build that records nothing was served nothing")
	}
	if build(testkit.Invocation{Forms: true}) {
		t.Error("a build that records forms was served an object")
	}
}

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
