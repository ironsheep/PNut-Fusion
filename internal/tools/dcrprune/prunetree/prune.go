// Package prunetree writes a program with everything dead-code removal removes
// from it deleted, as a source tree: the program a person would write who kept
// only what removal keeps. Compiled without removal, the tree makes the bytes
// the original makes with removal. It is a development library, linked by the
// dcrprune command and by tests, never by the compiler.
package prunetree

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/cli"
	"github.com/ironsheep/PNut-Fusion/internal/dce"
	dceprune "github.com/ironsheep/PNut-Fusion/internal/dce/prune"
	p1compile "github.com/ironsheep/PNut-Fusion/internal/p1/compile"
	"github.com/ironsheep/PNut-Fusion/internal/p2/compile"
)

// Config is one program to prune.
type Config struct {
	// Top is the program's top source file, and Out the folder the pruned
	// program is written to, which must be empty or not exist.
	Top, Out string
	// Includes are the include folders the program is compiled with, and
	// Defines the preprocessor symbols.
	Includes, Defines []string
	// Options are further command-line words that change what the program is,
	// such as -d or -U with its symbol, given to every compile of it.
	Options []string
	// Chip is "-p1" or "-p2" to choose the chip as the compiler's command line
	// does, or "" to leave it to the extension of Top.
	Chip string
}

// Result is what pruning a program did.
type Result struct {
	// Off says why the program was written unchanged, or is "".
	Off string
	// Removed are the removals written, and Files the files that changed, named
	// relative to the output folder.
	Removed []dce.Item
	Files   []string
	// Exposures are the exposure sites of the mark: where a pin keeps a unit
	// whole beside something removed.
	Exposures []dce.Exposure
	// Args are the arguments, before the top source's name, that compile the
	// output folder as the program was compiled.
	Args []string
}

// probe is a graph that notes whether the compile recorded any method and
// whether it named a root.
type probe struct {
	*dce.Graph
	touched, rooted bool
}

func (p *probe) SetRoot(n dce.Node) { p.rooted = true; p.Graph.SetRoot(n) }

func (p *probe) DeclareMethod(key dce.Key, name string, at dce.Span) {
	p.touched = true
	p.Graph.DeclareMethod(key, name, at)
}

// analysis is what the compile of a program recorded.
type analysis struct {
	graph     *probe
	member    byte
	instances []dceprune.Instance
	ownBaud   func(dce.Key) bool
	// guarded is set for a program that reads what removal would move.
	guarded bool
}

// Prune compiles the program of cfg with the analysis recording, marks what it
// recorded, and writes the program with every removal deleted to cfg.Out. A
// program removal is not applied to is written as it is. A removal the tool has
// no source form for is an *dceprune.UnwritableError.
func Prune(cfg Config) (*Result, error) {
	top, err := filepath.Abs(cfg.Top)
	if err != nil {
		return nil, err
	}
	out, err := filepath.Abs(cfg.Out)
	if err != nil {
		return nil, err
	}
	workDir := filepath.Dir(top)
	includes := make([]string, len(cfg.Includes))
	for i, dir := range cfg.Includes {
		if includes[i], err = filepath.Abs(dir); err != nil {
			return nil, err
		}
	}
	if err := checkEmpty(out); err != nil {
		return nil, err
	}
	an, err := analyze(cfg, workDir, filepath.Base(top), includes)
	if err != nil {
		return nil, err
	}
	res := &Result{}
	for i := range includes {
		res.Args = append(res.Args, "-I", filepath.Join(out, includeFolder(i)))
	}
	res.Args = append(res.Args, cfg.defineArgs()...)
	res.Args = append(res.Args, cfg.Options...)
	if cfg.Chip != "" {
		res.Args = append(res.Args, cfg.Chip)
	}
	var written *dceprune.Output
	switch {
	case !an.graph.rooted:
		res.Off = "the program has no method to start from"
	case an.guarded:
		res.Off = "the program reads $ outside a DAT block"
	default:
		marked, err := an.graph.Mark()
		if err != nil {
			return nil, fmt.Errorf("marking what the program keeps: %w", err)
		}
		res.Exposures = marked.Exposures()
		written, err = dceprune.Write(dceprune.Input{
			Result: marked, Instances: an.instances, OwnBaud: an.ownBaud, Member: an.member,
			Read: func(name string) ([]byte, error) { return os.ReadFile(locate(workDir, includes, name)) },
		})
		if err != nil {
			return nil, err
		}
		res.Removed = written.Removed
	}
	if err := writeTree(res, written, workDir, includes, out); err != nil {
		return nil, err
	}
	return res, nil
}

