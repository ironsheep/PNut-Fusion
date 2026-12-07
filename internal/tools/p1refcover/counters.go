package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
)

// objects is the coverage build's object folder and the notes files (.gcno)
// the compiler wrote in it, one for each object.
type objects struct {
	dir   string   // absolute
	notes []string // paths relative to dir, sorted
}

func findObjects(dir string) (objects, error) {
	o := objects{dir: dir}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(path, ".gcno") {
			rel, err := filepath.Rel(dir, path)
			if err != nil {
				return err
			}
			o.notes = append(o.notes, rel)
		}
		return nil
	})
	if err != nil {
		return o, err
	}
	if len(o.notes) == 0 {
		return o, fmt.Errorf("%s holds no .gcno file: it is not the object folder of a coverage build", dir)
	}
	slices.Sort(o.notes)
	return o, nil
}

// counterDir is where a run given GCOV_PREFIX prefix and GCOV_PREFIX_STRIP 0
// writes the counters of the objects: the prefix followed by the object
// folder's absolute path, laid out as the object folder.
func (o objects) counterDir(prefix string) string { return filepath.Join(prefix, o.dir) }

// counted returns the notes whose object has counters under prefix. A .gcda
// file under prefix that is no object's counters is an error: it was written
// by a build whose objects lie elsewhere.
func (o objects) counted(prefix string) (map[string]bool, error) {
	have := map[string]bool{}
	for _, n := range o.notes {
		have[strings.TrimSuffix(n, ".gcno")+".gcda"] = true
	}
	dir := o.counterDir(prefix)
	counted := map[string]bool{}
	err := filepath.WalkDir(prefix, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) && path == prefix {
				return fs.SkipDir // no run wrote counters
			}
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".gcda") {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil || !have[rel] {
			return fmt.Errorf("%s is not the counters of an object in %s: was the coverage build made there?", path, o.dir)
		}
		counted[strings.TrimSuffix(rel, ".gcda")+".gcno"] = true
		return nil
	})
	return counted, err
}

// gcov's notes on stderr that are not failures: for an object no run reached,
// whose lines it reports with count 0, and for an object that holds no
// function (as ErrorStrings.o, all data), which has no line to report.
var (
	missingData = regexp.MustCompile(`(?m)^.*:cannot open data file, assuming not executed\n?`)
	noFunctions = regexp.MustCompile(`(?m)^.*:no functions found\n?`)
)

// measure reports the counters under prefix with gcov -j, one object at a
// time, and merges the reports. Every object is reported, so a line no run
// reached is in the result with count 0, unless countedOnly, which reports
// only the objects some run reached.
func measure(ctx context.Context, cfg config, o objects, t sourceTree, prefix string, countedOnly bool) (*merged, error) {
	counted, err := o.counted(prefix)
	if err != nil {
		return nil, err
	}
	var notes []string
	for _, n := range o.notes {
		if counted[n] || !countedOnly {
			notes = append(notes, n)
		}
	}
	var (
		mu sync.Mutex
		m  = newMerged()
	)
	err = forEach(ctx, cfg.jobs, notes, func(ctx context.Context, note string) error {
		reports, err := gcovReports(ctx, cfg.gcov, o, prefix, note, counted[note])
		if err != nil {
			return err
		}
		mu.Lock()
		defer mu.Unlock()
		for _, r := range reports {
			m.add(r, t)
		}
		return nil
	})
	return m, err
}

// gcovReports runs gcov -j on one object, with its notes file copied beside
// its counters, and returns the reports it writes.
func gcovReports(ctx context.Context, gcov string, o objects, prefix, note string, hasCounters bool) ([]gcovReport, error) {
	notes := filepath.Join(o.counterDir(prefix), note)
	data, err := os.ReadFile(filepath.Join(o.dir, note))
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(notes), 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(notes, data, 0o644); err != nil {
		return nil, err
	}
	out, err := os.MkdirTemp("", "p1refcover-gcov-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(out) }()
	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, gcov, "-j", "-o", filepath.Dir(notes), notes)
	cmd.Dir = out
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("%s -j %s: %w\n%s", gcov, notes, err, stderr.Bytes())
	}
	rest := missingData.ReplaceAllString(stderr.String(), "")
	if hasCounters && rest != stderr.String() {
		return nil, fmt.Errorf("%s -j %s did not read the counters beside it: %s", gcov, notes, stderr.Bytes())
	}
	empty := noFunctions.MatchString(rest)
	if rest = noFunctions.ReplaceAllString(rest, ""); strings.TrimSpace(rest) != "" {
		return nil, fmt.Errorf("%s -j %s: %s", gcov, notes, stderr.Bytes())
	}
	files, err := filepath.Glob(filepath.Join(out, "*.gcov.json.gz"))
	if err != nil {
		return nil, err
	}
	if len(files) == 0 && !empty {
		return nil, fmt.Errorf("%s -j %s wrote no report", gcov, notes)
	}
	reports := make([]gcovReport, 0, len(files))
	for _, f := range files {
		r, err := readReportFile(f)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		reports = append(reports, r)
	}
	return reports, nil
}

func readReportFile(path string) (gcovReport, error) {
	f, err := os.Open(path)
	if err != nil {
		return gcovReport{}, err
	}
	defer func() { _ = f.Close() }()
	return readReport(f)
}
