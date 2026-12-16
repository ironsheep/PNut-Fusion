package prune

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
)

// maxName is the length of the longest name either chip accepts.
const maxName = 30

// file is a source file being written out.
type file struct {
	name   string
	lines  []string
	masks  []string
	depth  []int // the depth of brace comment each line starts in
	del    []bool
	repl   map[int]string // a line written in place of itself
	drop   map[int]map[string]bool
	uses   []use
	top    []string // lines to put before the first
	taken  map[string]bool
	names  map[string]string // the name given to each object constant used
	hasTop bool
	// enc is how the file's bytes are text, and sep the line end it is cut at, as
	// the compiler cuts it: CRLF, else LF, else CR.
	enc encoding
	sep string
}

// use is a place where kept text names a constant of a dropped object.
type use struct {
	line, start, end int
	inst             *Instance
	constant         *Constant
	name             string
}

type writer struct {
	in    Input
	files map[string]*file
}

// Write writes the removal in out, and the files it changes. A construct it
// cannot write is an *UnwritableError; there is then no Output.
func Write(in Input) (*Output, error) {
	if in.Result == nil || in.Read == nil || (in.Member != '.' && in.Member != '#') {
		return nil, errors.New("prune: a Result, a Read and a Member are needed")
	}
	w := &writer{in: in, files: make(map[string]*file)}
	removed := in.Result.Report().Removed
	if err := w.delete(removed); err != nil {
		return nil, err
	}
	if err := w.constants(); err != nil {
		return nil, err
	}
	if err := w.bauds(); err != nil {
		return nil, err
	}
	out := &Output{Files: make(map[string][]byte), Removed: removed}
	for _, name := range w.names() {
		data, err := w.files[name].render()
		if err != nil {
			return nil, err
		}
		out.Files[name] = data
	}
	return out, nil
}

// names are the files written, sorted.
func (w *writer) names() []string {
	var names []string
	for n, f := range w.files {
		if f.changed() {
			names = append(names, n)
		}
	}
	slices.Sort(names)
	return names
}

func (f *file) changed() bool {
	return slices.Contains(f.del, true) || len(f.repl) > 0 || len(f.drop) > 0 || len(f.uses) > 0 || f.hasTop
}

// load reads a file once.
func (w *writer) load(name string) (*file, error) {
	if f := w.files[name]; f != nil {
		return f, nil
	}
	data, err := w.in.Read(name)
	if err != nil {
		return nil, fmt.Errorf("prune: reading %s: %w", name, err)
	}
	text, enc := decode(data)
	if !enc.utf16 && strings.IndexByte(text, 0) >= 0 {
		return nil, unwritable(dce.Pos{File: name, Line: 1}, "a source file with NUL bytes")
	}
	sep := "\r"
	switch {
	case strings.Contains(text, "\r\n"):
		sep = "\r\n"
	case strings.Contains(text, "\n"):
		sep = "\n"
	}
	f := &file{name: name, enc: enc, sep: sep, lines: strings.Split(text, sep), repl: make(map[int]string),
		drop: make(map[int]map[string]bool), names: make(map[string]string)}
	f.masks = make([]string, len(f.lines))
	f.depth = make([]int, len(f.lines))
	f.del = make([]bool, len(f.lines))
	depth := 0
	for i, l := range f.lines {
		f.depth[i] = depth
		f.masks[i], depth = maskLine(l, depth)
	}
	w.files[name] = f
	return f, nil
}

// delete marks the lines of every removed item, and rewrites the lines of the
// variables a kept statement loses.
func (w *writer) delete(items []dce.Item) error {
	type span struct {
		f    *file
		a, b int // zero-based lines, inclusive
		item dce.Item
	}
	var spans []span
	for _, it := range items {
		switch it.Node.Kind {
		case dce.Method, dce.DatRegion, dce.VarStatement, dce.Instance, dce.Variable:
		default:
			return unwritable(it.At.Pos(), "a removed %s", it.Node.Kind)
		}
		f, err := w.load(it.At.File)
		if err != nil {
			return err
		}
		a, b := it.At.Line-1, max(it.At.End, it.At.Line)-1
		if a < 0 || b >= len(f.lines) {
			return unwritable(it.At.Pos(), "%s %s outside its file", it.Node.Kind, it.Node.Name)
		}
		if it.Node.Kind == dce.Instance {
			// An OBJ declaration's continuation lines are part of it.
			for b < len(f.lines)-1 && continues(f.masks[b]) {
				b++
			}
		}
		if it.Node.Kind == dce.Variable {
			if continues(f.masks[a]) || a > 0 && continues(f.masks[a-1]) {
				return unwritable(it.At.Pos(), "variable %s declared in a list continued over lines", it.Node.Name)
			}
			if f.drop[a] == nil {
				f.drop[a] = make(map[string]bool)
			}
			f.drop[a][it.Node.Name] = true
			continue
		}
		spans = append(spans, span{f, a, b, it})
	}
	for _, s := range spans {
		at := s.item.At.Pos()
		if s.a > 0 && continues(s.f.masks[s.a-1]) {
			return unwritable(at, "a removed %s that continues the line before it", s.item.Node.Kind)
		}
		if s.item.Node.Kind != dce.Method && s.item.Node.Kind != dce.DatRegion && continues(s.f.masks[s.b]) {
			return unwritable(at, "a removed %s on a line that continues on the next", s.item.Node.Kind)
		}
		for i := s.a; i <= s.b; i++ {
			s.f.del[i] = true
		}
	}
	for _, s := range spans {
		w.keepKeyword(s.f, s.a)
	}
	for _, f := range w.files {
		for line, names := range f.drop {
			if f.del[line] {
				delete(f.drop, line)
				continue
			}
			if _, _, ok := dropDeclarators(f.lines[line], f.masks[line], names); !ok {
				return unwritable(dce.Pos{File: f.name, Line: line + 1}, "VAR declaration of %s it cannot split", joinNames(names))
			}
		}
	}
	return nil
}

