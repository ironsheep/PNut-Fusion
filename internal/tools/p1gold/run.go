package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/regress/p1run"
)

// foldsCase is how a staging root is probed; a test replaces it to stand in
// for a case-insensitive folder.
var foldsCase = p1run.FoldsCase

// capture carries out cfg with r: it checks the staging root and the compiler,
// then captures each selected case, cfg.jobs at a time. Each case's outcome is
// reported on out in corpus order; a case that is stopped is reported on errs
// with its reason, and capture returns an error that counts them.
func capture(cfg config, r runner, out, errs io.Writer) error {
	if err := checkStagingRoot(cfg.work); err != nil {
		return err
	}
	if err := checkLevel(cfg.corpus, cfg.work, r); err != nil {
		return err
	}
	if cfg.san != nil {
		if err := checkLevel(cfg.corpus, cfg.work, cfg.san); err != nil {
			return fmt.Errorf("the sanitizer build: %w", err)
		}
	}
	tasks, err := selectTasks(cfg)
	if err != nil {
		return err
	}

	type outcome struct {
		goldens caseGoldens
		err     error
	}
	outcomes := make([]outcome, len(tasks))
	p := &capturer{runner: r, san: cfg.san, work: cfg.work}
	forEach(tasks, cfg.jobs, func(i int, t task) {
		outDir := filepath.Join(cfg.out, t.a.name, t.c.Name)
		outcomes[i].goldens, outcomes[i].err = p.captureCase(*t.a, t.c, outDir)
	})

	stopped, files, runs, noGolden := 0, 0, 0, 0
	var scan scanTally
	for i, t := range tasks {
		label := t.a.name + "/" + t.c.Name
		o := outcomes[i]
		if o.err != nil {
			stopped++
			_, _ = fmt.Fprintf(errs, "STOPPED %s: nothing written for the case: %v\n", label, o.err)
			continue
		}
		files += len(o.goldens.files)
		runs += o.goldens.runs
		noGolden += o.goldens.noGolden
		scan.merge(o.goldens.scan)
		_, _ = fmt.Fprintf(out, "captured %s: %d goldens from %d runs, %d without a golden\n", label, len(o.goldens.files), o.goldens.runs-o.goldens.noGolden, o.goldens.noGolden)
	}
	_, _ = fmt.Fprintf(out, "%d cases captured, %d stopped; %d goldens written from %d runs, %d legs without a golden\n",
		len(tasks)-stopped, stopped, files, runs-noGolden, noGolden)
	if cfg.san != nil {
		_, _ = fmt.Fprint(out, scan.report())
	}
	if stopped > 0 {
		return fmt.Errorf("%d cases stopped", stopped)
	}
	return nil
}

// task is one case of an area, selected for a run of the tool.
type task struct {
	a *area
	c p1corpus.Case
}

// selectTasks reads the areas cfg selects and returns their selected cases,
// in corpus order. A selection that names no case is an error.
func selectTasks(cfg config) ([]task, error) {
	areas, err := loadAreas(cfg)
	if err != nil {
		return nil, err
	}
	var tasks []task
	for _, a := range areas {
		for i, c := range a.m.Cases {
			if len(cfg.cases) > 0 && !slices.Contains(cfg.cases, c.Name) {
				continue
			}
			if a.kind == p1run.Programs && cfg.every > 1 && i%cfg.every != 0 {
				continue
			}
			tasks = append(tasks, task{a, c})
		}
	}
	if len(tasks) == 0 {
		return nil, errors.New("no case is selected")
	}
	return tasks, nil
}

// forEach calls do for each task, jobs at a time, and returns when all have
// returned. do is given the task's index, so it can keep its result in order.
func forEach(tasks []task, jobs int, do func(i int, t task)) {
	slots := make(chan struct{}, jobs)
	var wg sync.WaitGroup
	for i, t := range tasks {
		wg.Add(1)
		slots <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-slots }()
			do(i, t)
		}()
	}
	wg.Wait()
}

// checkStagingRoot refuses a staging root that is not a folder or that
// resolves names without regard to case, where a file and another spelling of
// it are one.
func checkStagingRoot(work string) error {
	info, err := os.Stat(work)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a folder", work)
	}
	folds, err := foldsCase(work)
	if err != nil {
		return err
	}
	if folds {
		return fmt.Errorf("%s resolves names without regard to case: staging there cannot tell a file from another spelling of it; use a case-sensitive folder", work)
	}
	return nil
}

// checkLevel requires the compiler r to report the level the corpus's
// REFERENCE names.
func checkLevel(corpus, work string, r runner) error {
	level, err := p1run.ReadReference(filepath.Join(corpus, "REFERENCE"))
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp(work, "level-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	if err := os.WriteFile(filepath.Join(dir, p1run.LevelTop), []byte(p1run.LevelProgram), 0o644); err != nil {
		return err
	}
	res := r.run(dir, []string{p1run.LevelTop})
	if err := p1run.CheckLevel(level, res.exit, res.stdout, res.stderr); err != nil {
		return fmt.Errorf("the compiler is not the corpus's reference: %w", err)
	}
	return nil
}

// loadAreas reads the corpus's areas (p1run.Areas), less those cfg leaves out
// by name or directory. An area whose manifest cannot be read is an error, and
// so is a selection that names no area.
func loadAreas(cfg config) ([]*area, error) {
	var areas []*area
	for _, a := range p1run.Areas {
		if len(cfg.areas) > 0 && !slices.Contains(cfg.areas, a.Name) && !slices.Contains(cfg.areas, a.Dir) {
			continue
		}
		dir := filepath.Join(cfg.corpus, a.Dir)
		m, err := p1corpus.Load(dir)
		if err != nil {
			return nil, err
		}
		areas = append(areas, &area{name: a.Dir, dir: dir, kind: a.Kind, m: m})
	}
	if len(areas) == 0 {
		return nil, fmt.Errorf("no area is selected in %s", cfg.corpus)
	}
	return areas, nil
}
