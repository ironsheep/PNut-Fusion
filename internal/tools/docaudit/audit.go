package main

import (
	"bytes"
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/cli/cmdline"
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
	// Version is the version the binary reports, as stamped: x.y.z for a
	// release build, a git-describe string for a local one.
	Version string
	// Terms are the option table's terms ("-o, --output <name>").
	Terms []string
	// Binary is the built executable's bytes, where the compiler's message
	// text sits as string literals.
	Binary []byte
	// SpinLow and SpinHigh are the Spin2 versions the binary says it compiles.
	SpinLow, SpinHigh int
	// Cases is the number of cases the P2 regression run compiles.
	Cases int
	// P1Cases is the number of cases the P1 regression run judges.
	P1Cases int
	// MultiErrorCases and P1MultiErrorCases are the numbers of cases of the
	// P2 and P1 multi-error areas, as TestMultiError runs them.
	MultiErrorCases, P1MultiErrorCases int
	// GateSteps is the number of steps of the release gate, read from the
	// labels of the Makefile's release-gate recipe.
	GateSteps int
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
	case classPointer:
		return 3
	}
	return 2
}

// ---- ORPHAN ----------------------------------------------------------------

// A block is quoted CLI output when its first non-blank line is the start of
// the binary's -h output ("pnuts: Usage: ...") or of its -V output
// ("pnuts v... (Spin2 ...)"), under either name the program is started as; every
// line of it must then be a line the binary prints. Any other block is read
// line by line: a line that starts with a pnuts, pnut-fusion or pnut-ts command
// is a quoted command, whose options must be in the option table, and a line
// laid out as an option's help entry must name an option of the table and
// describe it in the words of the help.
var (
	helpOpening    = regexp.MustCompile(`^(?:pnuts|pnut-fusion): Usage: `)
	versionOpening = regexp.MustCompile(`^(?:pnuts|pnut-fusion) v\S+ \(Spin2 `)
	commandLine    = regexp.MustCompile(`^\s*(?:\$\s+)?(pnuts|pnut-fusion|pnut-ts)\s+(.*)$`)
	optionEntry    = regexp.MustCompile(`^\s{0,6}((?:-[A-Za-z], )?--[A-Za-z][\w-]*(?: <[^>]+>)?)\s{2,}(\S.*)$`)
)

// asPnuts reads a line of the binary's output quoted under the alias, pnut-fusion,
// as the binary prints it under its own name, pnuts: the program is the same
// and names itself by the name it is started as.
func asPnuts(l string) string {
	if rest, ok := strings.CutPrefix(l, "pnut-fusion v"); ok {
		return "pnuts v" + rest
	}
	if rest, ok := strings.CutPrefix(l, "pnut-fusion: Usage: pnut-fusion "); ok {
		return "pnuts: Usage: pnuts " + rest
	}
	return l
}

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
		l = asPnuts(markVersions(strings.TrimRight(l, " \t\r")))
		if strings.TrimSpace(l) == "" || have[l] {
			continue
		}
		out = append(out, Finding{classOrphan, b.Doc, b.Line + i, strings.TrimSpace(l),
			"not a line of pnuts -h; " + nearest(l, helpLines)})
	}
	return out
}

