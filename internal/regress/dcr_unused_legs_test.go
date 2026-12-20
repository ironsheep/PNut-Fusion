package regress

import (
	"bytes"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// The legs of a P1 run (line tables, object trees, archives, the unified command
// line and the object cache) are held to the P1 corpus's goldens, and none of its
// runs is built with -u: the goldens of those are OpenSpin's unused method
// elimination, which PNut-Fusion's -u is not. Each leg keeps a -u class of its
// own instead, made of the dead-code removal cases (testdata/dcr/p1) built with
// -u. A case whose -u build succeeds is taken through every leg, and each leg's
// summary line counts the builds it held.

// dcrUnusedLegs counts the -u builds of the DCR cases that the legs whose
// counters are not in the corpus's own legs held: the object trees, and the unified
// command line, each of which prints its summary line itself.
type dcrUnusedLegs struct {
	trees, unified atomic.Int64
}

// unusedClassProblems names each leg whose -u class held no build, which means
// the dead-code removal cases did not reach it.
func unusedClassProblems(lines *lineLeg, cache *cacheLeg, archives *archiveLeg, legs *dcrUnusedLegs) []string {
	lines.mu.Lock()
	cache.mu.Lock()
	counts := []struct {
		leg string
		n   int64
	}{
		{"line-table", int64(lines.unused)},
		{"object-cache", int64(cache.unused)},
		{"archive", archives.unused.Load()},
		{"object-tree", legs.trees.Load()},
		{"unified", legs.unified.Load()},
	}
	cache.mu.Unlock()
	lines.mu.Unlock()
	var problems []string
	for _, c := range counts {
		if c.n == 0 {
			problems = append(problems, fmt.Sprintf("the %s leg held no -u build of the DCR cases: its -u class is empty", c.leg))
		}
	}
	return problems
}

// dcrUnusedBuilds returns the cases of the P1 area whose -u build succeeds, the
// ones the legs take.
func dcrUnusedBuilds(t *testing.T) []dcrCase {
	t.Helper()
	cases, err := dcrP1Area.load()
	if err != nil {
		t.Fatal(err)
	}
	var builds []dcrCase
	for _, c := range cases {
		if !strings.HasPrefix(c.Name, dcrErrPrefix) {
			builds = append(builds, c)
		}
	}
	return builds
}

// runDCRUnusedLegs takes every DCR case whose -u build succeeds through the legs'
// -u classes, each as a subtest of its own. runner is PNut-Fusion's compiler on
// the OpenSpin command line, as the corpus's runs are sent, and unified its
// compiler on the unified one. cases are the cases to take, and legs the counters
// that are not the corpus's own.
func runDCRUnusedLegs(t *testing.T, runner, unified Runner, cases []dcrCase, own *ownLegs, archives *archiveLeg, legs *dcrUnusedLegs) {
	t.Helper()
	t.Run("DCR-unused", func(t *testing.T) {
		for _, c := range cases {
			t.Run(c.Name, func(t *testing.T) {
				t.Parallel()
				c.checkUnusedLegs(t, runner, unified, own, archives, legs)
			})
		}
	})
}

// checkUnusedLegs builds the case with -u through each leg and fails t for each
// difference: the image each makes must be the image the case's -u build makes,
// which its gold, or its expected file, holds.
func (c dcrCase) checkUnusedLegs(t *testing.T, runner, unified Runner, own *ownLegs, archives *archiveLeg, legs *dcrUnusedLegs) {
	t.Helper()
	want, err := os.ReadFile(c.imageExpected())
	if err != nil {
		t.Fatal(err)
	}
	c.checkLineTable(t, runner, want, own.lines)
	c.checkObjectTree(t, unified, legs)
	c.checkArchive(t, unified, archives)
	c.checkCommandLines(t, runner, unified, want, legs)
	c.checkNoCache(t, unified, want, own.cache)
}

// built compiles the case with -u in a staging folder of its own, on runner, with
// the words extra, and returns the folder its outputs are written to (the image's,
// which -o names), the image it wrote and what the compile said.
func (c dcrCase) built(t *testing.T, runner Runner, extra ...string) (outDir string, image []byte, r Result) {
	t.Helper()
	p := c.stage(t)
	outDir = t.TempDir()
	out := filepath.Join(outDir, "unused.img")
	r = runner.Run(p.dir, p.args(out, append([]string{"-q", "-u"}, extra...)...))
	if r.ExitCode != 0 {
		t.Errorf("%s: the -u build with %q fails\n%s", c.name(), extra, resultText(r))
		return outDir, nil, r
	}
	image, err := os.ReadFile(out)
	if err != nil {
		t.Errorf("%s: the -u build with %q writes no image: %v", c.name(), extra, err)
	}
	return outDir, image, r
}

// checkLineTable holds the line table and the annotated listing of the case's -u
// build to its image, as the line-table leg does a run of the corpus: the table
// of the in-process compile must account for the image, and the binary's image
// must be the in-process compile's.
func (c dcrCase) checkLineTable(t *testing.T, runner Runner, want []byte, leg *lineLeg) {
	t.Helper()
	defer leg.spend(time.Now())
	_, ours, r := c.built(t, InProcess{})
	if r.BuiltP1 == nil {
		t.Errorf("%s: line table: the -u build was not seen (exit %d)", c.name(), r.ExitCode)
		return
	}
	if !bytes.Equal(ours, want) {
		t.Errorf("%s: line table: the in-process -u build makes %d bytes and the case holds %d, which differ at %s", c.name(), len(ours), len(want), firstDifference(want, ours))
	}
	if _, inProcess := runner.(InProcess); !inProcess {
		if _, theirs, _ := c.built(t, runner); !bytes.Equal(theirs, ours) {
			t.Errorf("%s: line table: the binary's -u image is not the in-process compile's", c.name())
		}
	}
	if err := checkP1LineTable(r.BuiltP1); err != nil {
		t.Errorf("%s: line table of the -u build does not account for the image:\n%v", c.name(), err)
	}
	if err := checkP1Annotated(r.BuiltP1); err != nil {
		t.Errorf("%s: annotated listing of the -u build does not account for the image:\n%v", c.name(), err)
	}
	leg.countUnused()
}

// checkObjectTree holds the tree a -u build prints with --tree to the OBJECT TREE
// section of the map it writes with -m.
func (c dcrCase) checkObjectTree(t *testing.T, runner Runner, legs *dcrUnusedLegs) {
	t.Helper()
	outDir, _, r := c.built(t, runner, "-m", "--tree")
	if r.ExitCode != 0 {
		return
	}
	top := path.Base(c.run.Top)
	mapText, err := os.ReadFile(filepath.Join(outDir, strings.TrimSuffix(top, path.Ext(top))+".map"))
	if err != nil {
		t.Errorf("%s: object tree: the -u build with -m wrote no map: %v", c.name(), err)
		return
	}
	for _, problem := range treeProblems(r.Stdout, mapText) {
		t.Errorf("%s: object tree of the -u build: %s", c.name(), problem)
	}
	legs.trees.Add(1)
}

// checkArchive rebuilds the case's -u build from the files of its --archive zip,
// as the archive leg does a program of the corpus.
func (c dcrCase) checkArchive(t *testing.T, runner Runner, leg *archiveLeg) {
	t.Helper()
	if !isOwn(runner) {
		return
	}
	archiveProgram{
		name: c.Name, stage: []string{"dcr/p1/" + c.Name}, source: c.run.Top,
		flags: []string{"-u"}, include: c.includes(), image: ".binary",
	}.check(t, runner)
	leg.unused.Add(1)
}

// checkCommandLines builds the case with -u on the OpenSpin command line and on
// the unified one, and holds both images to the case's.
func (c dcrCase) checkCommandLines(t *testing.T, runner, unified Runner, want []byte, legs *dcrUnusedLegs) {
	t.Helper()
	_, onUnified, _ := c.built(t, unified)
	if !bytes.Equal(onUnified, want) {
		t.Errorf("%s: unified command line: the -u image of %d bytes is not the case's of %d, which differ at %s", c.name(), len(onUnified), len(want), firstDifference(want, onUnified))
	}
	args, err := p1Argv(runner, c.run)
	if err != nil {
		t.Fatal(err)
	}
	p := c.stage(t)
	if r := runner.Run(p.dir, args); r.ExitCode != 0 {
		t.Errorf("%s: OpenSpin command line: the -u build %q fails\n%s", c.name(), args, resultText(r))
		return
	}
	top := c.run.Top
	onOpenSpin, err := os.ReadFile(filepath.Join(p.dir, strings.TrimSuffix(top, path.Ext(top))+".binary"))
	if err != nil {
		t.Errorf("%s: OpenSpin command line: the -u build %q writes no image: %v", c.name(), args, err)
		return
	}
	if !bytes.Equal(onOpenSpin, onUnified) {
		t.Errorf("%s: OpenSpin command line: the -u image of %d bytes is not the unified one of %d, which differ at %s", c.name(), len(onOpenSpin), len(onUnified), firstDifference(onUnified, onOpenSpin))
	}
	legs.unified.Add(1)
}

// checkNoCache builds the case twice with -u and -C, into a cache folder that
// starts empty: each build must make the case's image, and a -u build neither
// reads the cache nor writes it, so the folder must stay empty.
func (c dcrCase) checkNoCache(t *testing.T, runner Runner, want []byte, leg *cacheLeg) {
	t.Helper()
	defer leg.spend(time.Now())
	store := t.TempDir()
	p := c.stage(t)
	for pass := 1; pass <= 2; pass++ {
		out := filepath.Join(t.TempDir(), "cached.img")
		r := runner.Run(p.dir, p.args(out, "-q", "-u", "-C", "--cache-dir", store))
		if r.ExitCode != 0 {
			t.Errorf("%s: object cache, compile %d: the -u build fails\n%s", c.name(), pass, resultText(r))
			return
		}
		if image, err := os.ReadFile(out); err != nil || !bytes.Equal(image, want) {
			t.Errorf("%s: object cache, compile %d: the -u build does not make the case's image (%d bytes of %d: %v)", c.name(), pass, len(image), len(want), err)
		}
	}
	if state := storeState(store); len(state) > 0 {
		t.Errorf("%s: object cache: a -u build neither reads the cache nor writes it, and the folder holds %v", c.name(), fmt.Sprint(len(state))+" files")
	}
	leg.countUnused()
}
