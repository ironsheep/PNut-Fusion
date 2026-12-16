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

// pass is the preprocessing of one document: the symbols it shares with the
// files around it, the conditionals open at the line being read, what the
// comments it has seen decide, and the lines it has produced.
type pass struct {
	r    *run
	d    *source.Document
	raw  []string
	defs *defines
	// own holds the values of symbols that are the file's own, and not shared
	// with the file that includes it.
	own     map[string]string
	incDirs []string
	nest    []*conditional

	// Comment tracking. The state is advanced by every line of the file, kept
	// or not, since a line that is not kept can still open or close a comment.
	comment commentState
	// passCarried says the { } comment open at the end of the last line was
	// opened on a line of code, so the lines it covers are emitted as written
	// and not blanked: a comment can span lines in the middle of a statement,
	// and blanking would cut the statement in two.
	passCarried bool
	gathering   bool // header comments are still being collected
	header      []source.Line
	required    int // the version a header selects, 0 for none

	// replace is a stand-in for the line being emitted, a directive as a
	// comment. It is used by the next line that is emitted, not necessarily
	// the line that set it.
	replace string

	out   []source.Line
	fatal bool
}

// newPass begins the preprocessing of a document. The top file starts with
// the predefined symbols and the ones given from outside; a file it includes
// shares the symbols of the file that includes it.
func newPass(r *run, d *source.Document, raw []string, top bool) *pass {
	p := &pass{
		r: r, d: d, raw: raw, defs: r.defs, gathering: true,
		own: map[string]string{"__FILE__": d.Base},
	}
	if top {
		p.predefine()
		for _, name := range r.env.Defines {
			p.defs.define(name, "1", false)
			p.defs.cmdLine = append(p.defs.cmdLine, name)
		}
		for _, name := range r.env.Exported {
			p.defs.define(name, "1", false)
			p.defs.exported = append(p.defs.exported, name)
		}
	}
	for _, dir := range r.env.IncludeDirs {
		p.addIncludeDir(dir)
	}
	return p
}

// predefine defines the symbols every compile has. The date and time are those
// of the moment the top file was begun.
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
		p.defs.define(s.name, s.value, s.text)
		p.defs.builtin[jsstr.ToUpper(s.name)] = true
	}
}

