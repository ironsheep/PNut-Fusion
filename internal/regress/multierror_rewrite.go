package regress

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
)

// The rules of a rewrite. A step's rewrite is the recovery PNut-Fusion's
// compiler makes, written as source, and it must repair the failed construct,
// never delete a definition: a deleted definition turns every use of it into
// an error of its own, and a chain that certifies those would certify
// cascades. The rules are read from the source text alone, by lines and the
// block each line lies in, so they are conservative: a rewrite they refuse
// may be harmless, and one they let through is one of these.
//   - blank: each line holds no code (a comment or nothing), or is a
//     statement of a method body, or is a DAT line whose first word is not
//     used elsewhere in the file. A CON, VAR or OBJ line, and a method's
//     header, are refused: each defines names. A span that holds part of an
//     inline assembly block (ORG or ORGH to END, or to the method's end) holds
//     all of it, and the first word of each of its lines is not used outside
//     the span.
//   - replace: the text replaced occurs once on its line, after the line's
//     first word, which is the name the line defines, and holds no comma, so
//     it lies within one item of a list; on a method's header the method's
//     name stays too, and so does every name outside its array sizes (a
//     parameter, result, local or type), so a repair may part two names but
//     never leave one out.
//   - replace-all: the name has a use in the file and no definition there:
//     it is not the first word of a CON, VAR, OBJ or DAT line or of an inline
//     assembly line, not on a method's header, not assigned with = in CON, not
//     an item of a CON enumeration, and not declared in VAR. Its uses are its
//     whole-word occurrences, in any case, outside comments and strings, not
//     joined to a dot or a colon before it (a member, or a P1 local label).
//     The literal is numeric, never a name.
//   - file: the stub exists in the case's StubDir and the working folder has
//     no file of its name, so it adds and never replaces.
//
// Every rewrite keeps the line count of every file. The rules do not model
// the preprocessor, DEBUG's backtick strings, or a definition placed by any
// other text, so a case written against them states its rewrites plainly.

// spinBlock is the kind of block a source line lies in.
type spinBlock int

const (
	blockCON spinBlock = iota // also the lines before the first designator
	blockVAR
	blockOBJ
	blockDAT
	blockPUB
	blockPRI
)

var blockNames = map[spinBlock]string{blockCON: "CON", blockVAR: "VAR", blockOBJ: "OBJ", blockDAT: "DAT", blockPUB: "PUB", blockPRI: "PRI"}

var designators = map[string]spinBlock{"con": blockCON, "var": blockVAR, "obj": blockOBJ, "dat": blockDAT, "pub": blockPUB, "pri": blockPRI}

// span is a byte range of a line, from inclusive, to exclusive.
type span struct{ from, to int }

// sourceLine is one line of a source as the rules read it.
type sourceLine struct {
	text   string // the line, less its line end
	block  spinBlock
	header bool   // the line holds its block's designator
	inline int    // the inline assembly block the line lies in, numbered from 1; 0 for none
	code   []span // the parts of the line outside comments and strings
}

// method reports whether the line is a statement of a method body.
func (l sourceLine) method() bool { return (l.block == blockPUB || l.block == blockPRI) && !l.header }

// hasCode reports whether the line holds anything but blanks outside
// comments and strings.
func (l sourceLine) hasCode() bool {
	for _, s := range l.code {
		if strings.TrimSpace(l.text[s.from:s.to]) != "" {
			return true
		}
	}
	return false
}

var reWord = regexp.MustCompile(`[.:]?[A-Za-z_][A-Za-z0-9_]*`)

