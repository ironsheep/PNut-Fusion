package cli

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/cache"
	"github.com/ironsheep/PNut-Fusion/internal/p2/compile"
)

// cacheOn reports whether the build uses the object cache: --cache asks for
// it, and --cache-verify implies it, since verifying without the cache would
// compare a build with itself.
func (s *session) cacheOn() bool { return s.opts.Cache || s.opts.CacheVerify }

// cacheDir is the cache folder, as an absolute path.
func (s *session) cacheDir() string {
	dir := s.opts.CacheDir
	if dir == "" {
		dir = defaultCacheDir
	}
	return s.resolve(dir)
}

// clearCache removes the cache folder for --cache-clear, which needs no source
// file. It reports false when the folder could not be removed, which ends the
// run.
func (s *session) clearCache() bool {
	dir := s.cacheDir()
	removed, err := cache.Clear(dir)
	switch {
	case err != nil:
		s.report.error(err.Error())
		return false
	case removed:
		s.report.info("Cleared object cache: " + dir)
	default:
		s.report.verboseLine("Cache directory not present, nothing to clear: " + dir)
	}
	return true
}

// openCache opens the cache folder for the build, creating it. It reports
// false when the folder could not be created, which ends the run.
func (s *session) openCache() bool {
	store, err := cache.Open(s.cacheDir())
	if err != nil {
		s.report.error(err.Error())
		return false
	}
	s.store = store
	return true
}

// cacheOptions are what the compile is given to use the cache, nil when the
// build uses none.
func (s *session) cacheOptions() *compile.CacheOptions {
	if s.store == nil {
		return nil
	}
	return &compile.CacheOptions{
		Store:        s.store,
		Version:      s.env.Version,
		Includes:     s.includes,
		Undefines:    s.undefines,
		NoPreprocess: s.opts.NoPreprocess,
		Now:          s.now(),
		Files:        s.tree(),
	}
}

// cacheMode is how a build of the options asked for uses the object cache,
// when it uses it less than a plain build does: the option that decides it,
// why, and whether the build still keeps the objects it compiles. The zero
// cacheMode reads the cache and writes it.
type cacheMode struct {
	option, why string
	writes      bool
}

// reads reports whether the build may be served objects from the cache.
func (m cacheMode) reads() bool { return m.option == "" }

// used reports whether the build reads the cache or writes it.
func (m cacheMode) used() bool { return m.reads() || m.writes }

// Why a build does not read the object cache, or write it, as cacheLine says.
const (
	whyNoLineTable    = "since an entry holds no line table"
	whyCompilesTwice  = "which compiles the program twice"
	whyLinksNothing   = "whose objects no program links"
	whyAsksForObjects = "which asks for the objects compiled"
)

// p2CacheMode is how a P2 build uses the cache. A removal of unused code
// compiles the program twice, the second time without what the first shows
// unused: it reads the cache and writes it no more than on P1, so that the
// cache never serves an object compiled for one program to the other. A build
// that writes the annotated listing records each object's line table, which no
// entry holds: it is served nothing, and keeps what it compiles (the compile's
// own rule, in cacheLookup).
func (s *session) p2CacheMode() cacheMode {
	switch {
	case s.opts.Unused:
		return cacheMode{option: "-u", why: whyCompilesTwice}
	case s.opts.ListVerbose:
		return cacheMode{option: "--list-verbose", why: whyNoLineTable, writes: true}
	}
	return cacheMode{}
}

// p1CacheMode is how a P1 build uses the cache. The annotated listing needs
// each object's line table, which no entry holds, so that build reads nothing
// and keeps what it compiles. A removal of unused code compiles the program
// twice, the second time without what the first shows unused, and a compile of
// the DAT blocks alone makes no object a program links: neither reads the
// cache or writes it.
func (s *session) p1CacheMode() cacheMode {
	switch o := &s.opts; {
	case o.Unused:
		return cacheMode{option: "-u", why: whyCompilesTwice}
	case o.DatOnly:
		return cacheMode{option: "--dat-only", why: whyLinksNothing}
	case o.ListVerbose:
		return cacheMode{option: "--list-verbose", why: whyNoLineTable, writes: true}
	}
	return cacheMode{}
}

// cacheLine is the line that says how a build used the cache store, whose mode
// is m, or "" for a build that has nothing to say: how many objects it served
// and how many it did not, or, for a build the mode kept from reading the
// cache, how many objects it kept, or that it did not use the cache.
func cacheLine(store *cache.Store, m cacheMode) string {
	switch {
	case !m.used():
		return fmt.Sprintf("Object cache: not used under [%s], %s", m.option, m.why)
	case store == nil:
		return ""
	}
	hits, misses := store.Stats()
	switch {
	case hits+misses > 0:
		return fmt.Sprintf("Object cache: %d hit(s), %d miss(es) (%s)", hits, misses, store.Dir())
	case !m.reads():
		return fmt.Sprintf("Object cache: not read under [%s], %s; %d object(s) written (%s)", m.option, m.why, store.Written(), store.Dir())
	}
	return ""
}

// reportCache says how the cache did, once the objects of the program have
// compiled and before anything is written: how many objects it served and how
// many it did not, or why it read none.
func (s *session) reportCache(cs *compile.Session) {
	if s.store == nil || cs == nil || !cs.TreeCompiled() {
		return
	}
	if line := cacheLine(s.store, s.p2CacheMode()); line != "" {
		s.report.info(line)
	}
}

// reference is what a build with no cache left, for --cache-verify to compare
// the cached build with.
type reference struct {
	binary []byte // nil when the build wrote none
	mapped *string
}

// cacheFlags are the options of the cache, which the reference build does not
// take, and --archive, which it leaves to the build that is verified.
var cacheFlags = map[string]bool{"-C": true, "--cache": true, "--cache-clear": true, "--cache-verify": true, "--archive": true}

