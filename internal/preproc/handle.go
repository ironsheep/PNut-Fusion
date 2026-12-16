package preproc

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/jsstr"
	"github.com/ironsheep/PNut-Fusion/internal/source"
	"github.com/ironsheep/PNut-Fusion/internal/trace"
)

// directive acts on a line that begins with "#". Whatever it does to the
// line, a directive that is understood stays in the output as a comment,
// and its diagnostics, which do not stop the pass, are reported against the
// line.
//
// It returns an error only for a directive that ends the pass at once: a
// live #error, or an #include of a file that fails.
func (p *pass) directive(ls *lineState, idx int) error {
	line := ls.cur
	kind, arg := classify(line)
	switch kind {
	case dirDefine:
		p.define(ls, idx)
	case dirUndef:
		p.undef(ls, idx)
	case dirIfdef:
		p.conditional(ls, idx, false, false)
	case dirElseifdef:
		p.conditional(ls, idx, true, false)
	case dirIfndef:
		p.conditional(ls, idx, false, true)
	case dirElseifndef:
		p.conditional(ls, idx, true, true)
	case dirIf, dirElseif:
		// C-style spellings PNut has no use for; naming the supported ones
		// where the mistake is made beats the failure it would cause later.
		p.replace = commentOut(line)
		if kind == dirElseif {
			p.report(idx+1, msgUnsupportedElseif, false)
		} else {
			p.report(idx+1, msgUnsupportedIf, false)
		}
	case dirElse:
		p.elseSide(ls, idx)
	case dirEndif:
		p.replace = commentOut(line)
		if !p.open() {
			p.report(idx+1, msgMissingConditional, false)
		} else {
			p.pop()
		}
	case dirError:
		p.replace = commentOut(line)
		if p.live() {
			// #error is a stop the author placed on purpose, so it does not
			// wait for the end of the pass.
			p.report(idx+1, directiveMessage(arg), false)
			return &Error{Msg: "Preprocessing stopped by #error in [" + p.d.Base + "]", Stopped: true}
		}
	case dirWarn:
		p.replace = commentOut(line)
		if p.live() {
			p.report(idx+1, directiveMessage(arg), true)
		}
	case dirInclude:
		return p.include(ls, idx)
	case dirPragma:
		p.pragma(ls, idx)
	default:
		p.other(ls, idx)
	}
	return nil
}

// other handles a line that begins with "#" and is none of the directives:
// a directive written with nothing after it, the start of a CON
// enumeration, or a mistake.
func (p *pass) other(ls *lineState, idx int) {
	line := ls.cur
	if name := bareDirective(line); name != "" {
		p.replace = commentOut(line)
		if symbolTaking(name) {
			p.report(idx+1, msgExpectedSymbol, false)
		} else {
			p.report(idx+1, "#"+name+" is missing its argument", false)
		}
		return
	}
	if isEnumStart(line) {
		// "#alpha, beta" is for the lexer, and so is a comment it leaves open.
		p.passCarried = p.comment.braceDepth > 0
		ls.passed = true
		return
	}
	p.report(idx+1, "Undefined symbol", false)
	ls.skip = true
}

// define handles #define SYMBOL [text]. On a line that is in effect the
// symbol is defined to stand for the text, or for "1" when there is none.
// A symbol that is defined already takes the new meaning from this line on,
// with a warning when the meaning differs; a predefined symbol keeps its own,
// with a warning.
func (p *pass) define(ls *lineState, idx int) {
	symbol, value, ok := defineParts(ls.cur)
	p.replace = commentOut(ls.cur)
	switch {
	case ok && strings.Contains(symbol, "("):
		// A macro with arguments: it would never expand, so the build would
		// be wrong without knowing it.
		p.report(idx+1, "Expected end of line", false)
	case ok:
		if !p.live() {
			return
		}
		switch outcome, old := p.defs.set(symbol, value); outcome {
		case keptBuiltin:
			p.report(idx+1, "#define ["+symbol+"] redefines a built-in symbol; built-in kept", true)
		case replaced:
			p.report(idx+1, "#define ["+symbol+"] redefined: ["+old+"] replaced by ["+value+"]", true)
		}
	default:
		p.report(idx+1, msgExpectedSymbol, false)
	}
}

// undef handles #undef SYMBOL. A symbol the compiler predefines stays, with
// a warning; so does a warning say there was nothing to remove. A dead
// #undef does nothing.
func (p *pass) undef(ls *lineState, idx int) {
	symbol, ok := symbolName(ls.cur)
	if !ok {
		p.replace = commentOut(ls.cur)
		p.report(idx+1, msgExpectedSymbol, false)
		return
	}
	if !p.live() {
		return
	}
	switch {
	case p.defs.builtin[symbol]:
		p.report(idx+1, "cannot undefine built-in symbol ["+symbol+"]", true)
	case !p.defs.remove(symbol):
		p.report(idx+1, "#undef symbol ["+symbol+"] not found", true)
	}
	p.replace = commentOut(ls.cur)
}

