package regress

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/cli/openspinargs"
	"github.com/ironsheep/PNut-Fusion/internal/regress/p1run"
)

// The cache leg holds the object cache to what it is for: a build that fills
// the cache, and a build that is served from it, each make what the build with
// no cache makes, and the second adds nothing to the cache the first filled.
// Every run PNut-Fusion's compiler is sent is compiled twice more, with -C and
// a --cache-dir of its own that starts empty, and each compile is judged
// against the run's goldens as the run itself was, less the line that says how
// the build used the cache. What each compile does to the store is judged by
// how the run uses the cache (cacheUse): a run that reads the cache leaves what
// the first compile stored as it was, a run that only writes keeps what it
// stores, and a run that neither reads nor writes leaves the store empty.
//
// The leg is run by PNut-Fusion's compiler only: the reference compilers have
// no cache.

// cacheUse is how a run uses the object cache, decided by the compiler's own
// rule (openspinargs.Config.CacheUse) over the run's command line.
type cacheUse = openspinargs.CacheUse

const (
	cacheServes        = openspinargs.CacheServes
	cacheWritesThrough = openspinargs.CacheWritesThrough
	cacheNeither       = openspinargs.CacheUnused
)

// cacheUseOf is the use of the cache by the compile of args, a command line
// that begins with --openspin, as the compiler parses it. A command line the
// compiler rejects compiles nothing, and is taken as served: it fills nothing,
// so the leg asserts nothing of it.
func cacheUseOf(args []string) cacheUse {
	cfg, err := openspinargs.Parse(slices.DeleteFunc(slices.Clone(args), func(a string) bool { return a == "--openspin" }))
	if err != nil {
		return cacheServes
	}
	return cfg.CacheUse()
}

// cacheClass is what the leg counted of the runs of one use: the runs, those
// whose first compile left files in the store, and those whose second compile
// then changed the store, by adding, rewriting or removing a file.
type cacheClass struct{ runs, filled, changed int }

// cacheLeg is what the cache leg saw, by use of the cache, the runs it could
// not give the options, and how long the compiles took.
type cacheLeg struct {
	mu      sync.Mutex
	classes [cacheNeither + 1]cacheClass
	noInput int
	spent   time.Duration
	// unused counts the -u builds of the dead-code removal cases that left the
	// cache folder empty.
	unused int
}

// countUnused counts a -u build of a removal case, taken through the leg, whose
// cache folder stayed empty.
func (l *cacheLeg) countUnused() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.unused++
}

// spend adds the time since start to the leg's.
func (l *cacheLeg) spend(start time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.spent += time.Since(start)
}

func (l *cacheLeg) count(use cacheUse, filled, changed bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	c := &l.classes[use]
	c.runs++
	if filled {
		c.filled++
	}
	if changed {
		c.changed++
	}
}

func (l *cacheLeg) skip() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.noInput++
}

// report is the leg's summary. It is empty when the leg did not run. For each
// use of the cache it counts the runs and what the first and second compiles
// did to the store. A compile says whether it read the cache only under -v,
// which never reads, so serving is shown by the store the second compile leaves
// as the first left it.
func (l *cacheLeg) report(target string) string {
	l.mu.Lock()
	defer l.mu.Unlock()
	serves, through, neither := l.classes[cacheServes], l.classes[cacheWritesThrough], l.classes[cacheNeither]
	if serves.runs+through.runs+neither.runs+l.noInput+l.unused == 0 {
		return ""
	}
	return fmt.Sprintf("%s object cache: each run compiled twice with -C and a cache folder of its own, each compile judged against the goldens; "+
		"served: %d runs read the cache, %d of them filled it with the first compile and the second left it unchanged in %d; "+
		"written through: %d runs under -v, -s or -d, %d of them filled it and the second changed it in %d; "+
		"untouched: %d runs under -c, %d of them left it empty after both compiles; "+
		"untouched under -u: %d DCR cases built twice, each leaving it empty; "+
		"%d runs have no word to put the options before and were not run; %s\n",
		target,
		serves.runs, serves.filled, serves.filled-serves.changed,
		through.runs, through.filled, through.changed,
		neither.runs, neither.runs-neither.filled-neither.changed,
		l.unused,
		l.noInput, workSeconds(l.spent))
}

// cacheLinePrefixes begin the line that says how a build used the cache: the
// unified command line's, under either name the program is started as, and
// OpenSpin's, which prints it under -v only.
var cacheLinePrefixes = [][]byte{[]byte("pnuts: Object cache:"), []byte("pnut-fusion: Object cache:"), []byte("Object cache:")}

// withoutCacheLine returns out less the lines that say how the build used the
// cache.
func withoutCacheLine(out []byte) []byte {
	var kept []byte
	for line := range bytes.Lines(out) {
		if !slices.ContainsFunc(cacheLinePrefixes, func(p []byte) bool { return bytes.HasPrefix(line, p) }) {
			kept = append(kept, line...)
		}
	}
	return kept
}