// referenceArgs are the arguments with the cache's options taken out, so that
// a build made from them uses no cache. Everything else the run was given is
// kept: a reference built under other options would differ for reasons that
// are not the cache's fault.
func referenceArgs(args []string) []string {
	var out []string
	for i := 0; i < len(args); i++ {
		switch arg := args[i]; {
		case cacheFlags[arg]:
		case arg == "--cache-dir":
			i++ // its value goes too
		case strings.HasPrefix(arg, "--cache-dir="):
		default:
			out = append(out, arg)
		}
	}
	return out
}

// captureReference builds the program with no cache, before the real build, and
// keeps what it wrote. It runs first because -o renames only the binary: the
// listing, map and object file keep their names, so the reference build cannot
// be sent anywhere harmless, and it writes over the same files the cached
// build does. Its outputs are read into memory and the cached build then
// writes over them.
//
// It reports false, having said why, when the reference build failed: a
// comparison that could not be made is not one that passed.
func (s *session) captureReference() (*reference, bool) {
	var stderr bytes.Buffer
	env := s.env
	env.Stdout, env.Stderr = io.Discard, &stderr
	if code := Run(referenceArgs(s.args), env); code != 0 {
		s.report.error("--cache-verify: the uncached reference compile failed, so nothing could be verified.\n" +
			strings.TrimSpace(stderr.String()))
		return nil, false
	}
	ref := &reference{}
	if data, err := os.ReadFile(s.resolve(s.outputs.binary)); err == nil {
		ref.binary = data
	}
	if s.opts.Map {
		ref.mapped = s.readMap()
	}
	return ref, true
}

// readMap is the memory map the build wrote, without its Generated line, which
// is the one line two identical builds may differ on; nil when there is none.
func (s *session) readMap() *string {
	data, err := os.ReadFile(s.resolve(s.outputs.mapFile))
	if err != nil {
		return nil
	}
	var kept []string
	for _, line := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		if !strings.HasPrefix(line, "Generated:") {
			kept = append(kept, line)
		}
	}
	text := strings.Join(kept, "\n")
	return &text
}

// verifyAgainst compares what the cached build left on disk with the
// reference build's, and says so. A difference names the artifact and the
// sizes, because a cache that serves wrong output is only actionable when it
// says which output disagreed. It reports whether the two agree.
func (s *session) verifyAgainst(ref *reference) bool {
	var v verdict
	if ref.binary != nil {
		v.compareBinary(readIfPresent(s.resolve(s.outputs.binary)), ref.binary)
	}
	if ref.mapped != nil {
		switch cachedMap := s.readMap(); {
		case cachedMap == nil:
			v.add("the cached build produced no map, the uncached one did")
		case *cachedMap != *ref.mapped:
			v.add("map differs from the uncached build")
		}
	}
	if v.agrees() {
		s.report.info(verifiedLine)
		return true
	}
	s.report.error(v.failure())
	return false
}

// verifiedLine says that a cached build reproduced the uncached one.
const verifiedLine = "Object cache verified: output matches an uncached build"

// verdict is how a cached build differs from the uncached one, as --cache-verify
// finds it, on either command line: one problem for each difference.
type verdict struct{ problems []string }

// add notes a difference.
func (v *verdict) add(problem string) { v.problems = append(v.problems, problem) }

// agrees reports whether no difference was found.
func (v *verdict) agrees() bool { return len(v.problems) == 0 }

// compareBinary notes a difference between the binary the cached build wrote,
// nil when it wrote none, and the uncached build's.
func (v *verdict) compareBinary(cached, uncached []byte) {
	switch {
	case cached == nil && uncached != nil:
		v.add(fmt.Sprintf("the cached build produced no binary, the uncached one produced %d bytes", len(uncached)))
	case bytes.Equal(cached, uncached):
	case len(cached) == len(uncached):
		// The same size is the nastier case, and one number printed twice would
		// read like a broken checker, so it says where instead.
		v.add(fmt.Sprintf("binary differs — same size (%d bytes), first difference at byte %d",
			len(cached), firstDifference(cached, uncached)))
	default:
		v.add(fmt.Sprintf("binary differs — cached %d bytes, uncached %d bytes", len(cached), len(uncached)))
	}
}

// failure is the message of a verification that found differences, naming each.
func (v *verdict) failure() string {
	lines := make([]string, len(v.problems))
	for i, p := range v.problems {
		lines[i] = "  - " + p
	}
	return "Object cache VERIFICATION FAILED — a cached build did not reproduce the uncached result:\n" +
		strings.Join(lines, "\n") +
		"\n  Rebuild with --cache-clear to recover, and please report this: a cache hit served content " +
		"a fresh compile would not have produced."
}

// readIfPresent is the content of the file name, or nil when it cannot be read.
func readIfPresent(name string) []byte {
	data, err := os.ReadFile(name)
	if err != nil {
		return nil
	}
	return data
}

// firstDifference is the 1-based place of the first byte at which a and b
// disagree, as cmp numbers bytes; one more than the shorter's length when one
// is the start of the other.
func firstDifference(a, b []byte) int {
	n := min(len(a), len(b))
	for i := range n {
		if a[i] != b[i] {
			return i + 1
		}
	}
	return n + 1
}

// cacheDirFailure is the cache folder's error in err, if it is one: a failure
// that has no source line to be reported at.
func cacheDirFailure(err error) (*cache.DirError, bool) {
	return errors.AsType[*cache.DirError](err)
}

// isCacheDirFailure reports whether err is a failure of the cache folder.
func isCacheDirFailure(err error) bool {
	_, ok := cacheDirFailure(err)
	return ok
}
