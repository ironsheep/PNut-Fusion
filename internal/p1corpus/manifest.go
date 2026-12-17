package p1corpus

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// ManifestName is the name of the manifest file in an area directory.
const ManifestName = "MANIFEST"

// SharedDir is the conventional folder of an area directory that holds the
// shared include data its cases reach.
const SharedDir = "_shared"

// OutPlaceholder stands for an output path in a raw run's arguments. The
// harness replaces it with a path in its staging copy (Run.Argv).
const OutPlaceholder = "{out}"

// Term is a neutral option of a run.
type Term string

// The terms a run may name. Each comment gives the OpenSpin option the term
// stands for; the harness translates a term for the compiler it drives.
const (
	Quiet           Term = "quiet"            // -q: no banner, no text but errors
	Unused          Term = "unused"           // -u: OpenSpin's unused method elimination; PNut-Fusion's own -u is its dead-code removal
	Listing         Term = "listing"          // -v: the verbose listing
	Doc             Term = "doc"              // -d: documentation mode
	Tree            Term = "tree"             // -t: the object file tree only
	Files           Term = "files"            // -f: the list of files read
	Symbols         Term = "symbols"          // -s: the top object's PUB and CON symbols
	DatOnly         Term = "dat-only"         // -c: only the DAT sections
	Eeprom          Term = "eeprom"           // -e: the eeprom image
	Binary          Term = "binary"           // -b: the binary image
	NoPreprocessor  Term = "no-preprocessor"  // -p: the preprocessor disabled
	AltPreprocessor Term = "alt-preprocessor" // -a: the alternative preprocessor rules
	EepromSize      Term = "eeprom-size"      // -M N: the eeprom size; takes a decimal value
	Define          Term = "define"           // -D NAME: a define; takes a value
	Include         Term = "include"          // -I DIR: an include folder; takes a folder relative to the working folder
	Debug           Term = "debug"            // -d of the P2 compiler: DEBUG statements compiled in; no OpenSpin option stands for it
)

// valued reports, for every known term, whether it takes a value.
var valued = map[Term]bool{
	Quiet: false, Unused: false, Listing: false, Doc: false, Tree: false, Files: false,
	Symbols: false, DatOnly: false, Eeprom: false, Binary: false, NoPreprocessor: false,
	AltPreprocessor: false, EepromSize: true, Define: true, Include: true, Debug: false,
}

// Option is one neutral option of a run: a term, and its value if the term
// takes one.
type Option struct {
	Term  Term
	Value string
}

// String returns the option as a manifest writes it.
func (o Option) String() string {
	if valued[o.Term] {
		return string(o.Term) + "=" + o.Value
	}
	return string(o.Term)
}

// Manifest is the parsed manifest of one area directory.
type Manifest struct {
	Name   string   // the file it was read from, for messages
	Cases  []Case   // in file order, which is byte order of their names
	Shared []Shared // in file order, which is byte order of their folders
}

// Case is one case folder and its runs.
type Case struct {
	Name      string      // the folder's name
	Line      int         // the line of its case keyword
	Files     []string    // its committed inputs, slash paths relative to the folder
	Generated []Generated // its inputs that are made, not committed
	Runs      []Run
	// Steps are a multi-error case's certification steps, in the order the
	// reference reports their errors; Stop, when not nil, is its last step,
	// an error the reference reports that PNut-Fusion's compiler must not.
	Steps []Step
	Stop  *Stop
}

// StubDir is the folder of a case folder that holds the stub files a file
// step adds (RewriteFile). A stub is not an input of the case: it is copied
// into the run's working folder only by its step.
const StubDir = "stubs"

// Place is where a step expects the reference's error: a file, as a slash
// path relative to the run's working folder, and a line numbered from 1; Line
// is 0 for an error the reference reports with no place.
type Place struct {
	File string
	Line int
}

// String returns the place as a manifest writes it: file:line, or file.
func (p Place) String() string {
	if p.Line == 0 {
		return p.File
	}
	return p.File + ":" + strconv.Itoa(p.Line)
}