// defineArgs are the arguments that define the program's symbols.
func (c Config) defineArgs() []string {
	var args []string
	for _, sym := range c.Defines {
		args = append(args, "-D", sym)
	}
	return args
}

// analyze compiles the program with the analysis recording, with its output
// kept out of the program's folder, and reports what it recorded.
func analyze(cfg Config, workDir, base string, includes []string) (*analysis, error) {
	scratch, err := os.MkdirTemp("", "dcrprune-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(scratch) }()
	args := []string{"-q", "-o", filepath.Join(scratch, "image")}
	for _, dir := range includes {
		args = append(args, "-I", dir)
	}
	args = append(args, cfg.defineArgs()...)
	args = append(args, cfg.Options...)
	if cfg.Chip != "" {
		args = append(args, cfg.Chip)
	}
	args = append(args, base)
	p2, p1 := &probe{Graph: &dce.Graph{}}, &probe{Graph: &dce.Graph{}}
	a2, a1 := &compile.Analysis{Graph: p2}, &p1compile.Analysis{Graph: p1}
	var stdout, stderr bytes.Buffer
	if code := cli.Run(args, cli.Env{
		Stdout: &stdout, Stderr: &stderr, Version: "dcrprune", WorkDir: workDir, Clock: time.Now,
		Analysis: a2, AnalysisP1: a1,
	}); code != 0 {
		return nil, fmt.Errorf("the program does not compile:\n%s%s", stdout.String(), stderr.String())
	}
	if p1.touched {
		return &analysis{graph: p1, member: '#', instances: p1Instances(a1.Instances)}, nil
	}
	return &analysis{graph: p2, member: '.', instances: p2Instances(a2.Instances), ownBaud: a2.SetsBaud, guarded: len(a2.Dollars) > 0}, nil
}

// locate is the path of a file as the compile names it: the name itself when it
// is a path, else the file of that name in the program's folder, or in the first
// include folder that has one.
func locate(workDir string, includes []string, name string) string {
	if filepath.IsAbs(name) {
		return name
	}
	for _, dir := range append([]string{workDir}, includes...) {
		path := filepath.Join(dir, name)
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return filepath.Join(workDir, name)
}

// includeFolder is the folder of the output that holds the copy of include
// folder i.
func includeFolder(i int) string { return fmt.Sprintf("include%d", i) }

// within returns path relative to dir, and false when path is not under it.
func within(dir, path string) (string, bool) {
	rel, err := filepath.Rel(dir, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return rel, true
}

// checkEmpty refuses a folder that holds something.
func checkEmpty(dir string) error {
	entries, err := os.ReadDir(dir)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil
	case err != nil:
		return err
	case len(entries) > 0:
		return fmt.Errorf("the output folder %s is not empty", dir)
	}
	return nil
}

// writeTree copies the program's folder and its include folders to out and puts
// the files written over the copies. A file with no place in the output leaves
// the output as it was.
func writeTree(res *Result, written *dceprune.Output, workDir string, includes []string, out string) error {
	paths := make(map[string]string)
	if written != nil {
		for name := range written.Files {
			path := locate(workDir, includes, name)
			dest := ""
			if rel, ok := within(workDir, path); ok {
				dest = filepath.Join(out, rel)
			}
			for i, dir := range includes {
				if rel, ok := within(dir, path); ok && dest == "" {
					dest = filepath.Join(out, includeFolder(i), rel)
				}
			}
			if dest == "" {
				return fmt.Errorf("the file %s is in neither the program's folder nor an include folder", name)
			}
			paths[name] = dest
		}
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	if err := copyTree(workDir, out, out); err != nil {
		return err
	}
	for i, dir := range includes {
		if err := copyTree(dir, filepath.Join(out, includeFolder(i)), out); err != nil {
			return err
		}
	}
	for name, path := range paths {
		if err := os.WriteFile(path, written.Files[name], 0o644); err != nil {
			return err
		}
		rel, _ := filepath.Rel(out, path)
		res.Files = append(res.Files, filepath.ToSlash(rel))
	}
	slices.Sort(res.Files)
	return nil
}

// copyTree copies the regular files under src to dst, leaving out the folder
// skip and the folders whose names begin with a dot.
func copyTree(src, dst, skip string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		if d.IsDir() {
			if path == skip || (path != src && strings.HasPrefix(d.Name(), ".")) {
				return filepath.SkipDir
			}
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		if !d.Type().IsRegular() {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dst, rel), data, 0o644)
	})
}
