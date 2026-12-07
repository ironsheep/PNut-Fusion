package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"

	"github.com/ironsheep/PNut-Fusion/internal/regress/p1run"
)

// measureCorpus carries out cfg and writes its report.
//
// The program cases run first, into the one counter prefix. When focused
// cases are selected, the lines the programs executed are then read from it,
// and each focused case runs twice: into the one prefix, and alone into a
// prefix of its own. A focused case adds coverage when it executes a line that
// neither the programs nor another focused case executes. The prefix of each
// case is read only for that; the report is the one prefix's.
func measureCorpus(ctx context.Context, cfg config, out io.Writer) error {
	if err := removeStale(cfg.out); err != nil {
		return err
	}
	objs, err := findObjects(cfg.objects)
	if err != nil {
		return err
	}
	tree, err := newSourceTree(cfg.src)
	if err != nil {
		return err
	}
	if cfg.counters != "" {
		m, err := measure(ctx, cfg, objs, tree, cfg.counters, false)
		if err != nil {
			return err
		}
		return finish(cfg, tree, result{merged: m}, out)
	}

	work, cleanup, err := workFolder(cfg.work)
	if err != nil {
		return err
	}
	defer cleanup()
	r := runner{path: cfg.openspin}
	if err := checkLevel(ctx, cfg.corpus, work, r); err != nil {
		return err
	}
	programs, focused, err := loadAreas(cfg.corpus, cfg.sel)
	if err != nil {
		return err
	}
	global := filepath.Join(work, "counters")
	p := pass{r: r, work: work, sel: cfg.sel}
	var (
		mu   sync.Mutex
		runs tally
	)
	record := func(t tally) {
		mu.Lock()
		defer mu.Unlock()
		runs.add(t)
	}
	err = forEach(ctx, cfg.jobs, programs, func(ctx context.Context, c caseRef) error {
		t, err := p.runCase(ctx, c, global)
		record(t)
		return err
	})
	if err != nil {
		return err
	}
	var before map[lineID]bool
	if len(focused) > 0 {
		m, err := measure(ctx, cfg, objs, tree, global, true)
		if err != nil {
			return err
		}
		before = m.executed()
	}
	err = forEach(ctx, cfg.jobs, focused, func(ctx context.Context, c caseRef) error {
		t, err := p.runCase(ctx, c, global)
		record(t)
		if err != nil {
			return err
		}
		_, err = p.runCase(ctx, c, caseCounters(work, c))
		return err
	})
	if err != nil {
		return err
	}
	final, err := measure(ctx, cfg, objs, tree, global, false)
	if err != nil {
		return err
	}
	res := result{merged: final, runs: runs, focused: len(focused)}
	if len(focused) > 0 {
		if res.gainless, err = gainlessCases(ctx, cfg, objs, tree, work, focused, before, final.executed()); err != nil {
			return err
		}
	}
	return finish(cfg, tree, res, out)
}

// finish keys the merged lines from the source tree and writes the report,
// then prints its summary.
func finish(cfg config, tree sourceTree, res result, out io.Writer) error {
	var err error
	if res.rows, err = buildRows(res.merged, newSources(tree)); err != nil {
		return err
	}
	if err := writeReport(cfg.out, cfg.args, res); err != nil {
		return err
	}
	_, _ = fmt.Fprint(out, summaryText(res))
	_, _ = fmt.Fprintf(out, "report written to %s\n", cfg.out)
	return nil
}

// workFolder makes a new folder for staging and counters, under dir or, when
// dir is "", the system's temporary folder, and refuses one that resolves
// names without regard to case, where staging cannot tell a file from another
// spelling of it.
func workFolder(dir string) (string, func(), error) {
	work, err := os.MkdirTemp(dir, "p1refcover-")
	if err != nil {
		return "", func() {}, err
	}
	cleanup := func() { _ = os.RemoveAll(work) }
	folds, err := p1run.FoldsCase(work)
	if err != nil {
		cleanup()
		return "", func() {}, err
	}
	if folds {
		cleanup()
		return "", func() {}, fmt.Errorf("%s resolves names without regard to case; give -work a folder on a case-sensitive file system", work)
	}
	return work, cleanup, nil
}

// caseCounters is the prefix of a focused case's own counters.
func caseCounters(work string, c caseRef) string {
	return filepath.Join(work, "cases", c.a.Dir, c.c.Name)
}

// gainlessCases returns the focused cases that execute no line that neither
// the programs (before) nor another focused case executes. Every line a case
// executes must be executed in the one prefix (all): the counters there are
// the union of the runs, and a line missing from it means they are not.
func gainlessCases(ctx context.Context, cfg config, objs objects, tree sourceTree, work string, focused []caseRef, before, all map[lineID]bool) ([]string, error) {
	sets := make([]map[lineID]bool, len(focused))
	idx := make([]int, len(focused))
	for i := range idx {
		idx[i] = i
	}
	err := forEach(ctx, cfg.jobs, idx, func(ctx context.Context, i int) error {
		m, err := measure(ctx, cfg, objs, tree, caseCounters(work, focused[i]), true)
		if err != nil {
			return err
		}
		sets[i] = m.executed()
		return nil
	})
	if err != nil {
		return nil, err
	}
	labels := make([]string, len(focused))
	for i, c := range focused {
		labels[i] = c.label()
	}
	return gainless(labels, sets, before, all)
}

// gainless returns the labels of the line sets that hold no line which neither
// before nor another set holds. Every line of every set must be in all.
func gainless(labels []string, sets []map[lineID]bool, before, all map[lineID]bool) ([]string, error) {
	owners := map[lineID]int{}
	for _, s := range sets {
		for id := range s {
			owners[id]++
		}
	}
	var out []string
	for i, s := range sets {
		adds := false
		for id := range s {
			if !all[id] {
				return nil, fmt.Errorf("%s executes %s:%d alone, but the counters of every run do not: they are not the union of the runs", labels[i], id.file, id.line)
			}
			if !before[id] && owners[id] == 1 {
				adds = true
			}
		}
		if !adds {
			out = append(out, labels[i])
		}
	}
	return out, nil
}