// RewriteKind names how a step rewrites the source.
type RewriteKind string

// The rewrites of a step. Each keeps every file's line count.
const (
	// RewriteBlank empties the lines From to To of the step's file.
	RewriteBlank RewriteKind = "blank"
	// RewriteReplace replaces the one occurrence of Old on line From of the
	// step's file with New.
	RewriteReplace RewriteKind = "replace"
	// RewriteReplaceAll replaces every use of the name Old in the step's file
	// with the numeric literal New.
	RewriteReplaceAll RewriteKind = "replace-all"
	// RewriteFile copies the stub Stub from the case's StubDir into the run's
	// working folder.
	RewriteFile RewriteKind = "file"
)

// Rewrite is the recovery of one step, written as source.
type Rewrite struct {
	Kind     RewriteKind
	From, To int    // blank: the first and last line; replace: From is the line
	Old, New string // replace: the text and its replacement; replace-all: the name and the literal
	Stub     string // file: the stub's name
}

// Step is one step of a multi-error case: the reference's next error must be
// at At, and Rewrite is the recovery that the step then applies to the source.
type Step struct {
	Line    int // the line of its step keyword
	At      Place
	Rewrite Rewrite
}

// StopClass names a class of error that the reference reports once the errors
// before it are repaired, and that PNut-Fusion's compiler rightly never
// reports, since its inputs were incomplete in the source as written.
type StopClass string

// The suppressed classes a stop may name.
const (
	StopLimit      StopClass = "limit"       // a size limit checked after an earlier error
	StopDATAddress StopClass = "dat-address" // a P2 DAT address error after a failed line of unknown size
	StopDATPass2   StopClass = "dat-pass2"   // a P1 DAT pass-2 error after a pass-1 error
	StopCallCount  StopClass = "call-count"  // a call to a failed method header with another count
	// StopBarrier is an error after which no more are collected: an unclosed
	// comment, string or brace, a failed include, a live #error. Unlike the
	// others, the error is in the list, and ends it.
	StopBarrier StopClass = "barrier"
)

var stopClasses = []StopClass{StopLimit, StopDATAddress, StopDATPass2, StopCallCount, StopBarrier}

// Stop is the last step of a multi-error case whose chain ends in a
// suppressed class: the reference's next error must be at At with the
// message Text. A barrier's error is in the case's list.
type Stop struct {
	Line  int // the line of its stop keyword
	At    Place
	Class StopClass
	Text  string
}

// MultiError reports whether the case is a multi-error case: one with steps
// or a stop.
func (c Case) MultiError() bool { return len(c.Steps) > 0 || c.Stop != nil }

// UsesMultiError reports whether any case of the manifest is a multi-error
// case or any run carries max-errors=. A golden area uses none of it.
func (m *Manifest) UsesMultiError() bool {
	for _, c := range m.Cases {
		if c.MultiError() {
			return true
		}
		for _, r := range c.Runs {
			if r.MaxErrors != 0 {
				return true
			}
		}
	}
	return false
}

// Generated is an input a generator makes in the staging copy.
type Generated struct {
	Path      string   // slash path relative to the case folder
	SHA256    string   // the digest the made file must have, lower-case hex
	Generator string   // the generator's name
	Args      []string // the generator's arguments
	Line      int
}

// Run is one compile of a case.
type Run struct {
	Line     int      // the line of its run keyword
	Dir      string   // working folder, slash path relative to the case folder; "" is the case folder
	Top      string   // the file the compiler is given, relative to Dir; "" in a raw run
	Options  []Option // neutral options in the order they are passed; none in a raw run
	Raw      bool     // the run passes RawArgs to the reference compiler verbatim
	RawArgs  []string // a raw run's arguments, which may hold OutPlaceholder
	NoGolden int      // the entry of the defect ledger (LedgerName) that a leg with no golden names; 0 for a leg with one
	// Corrects lists the entries of the defect ledger whose corrected
	// behaviour the run's expected files hold, in the order written; none for
	// a run that PNut-Fusion's compiler must answer as its goldens do.
	Corrects []int
	// MaxErrors is the limit a multi-error run passes PNut-Fusion's compiler
	// as --max-errors; 0, the default, reports every error. A reference is
	// never given it.
	MaxErrors int
}