func joinNames(set map[string]bool) string {
	names := make([]string, 0, len(set))
	for n := range set {
		names = append(names, n)
	}
	slices.Sort(names)
	return strings.Join(names, ", ")
}

// keepKeyword keeps the OBJ, VAR or DAT keyword that the first line of a
// deleted run holds, alone, when what follows the run still belongs to its block.
func (w *writer) keepKeyword(f *file, a int) {
	word, col := leadWord(f.masks[a])
	if word != "OBJ" && word != "VAR" && word != "DAT" {
		return
	}
	end := a
	for end+1 < len(f.lines) && f.del[end+1] {
		end++
	}
	next := end + 1
	for next < len(f.lines) && (blank(f.masks[next]) || f.del[next]) {
		next++
	}
	if next >= len(f.lines) {
		return
	}
	if lead, _ := leadWord(f.masks[next]); blocks[lead] {
		return
	}
	f.del[a] = false
	text := f.lines[a][:col+len(word)]
	if strings.HasSuffix(f.lines[a], "\r") {
		text += "\r"
	}
	f.repl[a] = text
}

// instance finds the declaration of the symbol name in the object parent.
func (w *writer) instance(parent dce.Key, name string) *Instance {
	for i := range w.in.Instances {
		if in := &w.in.Instances[i]; in.Parent == parent && in.Name == name {
			return in
		}
	}
	return nil
}

// constants finds, in the text the removal keeps, every use of a constant of a
// dropped object, and gives it a name in the object that declares the line.
func (w *writer) constants() error {
	dropped := w.in.Result.Dropped()
	for _, n := range dropped {
		inst := w.instance(n.Key, n.Name)
		if inst == nil {
			return unwritable(dce.Pos{}, "dropped object %s, of which the analysis recorded no interface", n.Name)
		}
		f, err := w.load(inst.File)
		if err != nil {
			return err
		}
		by := make(map[string]*Constant, len(inst.Constants))
		for i := range inst.Constants {
			c := &inst.Constants[i]
			if _, dup := by[c.Name]; !dup {
				by[c.Name] = c
			}
		}
		for i, m := range f.masks {
			if f.del[i] {
				continue
			}
			f.uses = append(f.uses, w.findUses(m, i, inst, by)...)
		}
	}
	for _, f := range w.files {
		if len(f.uses) == 0 {
			continue
		}
		if err := f.assignNames(); err != nil {
			return err
		}
	}
	return nil
}

// findUses finds the uses of the constants by of the object inst declares in a
// masked line.
func (w *writer) findUses(m string, line int, inst *Instance, by map[string]*Constant) []use {
	var out []use
	for i := 0; i < len(m); {
		if !isWord(m[i]) {
			i++
			continue
		}
		j := wordAt(m, i)
		if isNameStart(m[i]) && strings.EqualFold(m[i:j], inst.Name) && !afterMemberDot(m, i) {
			k := j
			for k < len(m) && (m[k] == ' ' || m[k] == '\t') {
				k++
			}
			if k < len(m) && m[k] == w.in.Member {
				k++
				for k < len(m) && (m[k] == ' ' || m[k] == '\t') {
					k++
				}
				if k < len(m) && isNameStart(m[k]) {
					e := wordAt(m, k)
					if c := by[strings.ToUpper(m[k:e])]; c != nil {
						out = append(out, use{line: line, start: i, end: e, inst: inst, constant: c})
						i = e
						continue
					}
				}
			}
		}
		i = j
	}
	return out
}