// identifier is a name.
var identifier = regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_]*`)

// arraySize is an array size, whose names are uses.
var arraySize = regexp.MustCompile(`\[[^\]]*\]`)

// headerNames are the names on a method's header outside its array sizes:
// its name, parameters, results and locals, and the types it names, which a
// repair keeps.
func headerNames(header string) []string {
	return identifier.FindAllString(arraySize.ReplaceAllString(header, " "), -1)
}

// words are the words of the line's code, each with its span.
func (l sourceLine) words() []span {
	var out []span
	for _, s := range l.code {
		for _, m := range reWord.FindAllStringIndex(l.text[s.from:s.to], -1) {
			out = append(out, span{s.from + m[0], s.from + m[1]})
		}
	}
	return out
}

// firstWord is the span of the line's first word, when the line's code opens
// with one.
func (l sourceLine) firstWord() (span, bool) {
	for _, s := range l.code {
		text := l.text[s.from:s.to]
		trimmed := strings.TrimLeft(text, " \t")
		if trimmed == "" {
			continue
		}
		at := s.from + len(text) - len(trimmed)
		if m := reWord.FindStringIndex(trimmed); m != nil && m[0] == 0 {
			return span{at, at + m[1]}, true
		}
		return span{}, false
	}
	return span{}, false
}

// methodName is the span of the method's name on a PUB or PRI header.
func (l sourceLine) methodName() (span, bool) {
	if !l.header || (l.block != blockPUB && l.block != blockPRI) {
		return span{}, false
	}
	if w := l.words(); len(w) >= 2 {
		return w[1], true
	}
	return span{}, false
}

// spinSource is a source file split into lines, with what the rules read of
// each, and the line end each line had.
type spinSource struct {
	lines []sourceLine
	ends  []string
}

// scanSpin reads text, a Spin or Spin2 source; p2 turns on inline assembly
// blocks in method bodies.
func scanSpin(text string, p2 bool) *spinSource {
	raw := strings.Split(text, "\n")
	src := &spinSource{lines: make([]sourceLine, len(raw)), ends: make([]string, len(raw))}
	block, depth, inline, inlines := blockCON, 0, 0, 0
	for i, r := range raw {
		if i < len(raw)-1 {
			src.ends[i] = "\n"
		}
		if t, ok := strings.CutSuffix(r, "\r"); ok {
			r, src.ends[i] = t, "\r"+src.ends[i]
		}
		l := sourceLine{text: r}
		if depth == 0 {
			if m := reWord.FindString(r); m != "" && strings.HasPrefix(r, m) {
				if b, ok := designators[strings.ToLower(m)]; ok {
					block, l.header, inline = b, true, 0
				}
			}
		}
		l.block = block
		l.code, depth = codeSpans(r, depth)
		if p2 && l.method() {
			if w, ok := l.firstWord(); ok {
				switch strings.ToLower(r[w.from:w.to]) {
				case "org", "orgh":
					if inline == 0 {
						inlines++
						inline = inlines
					}
				case "end":
					if inline != 0 {
						l.inline, inline = inline, 0
					}
				}
			}
			if inline != 0 {
				l.inline = inline
			}
		}
		src.lines[i] = l
	}
	return src
}

// codeSpans returns the parts of line outside comments and strings, given the
// depth of brace comments open at its start, and that depth at its end.
func codeSpans(line string, depth int) ([]span, int) {
	var spans []span
	start := -1
	closeSpan := func(at int) {
		if start >= 0 {
			spans = append(spans, span{start, at})
			start = -1
		}
	}
	for i := 0; i < len(line); i++ {
		c := line[i]
		if depth > 0 {
			switch c {
			case '{':
				depth++
			case '}':
				depth--
			}
			continue
		}
		switch c {
		case '{':
			closeSpan(i)
			depth++
		case '\'':
			closeSpan(i)
			return spans, depth
		case '"':
			closeSpan(i)
			if j := strings.IndexByte(line[i+1:], '"'); j >= 0 {
				i += j + 1
			} else {
				i = len(line)
			}
		default:
			if start < 0 {
				start = i
			}
		}
	}
	closeSpan(len(line))
	return spans, depth
}

// text joins the source's lines again with their line ends.
func (s *spinSource) text() string {
	var b strings.Builder
	for i, l := range s.lines {
		b.WriteString(l.text)
		b.WriteString(s.ends[i])
	}
	return b.String()
}

// usedOutside reports the first use of word outside the lines from to to
// (numbered from 1): a whole-word occurrence, in any case, that is not the
// first word of its line, nor the word after a first word that is a
// condition (IF_... or _RET_).
func (s *spinSource) usedOutside(word string, from, to int) (int, bool) {
	for i, l := range s.lines {
		if n := i + 1; n >= from && n <= to {
			continue
		}
		ws := l.words()
		for k, w := range ws {
			if !strings.EqualFold(l.text[w.from:w.to], word) {
				continue
			}
			first, _ := l.firstWord()
			switch {
			case w == first:
			case k == 1 && isCondition(l.text[ws[0].from:ws[0].to]) && ws[0] == first:
			default:
				return i + 1, true
			}
		}
	}
	return 0, false
}

func isCondition(word string) bool {
	w := strings.ToLower(word)
	return strings.HasPrefix(w, "if_") || w == "_ret_"
}

// errRule opens every refusal of a rewrite.
var errRule = errors.New("the rewrite breaks the certification's rules")

func refuse(format string, args ...any) error {
	return fmt.Errorf("%w: %s", errRule, fmt.Sprintf(format, args...))
}

// applyRewrite applies step's rewrite in the working folder work, after
// checking it against the rules, and records what it rewrote in done. caseDir
// is the case folder in the corpus, which holds the stubs.
func applyRewrite(work, caseDir string, target Target, step p1corpus.Step, done *rewritten) error {
	rw := step.Rewrite
	if rw.Kind == p1corpus.RewriteFile {
		dst := filepath.Join(work, filepath.FromSlash(rw.Stub))
		if _, err := os.Stat(dst); err == nil {
			return refuse("file %s: the working folder has a file of that name; a stub adds a file, never replaces one", rw.Stub)
		}
		data, err := os.ReadFile(filepath.Join(caseDir, p1corpus.StubDir, filepath.FromSlash(rw.Stub)))
		if err != nil {
			return refuse("file %s: %v", rw.Stub, err)
		}
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			return err
		}
		done.addFile(path.Base(rw.Stub))
		return nil
	}
	name := filepath.Join(work, filepath.FromSlash(step.At.File))
	data, err := os.ReadFile(name)
	if err != nil {
		return refuse("%s %s: %v", rw.Kind, step.At.File, err)
	}
	src := scanSpin(string(data), target == TargetP2)
	var changed []int
	switch rw.Kind {
	case p1corpus.RewriteBlank:
		changed, err = src.blank(rw.From, rw.To)
	case p1corpus.RewriteReplace:
		changed, err = src.replace(rw.From, rw.Old, rw.New)
	case p1corpus.RewriteReplaceAll:
		changed, err = src.replaceAll(rw.Old, rw.New)
	default:
		err = refuse("rewrite %q is not known", rw.Kind)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", step.At.File, err)
	}
	out := src.text()
	if strings.Count(out, "\n") != strings.Count(string(data), "\n") {
		return refuse("%s: the rewrite changed the line count", step.At.File)
	}
	if err := os.WriteFile(name, []byte(out), 0o644); err != nil {
		return err
	}
	done.addLines(path.Base(step.At.File), changed)
	return nil
}

// lineRange checks that from to to are lines of the source.
func (s *spinSource) lineRange(from, to int) error {
	if from < 1 || to < from || to > len(s.lines) {
		return refuse("lines %d to %d: the file has %d lines", from, to, len(s.lines))
	}
	return nil
}

// blank empties the lines from to to, numbered from 1, under the rules of
// blank.
func (s *spinSource) blank(from, to int) ([]int, error) {
	if err := s.lineRange(from, to); err != nil {
		return nil, err
	}
	for n := from; n <= to; n++ {
		l := s.lines[n-1]
		switch {
		case !l.hasCode():
		case l.method() && l.inline == 0:
		case l.method() || (l.block == blockDAT && !l.header):
			if w, ok := l.firstWord(); ok {
				word := l.text[w.from:w.to]
				if at, used := s.usedOutside(word, from, to); used {
					return nil, refuse("blank %d-%d: line %d begins with %s, which line %d uses: blanking it would delete a definition", from, to, n, word, at)
				}
			}
		case l.header && (l.block == blockPUB || l.block == blockPRI):
			return nil, refuse("blank %d-%d: line %d is the header of a method: blanking it would delete the method, whose calls the reference would then report; a rewrite blanks only the statements of a method body or an unlabelled DAT line", from, to, n)
		default:
			return nil, refuse("blank %d-%d: line %d lies in a %s block: blanking it would delete a definition, whose uses the reference would then report; a rewrite blanks only the statements of a method body or an unlabelled DAT line", from, to, n, blockNames[l.block])
		}
	}
	for n := from; n <= to; n++ {
		if k := s.lines[n-1].inline; k != 0 {
			first, last := s.inlineLines(k)
			if first < from || last > to {
				return nil, refuse("blank %d-%d: it holds part of the inline assembly block of lines %d to %d, which is blanked whole", from, to, first, last)
			}
		}
	}
	var changed []int
	for n := from; n <= to; n++ {
		s.lines[n-1].text = ""
		changed = append(changed, n)
	}
	return changed, nil
}

// inlineLines are the first and last lines of the inline block k.
func (s *spinSource) inlineLines(k int) (first, last int) {
	for i, l := range s.lines {
		if l.inline == k {
			if first == 0 {
				first = i + 1
			}
			last = i + 1
		}
	}
	return first, last
}

// replace replaces the one occurrence of text on line n with with, under the
// rules of replace.
func (s *spinSource) replace(n int, text, with string) ([]int, error) {
	if err := s.lineRange(n, n); err != nil {
		return nil, err
	}
	l := s.lines[n-1]
	if c := strings.Count(l.text, text); c != 1 {
		return nil, refuse("replace %d: %q occurs %d times on the line, not once", n, text, c)
	}
	if strings.Contains(text, ",") {
		return nil, refuse("replace %d: %q holds a comma: a replacement lies within one item of a list, so no name of the list is deleted", n, text)
	}
	at := strings.Index(l.text, text)
	if at < 0 {
		return nil, refuse("replace %d: %q is not on the line", n, text)
	}
	got := span{at, at + len(text)}
	if w, ok := l.firstWord(); ok && got.from < w.to {
		return nil, refuse("replace %d: %q reaches the line's first word %s, the name the line defines, which stays", n, text, l.text[w.from:w.to])
	}
	if w, ok := l.methodName(); ok && got.from < w.to && w.from < got.to {
		return nil, refuse("replace %d: %q reaches the method's name %s, which stays", n, text, l.text[w.from:w.to])
	}
	after := l.text[:at] + with + l.text[got.to:]
	if l.header && (l.block == blockPUB || l.block == blockPRI) {
		kept := headerNames(after)
		for _, name := range headerNames(l.text) {
			if !slices.ContainsFunc(kept, func(k string) bool { return strings.EqualFold(k, name) }) {
				return nil, refuse("replace %d: %q leaves out %s, a name the method's header defines, which stays", n, text, name)
			}
		}
	}
	s.lines[n-1].text = after
	return []int{n}, nil
}

// replaceAll replaces every use of name with literal, under the rules of
// replace-all.
func (s *spinSource) replaceAll(name, literal string) ([]int, error) {
	type use struct {
		line int
		at   span
	}
	var uses []use
	for i, l := range s.lines {
		for _, w := range l.words() {
			if !strings.EqualFold(l.text[w.from:w.to], name) {
				continue
			}
			if why := s.defines(i, w); why != "" {
				return nil, refuse("replace-all %s: line %d %s: the name is defined in the file, so it is not missing", name, i+1, why)
			}
			uses = append(uses, use{i, w})
		}
	}
	if len(uses) == 0 {
		return nil, refuse("replace-all %s: the file has no use of it", name)
	}
	var changed []int
	for k := len(uses) - 1; k >= 0; k-- {
		u := uses[k]
		l := &s.lines[u.line]
		l.text = l.text[:u.at.from] + literal + l.text[u.at.to:]
		if len(changed) == 0 || changed[len(changed)-1] != u.line+1 {
			changed = append(changed, u.line+1)
		}
	}
	return changed, nil
}

// defines says how the occurrence w on line i defines its name, or returns ""
// for a use.
func (s *spinSource) defines(i int, w span) string {
	l := s.lines[i]
	first, hasFirst := l.firstWord()
	before := strings.TrimRight(l.text[:w.from], " \t")
	after := strings.TrimLeft(l.text[w.to:], " \t")
	switch {
	case l.header && (l.block == blockPUB || l.block == blockPRI):
		return "is a method's header"
	case hasFirst && w == first && (l.block != blockPUB && l.block != blockPRI || l.inline != 0):
		return "begins with it"
	case l.block == blockCON && strings.HasPrefix(after, "=") && !strings.HasPrefix(after, "==") &&
		!strings.HasPrefix(after, "=>") && !strings.HasPrefix(after, "=<"):
		return "assigns it"
	case l.block == blockCON && strings.HasSuffix(before, ",") && (after == "" || strings.HasPrefix(after, ",") || strings.HasPrefix(after, "'") || strings.HasPrefix(after, "{")):
		return "lists it in an enumeration"
	case l.block == blockVAR && bracketDepth(l.text[:w.from]) == 0:
		return "declares it"
	}
	return ""
}

// bracketDepth is how many brackets and parentheses are open at the end of
// text.
func bracketDepth(text string) int {
	d := 0
	for _, c := range text {
		switch c {
		case '[', '(':
			d++
		case ']', ')':
			d--
		}
	}
	return d
}