// Corrected reports whether the run carries corrects=: PNut-Fusion's compiler
// is judged on its expected files where it has them.
func (r Run) Corrected() bool { return len(r.Corrects) > 0 }

// Shared is a folder of include data in an area directory.
type Shared struct {
	Dir   string   // slash path relative to the area directory
	Files []string // slash paths relative to Dir
	Line  int
}

// ID identifies the run within its case: the run as the manifest writes it,
// less its no-golden marker and its corrects= list. A case's runs have
// distinct IDs.
func (r Run) ID() string {
	var parts []string
	if r.Dir != "" {
		parts = append(parts, "dir="+quote(r.Dir))
	}
	if r.MaxErrors != 0 {
		parts = append(parts, "max-errors="+strconv.Itoa(r.MaxErrors))
	}
	if r.Raw {
		parts = append(parts, "raw:")
		for _, a := range r.RawArgs {
			parts = append(parts, quote(a))
		}
		return strings.Join(parts, " ")
	}
	parts = append(parts, quote(r.Top))
	for _, o := range r.Options {
		parts = append(parts, quote(o.String()))
	}
	return strings.Join(parts, " ")
}

// Has reports whether the run names term.
func (r Run) Has(term Term) bool {
	for _, o := range r.Options {
		if o.Term == term {
			return true
		}
	}
	return false
}

// Values returns the values of every option of the run that names term, in
// order. Values(Include) is the run's ordered include list.
func (r Run) Values(term Term) []string {
	var vals []string
	for _, o := range r.Options {
		if o.Term == term {
			vals = append(vals, o.Value)
		}
	}
	return vals
}

// Argv returns a raw run's arguments with every OutPlaceholder replaced by
// out. It returns nil for a run that is not raw.
func (r Run) Argv(out string) []string {
	if !r.Raw {
		return nil
	}
	argv := make([]string, len(r.RawArgs))
	for i, a := range r.RawArgs {
		argv[i] = strings.ReplaceAll(a, OutPlaceholder, out)
	}
	return argv
}

// Case returns the case named name.
func (m *Manifest) Case(name string) (Case, bool) {
	for _, c := range m.Cases {
		if c.Name == name {
			return c, true
		}
	}
	return Case{}, false
}

// RunCount returns the number of runs over every case.
func (m *Manifest) RunCount() int {
	n := 0
	for _, c := range m.Cases {
		n += len(c.Runs)
	}
	return n
}

// ReadFile parses the manifest file at name.
func ReadFile(name string) (*Manifest, error) {
	data, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}
	return Parse(name, bytes.NewReader(data))
}

// Parse reads a manifest from r. name labels its messages. Parse checks
// everything that needs no file system: the syntax, the terms and their
// values, the paths, the order of the entries, that a no-golden marker and
// each entry of a corrects= list is an entry number, and the absence of host
// paths. Whether that entry is in the ledger is a question for the ledger file
// (Manifest.Check). It reports every problem it finds, each prefixed with
// name and line.
func Parse(name string, r io.Reader) (*Manifest, error) {
	p := &parser{m: &Manifest{Name: name}}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		p.line++
		p.parseLine(sc.Text())
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	p.finish()
	if len(p.errs) > 0 {
		return nil, errors.Join(p.errs...)
	}
	return p.m, nil
}

type parser struct {
	m      *Manifest
	line   int
	cur    *Case   // the case whose entry is open, if any
	shared *Shared // the shared folder whose entry is open, if any
	errs   []error
}

func (p *parser) errorf(format string, args ...any) {
	p.errs = append(p.errs, fmt.Errorf("%s:%d: %s", p.m.Name, p.line, fmt.Sprintf(format, args...)))
}