func checkVersionBlock(b block, truth Truth) []Finding {
	var out []Finding
	for i, l := range b.Lines {
		l = asPnuts(markVersions(strings.TrimRight(l, " \t\r")))
		if strings.TrimSpace(l) == "" || l == truth.VersionLine {
			continue
		}
		out = append(out, Finding{classOrphan, b.Doc, b.Line + i, strings.TrimSpace(l),
			fmt.Sprintf("not the output of pnuts -V, which prints %q", truth.VersionLine)})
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
// rest), and "#" starts a comment. The words that choose the target are not
// options but are known, and the words after --openspin are OpenSpin's
// command line, which the table does not describe.
func unknownOptions(args string, o options) []string {
	if i := strings.Index(args, " #"); i >= 0 {
		args = args[:i]
	}
	var bad []string
	for _, w := range strings.Fields(args) {
		switch {
		case w == "--" || w == cmdline.OpenSpinWord:
			return bad
		case w == cmdline.P1Word || w == cmdline.P2Word:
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
//	<N> [P1|P2] [golden] case(s)    on a line that speaks of the corpus, the
//	/ <N>-case                      goldens or the regression run
//	<N>/<M> pass                    a pass tally of the regression run
//	<N> options                     the option table's length
//	Spin2 vNN-vNN                   the range the binary prints for -V
//	<N> steps                       in a paragraph that names the release gate
//
// A case count is of the P1 corpus when the claim says P1 before "case", or,
// when it does not say, the last personality the line names before the claim
// is P1 (P1, OpenSpin, Spin1); every other case count is of the P2 corpus.
var (
	caseClaim    = regexp.MustCompile(`\b(\d[\d,]*)[- ](?:(P[12])[- ])?(?:golden[- ])?cases?\b`)
	caseContext  = regexp.MustCompile(`(?i)corpus|golden|regress`)
	areaName     = regexp.MustCompile(`(?i)multi-?error`)
	corpusName   = regexp.MustCompile(`(?i)corpus|golden`)
	passTally    = regexp.MustCompile(`\b(\d[\d,]*)/(\d[\d,]*)\s+pass`)
	optionClaim  = regexp.MustCompile(`\b(\d+)\s+(?:command[- ]line\s+)?options\b`)
	spinRangeRef = regexp.MustCompile(`Spin2 v(\d+)\s*[–-]\s*v?(\d+)`)
	personality  = regexp.MustCompile(`(?i)\bp1\b|\bp2\b|\bopenspin\b|\bspin ?1\b|\bpnut-ts\b|\bspin ?2\b`)
	p1Marker     = regexp.MustCompile(`(?i)^(?:p1|openspin|spin ?1)$`)
)

func atoi(s string) int {
	n, _ := strconv.Atoi(strings.ReplaceAll(s, ",", ""))
	return n
}

// claimIsArea reports whether the count at offset at of line counts the cases of
// a multi-error area rather than a golden corpus: the area is named before it on
// the line, after any corpus is, or, with neither named before it, later on the
// line.
func claimIsArea(line string, at int) bool {
	last := func(re *regexp.Regexp) int {
		ms := re.FindAllStringIndex(line[:at], -1)
		if len(ms) == 0 {
			return -1
		}
		return ms[len(ms)-1][0]
	}
	area, corpus := last(areaName), last(corpusName)
	if area < 0 && corpus < 0 {
		return areaName.MatchString(line[at:])
	}
	return area > corpus
}

// claimIsP1 reports whether the count claim at line[at:] speaks of the P1
// corpus, given the personality tag the claim itself carries (empty when it
// carries none).
func claimIsP1(line string, at int, tag string) bool {
	if tag != "" {
		return tag == "P1"
	}
	marks := personality.FindAllString(line[:at], -1)
	return len(marks) > 0 && p1Marker.MatchString(marks[len(marks)-1])
}

// A step claim is a count of steps: digits or a number word, then "steps".
// "one" is left out because the plural never follows it.
var (
	stepClaim = regexp.MustCompile(`(?i)\b(\d+|two|three|four|five|six|seven|eight|nine|ten|eleven|twelve|thirteen|fourteen|fifteen|sixteen|seventeen|eighteen|nineteen|twenty)\s+steps\b`)
	gateName  = regexp.MustCompile(`(?i)\brelease[- ]gate\b`)
)

var numberWords = map[string]int{
	"two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7, "eight": 8, "nine": 9, "ten": 10,
	"eleven": 11, "twelve": 12, "thirteen": 13, "fourteen": 14, "fifteen": 15, "sixteen": 16,
	"seventeen": 17, "eighteen": 18, "nineteen": 19, "twenty": 20,
}

// paragraphs groups prose lines into paragraphs. A blank line ends one, except
// where it touches a fenced block (the prose around a fence has a gap in its
// line numbers): a command block belongs to the paragraph that introduces it,
// and the sentence after it, to the same paragraph.
func paragraphs(prose []proseLine) [][]proseLine {
	var out [][]proseLine
	var cur []proseLine
	flush := func() {
		if len(cur) > 0 {
			out = append(out, cur)
			cur = nil
		}
	}
	for i, p := range prose {
		if strings.TrimSpace(p.Text) == "" {
			prevGap := i > 0 && prose[i-1].N != p.N-1
			nextGap := i+1 < len(prose) && prose[i+1].N != p.N+1
			if !prevGap && !nextGap {
				flush()
			}
			continue
		}
		cur = append(cur, p)
	}
	flush()
	return out
}

var sectionHeading = regexp.MustCompile(`^##\s+\[?v?([^\]\s]+)`)

// sectionOf keeps of a changelog's prose the lines before its first section and
// the lines of the one section whose heading names version exactly, with or
// without brackets and a leading v. Every other section describes the gate of
// its own release. A version that names no section, as a local build's does,
// keeps only the lines before the first.
func sectionOf(prose []proseLine, version string) []proseLine {
	var out []proseLine
	keep := true
	for _, p := range prose {
		if m := sectionHeading.FindStringSubmatch(p.Text); m != nil {
			keep = version != "" && m[1] == strings.TrimPrefix(version, "v")
		}
		if keep {
			out = append(out, p)
		}
	}
	return out
}

// checkSteps reports each step count that a paragraph naming the release gate
// states differently from the gate's own.
func checkSteps(doc string, prose []proseLine, truth Truth, seen *Examined) []Finding {
	var out []Finding
	if path.Base(filepath.ToSlash(doc)) == "CHANGELOG.md" {
		prose = sectionOf(prose, truth.Version)
	}
	for _, para := range paragraphs(prose) {
		names := false
		for _, p := range para {
			names = names || gateName.MatchString(p.Text)
		}
		if !names {
			continue
		}
		for _, p := range para {
			for _, m := range stepClaim.FindAllStringSubmatch(p.Text, -1) {
				seen.CountClaims++
				n, isWord := numberWords[strings.ToLower(m[1])]
				if !isWord {
					n = atoi(m[1])
				}
				if n != truth.GateSteps {
					out = append(out, Finding{classCount, doc, p.N, m[0],
						fmt.Sprintf("this paragraph says the release gate has %d steps; the n/%d labels of the Makefile's release-gate recipe say %d", n, truth.GateSteps, truth.GateSteps)})
				}
			}
		}
	}
	return out
}

func checkCounts(doc string, prose []proseLine, truth Truth, seen *Examined) []Finding {
	out := checkSteps(doc, prose, truth, seen)
	add := func(p proseLine, quote, verdict string) {
		out = append(out, Finding{classCount, doc, p.N, quote, verdict})
	}
	corpusVerdict := func(line string, at int, tag string) (int, string) {
		isP1, isArea := claimIsP1(line, at, tag), claimIsArea(line, at)
		switch {
		case isArea && isP1:
			return truth.P1MultiErrorCases, fmt.Sprintf("the P1 multi-error area has %d cases (as TestMultiError runs them)", truth.P1MultiErrorCases)
		case isArea:
			return truth.MultiErrorCases, fmt.Sprintf("the P2 multi-error area has %d cases (as TestMultiError runs them)", truth.MultiErrorCases)
		case isP1:
			return truth.P1Cases, fmt.Sprintf("the P1 golden corpus has %d cases (as TestP1 counts them, one per case folder)", truth.P1Cases)
		}
		return truth.Cases, fmt.Sprintf("the golden corpus has %d cases (as TestP2 counts them)", truth.Cases)
	}
	for _, p := range prose {
		if caseContext.MatchString(p.Text) || areaName.MatchString(p.Text) {
			for _, m := range caseClaim.FindAllStringSubmatchIndex(p.Text, -1) {
				seen.CountClaims++
				tag := ""
				if m[4] >= 0 {
					tag = p.Text[m[4]:m[5]]
				}
				want, verdict := corpusVerdict(p.Text, m[0], tag)
				if n := atoi(p.Text[m[2]:m[3]]); n != want {
					add(p, p.Text[m[0]:m[1]], verdict)
				}
			}
			for _, m := range passTally.FindAllStringSubmatchIndex(p.Text, -1) {
				seen.CountClaims++
				want, verdict := corpusVerdict(p.Text, m[0], "")
				if atoi(p.Text[m[2]:m[3]]) != want || atoi(p.Text[m[4]:m[5]]) != want {
					add(p, p.Text[m[0]:m[1]], verdict)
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
				add(p, m[0], fmt.Sprintf("pnuts -V says Spin2 v%d–v%d", truth.SpinLow, truth.SpinHigh))
			}
		}
	}
	return out
}
