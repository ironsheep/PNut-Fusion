// Package unused compiles a P1 program as OpenSpin does under -u: it compiles
// the program once, finds from that compile's image which methods no call
// reaches and which objects then have no method left, and compiles the
// program again without them. The report is what OpenSpin prints of what the
// second compile left out (OpenSpin d1991aa CompileSpin.cpp:599-723).
//
// The two compiles are walks of the program (internal/p1/program) with the
// first's settings and the second's removal set: the second takes the methods
// each object keeps (Config.Keep) and the objects it drops to their interfaces
// (Config.Drop). The set is found as OpenSpin finds it, from the image of the
// first compile and the files of its tree, at OpenSpin's granularity, without
// the mistakes the defect ledger records of it (analyse).
package unused

import (
	"fmt"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/p1/compile"
	"github.com/ironsheep/PNut-Fusion/internal/p1/objfile"
	"github.com/ironsheep/PNut-Fusion/internal/p1/program"
)

// methodListLimit is the most methods the report names (OpenSpin d1991aa
// PropellerCompiler.cpp:1410); the count stops there too.
const methodListLimit = 1024

// Report is what the second compile left out of the program.
type Report struct {
	// Objects are the files the top object's OBJ lines name that it took as
	// interfaces only, as written, one for each such line.
	Objects []string
	// Methods are the methods left out of each object compiled, as
	// "file.method": the object's file without ".spin", and the method as
	// declared. An object is compiled for each place the tree names its file,
	// so its methods are named for each.
	Methods []string
	// Saved is the bytes the top object's image lost.
	Saved int
}

// Nothing reports whether the second compile left nothing out: its top object
// is no smaller.
func (r *Report) Nothing() bool { return r.Saved <= 0 }

// Lines returns the lines OpenSpin prints of the removal, without their line
// endings. verbose adds the names of the objects and methods left out, as
// OpenSpin's -v does.
func (r *Report) Lines(verbose bool) []string {
	lines := []string{"Unused Method Elimination:"}
	if r.Nothing() {
		return append(lines, "Nothing removed.", dashes(26))
	}
	if verbose {
		if len(r.Objects) > 0 {
			lines = append(append(lines, "Unused Objects:"), r.Objects...)
		}
		if len(r.Methods) > 0 {
			lines = append(append(lines, "Unused Methods:"), r.Methods...)
		}
		if len(r.Objects) > 0 || len(r.Methods) > 0 {
			lines = append(lines, dashes(15))
		}
	}
	return append(lines,
		fmt.Sprintf("%5d methods removed", len(r.Methods)),
		fmt.Sprintf("%5d objects removed", len(r.Objects)),
		fmt.Sprintf("%5d bytes saved", r.Saved),
		dashes(26))
}

func dashes(n int) string { return strings.Repeat("-", n) }

// Compile compiles the program cfg names with its unused methods and objects
// left out. The result is the second compile's, but for its Messages, which
// are the first compile's: both compiles begin from the defines cfg gives, so
// the preprocessor says the same of every file the second reads, and each
// message is said once. OpenSpin begins the second from the defines the first
// ended with, so it says its messages twice and warns of each define it makes
// again (ledger entries 44 and 39, D10). cfg.Reached is told of the second
// compile's walk alone, and cfg.Keep and cfg.Drop are not read.
//
// An error of either compile ends it: the result then holds the messages of
// the first.
func Compile(cfg program.Config) (*program.Result, *Report, error) {
	first := cfg
	first.Reached = nil
	first.SkipSizeCheck = true
	first.Keep, first.Drop = nil, nil
	one, err := program.Compile(first)
	if err != nil {
		return one, nil, err
	}
	img := one.Top.File.Program
	set, err := newRemoval(one.Top, img)
	if err != nil {
		return one, nil, err
	}

	second := cfg
	second.OpensBefore = len(one.Opened)
	second.SkipSizeCheck = false
	second.Keep, second.Drop = set.keep, set.drop
	var methods []string
	second.Compiled = func(o *program.Object) { methods = appendLeftOut(methods, o) }
	two, err := program.Compile(second)
	two.Messages = one.Messages
	if err != nil {
		return two, nil, err
	}
	rep := &Report{
		Objects: two.Top.Dropped,
		Methods: methods,
		Saved:   len(img) - len(two.Top.File.Program),
	}
	return two, rep, nil
}