func (p *parser) parseLine(text string) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" || strings.HasPrefix(trimmed, "#") {
		return
	}
	toks, err := tokenize(trimmed)
	if err != nil {
		p.errorf("%v", err)
		return
	}
	switch kw, args := toks[0], toks[1:]; kw {
	case "case":
		p.closeEntry()
		p.parseCase(args)
	case "shared":
		p.closeEntry()
		p.parseShared(args)
	case "file":
		p.parseFile(args)
	case "gen":
		p.parseGen(args)
	case "run":
		p.parseRun(args)
	case "step":
		p.parseStep(args)
	case "stop":
		p.parseStop(args)
	default:
		p.errorf("unknown keyword %q", kw)
	}
}

func (p *parser) parseCase(args []string) {
	if len(args) != 1 {
		p.errorf("case takes one name, got %d tokens", len(args))
		p.cur = &Case{Line: p.line} // takes the entry's lines, kept out of the manifest
		return
	}
	name := args[0]
	if err := checkComponent(name); err != nil {
		p.errorf("case %q: %v", name, err)
		p.cur = &Case{Name: name, Line: p.line} // takes the entry's lines, kept out of the manifest
		return
	}
	if n := len(p.m.Cases); n > 0 && p.m.Cases[n-1].Name >= name {
		p.errorf("case %q follows %q: cases are in byte order, each once", name, p.m.Cases[n-1].Name)
	}
	p.m.Cases = append(p.m.Cases, Case{Name: name, Line: p.line})
	p.cur = &p.m.Cases[len(p.m.Cases)-1]
}

func (p *parser) parseShared(args []string) {
	if len(args) != 1 {
		p.errorf("shared takes one folder, got %d tokens", len(args))
		p.shared = &Shared{Line: p.line} // takes the entry's lines, kept out of the manifest
		return
	}
	dir := args[0]
	if err := checkPath(dir); err != nil {
		p.errorf("shared %q: %v", dir, err)
		p.shared = &Shared{Dir: dir, Line: p.line} // takes the entry's lines, kept out of the manifest
		return
	}
	if n := len(p.m.Shared); n > 0 && p.m.Shared[n-1].Dir >= dir {
		p.errorf("shared %q follows %q: shared folders are in byte order, each once", dir, p.m.Shared[n-1].Dir)
	}
	p.m.Shared = append(p.m.Shared, Shared{Dir: dir, Line: p.line})
	p.shared = &p.m.Shared[len(p.m.Shared)-1]
}

func (p *parser) closeEntry() {
	if p.cur != nil {
		if len(p.cur.Runs) == 0 {
			p.errs = append(p.errs, fmt.Errorf("%s:%d: case %s has no run", p.m.Name, p.cur.Line, p.cur.Name))
		}
		if len(p.cur.Files) == 0 && len(p.cur.Generated) == 0 {
			p.errs = append(p.errs, fmt.Errorf("%s:%d: case %s names no input", p.m.Name, p.cur.Line, p.cur.Name))
		}
	}
	if p.shared != nil && len(p.shared.Files) == 0 {
		p.errs = append(p.errs, fmt.Errorf("%s:%d: shared %s names no file", p.m.Name, p.shared.Line, p.shared.Dir))
	}
	p.cur, p.shared = nil, nil
}

func (p *parser) finish() {
	p.closeEntry()
	cases := map[string]bool{}
	for _, c := range p.m.Cases {
		cases[c.Name] = true
	}
	for _, s := range p.m.Shared {
		if top, _, _ := strings.Cut(s.Dir, "/"); cases[top] {
			p.errs = append(p.errs, fmt.Errorf("%s:%d: shared %s lies in the folder of case %s", p.m.Name, s.Line, s.Dir, top))
		}
	}
	for i := range p.m.Cases {
		p.checkTops(&p.m.Cases[i])
	}
}