// addIncludeDir adds an -I folder to the ones this file's #include searches.
// A folder that is not absolute is taken as it stands if it exists, else
// relative to the file's own folder. The file's own folder is not added,
// since it is searched anyway.
func (p *pass) addIncludeDir(dir string) {
	tree := p.r.env.Tree
	// exists is Exists for a folder written in any letter case. A folder with
	// two spellings is kept, for the search to report.
	exists := func(dir string) bool {
		disk, err := source.FolderOnDisk(dir, tree)
		return err != nil || tree.Exists(disk)
	}
	found := dir
	if !jsstr.IsAbs(dir) && !exists(dir) {
		found = jsstr.Join(p.d.Dir, dir)
	}
	if strings.HasSuffix(p.d.Dir, dir) {
		return
	}
	if exists(found) {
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
	scan   lineScan      // the comments and strings of the line as written
	skip   bool          // the line is not emitted
	force  bool          // the line is emitted even on a side that does not emit
	insert []source.Line // lines emitted after it, skipped or not
	// dropped are the lines of comment alone an included file left out, at their
	// places in insert.
	dropped []source.Dropped
	// passed says a line that starts with "#" is passed on to the compiler as
	// source, the start of an enumeration, and is not a directive.
	passed bool
}

// preprocess reads the file's lines in order and produces the document's
// lines. It returns an *Error when a directive stops the pass, or when the
// pass ends having reported an error.
func (p *pass) preprocess() error {
	record := p.r.env.Record
	if record {
		p.d.Activity = source.Activity{Active: make([]bool, len(p.raw)), Comments: make([]source.BlockComment, len(p.raw))}
	}
	for idx := 0; idx < len(p.raw); idx++ {
		ls := lineState{cur: p.raw[idx]}
		directive := false
		u := toUnits(ls.cur)
		if record {
			p.d.Activity.Comments[idx] = p.comment.block()
		}
		ls.scan = p.comment.scan(u)
		carried := ls.scan.carriedIn
		kind := spanTick
		if carried {
			kind = ls.scan.spans[0].kind
		}
		switch {
		case carried && kind == spanBrace && p.passCarried:
			// Continuing a { } comment that a line of code opened: the line is
			// emitted as written, and is never a directive.
			p.passCarried = p.comment.braceDepth > 0
		case carried && kind == spanBrace:
			// Continuing a { } comment opened on an earlier line. A leading
			// tick or "#" is comment text here, so a "}" after a tick still
			// closes and a #define is never run. What follows the closing
			// brace is source.
			if startsTick(ls.cur) {
				p.recordComment(ls.cur, idx)
			}
			ls.cur = jsstr.TrimEnd(fromUnits(blanked(u, ls.scan, true)))
			if jsstr.Trim(ls.cur) == "" {
				ls.skip = true
			}
		case carried && kind == spanDoc:
			// Continuing a {{ }} comment. Its text is kept for the lexer; only
			// the part before the closing braces is a comment of the header.
			doc := ls.scan.spans[0]
			if doc.closes {
				p.recordComment(fromUnits(u[:doc.end-1]), idx)
			} else {
				p.recordComment(ls.cur, idx)
			}
			ls.cur = blankOpen(ls.cur, u, ls.scan)
		case startsTick(ls.cur):
			p.recordComment(ls.cur, idx)
		case startsHash(ls.cur) && !p.r.env.AsWritten:
			p.gathering = false
			if err := p.directive(&ls, idx); err != nil {
				return err
			}
			directive = !ls.passed
		case strings.HasPrefix(ls.cur, "{{"):
			p.recordComment(ls.cur, idx)
			ls.cur = blankOpen(ls.cur, u, ls.scan)
		case strings.HasPrefix(ls.cur, "{"):
			p.recordComment(ls.cur, idx)
			// Source outside the comments is emitted, even when a comment
			// stays open past the end of the line.
			ls.cur = jsstr.TrimEnd(fromUnits(blanked(u, ls.scan, true)))
			if jsstr.Trim(ls.cur) == "" {
				if p.comment.braceDepth == 0 {
					// A line of comment alone is dropped, and is active when its
					// side of any conditional is.
					if record {
						p.d.Activity.Active[idx] = p.live()
					}
					if p.live() {
						p.d.Dropped = append(p.d.Dropped, source.Dropped{
							Line:   source.Line{Text: p.raw[idx], Num: idx + 1, File: p.d.ID},
							Before: len(p.out),
						})
					}
					continue
				}
				ls.skip = true
			}
		case jsstr.Trim(ls.cur) == "":
			// A blank line does not end the header.
		default:
			p.gathering = false
			// A { comment opened after indentation or code and left open is
			// passed through as written, with every line it covers.
			p.passCarried = p.comment.braceDepth > 0
		}

		// A directive is never active; any other line is when its side of any
		// conditional emits, the test below.
		if record {
			p.d.Activity.Active[idx] = !directive && p.live()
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
		for _, d := range ls.dropped {
			d.Before += len(p.out)
			p.d.Dropped = append(p.d.Dropped, d)
		}
		p.out = append(p.out, ls.insert...)
	}

	p.checkVersion()
	// A comment still open at the end of the file swallowed every line after
	// it, and any #endif there was. They are reported here, since the lexer
	// does not see the lines a conditional leaves out.
	braceOpen, docOpen := p.comment.braceDepth > 0, p.comment.doc
	if braceOpen {
		p.report(len(p.raw), `Expected "}"`, false)
	}
	if docOpen {
		p.report(len(p.raw), `Expected "}}"`, false)
	}
	if p.open() && !braceOpen && !docOpen {
		p.report(len(p.raw), msgExpectedEndif, false)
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

// blankOpen is a line whose { } comment is still open at its end without the
// comment's opening part and the trailing space; any other line is returned as
// written.
func blankOpen(cur string, u []uint16, scan lineScan) string {
	b := blanked(u, scan, false)
	if slices.Equal(b, u) {
		return cur
	}
	return jsstr.TrimEnd(fromUnits(b))
}

// emitLine writes the line, with the symbols substituted in it when it is not
// a directive or a comment. A line that changes is written twice: as a comment
// holding what the author wrote, then as it became.
func (p *pass) emitLine(ls *lineState, idx int) {
	skipSubst := p.replace != "" || isDirective(ls.cur) || startsTick(ls.cur) || p.r.env.AsWritten
	line := ls.cur
	if p.replace != "" {
		line = p.replace
	}
	if !skipSubst {
		if changed, ok := p.defs.substitute(toUnits(line), ls.scan, p.own); ok {
			p.emit(commentOut(line), idx)
			line = jsstr.TrimEnd(fromUnits(changed))
		}
	}
	p.emit(line, idx)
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
