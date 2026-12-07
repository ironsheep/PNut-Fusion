package main

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
)

// How a compile of a top ended, as the import classifies it.
type verdict int

const (
	compiles     verdict = iota // exit 0
	language                    // fails for a reason in the source
	caseMismatch                // a file it names is in its folder under another letter case
	absent                      // a file it names is in its folder under no spelling
	unreadable                  // a file it names exists under that exact name but cannot be read
	refused                     // the command line refuses the top's name
)

func (v verdict) String() string {
	return [...]string{"compiles", "language failure", "case mismatch", "dependency absent", "empty file", "refused"}[v]
}

// result is the verdict on one compile, with what decided it.
type result struct {
	verdict verdict
	missing missing // the file it could not open, for the file verdicts
	found   string  // for caseMismatch: the file in the tree under another case
	message string  // the first line of the compile's stdout when it failed
	outcome outcome
}

// classify reads the outcome of a compile of top, run in top's folder.
func classify(t *tree, top string, o outcome) result {
	r := result{outcome: o, message: firstLine(o.stdout)}
	if o.exit == 0 {
		r.verdict = compiles
		return r
	}
	if strings.Contains(string(o.stdout), extensionRefusal) {
		r.verdict = refused
		return r
	}
	m, ok := missingFile(o.stdout)
	if !ok {
		r.verdict = language
		return r
	}
	r.missing = m
	dir := path.Dir(top)
	switch found, ok := t.foldLookup(dir, m.name); {
	case ok && found == path.Clean(path.Join(dir, m.name)):
		r.verdict, r.found = unreadable, found
	case ok:
		r.verdict, r.found = caseMismatch, found
	default:
		r.verdict = absent
	}
	return r
}

// resolver builds the shared include folders by the dependency rule:
//  1. for each name a top cannot find that exists elsewhere in the tree,
//     lib/ holds the version most common in the tree, ties by path order,
//     under every spelling a source asks for;
//  2. when a top then fails for a language reason, the next versions, in
//     frequency order, of the lib/ files it reads are tried; one that makes it
//     compile is adopted in lib/ when no other top that compiled stops
//     compiling and more tops compile;
//  3. a version that makes a top compile but cannot be adopted goes to lib2/,
//     which that top's include list puts ahead of lib/.
//
// A version whose content reserves all rights with no grant is never chosen:
// the rule takes the next version.
type resolver struct {
	t         *tree
	c         compiler
	sb        *sandboxes
	lib, lib2 string // the folders, absolute
	eligible  func(sha string) bool
	ranks     map[string][]version
	choice    map[string]int             // lower-cased name -> index in its ranking
	spellings map[string]map[string]bool // lower-cased name -> the spellings placed
	lib2Pick  map[string]int             // lower-cased name -> index of the lib2/ version
	lib2Tops  map[string]bool            // tops whose include list is lib2/, lib/
	reversed  map[string]result          // lib2 tops compiled with lib/ ahead of lib2/
	// fallbackWhy says, for a name lib/ holds at a later version, which top
	// that version made compile.
	fallbackWhy map[string]string
	log         func(format string, args ...any)
	mu          sync.Mutex
}

func (r *resolver) ranking(lname string) []version {
	r.mu.Lock()
	defer r.mu.Unlock()
	if v, ok := r.ranks[lname]; ok {
		return v
	}
	v := r.t.versions(lname, r.eligible, isExcludedPackage)
	r.ranks[lname] = v
	return v
}

// place puts the chosen version of lname into dir under spelling.
func (r *resolver) place(dir, lname, spelling string, index int) error {
	v := r.ranking(lname)[index]
	return copyFile(r.t.abs(v.source), filepath.Join(dir, spelling))
}