// checkTops requires every run's top to be an input the case names, and the
// runs of a case to be distinct.
func (p *parser) checkTops(c *Case) {
	inputs := map[string]bool{}
	for _, f := range c.Files {
		inputs[f] = true
	}
	for _, g := range c.Generated {
		inputs[g.Path] = true
	}
	ids := map[string]int{}
	for _, r := range c.Runs {
		if prev, dup := ids[r.ID()]; dup {
			p.errs = append(p.errs, fmt.Errorf("%s:%d: case %s: run repeats the run of line %d", p.m.Name, r.Line, c.Name, prev))
		}
		ids[r.ID()] = r.Line
		if r.Raw {
			continue
		}
		if top := path.Join(r.Dir, r.Top); !inputs[top] {
			p.errs = append(p.errs, fmt.Errorf("%s:%d: case %s: top %s is not a file or gen of the case", p.m.Name, r.Line, c.Name, top))
		}
	}
}

func (p *parser) parseFile(args []string) {
	if len(args) != 1 {
		p.errorf("file takes one path, got %d tokens", len(args))
		return
	}
	name := args[0]
	if err := checkPath(name); err != nil {
		p.errorf("file %q: %v", name, err)
		return
	}
	switch {
	case p.cur != nil:
		if p.named(name) {
			p.errorf("case %s names %s twice", p.cur.Name, name)
			return
		}
		p.cur.Files = append(p.cur.Files, name)
	case p.shared != nil:
		for _, f := range p.shared.Files {
			if f == name {
				p.errorf("shared %s names %s twice", p.shared.Dir, name)
				return
			}
		}
		p.shared.Files = append(p.shared.Files, name)
	default:
		p.errorf("file outside a case or shared entry")
	}
}

// named reports whether the open case already names rel as a file or gen.
func (p *parser) named(rel string) bool {
	for _, f := range p.cur.Files {
		if f == rel {
			return true
		}
	}
	for _, g := range p.cur.Generated {
		if g.Path == rel {
			return true
		}
	}
	return false
}