// withCacheOptions returns args with -C and --cache-dir dir added. A raw run's
// arguments may give an option a value, so the options go first, behind
// --openspin; the others have their input last, and the options go before it.
// It reports false for a command line that has nothing after --openspin.
func withCacheOptions(args []string, dir string, raw bool) ([]string, bool) {
	if len(args) < 2 {
		return nil, false
	}
	at := len(args) - 1
	if raw {
		at = 1
	}
	return slices.Concat(args[:at], []string{"-C", "--cache-dir", dir}, args[at:]), true
}

// storeState maps each file under dir, by its path in dir, to its size and the
// time it was last written, so that a build that added or rewrote one shows.
func storeState(dir string) map[string]string {
	files := map[string]string{}
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return nil
		}
		if info, err := d.Info(); err == nil {
			rel, _ := filepath.Rel(dir, path)
			files[filepath.ToSlash(rel)] = fmt.Sprintf("%d bytes, written %d", info.Size(), info.ModTime().UnixNano())
		}
		return nil
	})
	return files
}

// storeChanges names the files that differ between two states of a store:
// those added, rewritten and removed, in the order of their names.
func storeChanges(before, after map[string]string) []string {
	var changes []string
	for _, name := range slices.Sorted(func(yield func(string) bool) {
		for n := range before {
			if !yield(n) {
				return
			}
		}
		for n := range after {
			if _, both := before[n]; !both && !yield(n) {
				return
			}
		}
	}) {
		switch was, is := before[name], after[name]; {
		case was == "":
			changes = append(changes, "added "+name)
		case is == "":
			changes = append(changes, "removed "+name)
		case was != is:
			changes = append(changes, "rewritten "+name)
		}
	}
	return changes
}

// checkCache is the cache leg of a run by PNut-Fusion's compiler: the run is
// compiled twice more with the cache on, in the run's working folder, into a
// store that began empty, and each compile is compared with the run's goldens
// as the first was. A difference names the compile that has it. The cache line
// is cut from stdout before the comparison. A run that reads the cache, whose
// first compile filled it, must leave it as the first compile left it; a run
// that writes only must lose nothing from it; a run that uses no cache must
// leave it empty. A reference compiler's run has no leg.
func (j *p1Judgement) checkCache(t testing.TB, leg *cacheLeg) {
	t.Helper()
	if !isOwn(j.runner) {
		return
	}
	defer leg.spend(time.Now())
	args, err := p1Argv(j.runner, j.leg.run)
	if err != nil {
		j.fail("", "object cache: %v", err)
		return
	}
	dir := t.TempDir()
	cached, ok := withCacheOptions(args, dir, j.leg.run.Raw)
	if !ok {
		leg.skip()
		return
	}
	cold := j.result
	defer func() { j.result = cold }()
	const first, second = "object cache, first compile, filling it", "object cache, second compile, reading it"
	var states [2]map[string]string
	for pass, what := range []string{first, second} {
		if out := j.names.Output; out != "" {
			_ = os.Remove(filepath.Join(j.work, filepath.FromSlash(out)))
		}
		before := len(j.problems)
		r := j.runner.Run(j.work, cached)
		r.Stdout = withoutCacheLine(r.Stdout)
		r.Stderr = p1run.OwnStderr(r.Stderr)
		j.result = r
		if j.leg.mode == p1OutcomeAndBinary {
			j.compareOutcome()
		} else {
			j.compare()
		}
		for i := before; i < len(j.problems); i++ {
			j.problems[i] = what + ": " + j.problems[i]
		}
		states[pass] = storeState(dir)
	}
	use := cacheUseOf(cached)
	filled := len(states[0]) > 0
	changes := storeChanges(states[0], states[1])
	switch use {
	case cacheServes:
		if filled && len(changes) > 0 {
			j.fail("", "%s: the run reads the cache and its first compile filled it, so the second must leave it as it was; it changed: %s",
				second, strings.Join(changes, ", "))
		}
	case cacheWritesThrough:
		for _, c := range changes {
			if strings.HasPrefix(c, "removed ") {
				j.fail("", "%s: the run writes the cache and must lose nothing from it; it changed: %s", second, c)
			}
		}
		if filled && len(changes) == 0 {
			j.fail("", "%s: the run writes every object it compiles, even one the cache holds, so the second compile must rewrite the store; it left it as it was", second)
		}
	case cacheNeither:
		if filled || len(states[1]) > 0 {
			j.fail("", "%s: the run neither reads the cache nor writes it, so the store must stay empty; it holds: %s",
				first, strings.Join(slices.Sorted(func(yield func(string) bool) {
					for n := range states[1] {
						if !yield(n) {
							return
						}
					}
				}), ", "))
		}
	}
	if use == cacheNeither {
		// Whatever it left, in either compile, counts as filled; none of it
		// is a change the leg reports.
		leg.count(use, filled || len(states[1]) > 0, false)
		return
	}
	leg.count(use, filled, len(changes) > 0)
}