// conditional handles #ifdef, #ifndef, #elseifdef and #elseifndef. The
// line that opens or continues a conditional is itself kept or dropped by
// the side it begins: an #ifdef or #elseifdef line is always kept, so a
// conditional stays visible in the output, and an #ifndef or #elseifndef line
// only if its own side emits.
//
// A conditional that opens where nothing is emitted, or an #elseifdef after
// a side that was taken, emits nothing on any side.
func (p *pass) conditional(ls *lineState, idx int, elseForm, negate bool) {
	line := ls.cur
	wasEmitting := !p.open() || p.keeps()
	var c *conditional
	if elseForm {
		c = p.top()
	} else {
		c = p.push()
	}
	if c == nil {
		p.replace = commentOut(line)
		p.report(idx+1, msgMissingConditional, false)
		return
	}
	if elseForm && c.sawElse {
		// Nothing follows an #else but its #endif.
		p.replace = commentOut(line)
		p.report(idx+1, msgExpectedEndif, false)
		return
	}
	c.enterIf()
	if elseForm && wasEmitting {
		c.dead = true
	}
	if !elseForm && !wasEmitting {
		c.dead = true
	}
	symbol, ok := symbolName(line)
	p.replace = commentOut(line)
	if !ok {
		p.report(idx+1, msgExpectedSymbol, false)
		return
	}
	switch {
	case p.defs.fromCommandLine(symbol):
		ls.insert = []source.Line{p.note("NOTE: "+symbol+" provided on command line using -D "+symbol, idx)}
	case p.defs.fromExport(symbol):
		ls.insert = []source.Line{p.note("NOTE: "+symbol+" provided by #pragma exportdef "+symbol, idx)}
	}
	defined := p.defs.exists(symbol)
	c.setCondition(defined != negate)
	if p.r.env.Record && !c.dead {
		p.d.Activity.Tests = append(p.d.Activity.Tests, source.SymbolTest{Name: symbol, Defined: defined})
	}
	if !negate {
		ls.force = true
	}
}

// elseSide handles #else.
func (p *pass) elseSide(ls *lineState, idx int) {
	p.replace = commentOut(ls.cur)
	switch c := p.top(); {
	case c == nil:
		p.report(idx+1, msgMissingConditional, false)
	case c.sawElse:
		p.report(idx+1, msgExpectedEndif, false)
	default:
		c.enterElse()
	}
}

// note is a comment line the preprocessor adds to say what it did.
func (p *pass) note(text string, idx int) source.Line {
	return source.Line{Text: "' " + text, Num: idx + 1, File: p.d.ID}
}

// folderOnDisk is the folder of the file being preprocessed as the file system
// spells it, which is the folder of the path it was opened by. It is the folder
// as written when that names the same folder, so a file found in a folder
// spelt exactly keeps the name it has always had.
func (p *pass) folderOnDisk() string {
	disk := jsstr.Dir(p.d.Path)
	if disk == p.r.env.Tree.Resolve(p.d.Dir) {
		return p.d.Dir
	}
	return disk
}