var (
	reSHA256    = regexp.MustCompile(`^[0-9a-f]{64}$`)
	reGenerator = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*$`)
	reDecimal   = regexp.MustCompile(`^[0-9]+$`)
)

func (p *parser) parseGen(args []string) {
	if p.cur == nil {
		p.errorf("gen outside a case entry")
		return
	}
	if len(args) < 3 {
		p.errorf("gen takes a path, a sha256 and a generator, got %d tokens", len(args))
		return
	}
	g := Generated{Path: args[0], SHA256: args[1], Generator: args[2], Args: args[3:], Line: p.line}
	if err := checkPath(g.Path); err != nil {
		p.errorf("gen %q: %v", g.Path, err)
		return
	}
	if p.named(g.Path) {
		p.errorf("case %s names %s twice", p.cur.Name, g.Path)
		return
	}
	if !reSHA256.MatchString(g.SHA256) {
		p.errorf("gen %s: %q is not 64 lower-case hex digits", g.Path, g.SHA256)
		return
	}
	if !reGenerator.MatchString(g.Generator) {
		p.errorf("gen %s: %q is not a generator name", g.Path, g.Generator)
		return
	}
	p.cur.Generated = append(p.cur.Generated, g)
}

func (p *parser) parseRun(args []string) {
	if p.cur == nil {
		p.errorf("run outside a case entry")
		return
	}
	r := Run{Line: p.line}
	ok := true
	for len(args) > 0 {
		key, val, isAttr := strings.Cut(args[0], "=")
		if !isAttr || (key != "dir" && key != "no-golden" && key != "corrects" && key != "max-errors") {
			break
		}
		args = args[1:]
		switch key {
		case "max-errors":
			n, err := strconv.Atoi(val)
			switch {
			case r.MaxErrors != 0:
				p.errorf("run names max-errors= twice")
				ok = false
			case err != nil || n < 1 || !reDecimal.MatchString(val):
				p.errorf("run max-errors=%s: a limit is a decimal number from 1; without it every error is reported", val)
				ok = false
			default:
				r.MaxErrors = n
			}
		case "dir":
			if r.Dir != "" {
				p.errorf("run names dir= twice")
				ok = false
			} else if err := checkPath(val); err != nil {
				p.errorf("run dir %q: %v", val, err)
				ok = false
			}
			r.Dir = val
		case "no-golden":
			n, err := strconv.Atoi(val)
			switch {
			case r.NoGolden != 0:
				p.errorf("run names no-golden= twice")
				ok = false
			case err != nil || n < 1:
				p.errorf("run no-golden=%s: not a ledger entry number", val)
				ok = false
			default:
				r.NoGolden = n
			}
		case "corrects":
			if r.Corrected() {
				p.errorf("run names corrects= twice")
				ok = false
				continue
			}
			entries, err := parseEntries(val)
			if err != nil {
				p.errorf("run corrects=%s: %v", val, err)
				ok = false
				continue
			}
			r.Corrects = entries
		}
	}
	switch {
	case len(args) == 0:
		p.errorf("run names no top and no raw:")
		ok = false
	case args[0] == "raw:":
		r.Raw = true
		r.RawArgs = append([]string{}, args[1:]...)
		for _, a := range r.RawArgs {
			if err := checkRawArg(a); err != nil {
				p.errorf("raw argument %q: %v", a, err)
				ok = false
			}
		}
	default:
		r.Top = args[0]
		if err := checkPath(r.Top); err != nil {
			p.errorf("run top %q: %v", r.Top, err)
			ok = false
		}
		for _, tok := range args[1:] {
			opt, err := parseOption(tok)
			if err != nil {
				p.errorf("run option %q: %v", tok, err)
				ok = false
				continue
			}
			r.Options = append(r.Options, opt)
		}
	}
	if ok {
		p.cur.Runs = append(p.cur.Runs, r)
	}
}

var (
	reName    = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	reLiteral = regexp.MustCompile(`^(?:[0-9][0-9_]*|\$[0-9A-Fa-f][0-9A-Fa-f_]*|%[01][01_]*|%%[0-3][0-3_]*)$`)
	reLines   = regexp.MustCompile(`^([0-9]+)(?:-([0-9]+))?$`)
)

// multiErrorEntry returns the open case for a step or a stop, or nil, having
// reported why, when there is none or its stop is already written.
func (p *parser) multiErrorEntry(kw string) *Case {
	switch {
	case p.cur == nil:
		p.errorf("%s outside a case entry", kw)
		return nil
	case p.cur.Stop != nil:
		p.errorf("%s after the stop of line %d: the stop is a case's last step", kw, p.cur.Stop.Line)
		return nil
	}
	return p.cur
}

// parsePlace reads file:line, or file alone for an error with no place.
func parsePlace(tok string) (Place, error) {
	file, line := tok, 0
	if i := strings.LastIndexByte(tok, ':'); i >= 0 && reDecimal.MatchString(tok[i+1:]) {
		n, err := strconv.Atoi(tok[i+1:])
		if err != nil || n < 1 {
			return Place{}, fmt.Errorf("place %q: a line is numbered from 1", tok)
		}
		file, line = tok[:i], n
	}
	if err := checkPath(file); err != nil {
		return Place{}, fmt.Errorf("place %q: %w", tok, err)
	}
	return Place{File: file, Line: line}, nil
}

// parseStep reads one step: step <place> <rewrite>, the rewrite one of
//
//	blank <line>[-<line>]
//	replace <line> <old> <new>
//	replace-all <name> <literal>
//	file <stub>
func (p *parser) parseStep(args []string) {
	c := p.multiErrorEntry("step")
	if c == nil {
		return
	}
	if len(args) < 2 {
		p.errorf("step takes a place and a rewrite, got %d tokens", len(args))
		return
	}
	at, err := parsePlace(args[0])
	if err != nil {
		p.errorf("step %v", err)
		return
	}
	rw := Rewrite{Kind: RewriteKind(args[1])}
	ops := args[2:]
	want := map[RewriteKind]int{RewriteBlank: 1, RewriteReplace: 3, RewriteReplaceAll: 2, RewriteFile: 1}
	n, known := want[rw.Kind]
	switch {
	case !known:
		p.errorf("step rewrite %q: not blank, replace, replace-all or file", args[1])
		return
	case len(ops) != n:
		p.errorf("step %s takes %d tokens, got %d", rw.Kind, n, len(ops))
		return
	}
	switch rw.Kind {
	case RewriteBlank:
		m := reLines.FindStringSubmatch(ops[0])
		if m == nil {
			p.errorf("step blank %q: lines are <line> or <first>-<last>", ops[0])
			return
		}
		rw.From, _ = strconv.Atoi(m[1])
		rw.To = rw.From
		if m[2] != "" {
			rw.To, _ = strconv.Atoi(m[2])
		}
		if rw.From < 1 || rw.To < rw.From {
			p.errorf("step blank %s: lines are numbered from 1, the first before the last", ops[0])
			return
		}
	case RewriteReplace:
		line, err := strconv.Atoi(ops[0])
		switch {
		case err != nil || line < 1 || !reDecimal.MatchString(ops[0]):
			p.errorf("step replace %q: not a line number", ops[0])
			return
		case ops[1] == "":
			p.errorf("step replace: the text replaced is empty")
			return
		case strings.ContainsAny(ops[1]+ops[2], "\r\n"):
			p.errorf("step replace: a line break would change the line count")
			return
		}
		rw.From, rw.To, rw.Old, rw.New = line, line, ops[1], ops[2]
	case RewriteReplaceAll:
		if !reName.MatchString(ops[0]) {
			p.errorf("step replace-all %q: not a name", ops[0])
			return
		}
		if !reLiteral.MatchString(ops[1]) {
			p.errorf("step replace-all %s %q: the replacement is a numeric literal, never a name", ops[0], ops[1])
			return
		}
		rw.Old, rw.New = ops[0], ops[1]
	case RewriteFile:
		if err := checkComponent(ops[0]); err != nil {
			p.errorf("step file %q: %v", ops[0], err)
			return
		}
		rw.Stub = ops[0]
	}
	c.Steps = append(c.Steps, Step{Line: p.line, At: at, Rewrite: rw})
}

// parseStop reads the stop: stop <place> <class> <text>.
func (p *parser) parseStop(args []string) {
	c := p.multiErrorEntry("stop")
	if c == nil {
		return
	}
	if len(args) != 3 {
		p.errorf("stop takes a place, a class and the reference's text, got %d tokens", len(args))
		return
	}
	at, err := parsePlace(args[0])
	if err != nil {
		p.errorf("stop %v", err)
		return
	}
	class := StopClass(args[1])
	if !slices.Contains(stopClasses, class) {
		p.errorf("stop class %q: not one of %v", args[1], stopClasses)
		return
	}
	if strings.TrimSpace(args[2]) == "" {
		p.errorf("stop: the reference's text is empty")
		return
	}
	c.Stop = &Stop{Line: p.line, At: at, Class: class, Text: args[2]}
}

func parseOption(tok string) (Option, error) {
	name, val, hasVal := strings.Cut(tok, "=")
	term := Term(name)
	takes, known := valued[term]
	switch {
	case !known:
		return Option{}, errors.New("not a neutral term")
	case takes && (!hasVal || val == ""):
		return Option{}, fmt.Errorf("%s takes a value", name)
	case !takes && hasVal:
		return Option{}, fmt.Errorf("%s takes no value", name)
	}
	switch term {
	case EepromSize:
		if !reDecimal.MatchString(val) {
			return Option{}, errors.New("the eeprom size is a decimal number")
		}
	case Include:
		if err := checkRelative(val); err != nil {
			return Option{}, err
		}
	}
	return Option{Term: term, Value: val}, nil
}

// parseEntries reads a comma-separated list of ledger entry numbers, each
// positive and named once.
func parseEntries(val string) ([]int, error) {
	var entries []int
	for _, field := range strings.Split(val, ",") {
		n, err := strconv.Atoi(field)
		if err != nil || n < 1 || !reDecimal.MatchString(field) {
			return nil, fmt.Errorf("%q is not a ledger entry number", field)
		}
		if slices.Contains(entries, n) {
			return nil, fmt.Errorf("entry %d is named twice", n)
		}
		entries = append(entries, n)
	}
	return entries, nil
}

// checkComponent requires name to be one ordinary path component.
func checkComponent(name string) error {
	if strings.Contains(name, "/") {
		return errors.New("a case name is one folder, with no slash")
	}
	return checkPath(name)
}

// checkPath requires a slash path in clean form, relative and inside its
// folder, with no hidden component.
func checkPath(p string) error {
	if p == "" {
		return errors.New("empty path")
	}
	if strings.Contains(p, `\`) {
		return errors.New("paths are written with slashes")
	}
	if path.IsAbs(p) || !isLocal(p) {
		return errors.New("not a path inside its folder")
	}
	if path.Clean(p) != p {
		return errors.New("not in clean form")
	}
	for _, comp := range strings.Split(p, "/") {
		if strings.HasPrefix(comp, ".") {
			return errors.New("hidden component")
		}
	}
	return nil
}

// checkRelative requires a relative slash path in clean form; unlike
// checkPath it may climb out of its folder with leading .. components.
func checkRelative(p string) error {
	if p == "" {
		return errors.New("empty path")
	}
	if strings.Contains(p, `\`) {
		return errors.New("paths are written with slashes")
	}
	if path.IsAbs(p) || isHostPath(p) {
		return errors.New("a host path")
	}
	if path.Clean(p) != p {
		return errors.New("not in clean form")
	}
	return nil
}

func isLocal(p string) bool {
	for _, comp := range strings.Split(p, "/") {
		if comp == ".." || comp == "" {
			return false
		}
	}
	return true
}

var reDrive = regexp.MustCompile(`^[A-Za-z]:([/\\]|$)`)

// isHostPath reports whether s is a path into the host's file system rather
// than one relative to the staging copy: absolute in POSIX or Windows form,
// or under a home folder.
func isHostPath(s string) bool {
	return strings.HasPrefix(s, "/") || strings.HasPrefix(s, `\`) || strings.HasPrefix(s, "~") ||
		reDrive.MatchString(s)
}

// checkRawArg rejects a raw argument that holds a host path, alone or after
// an option letter (-o/tmp/x), and any placeholder but OutPlaceholder.
func checkRawArg(a string) error {
	candidates := []string{a}
	if len(a) > 2 && a[0] == '-' {
		candidates = append(candidates, a[2:])
	}
	for _, c := range candidates {
		if isHostPath(c) {
			return fmt.Errorf("a host path; write an output path as %s", OutPlaceholder)
		}
	}
	if strings.Contains(strings.ReplaceAll(a, OutPlaceholder, ""), "{") {
		return fmt.Errorf("the only placeholder is %s", OutPlaceholder)
	}
	return nil
}

// tokenize splits a line into tokens separated by blanks. A token that begins
// with a double quote is a Go string literal.
func tokenize(line string) ([]string, error) {
	var toks []string
	for {
		line = strings.TrimLeft(line, " \t")
		if line == "" {
			return toks, nil
		}
		if line[0] == '"' {
			lit, err := strconv.QuotedPrefix(line)
			if err != nil {
				return nil, fmt.Errorf("bad quoted token at %q", line)
			}
			s, err := strconv.Unquote(lit)
			if err != nil {
				return nil, fmt.Errorf("bad quoted token %s", lit)
			}
			line = line[len(lit):]
			if line != "" && line[0] != ' ' && line[0] != '\t' {
				return nil, fmt.Errorf("quoted token %s runs into %q", lit, line)
			}
			toks = append(toks, s)
			continue
		}
		end := strings.IndexAny(line, " \t")
		if end < 0 {
			end = len(line)
		}
		toks = append(toks, line[:end])
		line = line[end:]
	}
}

// quote returns s as a token: bare when that reads back as s, else a Go
// string literal.
func quote(s string) string {
	if s == "" || strings.ContainsAny(s, " \t\"") || strconv.Quote(s) != `"`+s+`"` {
		return strconv.Quote(s)
	}
	return s
}