// The cache leg's arguments are the run's, with -C and the cache folder before
// the input, or, for a raw run, first.
func TestWithCacheOptionsPutsThem(t *testing.T) {
	got, ok := withCacheOptions([]string{"--openspin", "-q", "-o", "x", "top.spin"}, "/c", false)
	if want := []string{"--openspin", "-q", "-o", "x", "-C", "--cache-dir", "/c", "top.spin"}; !ok || !slices.Equal(got, want) {
		t.Errorf("got %q, %v, want %q", got, ok, want)
	}
	got, ok = withCacheOptions([]string{"--openspin", "top.spin", "-o", "-D"}, "/c", true)
	if want := []string{"--openspin", "-C", "--cache-dir", "/c", "top.spin", "-o", "-D"}; !ok || !slices.Equal(got, want) {
		t.Errorf("raw: got %q, %v, want %q", got, ok, want)
	}
	if _, ok := withCacheOptions([]string{"--openspin"}, "/c", false); ok {
		t.Error("a command line with no input was given the options")
	}
}

// The cache line is cut from stdout, in either spelling, and nothing else is.
func TestWithoutCacheLineCutsOnlyThatLine(t *testing.T) {
	for _, tc := range []struct{ name, in, want string }{
		{"unified, served", "a\r\npnuts: Object cache: 2 hit(s), 0 miss(es) (/c)\r\nb\r\n", "a\r\nb\r\n"},
		{"openspin, missed", "Object cache: 0 hit(s), 3 miss(es) (/c)\nb\n", "b\n"},
		{"not used", "Object cache: not used under [-u], it compiles twice\n", ""},
		{"no line", "Object cache is not at the start\n", "Object cache is not at the start\n"},
	} {
		if got := withoutCacheLine([]byte(tc.in)); string(got) != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

// The store's state shows a file added, rewritten and removed, and nothing else.
func TestStoreChangesSeesAWrite(t *testing.T) {
	dir := t.TempDir()
	empty := storeState(dir)
	file := filepath.Join(dir, "a")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	one := storeState(dir)
	if got := storeChanges(empty, one); !slices.Equal(got, []string{"added a"}) {
		t.Errorf("an added file: %q", got)
	}
	if got := storeChanges(one, storeState(dir)); len(got) != 0 {
		t.Errorf("no write: %q", got)
	}
	if err := os.Chtimes(file, time.Now(), time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if got := storeChanges(one, storeState(dir)); !slices.Equal(got, []string{"rewritten a"}) {
		t.Errorf("a rewritten file: %q", got)
	}
	if got := storeChanges(one, empty); !slices.Equal(got, []string{"removed a"}) {
		t.Errorf("a removed file: %q", got)
	}
}

// The harness classifies a run's command line by the compiler's rule: -u, then
// -c, use none; then -v, -s and -d write only; any other run reads, as does a
// command line the compiler rejects.
func TestCacheUseOfFollowsTheCompilersRule(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want cacheUse
	}{
		{[]string{"--openspin", "top.spin"}, cacheServes},
		{[]string{"--openspin", "-q", "-t", "-f", "-e", "top.spin"}, cacheServes},
		{[]string{"--openspin", "-v", "top.spin"}, cacheWritesThrough},
		{[]string{"--openspin", "-s", "top.spin"}, cacheWritesThrough},
		{[]string{"--openspin", "-d", "-q", "top.spin"}, cacheWritesThrough},
		{[]string{"--openspin", "-u", "top.spin"}, cacheNeither},
		{[]string{"--openspin", "-c", "top.spin"}, cacheNeither},
		{[]string{"--openspin", "-v", "-u", "top.spin"}, cacheNeither},
		{[]string{"--openspin", "-s", "-c", "top.spin"}, cacheNeither},
		{[]string{"--openspin", "a.spin", "b.spin"}, cacheServes},
	} {
		if got := cacheUseOf(tc.args); got != tc.want {
			t.Errorf("%q: %d, want %d", tc.args, got, tc.want)
		}
	}
}

// The leg is for PNut-Fusion's compiler only: a reference compiler's run is
// compiled once, with no cache option, and the leg counts nothing.
func TestCacheLegIsNotRunForAReference(t *testing.T) {
	runner := &cannedRunner{answers: fixtureAnswers()}
	if isOwn(runner) {
		t.Fatal("the canned runner is taken for PNut-Fusion's compiler")
	}
	for _, r := range []Runner{runner, Identified{Runner: runner, Own: false}} {
		var leg cacheLeg
		j := &p1Judgement{leg: p1Leg{}, runner: r}
		j.checkCache(t, &leg)
		if len(runner.calls) != 0 || leg.noInput != 0 || leg.report("P1") != "" {
			t.Errorf("%T: a reference's run had the leg: calls %q", r, runner.calls)
		}
	}
}