// include handles #include "file". On a line that is in effect, the file is
// searched for in the -I folders and then the folder of the including file,
// preprocessed, and its lines put in after the directive. An include is text
// in its includer: the two share their symbols, so a #define on either side is
// seen by the other from then on. The file is preprocessed afresh at every
// place it is included, since it can come out differently under the symbols of
// each.
//
// A file that includes itself, directly or through others, is reported at
// the #include that closes the loop. A file that fails has said why; the file
// that includes it goes on, so that its own errors are reported too, unless
// the failure was an #error, which ends the run.
func (p *pass) include(ls *lineState, idx int) error {
	if !p.live() {
		return nil
	}
	line := ls.cur
	name, ok := p.includeFile(line, idx)
	if !ok {
		p.replace = commentOut(line)
		return nil
	}
	env := &p.r.env
	roots := source.Roots{Folder: p.d.Dir, OnDisk: p.folderOnDisk(), Beside: p.d.Path, Includes: p.incDirs}
	located, err := source.LocateAs(source.Include, roots, name, env.Tree)
	found := located.Found
	p.replace = commentOut(line)
	if tr := env.Trace; tr.On(trace.PreProcessor) {
		switch {
		case err == nil:
			tr.Printf(trace.PreProcessor, "%s:%d: #include [%s] found at %s", p.d.Base, idx+1, name, found.Spec)
		case errors.Is(err, source.ErrNotFound):
			tr.Printf(trace.PreProcessor, "%s:%d: #include [%s] not found", p.d.Base, idx+1, name)
		default:
			tr.Printf(trace.PreProcessor, "%s:%d: #include [%s] %v", p.d.Base, idx+1, name, err)
		}
	}
	if errors.Is(err, source.ErrNotFound) {
		p.report(idx+1, "File ["+name+"] not found in #include (m630)", false)
		return nil
	}
	if err != nil {
		p.report(idx+1, err.Error(), false)
		return nil
	}
	ls.cur = ""
	path := env.Tree.Resolve(found.Path)
	if start := slices.IndexFunc(p.r.frames, func(f frame) bool { return f.path == path }); start >= 0 {
		p.report(idx+1, p.r.cycleMessage(start, name, idx+1), false)
		return nil
	}
	includer := p.r.frames[len(p.r.frames)-1]
	inc, err := p.r.document(found, nil, name, fmt.Sprintf("%s:%d", includer.name, idx+1))
	if err != nil {
		if e, ok := errors.AsType[*Error](err); ok && e.Stopped {
			return err
		}
		p.fatal = true
		return nil
	}
	p.r.reg.AddInclude(inc)
	p.d.Includes = append(p.d.Includes, source.RealPath(inc.Path))
	p.d.Includes = append(p.d.Includes, inc.Includes...)
	p.d.IncludeReads = append(p.d.IncludeReads, source.Reading{Kind: source.Include, Path: path, Rel: located.Rel, Beside: roots.Beside})
	p.d.IncludeReads = append(p.d.IncludeReads, inc.IncludeReads...)
	ls.insert, ls.dropped = inc.Lines, inc.Dropped
	return nil
}

// includeFile returns the name of the file an #include line names, with
// ".spin2" added when it has no extension. A name that is not there, or has
// another extension, is reported.
func (p *pass) includeFile(line string, idx int) (string, bool) {
	name, ok := includeName(line)
	if !ok {
		p.report(idx+1, "Unable to get filename from #include ... (missing quotes?)", false)
		return "", false
	}
	switch ext := jsstr.Ext(name); {
	case ext == "":
		return name + ".spin2", true
	case jsstr.LowerASCII(ext) == ".spin2":
		return name, true
	default:
		p.report(idx+1, "Filetype ["+ext+"] NOT supported, must be .spin2", false)
		return "", false
	}
}

// cycleMessage is the text for an #include that closes a loop, such as
// "#include cycle: a.spin2 -> b.spin2 (a.spin2:2) -> a.spin2 (b.spin2:2)". It
// runs from the file the loop returns to, found at index start of the frames,
// down the nesting to the file the closing line names. Each file is named as
// its #include line wrote it, followed by that line as "includer:line"; the
// top file has no such line and is named by its file name. line is the number
// of the closing #include line.
func (r *run) cycleMessage(start int, name string, line int) string {
	describe := func(name, at string) string {
		if at == "" {
			return name
		}
		return name + " (" + at + ")"
	}
	loop := r.frames[start:]
	parts := make([]string, 0, len(loop)+1)
	for _, f := range loop {
		parts = append(parts, describe(f.name, f.includedAt))
	}
	last := r.frames[len(r.frames)-1]
	parts = append(parts, describe(name, fmt.Sprintf("%s:%d", last.name, line)))
	return "#include cycle: " + strings.Join(parts, " -> ")
}

// pragma handles #pragma. Only "exportdef SYMBOL" is known: on a line that
// is in effect it defines the symbol for the files read after this one, as
// -D would have, unless the command line already defined it or removed it
// with -U, which is noted. It does not define the symbol in this file, nor in
// the files it includes.
func (p *pass) pragma(ls *lineState, idx int) {
	command, symbol := pragmaParts(ls.cur)
	p.replace = commentOut(ls.cur)
	if command != "EXPORTDEF" {
		p.report(idx+1, "#pragma ["+command+"] UNSUPPORTED!", false)
		return
	}
	if symbol == "" {
		p.report(idx+1, "#pragma "+command+" is missing symbol name", false)
		return
	}
	env := &p.r.env
	prevented := slices.Contains(env.Undefines, symbol)
	already := slices.Contains(p.r.defined, symbol)
	switch {
	case p.live() && !prevented && !already:
		p.r.defined = append(p.r.defined, symbol)
		p.r.exports = append(p.r.exports, symbol)
	case prevented:
		ls.insert = []source.Line{p.note("NOTE: #pragma exportdef "+symbol+` prevented by command line "-U `+symbol+`"`, idx)}
	case already:
		why := "already exported"
		if p.defs.fromCommandLine(symbol) {
			why = `already defined by "-D ` + symbol + `" on command line`
		}
		ls.insert = []source.Line{p.note("NOTE: #pragma exportdef "+symbol+" IGNORED, "+why, idx)}
	}
}
