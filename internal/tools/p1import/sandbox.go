package main

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sync/atomic"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/regress/p1run"
)

// sandboxes makes the throw-away folders every compile runs in, so no run
// sees another's output and nothing is ever written into the staged tree.
type sandboxes struct {
	dir string // a folder of the work folder, emptied by nothing else
	n   atomic.Int64
}

// fresh returns a new empty folder.
func (s *sandboxes) fresh() (string, error) {
	d := filepath.Join(s.dir, fmt.Sprintf("s%07d", s.n.Add(1)))
	return d, os.MkdirAll(d, 0o755)
}

// inTree lays out the package of top, as it is in the tree, in a fresh folder
// and returns the folder and the top's working folder in it. Files are hard
// links into the staged tree, which OpenSpin only reads; the one file a run of
// the top writes, its output image, is copied instead when the package ships
// one, so writing it cannot reach the tree.
func (s *sandboxes) inTree(t *tree, top string) (root, work string, err error) {
	root, err = s.fresh()
	if err != nil {
		return "", "", err
	}
	output := ""
	if names, err := p1run.NamesOf(p1corpus.Run{Top: path.Base(top), Options: []p1corpus.Option{{Term: p1corpus.Quiet}}}, p1run.Programs); err == nil && names.Output != "" {
		output = path.Join(path.Dir(top), names.Output)
	}
	for _, rel := range t.packages[packageOf(top)] {
		dst := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return "", "", err
		}
		if rel == output {
			err = copyFile(t.abs(rel), dst)
		} else {
			err = os.Link(t.abs(rel), dst)
		}
		if err != nil {
			return "", "", err
		}
	}
	work = filepath.Join(root, filepath.FromSlash(path.Dir(top)))
	return root, work, nil
}

// copyFile copies the file src to dst, creating dst's folder.
func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0o644)
}

// The runs every program case has, as neutral terms: the
// default compile and the unused-method-elimination compile, both quiet; the
// non-quiet removal leg; and the four report modes, each without quiet so the
// banner (which the capture strips) stands where OpenSpin prints it.
var programModes = [][]p1corpus.Term{
	{p1corpus.Quiet},
	{p1corpus.Quiet, p1corpus.Unused},
	{p1corpus.Unused, p1corpus.Listing},
	{p1corpus.Listing},
	{p1corpus.Doc, p1corpus.Listing},
	{p1corpus.Tree},
	{p1corpus.Symbols},
}

// programRuns returns the runs of top with the include folders inc, in order.
func programRuns(top string, inc []string) []p1corpus.Run {
	runs := make([]p1corpus.Run, 0, len(programModes))
	for _, mode := range programModes {
		r := p1corpus.Run{Top: top}
		for _, term := range mode {
			r.Options = append(r.Options, p1corpus.Option{Term: term})
		}
		for _, dir := range inc {
			r.Options = append(r.Options, p1corpus.Option{Term: p1corpus.Include, Value: dir})
		}
		runs = append(runs, r)
	}
	return runs
}

// quietRun returns the default compile of top with the include folders inc.
func quietRun(top string, inc ...string) p1corpus.Run { return programRuns(top, inc)[0] }

// removeScratch removes a sandbox folder. A sandbox lives under the work
// folder, which the caller gave empty and discards whole, so a folder left
// behind costs only space and is not an error.
func removeScratch(root string) { _ = os.RemoveAll(root) }
