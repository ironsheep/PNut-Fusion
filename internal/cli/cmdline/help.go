package cmdline

import (
	"encoding/json"
	"strings"
	"unicode/utf8"

	"github.com/ironsheep/PNut-Fusion/internal/jsstr"
)

// The help text is laid out as commander lays it out for an 80-column
// output: each option's term padded to the widest term, two spaces, then
// its description wrapped under itself.
const (
	helpWidth     = 80
	itemIndent    = 2 // before each term
	itemSeparator = 2 // between the term column and the description
	minColumn     = 40
)

// targetHelp describes the words that choose the target, in the order of
// TargetWords. They are listed apart from the options because no option
// reads them.
var targetHelp = map[string]string{
	P1Word:       "Compile for P1 (Spin/PASM), whatever the file's extension",
	P2Word:       "Compile for P2 (Spin2/PASM2), whatever the file's extension",
	OpenSpinWord: "Compile for P1, reading every other argument as OpenSpin does (--openspin -h lists them)",
}

// Help returns everything --help writes for the command named program at
// the given version: a blank line, the usage block prefixed by
// "program: ", the options, the words that choose the target, and the
// examples. Lines end with LF.
func Help(program, version string) string {
	termWidth := 0
	for i := range table {
		termWidth = max(termWidth, utf8.RuneCountInString(table[i].flags()))
	}
	item := func(term, desc string) string {
		full := term + strings.Repeat(" ", termWidth+itemSeparator-utf8.RuneCountInString(term)) + desc
		return indentLines(wrap(full, helpWidth-itemIndent, termWidth+itemSeparator), itemIndent)
	}
	items := make([]string, len(table))
	for i := range table {
		items[i] = item(table[i].flags(), table[i].helpDescription())
	}
	var targets []string
	for _, word := range TargetWords() {
		targets = append(targets, item(word, targetHelp[word]))
	}

	var b strings.Builder
	b.WriteString("\n")
	b.WriteString(program + ": ")
	b.WriteString("Usage: " + program + " [options] filename\n")
	b.WriteString("\n")
	b.WriteString(wrap("Propeller Spin/PASM and Spin2/PASM2 compiler - v"+version, helpWidth, 0) + "\n")
	b.WriteString("\n")
	b.WriteString("Options:\n")
	b.WriteString(strings.Join(items, "\n") + "\n")
	b.WriteString("\n")
	b.WriteString(wrap("Target (a .spin file is compiled for P1, a .spin2 file for P2; these words, anywhere in the command line, choose instead):", helpWidth, 0) + "\n")
	b.WriteString(strings.Join(targets, "\n") + "\n")
	b.WriteString("\n")
	b.WriteString("      Example:\n")
	b.WriteString("         $ " + program + " my-top-level.spin2         # compile leaving .bin file\n")
	b.WriteString("         $ " + program + " -l my-top-level.spin2      # compile file leaving .bin and .lst files\n")
	b.WriteString("         $ " + program + " my-top-level.spin          # compile for P1 leaving .binary file\n")
	b.WriteString("         \n")
	return b.String()
}

// helpDescription is the option's description as help shows it: with its
// choices, each quoted as JSON, when it has any.
func (opt *option) helpDescription() string {
	if opt.choices == nil {
		return opt.desc
	}
	quoted := make([]string, len(opt.choices))
	for i, c := range opt.choices {
		quoted[i] = jsonString(c)
	}
	return opt.desc + " (choices: " + strings.Join(quoted, ", ") + ")"
}

// jsonString is JSON.stringify of a string.
func jsonString(s string) string {
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s) // a string always encodes
	return strings.TrimSuffix(b.String(), "\n")
}

// indentLines puts n spaces before every line of s.
func indentLines(s string, n int) string {
	pad := strings.Repeat(" ", n)
	return pad + strings.ReplaceAll(s, "\n", "\n"+pad)
}

// wrap is commander's Help.wrap: the text after the first indent
// characters is broken into lines of at most width-indent-1 characters,
// at whitespace, and every line after the first is indented by indent
// spaces. When that column would be narrower than minColumn the text is
// left as it is.
func wrap(s string, width, indent int) string {
	column := width - indent
	if column < minColumn {
		return s
	}
	r := []rune(s)
	lead, text := string(r[:indent]), r[indent:]
	lines := columnLines(text, column-1)
	pad := strings.Repeat(" ", indent)
	for i, line := range lines {
		if line == "\n" {
			lines[i] = ""
			continue
		}
		line = strings.TrimRightFunc(line, jsstr.IsSpace)
		if i > 0 {
			line = pad + line
		}
		lines[i] = line
	}
	return lead + strings.Join(lines, "\n")
}

// columnLines splits text as commander's wrap regular expression matches
// it, globally:
//
//	\n|.{1,max}([\s​]|$)|[^\s​]+?([\s​]|$)
//
// A piece is a line feed, or the longest run of up to max characters that
// is followed by a break (which the piece takes) or by the end, or else a
// run of non-break characters up to and including the next break. A
// position where nothing matches is skipped.
func columnLines(text []rune, maxRun int) []string {
	isBreak := func(c rune) bool { return jsstr.IsSpace(c) || c == '​' }
	isDot := func(c rune) bool { return c != '\n' && c != '\r' && c != ' ' && c != ' ' }

	var pieces []string
	for pos := 0; pos < len(text); {
		if text[pos] == '\n' {
			pieces = append(pieces, "\n")
			pos++
			continue
		}
		// The longest run of "." characters, up to maxRun, that ends at a
		// break or at the end of the text.
		run := 0
		for run < maxRun && pos+run < len(text) && isDot(text[pos+run]) {
			run++
		}
		matched := false
		for k := run; k >= 1; k-- {
			end := pos + k
			if end == len(text) {
				pieces = append(pieces, string(text[pos:end]))
				pos = end
				matched = true
				break
			}
			if isBreak(text[end]) {
				pieces = append(pieces, string(text[pos:end+1]))
				pos = end + 1
				matched = true
				break
			}
		}
		if matched {
			continue
		}
		if isBreak(text[pos]) {
			pos++
			continue
		}
		end := pos + 1
		for end < len(text) && !isBreak(text[end]) {
			end++
		}
		if end < len(text) {
			end++
		}
		pieces = append(pieces, string(text[pos:end]))
		pos = end
	}
	return pieces
}