// assignNames gives each use of the file a name, and writes the CON lines that
// define the names at the top of the file. A name is the constant's own, unless
// the file holds that word elsewhere, then the object's symbol and the name,
// then a number after that.
func (f *file) assignNames() error {
	f.taken = make(map[string]bool)
	for i, l := range f.lines {
		text := l
		for _, u := range f.uses {
			if u.line == i {
				text = text[:u.start] + strings.Repeat(" ", u.end-u.start) + text[u.end:]
			}
		}
		words(text, f.taken)
	}
	fresh := func(hint string) string {
		hint = strings.ToUpper(hint)
		name := hint[:min(len(hint), maxName)]
		for n := 2; f.taken[name]; n++ {
			suffix := "_" + strconv.Itoa(n)
			name = hint[:min(len(hint), maxName-len(suffix))] + suffix
		}
		f.taken[name] = true
		return name
	}
	slices.SortStableFunc(f.uses, func(a, b use) int {
		if a.line != b.line {
			return a.line - b.line
		}
		return a.start - b.start
	})
	var lines []string
	for i := range f.uses {
		u := &f.uses[i]
		key := u.inst.Name + "\x00" + u.constant.Name
		name, done := f.names[key]
		if !done {
			name = u.constant.Name
			if f.taken[name] {
				name = fresh(u.inst.Name + "_" + u.constant.Name)
			} else {
				f.taken[name] = true
			}
			src, err := u.constant.Source(name, fresh)
			if err != nil {
				return unwritable(dce.Pos{File: f.name, Line: u.line + 1}, "constant %s of dropped object %s: %v",
					u.constant.Name, u.inst.Name, err)
			}
			f.names[key] = name
			lines = append(lines, src...)
		}
		u.name = name
	}
	f.top = append(f.top, lines...)
	f.hasTop = true
	return nil
}

// bauds writes, into the object that declares the last of its OBJ lines to set
// DOWNLOAD_BAUD, the value a dropped one set: the objects compiled after the
// line took the value from it. An object that sets it itself takes no other.
func (w *writer) bauds() error {
	dropped := make(map[[2]string]bool)
	for _, n := range w.in.Result.Dropped() {
		dropped[[2]string{string(n.Key), n.Name}] = true
	}
	last := make(map[dce.Key]*Instance)
	var order []dce.Key
	for i := range w.in.Instances {
		in := &w.in.Instances[i]
		if _, seen := last[in.Parent]; !seen {
			order = append(order, in.Parent)
			last[in.Parent] = nil
		}
		if in.Baud != nil {
			last[in.Parent] = in
		}
	}
	for _, parent := range order {
		in := last[parent]
		if in == nil || !dropped[[2]string{string(in.Parent), in.Name}] || (w.in.OwnBaud != nil && w.in.OwnBaud(parent)) {
			continue
		}
		f, err := w.load(in.File)
		if err != nil {
			return err
		}
		f.top = append(f.top, "  DOWNLOAD_BAUD = "+strconv.FormatUint(uint64(*in.Baud), 10))
		f.hasTop = true
	}
	return nil
}

// render is the file's new bytes.
func (f *file) render() ([]byte, error) {
	var out []string
	byLine := make(map[int][]use)
	for _, u := range f.uses {
		byLine[u.line] = append(byLine[u.line], u)
	}
	// The CON block goes before the first line that is not a comment or blank, so
	// that a version tag in the comments before it still comes first.
	first := slices.IndexFunc(f.masks, func(m string) bool { return !blank(m) })
	if first < 0 {
		first = len(f.lines)
	}
	for i, l := range f.lines {
		if i == first && f.hasTop {
			out = append(out, "CON")
			out = append(out, f.top...)
			out = append(out, "")
		}
		if f.del[i] {
			continue
		}
		text := l
		for _, u := range slices.Backward(byLine[i]) {
			text = text[:u.start] + u.name + text[u.end:]
		}
		if names := f.drop[i]; names != nil {
			masked, _ := maskLine(text, f.depth[i])
			rest, empty, ok := dropDeclarators(text, masked, names)
			if !ok {
				return nil, unwritable(dce.Pos{File: f.name, Line: i + 1}, "VAR declaration of %s it cannot split", joinNames(names))
			}
			if empty {
				// Nothing of the line is kept but a VAR keyword, which the
				// lines after it in the block may need.
				word, col := leadWord(masked)
				if word != "VAR" {
					continue
				}
				rest = text[:col+len(word)]
				if strings.HasSuffix(text, "\r") {
					rest += "\r"
				}
			}
			text = rest
		}
		if r, ok := f.repl[i]; ok {
			text = r
		}
		out = append(out, text)
	}
	if first >= len(f.lines) && f.hasTop {
		out = append(append(append(out, "CON"), f.top...), "")
	}
	return f.enc.encode(strings.Join(out, f.sep)), nil
}
