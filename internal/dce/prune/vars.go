package prune

import "strings"

// declarator is one name of a VAR statement and the text that declares it.
type declarator struct {
	// start and end are the columns of its text, without the spaces around it.
	start, end int
	// prefix is the text before the name: the type, when this declarator
	// carries one.
	prefix string
	// name is the variable's name, upper case.
	name string
}

// splitVar splits the masked line of a VAR statement into its declarators: the
// pieces between its top-level commas, after a VAR keyword the line may begin
// with. codeEnd is the column the code ends at. ok is false for a line it
// cannot read as declarators.
func splitVar(line, masked string) (ds []declarator, codeEnd int, ok bool) {
	i := 0
	for i < len(masked) && (masked[i] == ' ' || masked[i] == '\t') {
		i++
	}
	if w := wordAt(masked, i); strings.EqualFold(masked[i:w], "VAR") {
		i = w
	}
	codeEnd = len(strings.TrimRight(masked, " \t\r"))
	depth, start := 0, -1
	flush := func(end int) bool {
		if start < 0 {
			return false
		}
		d, ok := parseDeclarator(line, masked, start, end)
		if !ok {
			return false
		}
		ds = append(ds, d)
		start = -1
		return true
	}
	for ; i < codeEnd; i++ {
		switch c := masked[i]; {
		case c == ',' && depth == 0:
			if !flush(i) {
				return nil, 0, false
			}
		case c == ' ' || c == '\t':
		default:
			if start < 0 {
				start = i
			}
			switch c {
			case '[', '(':
				depth++
			case ']', ')':
				depth--
			}
		}
	}
	if !flush(codeEnd) {
		return nil, 0, false
	}
	return ds, codeEnd, depth == 0 && len(ds) > 0
}

// parseDeclarator reads the declarator in columns start to end: its name is the
// last word outside brackets.
func parseDeclarator(line, masked string, start, end int) (declarator, bool) {
	end = start + len(strings.TrimRight(masked[start:end], " \t"))
	depth, nameAt, nameEnd := 0, -1, -1
	for i := start; i < end; {
		switch c := masked[i]; {
		case c == '[' || c == '(':
			depth++
			i++
		case c == ']' || c == ')':
			depth--
			i++
		case depth == 0 && isNameStart(c):
			nameAt, nameEnd = i, wordAt(masked, i)
			i = nameEnd
		default:
			i++
		}
	}
	if nameAt < 0 {
		return declarator{}, false
	}
	return declarator{
		start: start, end: end,
		prefix: strings.TrimSpace(line[start:nameAt]),
		name:   strings.ToUpper(line[nameAt:nameEnd]),
	}, true
}

// dropDeclarators returns line without the declarators whose names are in
// drop, and with empty set when none is left. It is false when a name in drop is
// not one of the line's, or the line is not a list of declarators. A type a
// dropped declarator carried is written before the first declarator kept after
// it that has none.
func dropDeclarators(line, masked string, drop map[string]bool) (text string, empty, ok bool) {
	ds, codeEnd, ok := splitVar(line, masked)
	if !ok {
		return "", false, false
	}
	var out []string
	var effective, written string
	found := 0
	for _, d := range ds {
		if d.prefix != "" {
			effective = d.prefix
		}
		if drop[d.name] {
			found++
			continue
		}
		piece := line[d.start:d.end]
		if d.prefix == "" && effective != written {
			piece = effective + " " + piece
		}
		written = effective
		out = append(out, piece)
	}
	switch {
	case found != len(drop):
		return "", false, false
	case len(out) == 0:
		return "", true, true
	}
	return line[:ds[0].start] + strings.Join(out, ", ") + line[codeEnd:], false, true
}
