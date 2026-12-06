package main

import (
	"bytes"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Finding classes.
const (
	classOrphan    = "ORPHAN"
	classDuplicate = "DUPLICATE"
	classCount     = "COUNT"
)

// Truth is what the documents are checked against. Every field is read from
// the built binary, its option table or the regression corpus, never typed in.
type Truth struct {
	// Help is the binary's -h output, its own version replaced by versionMark.
	Help string
	// VersionLine is the binary's -V output, its own version replaced by
	// versionMark.
	VersionLine string
	// Terms are the option table's terms ("-o, --output <name>").
	Terms []string
	// Binary is the built executable's bytes, where the compiler's message
	// text sits as string literals.
	Binary []byte
	// SpinLow and SpinHigh are the Spin2 versions the binary says it compiles.
	SpinLow, SpinHigh int
	// Cases is the number of cases the regression run compiles.
	Cases int
}

// Doc is one document under audit.
type Doc struct {
	Path string // as listed by version control, slash-separated
	Text string
}

// Finding is one problem in one document, with the verdict on it.
type Finding struct {
	Class   string
	Doc     string
	Line    int
	Quote   string
	Verdict string
}

// Examined counts what the audit looked at, so that a run that found nothing
// can be told from a run that looked at nothing.
type Examined struct {
	FencedBlocks  int
	HelpBlocks    int
	VersionBlocks int
	CommandLines  int
	OptionLines   int
	MessageSpans  int
	CountClaims   int
}

// versionMark stands for a release version in compared text: the binary
// reports whatever it was built as, and a document names a release.
const versionMark = "v<ver>"

var docVersion = regexp.MustCompile(`v\d+\.\d+\.\d+[0-9A-Za-z.+-]*`)

func markVersions(s string) string { return docVersion.ReplaceAllString(s, versionMark) }

// block is a fenced code block: Line is the number of its first content line.
type block struct {
	Doc   string
	Line  int
	Lines []string
}

type proseLine struct {
	N    int
	Text string
}

// split separates a document into its fenced blocks and the prose around
// them. A fence opens and closes on a line that starts with three backticks
// (or tildes), indented or not.
func split(doc Doc) (blocks []block, prose []proseLine) {
	var cur *block
	var marker string
	for i, line := range strings.Split(strings.ReplaceAll(doc.Text, "\r\n", "\n"), "\n") {
		trimmed := strings.TrimLeft(line, " \t")
		switch {
		case cur == nil && (strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~")):
			marker = trimmed[:3]
			cur = &block{Doc: doc.Path, Line: i + 2}
		case cur != nil && strings.HasPrefix(trimmed, marker):
			blocks = append(blocks, *cur)
			cur = nil
		case cur != nil:
			cur.Lines = append(cur.Lines, line)
		default:
			prose = append(prose, proseLine{N: i + 1, Text: line})
		}
	}
	if cur != nil { // an unclosed fence still holds quoted text
		blocks = append(blocks, *cur)
	}
	return blocks, prose
}

// audit runs the three checks over docs against truth.
func audit(docs []Doc, truth Truth) ([]Finding, Examined) {
	var findings []Finding
	var seen Examined
	var all []block
	for _, doc := range docs {
		blocks, prose := split(doc)
		all = append(all, blocks...)
		seen.FencedBlocks += len(blocks)
		for _, b := range blocks {
			findings = append(findings, checkBlock(b, truth, &seen)...)
		}
		findings = append(findings, checkMessages(doc.Path, prose, truth, &seen)...)
		findings = append(findings, checkCounts(doc.Path, prose, truth, &seen)...)
	}
	findings = append(findings, findDuplicates(all)...)
	sort.SliceStable(findings, func(i, j int) bool {
		a, b := findings[i], findings[j]
		if a.Class != b.Class {
			return classRank(a.Class) < classRank(b.Class)
		}
		if a.Doc != b.Doc {
			return a.Doc < b.Doc
		}
		return a.Line < b.Line
	})
	return findings, seen
}

func classRank(class string) int {
	switch class {
	case classOrphan:
		return 0
	case classDuplicate:
		return 1
	}
	return 2
}

// ---- ORPHAN ----------------------------------------------------------------

// A block is quoted CLI output when its first non-blank line is the start of
// the binary's -h output ("pnut-fusion: Usage: ...") or of its -V output
// ("pnut-fusion v... (Spin2 ...)"); every line of it must then be a line the
// binary prints. Any other block is read line by line: a line that starts
// with a pnut-fusion or pnut-ts command is a quoted command, whose options
// must be in the option table, and a line laid out as an option's help entry
// must name an option of the table and describe it in the words of the help.
var (
	helpOpening    = regexp.MustCompile(`^pnut-fusion: Usage: `)
	versionOpening = regexp.MustCompile(`^pnut-fusion v\S+ \(Spin2 `)
	commandLine    = regexp.MustCompile(`^\s*(?:\$\s+)?(pnut-fusion|pnut-ts)\s+(.*)$`)
	optionEntry    = regexp.MustCompile(`^\s{0,6}((?:-[A-Za-z], )?--[A-Za-z][\w-]*(?: <[^>]+>)?)\s{2,}(\S.*)$`)
)

func checkBlock(b block, truth Truth, seen *Examined) []Finding {
	first := ""
	for _, l := range b.Lines {
		if strings.TrimSpace(l) != "" {
			first = l
			break
		}
	}
	switch {
	case helpOpening.MatchString(first):
		seen.HelpBlocks++
		return checkHelpBlock(b, truth)
	case versionOpening.MatchString(first):
		seen.VersionBlocks++
		return checkVersionBlock(b, truth)
	}
	return checkLines(b, truth, seen)
}

func checkHelpBlock(b block, truth Truth) []Finding {
	have := map[string]bool{}
	var helpLines []string
	for _, l := range strings.Split(truth.Help, "\n") {
		l = strings.TrimRight(l, " \t")
		have[l] = true
		helpLines = append(helpLines, l)
	}
	var out []Finding
	for i, l := range b.Lines {
		l = markVersions(strings.TrimRight(l, " \t\r"))
		if strings.TrimSpace(l) == "" || have[l] {
			continue
		}
		out = append(out, Finding{classOrphan, b.Doc, b.Line + i, strings.TrimSpace(l),
			"not a line of pnut-fusion -h; " + nearest(l, helpLines)})
	}
	return out
}

func checkVersionBlock(b block, truth Truth) []Finding {
	var out []Finding
	for i, l := range b.Lines {
		l = markVersions(strings.TrimRight(l, " \t\r"))
		if strings.TrimSpace(l) == "" || l == truth.VersionLine {
			continue
		}
		out = append(out, Finding{classOrphan, b.Doc, b.Line + i, strings.TrimSpace(l),
			fmt.Sprintf("not the output of pnut-fusion -V, which prints %q", truth.VersionLine)})
	}
	return out
}

// nearest names the help line that shares the longest start with l.
func nearest(l string, helpLines []string) string {
	best, bestLen := "", 0
	for _, h := range helpLines {
		n := commonPrefix(strings.TrimSpace(l), strings.TrimSpace(h))
		if n > bestLen {
			best, bestLen = strings.TrimSpace(h), n
		}
	}
	if bestLen < 4 {
		return "no similar line in the help"
	}
	return fmt.Sprintf("closest help line: %q", best)
}

func commonPrefix(a, b string) int {
	n := 0
	for n < len(a) && n < len(b) && a[n] == b[n] {
		n++
	}
	return n
}

func checkLines(b block, truth Truth, seen *Examined) []Finding {
	var out []Finding
	known := optionSet(truth.Terms)
	collapsedHelp := collapse(truth.Help)
	for i, l := range b.Lines {
		l = strings.TrimRight(l, "\r")
		n := b.Line + i
		if m := commandLine.FindStringSubmatch(l); m != nil {
			seen.CommandLines++
			for _, bad := range unknownOptions(m[2], known) {
				out = append(out, Finding{classOrphan, b.Doc, n, strings.TrimSpace(l),
					fmt.Sprintf("%s is not an option of the option table", bad)})
			}
			continue
		}
		if m := optionEntry.FindStringSubmatch(l); m != nil {
			seen.OptionLines++
			term, desc := m[1], collapse(markVersions(m[2]))
			switch {
			case !known.terms[term]:
				out = append(out, Finding{classOrphan, b.Doc, n, strings.TrimSpace(l),
					fmt.Sprintf("%q is not an option term of the option table", term)})
			case !strings.Contains(collapsedHelp, desc):
				out = append(out, Finding{classOrphan, b.Doc, n, strings.TrimSpace(l),
					"the description is not in the help text of " + term})
			}
		}
	}
	return out
}

// A message quoted in running text is a code span that starts with a capital
// letter and has a placeholder in it ("Wrote <name>.map"). The text before
// the first placeholder is the fixed part the binary must carry as a string
// literal. A span that is a command line is not a message.
var (
	codeSpan       = regexp.MustCompile("`([^`\n]+)`")
	messageOpening = regexp.MustCompile(`^[A-Z][A-Za-z]* [^<]*<[^>]+>`)
)

func checkMessages(doc string, prose []proseLine, truth Truth, seen *Examined) []Finding {
	var out []Finding
	for _, p := range prose {
		for _, m := range codeSpan.FindAllStringSubmatch(p.Text, -1) {
			span := m[1]
			if !messageOpening.MatchString(span) || commandLine.MatchString(span) {
				continue
			}
			seen.MessageSpans++
			fixed, _, _ := strings.Cut(span, "<")
			if !bytes.Contains(truth.Binary, []byte(fixed)) {
				out = append(out, Finding{classOrphan, doc, p.N, span,
					fmt.Sprintf("the binary holds no message text %q", fixed)})
			}
		}
	}
	return out
}

func collapse(s string) string { return strings.Join(strings.Fields(s), " ") }

// options is the option table in the forms a command line can use.
type options struct {
	terms map[string]bool // whole terms, as help shows them
	long  map[string]bool // "--output"
	short map[byte]bool   // 'o'
	value map[byte]bool   // short options that take a value
}

// optionSet reads the terms ("-o, --output <name>") into lookups.
func optionSet(terms []string) options {
	o := options{terms: map[string]bool{}, long: map[string]bool{}, short: map[byte]bool{}, value: map[byte]bool{}}
	for _, t := range terms {
		o.terms[t] = true
		takes := strings.Contains(t, "<")
		for _, part := range strings.Split(t, ", ") {
			name := strings.Fields(part)[0]
			switch {
			case strings.HasPrefix(name, "--"):
				o.long[name] = true
			case len(name) == 2 && name[0] == '-':
				o.short[name[1]] = true
				o.value[name[1]] = takes
			}
		}
	}
	return o
}

// unknownOptions returns the option words of a quoted command's arguments
// that no row of the table has. A word after "--" is a file, a "-abc" word is
// read as commander reads it (flags, then a value-taking option takes the
// rest), and "#" starts a comment.
func unknownOptions(args string, o options) []string {
	if i := strings.Index(args, " #"); i >= 0 {
		args = args[:i]
	}
	var bad []string
	for _, w := range strings.Fields(args) {
		switch {
		case w == "--":
			return bad
		case strings.HasPrefix(w, "--"):
			name, _, _ := strings.Cut(w, "=")
			if !o.long[name] {
				bad = append(bad, w)
			}
		case len(w) > 1 && w[0] == '-':
			for j := 1; j < len(w); j++ {
				c := w[j]
				if !o.short[c] {
					bad = append(bad, "-"+string(c)+" (in "+w+")")
					break
				}
				if o.value[c] {
					break
				}
			}
		}
	}
	return bad
}

// ---- DUPLICATE -------------------------------------------------------------

// minDuplicateLines is the shortest block worth naming: a one-line block, a
// command or a path, is repeated by chance.
const minDuplicateLines = 2

type where struct {
	Doc  string
	Line int
}

// findDuplicates reports each transcript block that two or more documents
// carry, after trailing blanks, blank lines and release versions are set aside.
func findDuplicates(blocks []block) []Finding {
	byKey := map[string][]where{}
	var keys []string
	for _, b := range blocks {
		var lines []string
		for _, l := range b.Lines {
			if l = markVersions(strings.TrimRight(l, " \t\r")); strings.TrimSpace(l) != "" {
				lines = append(lines, l)
			}
		}
		if len(lines) < minDuplicateLines {
			continue
		}
		key := strings.Join(lines, "\n")
		if _, ok := byKey[key]; !ok {
			keys = append(keys, key)
		}
		byKey[key] = append(byKey[key], where{b.Doc, b.Line})
	}
	var out []Finding
	for _, key := range keys {
		copies := byKey[key]
		docs := map[string]bool{}
		for _, c := range copies {
			docs[c.Doc] = true
		}
		if len(docs) < 2 {
			continue
		}
		var at []string
		for _, c := range copies {
			at = append(at, fmt.Sprintf("%s:%d", c.Doc, c.Line))
		}
		first := strings.SplitN(key, "\n", 2)[0]
		out = append(out, Finding{classDuplicate, copies[0].Doc, copies[0].Line, strings.TrimSpace(first) + " ...",
			fmt.Sprintf("the same %d-line block is in %s; keep one canonical copy and link to it from the others",
				strings.Count(key, "\n")+1, strings.Join(at, ", "))})
	}
	return out
}

// ---- COUNT -----------------------------------------------------------------

// Counts are read only from prose (a quoted transcript is the ORPHAN
// check's), and only from explicit phrasings:
//
//	<N> case(s) / <N>-case          on a line that speaks of the corpus, the
//	                                goldens or the regression run
//	<N>/<M> pass                    a pass tally of the regression run
//	<N> options                     the option table's length
//	Spin2 vNN-vNN                   the range the binary prints for -V
var (
	caseClaim    = regexp.MustCompile(`\b(\d[\d,]*)[- ]cases?\b`)
	caseContext  = regexp.MustCompile(`(?i)corpus|golden|regress`)
	passTally    = regexp.MustCompile(`\b(\d[\d,]*)/(\d[\d,]*)\s+pass`)
	optionClaim  = regexp.MustCompile(`\b(\d+)\s+(?:command[- ]line\s+)?options\b`)
	spinRangeRef = regexp.MustCompile(`Spin2 v(\d+)\s*[–-]\s*v?(\d+)`)
)

func atoi(s string) int {
	n, _ := strconv.Atoi(strings.ReplaceAll(s, ",", ""))
	return n
}

func checkCounts(doc string, prose []proseLine, truth Truth, seen *Examined) []Finding {
	var out []Finding
	add := func(p proseLine, quote, verdict string) {
		out = append(out, Finding{classCount, doc, p.N, quote, verdict})
	}
	for _, p := range prose {
		if caseContext.MatchString(p.Text) {
			for _, m := range caseClaim.FindAllStringSubmatch(p.Text, -1) {
				seen.CountClaims++
				if n := atoi(m[1]); n != truth.Cases {
					add(p, m[0], fmt.Sprintf("the golden corpus has %d cases (as TestP2 counts them)", truth.Cases))
				}
			}
			for _, m := range passTally.FindAllStringSubmatch(p.Text, -1) {
				seen.CountClaims++
				if atoi(m[1]) != truth.Cases || atoi(m[2]) != truth.Cases {
					add(p, m[0], fmt.Sprintf("the golden corpus has %d cases (as TestP2 counts them)", truth.Cases))
				}
			}
		}
		for _, m := range optionClaim.FindAllStringSubmatch(p.Text, -1) {
			seen.CountClaims++
			if n := atoi(m[1]); n != len(truth.Terms) {
				add(p, m[0], fmt.Sprintf("the option table has %d options", len(truth.Terms)))
			}
		}
		for _, m := range spinRangeRef.FindAllStringSubmatch(p.Text, -1) {
			seen.CountClaims++
			if lo, hi := atoi(m[1]), atoi(m[2]); lo != truth.SpinLow || hi != truth.SpinHigh {
				add(p, m[0], fmt.Sprintf("pnut-fusion -V says Spin2 v%d–v%d", truth.SpinLow, truth.SpinHigh))
			}
		}
	}
	return out
}
