package preproc

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/diag"
	"github.com/ironsheep/PNut-Fusion/internal/jsstr"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// Texts of diagnostics that more than one directive can give. PNut's own
// wording is kept, "preceeded" included, so that a build log reads the same
// from either compiler.
const (
	msgMissingConditional = "Must be preceeded by #IFDEF or #IFNDEF"
	msgExpectedSymbol     = "Expected a preprocessor symbol"
	msgExpectedEndif      = "Expected #ENDIF"
	msgUnsupportedIf      = "#if is not a supported preprocessor directive — use #ifdef or #ifndef"
	msgUnsupportedElseif  = "#elseif is not a supported preprocessor directive — use #elseifdef or #elseifndef"
)

// unsupportedVersion is a version a header can select but this compiler
// does not compile, because PNut changed its data structures after it.
const unsupportedVersion = 44

// pass is the preprocessing of one document: its symbols, the conditionals
// open at the line being read, what the comments it has seen decide, and the
// lines it has produced.
type pass struct {
	r    *run
	d    *source.Document
	raw  []string
	syms *symbols

	// builtin holds the names of the predefined symbols, which #undef refuses
	// to remove.
	builtin map[string]bool
	// cmdLine holds the symbols defined from outside the file, with -D or by
	// another file's #pragma exportdef, which conditionals on them note.
	cmdLine []string
	incDirs []string
	nest    []*conditional

	// Comment tracking. Only a { or {{ in column 0 starts a comment here.
	gathering bool // header comments are still being collected
	header    []source.Line
	inDoc     bool // inside a {{ }} comment
	inNonDoc  bool // inside a { } comment
	depth     int  // nesting depth of that comment
	required  int  // the version a header selects, 0 for none

	// replace is a stand-in for the line being emitted, a directive as a
	// comment. It is used by the next line that is emitted, not necessarily
	// the line that set it.
	replace string

	out   []source.Line
	fatal bool
}

func newPass(r *run, d *source.Document, raw []string) *pass {
	p := &pass{r: r, d: d, raw: raw, syms: newSymbols(), builtin: make(map[string]bool), gathering: true}
	p.predefine()
	for _, dir := range r.env.IncludeDirs {
		p.addIncludeDir(dir)
	}
	for _, name := range r.defines {
		p.syms.define(name, "1", false)
		p.cmdLine = append(p.cmdLine, name)
	}
	return p
}

// predefine defines the symbols every file has. The date and time are those
// of the moment this file was begun, so files of one compile can differ.
func (p *pass) predefine() {
	env := &p.r.env
	var now = env.now()
	for _, s := range []struct {
		name, value string
		text        bool // stands for text, as well as being present
		skip        bool
	}{
		{name: "__propeller__", value: "1"},
		{name: "__P2__", value: "1"},
		{name: "__propeller2__", value: "1"},
		{name: "__PNUT_TS__", value: "1"},
		{name: "__PNUT_FUSION__", value: "1"},
		{name: "__DATE__", value: now.Format("2006-01-02"), text: true},
		{name: "__FILE__", value: p.d.Base, text: true},
		{name: "__TIME__", value: now.Format("15:04"), text: true},
		{name: "__VERSION__", value: env.Version, text: true, skip: env.Version == ""},
		{name: "__DEBUG__", value: "1", skip: !env.Debug},
	} {
		if s.skip {
			continue
		}
		p.syms.define(s.name, s.value, s.text)
		p.builtin[jsstr.ToUpper(s.name)] = true
	}
}

// addIncludeDir adds an -I folder to the ones this file's #include searches.
// A folder that is not absolute is taken as it stands if it exists, else
// relative to the file's own folder. The file's own folder is not added,
// since it is searched anyway.
func (p *pass) addIncludeDir(dir string) {
	found := dir
	if !jsstr.IsAbs(dir) && !p.r.env.Tree.Exists(dir) {
		found = jsstr.Join(p.d.Dir, dir)
	}
	if strings.HasSuffix(p.d.Dir, dir) {
		return
	}
	if p.r.env.Tree.Exists(found) {
		p.incDirs = append(p.incDirs, found)
	}
}

// report records a diagnostic against line number num of this file. An error
// makes the pass fail when it ends.
func (p *pass) report(num int, text string, warning bool) {
	severity := diag.Error
	if warning {
		severity = diag.Warning
	}
	p.r.diags = append(p.r.diags, diag.Diagnostic{File: p.d.Spec(), Line: num, Severity: severity, Msg: text})
	if !warning {
		p.fatal = true
	}
}

func (p *pass) emit(text string, idx int) {
	p.out = append(p.out, source.Line{Text: text, Num: idx + 1, File: p.d.ID})
}

// recordComment keeps a comment line while the header is being read, for the
// version tag.
func (p *pass) recordComment(text string, idx int) {
	if p.gathering {
		p.header = append(p.header, source.Line{Text: text, Num: idx + 1, File: p.d.ID})
	}
}

