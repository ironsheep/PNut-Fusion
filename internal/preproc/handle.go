package preproc

import (
	"slices"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/jsstr"
	"github.com/ironsheep/PNut-Fusion/internal/source"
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
			return &Error{Msg: "Preprocessing stopped by #error in [" + p.d.Base + "]"}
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
		return // "#alpha, beta" is for the lexer
	}
	p.report(idx+1, "Undefined symbol", false)
	ls.skip = true
}

// define handles #define SYMBOL [text]. On a line that is in effect the
// symbol is defined to stand for the text, or for "1" when there is none; an
// existing symbol of that name, defined earlier or from outside, keeps its
// meaning and nothing is said.
func (p *pass) define(ls *lineState, idx int) {
	symbol, value, ok := defineParts(ls.cur)
	p.replace = commentOut(ls.cur)
	switch {
	case ok && strings.Contains(symbol, "("):
		// A macro with arguments: it would never expand, so the build would
		// be wrong without knowing it.
		p.report(idx+1, "Expected end of line", false)
	case ok:
		if p.live() {
			p.syms.define(symbol, value, true)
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
	case p.builtin[symbol]:
		p.report(idx+1, "cannot undefine built-in symbol ["+symbol+"]", true)
	case !p.syms.remove(symbol):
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
	if p.fromOutside(symbol) {
		ls.insert = []source.Line{p.note("NOTE: "+symbol+" provided on command line using -D "+symbol, idx)}
	}
	c.setCondition(p.syms.exists(symbol) != negate)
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

// include handles #include "file". On a line that is in effect, the file is
// searched for in the -I folders and then the folder of the including file,
// preprocessed on its own, and its lines put in after the directive. The
// included file does not see the includer's symbols and the includer does
// not see its; a file already read in this compile is not read again.
//
// A file that includes itself, directly or through others, is reported at
// the #include that closes the loop.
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
	roots := source.Roots{Folder: p.d.Dir, Includes: p.incDirs}
	spec, found := source.Locate(source.Include, roots, name, env.Tree.Exists)
	p.replace = commentOut(line)
	if !found {
		p.report(idx+1, "File ["+name+"] not found in #include (m630)", false)
		return nil
	}
	ls.cur = ""
	path := env.Tree.Resolve(spec)
	if slices.Contains(p.r.chain, path) {
		p.report(idx+1, "Recursive #include of ["+name+"]", false)
		return nil
	}
	inc, known := p.r.reg.Lookup(path)
	if !known {
		lines, err := env.Tree.Load(spec)
		if err != nil {
			lines = []string{""} // a file that cannot be read is empty
		}
		inc, err = p.r.document(spec, lines)
		if err != nil {
			return err
		}
		p.r.reg.Add(inc)
	}
	ls.insert = inc.Lines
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

// pragma handles #pragma. Only "exportdef SYMBOL" is known: on a line that
// is in effect it defines the symbol for the files read after this one, as
// -D would have, unless the command line already defined it or removed it
// with -U, which is noted. It does not define the symbol in this file.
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
	already := slices.Contains(p.r.defines, symbol)
	switch {
	case p.live() && !prevented && !already:
		p.r.defines = append(p.r.defines, symbol)
		p.r.exports = append(p.r.exports, symbol)
	case prevented:
		ls.insert = []source.Line{p.note("NOTE: #pragma "+command+" "+symbol+` prevented by command line "-U `+symbol+`"`, idx)}
	case already:
		ls.insert = []source.Line{p.note("NOTE: #pragma "+command+" "+symbol+` IGNORED, already defined by "-D `+symbol+`" on command line`, idx)}
	}
}
