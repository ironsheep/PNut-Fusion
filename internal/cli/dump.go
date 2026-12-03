package cli

import (
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/ironsheep/PNut-Fusion/internal/cli/cmdline"
)

// argumentDump is what -v prints when no source file was given: the
// operands, every argument, and the options that were set, in the form
// Node's util.inspect gives them (strings in single quotes, an array's
// length shown last). Each value stays on one line when it fits in 80
// columns and is otherwise written one entry per line.
func argumentDump(operands, args []string, opts *cmdline.Options, filename *string) string {
	var fields []string
	for _, f := range opts.Fields() {
		fields = append(fields, f.Key+": "+inspectValue(f.Value, 2))
	}
	if filename == nil {
		fields = append(fields, "filename: undefined")
	} else {
		fields = append(fields, "filename: "+inspectString(*filename))
	}
	return "arguments: " + inspectArray(operands, 0) + "\n" +
		"combArguments: " + inspectArray(args, 0) + "\n" +
		"options: " + inspectEntries("{", "}", fields, 0) + "\n"
}

// inspectValue formats a bool, string or []string nested indent columns
// deep.
func inspectValue(v any, indent int) string {
	switch v := v.(type) {
	case bool:
		if v {
			return "true"
		}
		return "false"
	case string:
		return inspectString(v)
	case []string:
		return inspectArray(v, indent)
	}
	return "undefined"
}

// inspectArray formats a string array with its hidden length entry.
func inspectArray(a []string, indent int) string {
	entries := make([]string, 0, len(a)+1)
	for _, s := range a {
		entries = append(entries, inspectString(s))
	}
	entries = append(entries, "[length]: "+strconv.Itoa(len(a)))
	return inspectEntries("[", "]", entries, indent)
}

// inspectEntries joins entries between the open and closing braces on one
// line when they fit the 80-column break length, otherwise one per line.
func inspectEntries(open, closing string, entries []string, indent int) string {
	start := len(entries) + indent + len(open) + 10
	total := len(entries) + start
	fits := total+len(entries) <= 80
	for _, e := range entries {
		total += jsLen(e)
		if total > 80 {
			fits = false
		}
	}
	if fits && !strings.Contains(strings.Join(entries, ""), "\n") {
		return open + " " + strings.Join(entries, ", ") + " " + closing
	}
	pad := "\n" + strings.Repeat(" ", indent)
	return open + pad + "  " + strings.Join(entries, ","+pad+"  ") + pad + closing
}

// inspectString quotes s as util.inspect does: in single quotes, unless s
// holds one, then in double quotes, or in backquotes when it holds both;
// the quote in use, the backslash and control characters are escaped.
func inspectString(s string) string {
	quote := byte('\'')
	if strings.Contains(s, "'") {
		switch {
		case !strings.Contains(s, `"`):
			quote = '"'
		case !strings.Contains(s, "`") && !strings.Contains(s, "${"):
			quote = '`'
		}
	}
	var b strings.Builder
	b.WriteByte(quote)
	for _, r := range s {
		switch {
		case r == rune(quote) || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '\b':
			b.WriteString(`\b`)
		case r == '\t':
			b.WriteString(`\t`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\f':
			b.WriteString(`\f`)
		case r == '\r':
			b.WriteString(`\r`)
		case r < 0x20 || r == 0x7f:
			b.WriteString(`\x`)
			b.WriteByte("0123456789ABCDEF"[r>>4])
			b.WriteByte("0123456789ABCDEF"[r&15])
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte(quote)
	return b.String()
}

// jsLen is the length of s in UTF-16 code units.
func jsLen(s string) int { return len(utf16.Encode([]rune(s))) }