// lineState is what the reading of one line decides about it.
type lineState struct {
	cur    string        // the text, which a comment or a directive can change
	skip   bool          // the line is not emitted
	force  bool          // the line is emitted even on a side that does not emit
	insert []source.Line // lines emitted after it, skipped or not
}

// preprocess reads the file's lines in order and produces the document's
// lines. It returns an *Error when a directive stops the pass, or when the
// pass ends having reported an error.
func (p *pass) preprocess() error {
	for idx := 0; idx < len(p.raw); idx++ {
		ls := lineState{cur: p.raw[idx]}
		switch {
		case p.inNonDoc:
			// Continuing a { } comment. A leading tick is comment text here,
			// not a line comment, so a "}" after it still closes.
			if startsTick(ls.cur) {
				p.recordComment(ls.cur, idx)
			}
			blanked, depth, enteredDoc := blankComments(ls.cur, p.depth)
			p.depth, p.inNonDoc, p.inDoc = depth, depth > 0, enteredDoc
			// What follows the closing brace is source.
			ls.cur = jsstr.TrimEnd(blanked)
			if jsstr.Trim(ls.cur) == "" {
				ls.skip = true
			}
		case startsTick(ls.cur):
			p.recordComment(ls.cur, idx)
		case p.inDoc:
			if at := strings.Index(ls.cur, "}}"); at < 0 {
				p.recordComment(ls.cur, idx)
			} else {
				p.recordComment(ls.cur[:at+1], idx)
				p.inDoc = false
			}
		case startsHash(ls.cur):
			p.gathering = false
			if err := p.directive(&ls, idx); err != nil {
				return err
			}
		case strings.HasPrefix(ls.cur, "{{"):
			if !strings.Contains(ls.cur[2:], "}}") {
				p.inDoc = true
			}
			p.recordComment(ls.cur, idx)
		case strings.HasPrefix(ls.cur, "{"):
			blanked, depth, enteredDoc := blankComments(ls.cur, 0)
			p.depth, p.inNonDoc, p.inDoc = depth, depth > 0, enteredDoc
			p.recordComment(ls.cur, idx)
			// Source outside the comments is emitted, even when a comment
			// stays open past the end of the line.
			ls.cur = jsstr.TrimEnd(blanked)
			if jsstr.Trim(ls.cur) == "" {
				if !p.inNonDoc {
					continue // a line of comment alone is dropped
				}
				ls.skip = true
			}
		case jsstr.Trim(ls.cur) == "":
			// A blank line does not end the header.
		default:
			p.gathering = false
		}

		if !ls.skip && p.open() {
			ls.skip = !p.keeps()
			if ls.force {
				ls.skip = false
			}
		}
		if !ls.skip {
			p.emitLine(&ls, idx)
		}
		p.out = append(p.out, ls.insert...)
	}

	p.checkVersion()
	if p.open() {
		p.report(len(p.raw), msgExpectedEndif, false)
	}
	if p.inNonDoc {
		p.report(len(p.raw), `Expected "}"`, false)
	}
	p.d.Version = p.required
	if p.d.Version == 0 {
		p.d.Version = spin2.MinVersion
	}
	if p.fatal {
		return &Error{Msg: "Preprocessing failed for [" + p.d.Base + "]"}
	}
	return nil
}

// emitLine writes the line, with the symbols of the file substituted in it
// when it is not a directive or a comment. A line that changes is written
// twice: as a comment holding what the author wrote, then as it became.
func (p *pass) emitLine(ls *lineState, idx int) {
	substitute := !isDirective(ls.cur) && !startsTick(ls.cur)
	text := ls.cur
	if p.replace != "" {
		text = p.replace
	}
	if substitute {
		if changed := p.syms.substitute(text); changed != text {
			p.emit(commentOut(text), idx)
			text = jsstr.TrimEnd(changed)
		}
	}
	p.emit(text, idx)
	p.replace = ""
}

// checkVersion reads the version a header selects from the header comments.
// A later tag overrides an earlier one when both are allowed; the first one
// that is not allowed is reported, and ends the search.
func (p *pass) checkVersion() {
	for _, h := range p.header {
		n, ok := versionTag(h.Text)
		if !ok {
			continue
		}
		p.required = 0
		if n >= spin2.MinVersion && n <= spin2.MaxVersion {
			p.required = n
		}
		if n == unsupportedVersion {
			p.report(h.Num, "{Spin2_v44} is no longer supported due to changes in data structures beginning in v45", false)
			return
		}
		if n != p.required {
			text := fmt.Sprintf("Highest selectable Spin2 version is v%d", spin2.MaxVersion)
			if n < spin2.MinVersion {
				text = fmt.Sprintf("Lowest selectable Spin2 version is v%d", spin2.MinVersion)
			}
			p.report(h.Num, text, false)
			return
		}
	}
}

// fromOutside reports whether a symbol was defined from outside the file.
func (p *pass) fromOutside(symbol string) bool {
	return slices.Contains(p.cmdLine, symbol)
}