// discover compiles top against lib/, adding each name it cannot find, until
// it compiles or fails for another reason.
func (r *resolver) discover(top string) (result, error) {
	for range 64 {
		o, err := r.compileInTree(top, r.lib)
		if err != nil {
			return result{}, err
		}
		res := classify(r.t, top, o)
		if res.verdict != absent {
			return res, nil
		}
		name := res.missing.name
		lname := strings.ToLower(name)
		if strings.ContainsAny(name, `/\`) || len(r.ranking(lname)) == 0 {
			return res, nil
		}
		if r.spellings[lname][name] {
			return result{}, fmt.Errorf("%s: %s is in lib/ but OpenSpin did not open it", top, name)
		}
		if r.spellings[lname] == nil {
			r.spellings[lname] = map[string]bool{}
		}
		if err := r.place(r.lib, lname, name, r.choice[lname]); err != nil {
			return result{}, err
		}
		r.spellings[lname][name] = true
	}
	return result{}, fmt.Errorf("%s: more than 64 missing names", top)
}

// evaluate compiles every top, default mode, against the include folders inc.
func (r *resolver) evaluate(tops []string, jobs int, inc ...string) (map[string]result, error) {
	out := make([]result, len(tops))
	err := parallel(len(tops), jobs, func(i int) error {
		o, err := r.compileInTree(tops[i], inc...)
		if err != nil {
			return err
		}
		out[i] = classify(r.t, tops[i], o)
		return nil
	})
	if err != nil {
		return nil, err
	}
	m := make(map[string]result, len(tops))
	for i, top := range tops {
		m[top] = out[i]
	}
	return m, nil
}

// compileInTree compiles top, default mode, in its package as the tree holds
// it, against the include folders inc.
func (r *resolver) compileInTree(top string, inc ...string) (outcome, error) {
	root, work, err := r.sb.inTree(r.t, top)
	if err != nil {
		return outcome{}, err
	}
	defer removeScratch(root)
	return r.c.compile(work, quietRun(path.Base(top), inc...))
}

// libNamesRead returns the lower-cased names of the lib/ files a default
// compile of top opens, in byte order.
func (r *resolver) libNamesRead(top string) ([]string, error) {
	root, work, err := r.sb.inTree(r.t, top)
	if err != nil {
		return nil, err
	}
	defer removeScratch(root)
	_, accesses, err := r.c.trace(work, quietRun(path.Base(top), r.lib), filepath.Join(root, ".strace.log"))
	if err != nil {
		return nil, err
	}
	set := map[string]bool{}
	for _, a := range accesses {
		if a.ok && filepath.Dir(a.path) == r.lib {
			set[strings.ToLower(filepath.Base(a.path))] = true
		}
	}
	return sortedKeys(set), nil
}

// trialLib makes a copy of lib/ with lname at version index, under every
// spelling placed, and returns its folder.
func (r *resolver) trialLib(lname string, index int) (string, error) {
	dir, err := r.sb.fresh()
	if err != nil {
		return "", err
	}
	entries, err := os.ReadDir(r.lib)
	if err != nil {
		return "", err
	}
	for _, e := range entries {
		if err := copyFile(filepath.Join(r.lib, e.Name()), filepath.Join(dir, e.Name())); err != nil {
			return "", err
		}
	}
	for sp := range r.spellings[lname] {
		if err := r.place(dir, lname, sp, index); err != nil {
			return "", err
		}
	}
	return dir, nil
}

// fix is a version of one lib/ name that makes a top compile.
type fix struct {
	lname string
	index int
}

// findFix tries, for each lib/ name top reads, the other versions in rank
// order, and returns the first that makes top compile.
func (r *resolver) findFix(top string) (fix, bool, error) {
	names, err := r.libNamesRead(top)
	if err != nil {
		return fix{}, false, err
	}
	for _, lname := range names {
		for i := range r.ranking(lname) {
			if i == r.choice[lname] {
				continue
			}
			dir, err := r.trialLib(lname, i)
			if err != nil {
				return fix{}, false, err
			}
			o, err := r.compileInTree(top, dir)
			_ = os.RemoveAll(dir)
			if err != nil {
				return fix{}, false, err
			}
			if o.exit == 0 {
				return fix{lname, i}, true, nil
			}
		}
	}
	return fix{}, false, nil
}

// fallback applies steps 2 and 3 of the rule over tops, the tops resolved by
// lib/ so far. It returns the final verdict of each.
func (r *resolver) fallback(tops []string, jobs int) (map[string]result, error) {
	var conflicts map[string]fix
	for {
		current, err := r.evaluate(tops, jobs, r.lib)
		if err != nil {
			return nil, err
		}
		conflicts = map[string]fix{}
		adopted := false
		for _, top := range tops {
			if current[top].verdict != language {
				continue
			}
			f, ok, err := r.findFix(top)
			if err != nil {
				return nil, err
			}
			if !ok {
				continue
			}
			dir, err := r.trialLib(f.lname, f.index)
			if err != nil {
				return nil, err
			}
			trial, err := r.evaluate(tops, jobs, dir)
			_ = os.RemoveAll(dir)
			if err != nil {
				return nil, err
			}
			if gains(current, trial) {
				r.log("lib/: %s takes version %d (fixes %s)", f.lname, f.index+1, top)
				r.fallbackWhy[f.lname] = fmt.Sprintf("version %d failed %s for a language reason; this is the next version, in frequency order, with which it compiles",
					r.choice[f.lname]+1, top)
				r.choice[f.lname] = f.index
				for sp := range r.spellings[f.lname] {
					if err := r.place(r.lib, f.lname, sp, f.index); err != nil {
						return nil, err
					}
				}
				adopted = true
				break
			}
			conflicts[top] = f
		}
		if !adopted {
			break
		}
	}
	final, err := r.evaluate(tops, jobs, r.lib)
	if err != nil {
		return nil, err
	}
	for _, top := range sortedKeys(conflicts) {
		f := conflicts[top]
		if prev, ok := r.lib2Pick[f.lname]; ok && prev != f.index {
			return nil, fmt.Errorf("lib2/: %s needs version %d of %s, another top version %d", top, f.index+1, f.lname, prev+1)
		}
		r.lib2Pick[f.lname] = f.index
		for sp := range r.spellings[f.lname] {
			if err := r.place(r.lib2, f.lname, sp, f.index); err != nil {
				return nil, err
			}
		}
	}
	for _, top := range sortedKeys(conflicts) {
		with, err := r.evaluate([]string{top}, 1, r.lib2, r.lib)
		if err != nil {
			return nil, err
		}
		if with[top].verdict != compiles {
			continue
		}
		rev, err := r.evaluate([]string{top}, 1, r.lib, r.lib2)
		if err != nil {
			return nil, err
		}
		r.log("lib2/: %s compiles with lib2/ ahead of lib/ (%s version %d); reversed: %s", top, conflicts[top].lname, conflicts[top].index+1, rev[top].message)
		r.lib2Tops[top] = true
		r.reversed[top] = rev[top]
		final[top] = with[top]
	}
	return final, nil
}

// gains reports whether trial compiles more tops than current and every top
// current compiles.
func gains(current, trial map[string]result) bool {
	before, after := 0, 0
	for top, res := range current {
		if res.verdict == compiles {
			before++
			if trial[top].verdict != compiles {
				return false
			}
		}
		if trial[top].verdict == compiles {
			after++
		}
	}
	return after > before
}

// parallel calls f for 0..n-1 on up to jobs goroutines and returns the first
// error.
func parallel(n, jobs int, f func(i int) error) error {
	if jobs < 1 {
		jobs = 1
	}
	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		firstErr error
		next     int
	)
	for range min(jobs, n) {
		wg.Go(func() {
			for {
				mu.Lock()
				i := next
				next++
				stop := firstErr != nil
				mu.Unlock()
				if i >= n || stop {
					return
				}
				if err := f(i); err != nil {
					mu.Lock()
					if firstErr == nil {
						firstErr = err
					}
					mu.Unlock()
				}
			}
		})
	}
	wg.Wait()
	return firstErr
}
