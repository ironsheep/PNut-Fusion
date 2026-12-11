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
		Store:     s.store,
		Version:   s.env.Version,
		Includes:  s.includes,
		Undefines: s.undefines,
		Now:       s.now(),
		// An archive lists the data files the compile reads, which an object
		// served from the cache does not read.
		NoServe: s.opts.Archive,
	}
}

// reportCache says how the cache did, once the objects of the program have
// compiled and before anything is written: how many objects it served and how
// many it did not.
func (s *session) reportCache(cs *compile.Session) {
	if s.store == nil || cs == nil || !cs.TreeCompiled() {
		return
	}
	hits, misses := s.store.Stats()
	if hits+misses > 0 {
		s.report.info(fmt.Sprintf("Object cache: %d hit(s), %d miss(es) (%s)", hits, misses, s.store.Dir()))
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
	var problems []string
	if ref.binary != nil {
		cached, err := os.ReadFile(s.resolve(s.outputs.binary))
		switch {
		case err != nil:
			problems = append(problems, fmt.Sprintf("the cached build produced no binary, the uncached one produced %d bytes", len(ref.binary)))
		case !bytes.Equal(cached, ref.binary):
			// The same size is the nastier case, and one number printed twice
			// would read like a broken checker, so it says where instead.
			if len(cached) == len(ref.binary) {
				problems = append(problems, fmt.Sprintf("binary differs — same size (%d bytes), first difference at byte %d",
					len(cached), firstDifference(cached, ref.binary)))
			} else {
				problems = append(problems, fmt.Sprintf("binary differs — cached %d bytes, uncached %d bytes", len(cached), len(ref.binary)))
			}
		}
	}
	if ref.mapped != nil {
		switch cachedMap := s.readMap(); {
		case cachedMap == nil:
			problems = append(problems, "the cached build produced no map, the uncached one did")
		case *cachedMap != *ref.mapped:
			problems = append(problems, "map differs from the uncached build")
		}
	}
	if len(problems) == 0 {
		s.report.info("Object cache verified: output matches an uncached build")
		return true
	}
	lines := make([]string, len(problems))
	for i, p := range problems {
		lines[i] = "  - " + p
	}
	s.report.error("Object cache VERIFICATION FAILED — a cached build did not reproduce the uncached result:\n" +
		strings.Join(lines, "\n") +
		"\n  Rebuild with --cache-clear to recover, and please report this: a cache hit served content " +
		"a fresh compile would not have produced.")
	return false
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
