package main

import (
	"fmt"
	"net/url"
	"os"
	"strings"
	"unicode"
)

// page is a page of GitHub's Markdown, built from the top down. The strings its
// methods take are Markdown: what comes from the compiler's source or from a
// record goes through plain or code first.
type page struct {
	text strings.Builder
	// targets are the links written once, at the foot of the page, and numbers
	// is the place of each.
	targets []string
	numbers map[string]int
}

// reference is a link to a target that many places of the page may share.
func (p *page) reference(text, target string) string {
	n, ok := p.numbers[target]
	if !ok {
		if p.numbers == nil {
			p.numbers = make(map[string]int)
		}
		p.targets = append(p.targets, target)
		n = len(p.targets)
		p.numbers[target] = n
	}
	return fmt.Sprintf("[%s][%d]", text, n)
}

func (p *page) heading(level int, title string) {
	if p.text.Len() > 0 {
		p.text.WriteByte('\n')
	}
	_, _ = fmt.Fprintf(&p.text, "%s %s\n", strings.Repeat("#", level), title)
}

func (p *page) paragraph(text string) { _, _ = fmt.Fprintf(&p.text, "\n%s\n", text) }

func (p *page) list(items []string) {
	p.text.WriteByte('\n')
	for _, item := range items {
		_, _ = fmt.Fprintf(&p.text, "- %s\n", item)
	}
}

// table writes a table. A column whose title starts with > is aligned right.
func (p *page) table(columns []string, rows [][]string) {
	titles, rules := make([]string, len(columns)), make([]string, len(columns))
	for i, c := range columns {
		title, right := strings.CutPrefix(c, ">")
		titles[i], rules[i] = title, "---"
		if right {
			rules[i] = "---:"
		}
	}
	p.text.WriteByte('\n')
	for _, row := range append([][]string{titles, rules}, rows...) {
		p.text.WriteString("| " + strings.Join(row, " | ") + " |\n")
	}
}

// String is the page with the targets of its references.
func (p *page) String() string {
	var b strings.Builder
	b.WriteString(p.text.String())
	for i, target := range p.targets {
		if i == 0 {
			b.WriteByte('\n')
		}
		_, _ = fmt.Fprintf(&b, "[%d]: %s\n", i+1, target)
	}
	return b.String()
}

func (p *page) write(file string) error {
	return os.WriteFile(file, []byte(p.String()), 0o644)
}

// markup escapes every character that Markdown, or GitHub's mathematics between
// dollar signs, would take as its own.
var markup = strings.NewReplacer(`\`, `\\`, "`", "\\`", "*", `\*`, "_", `\_`, "[", `\[`, "]", `\]`,
	"<", `\<`, ">", `\>`, "|", `\|`, "~", `\~`, "&", `\&`, "$", "&#36;", "\n", " ")

// plain is the Markdown that shows s as it is.
func plain(s string) string { return markup.Replace(s) }

// code is the Markdown that shows s as code, in a cell of a table.
func code(s string) string {
	if s == "" {
		return ""
	}
	longest, run := 0, 0
	for _, r := range s {
		if r != '`' {
			run = 0
			continue
		}
		run++
		longest = max(longest, run)
	}
	fence := strings.Repeat("`", longest+1)
	if strings.HasPrefix(s, "`") || strings.HasSuffix(s, "`") {
		s = " " + s + " "
	}
	return fence + strings.NewReplacer("|", `\|`, "\n", " ").Replace(s) + fence
}

func link(text, target string) string { return "[" + text + "](" + target + ")" }

func bold(text string) string { return "**" + text + "**" }

// anchor is the name GitHub gives a heading, for a link to it.
func anchor(title string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == ' ':
			return '-'
		case r == '-', r == '_', unicode.IsLetter(r), unicode.IsDigit(r):
			return unicode.ToLower(r)
		}
		return -1
	}, title)
}

// escapePath is a file's path as part of a link.
func escapePath(path string) string {
	parts := strings.Split(path, "/")
	for i, s := range parts {
		parts[i] = url.PathEscape(s)
	}
	return strings.Join(parts, "/")
}