// removal is the set of methods and objects the second compile leaves out.
type removal struct {
	use *usage
	// interfaces are the constants of each object file, by the file's name
	// without ".spin": what an object taken as its interface only still gives
	// its parent.
	interfaces map[string]objfile.Interface
	// methods are the names of each object file's methods, in upper case, by
	// the file's name without ".spin", in the order of the object's table.
	methods map[string][]string
}

// newRemoval scans the image img of the first compile of top.
func newRemoval(top *program.Object, img []byte) (*removal, error) {
	r := &removal{interfaces: map[string]objfile.Interface{}, methods: map[string][]string{}}
	var starts []start
	objects := map[*program.Object]*compiled{}
	var visit func(o *program.Object) *compiled
	visit = func(o *program.Object) *compiled {
		if s, ok := objects[o]; ok {
			return s
		}
		file := stripSpin(o.Name)
		s := &compiled{file: file, codeEnd: codeEnds(o)}
		objects[o] = s
		for _, d := range o.Names.Objects {
			if d.File < len(o.Children) {
				s.decls = append(s.decls, childDecl{first: d.First, count: d.Count, child: visit(o.Children[d.File])})
			}
		}
		for _, c := range o.Children {
			visit(c)
		}
		if _, ok := r.interfaces[file]; !ok {
			r.interfaces[file] = o.File.Interface
			for _, m := range o.Methods {
				r.methods[file] = append(r.methods[file], m.Key())
			}
		}
		starts = appendStarts(starts, file, o)
		return s
	}
	use, err := analyse(img, visit(top), starts)
	if err != nil {
		return nil, err
	}
	r.use = use
	return r, nil
}

// codeEnds returns, for each entry of the method table of o, where the code
// of the method ends and its strings begin, from the object's start.
func codeEnds(o *program.Object) []int {
	n := 0
	for _, m := range o.Methods {
		n = max(n, m.Index)
	}
	ends := make([]int, n)
	for _, m := range o.Methods {
		if m.Index > 0 {
			ends[m.Index-1] = m.CodeEnd
		}
	}
	return ends
}

// appendStarts adds to starts the methods the object o, of file file, starts
// in a cog, each once.
func appendStarts(starts []start, file string, o *program.Object) []start {
	for _, e := range o.Edges {
		if e.Kind != compile.CogSpin {
			continue
		}
		for _, m := range o.Methods {
			if m.Key() != e.Callee {
				continue
			}
			s := start{file: file, method: m.Index}
			if !containsStart(starts, s) {
				starts = append(starts, s)
			}
		}
	}
	return starts
}

func containsStart(starts []start, s start) bool {
	for _, t := range starts {
		if t == s {
			return true
		}
	}
	return false
}

// keep returns the methods of the object of file file that a call reaches:
// those of the first object entered under the file's name, if it has any
// method marked, and none otherwise.
func (r *removal) keep(_ program.Key, file string) compile.MethodSet {
	set := compile.MethodSet{}
	o := r.use.byName(stripSpin(file))
	if o == nil || o.marked == 0 {
		return set
	}
	// The first compile kept every method, so the object's table lists the
	// file's methods in the order of the file's: a method is kept when the
	// entry of the same place is marked.
	for i, key := range r.methods[stripSpin(file)] {
		if i < len(o.called) && o.called[i] {
			set[key] = true
		}
	}
	return set
}

// drop decides whether the object of the file an OBJ line names, as written,
// is taken as its interface only: it is when no method of it is marked. Its
// interface is what the first compile made of the file, which is looked up
// by its name without ".spin", as the interfaces are kept. OpenSpin looks the
// written name up as it is, so a name written with ".spin" finds no
// interface, and a constant of the child it names is then undefined (ledger
// entry 3).
func (r *removal) drop(_ program.Key, file string) (objfile.Interface, bool) {
	if o := r.use.byName(stripSpin(file)); o != nil && o.marked > 0 {
		return nil, false
	}
	return r.interfaces[stripSpin(file)].Constants(), true
}

// appendLeftOut adds to list the methods the compile of o left out, named as
// the report names them. It is given each compile of each object, so a file
// compiled for each parent that names it is named for each, with the methods
// that compile left out.
func appendLeftOut(list []string, o *program.Object) []string {
	for _, m := range o.Methods {
		if m.Index == 0 && len(list) < methodListLimit {
			list = append(list, stripSpin(o.Name)+"."+m.Name)
		}
	}
	return list
}
