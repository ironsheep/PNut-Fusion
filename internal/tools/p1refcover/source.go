package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// normalizeLines returns the key text of each line of C++ source: the line
// with its comments dropped and every run of white space made one space, with
// none at either end. A block comment may span lines; a string or character
// literal is read as one, so a // or /* inside it is not a comment. The
// source is read as Latin-1, OpenSpin's encoding, so every byte is one
// character and the text is valid UTF-8 whatever the file holds.
func normalizeLines(src []byte) []string {
	text := strings.ReplaceAll(string(src), "\r\n", "\n")
	raw := strings.Split(text, "\n")
	out := make([]string, len(raw))
	inBlock := false
	for i, l := range raw {
		var b strings.Builder
		var quote byte // the quote of the literal being read, or 0
		for j := 0; j < len(l); j++ {
			ch := l[j]
			next := byte(0)
			if j+1 < len(l) {
				next = l[j+1]
			}
			switch {
			case inBlock:
				if ch == '*' && next == '/' {
					inBlock = false
					j++
				}
			case quote != 0:
				writeLatin1(&b, ch)
				if ch == '\\' && next != 0 {
					writeLatin1(&b, next)
					j++
				} else if ch == quote {
					quote = 0
				}
			case ch == '/' && next == '/':
				j = len(l)
			case ch == '/' && next == '*':
				inBlock = true
				b.WriteByte(' ')
				j++
			case ch == '"' || ch == '\'':
				quote = ch
				b.WriteByte(ch)
			default:
				writeLatin1(&b, ch)
			}
		}
		out[i] = strings.Join(strings.Fields(b.String()), " ")
	}
	return out
}

func writeLatin1(b *strings.Builder, ch byte) {
	if ch < 0x80 {
		b.WriteByte(ch)
		return
	}
	b.WriteRune(rune(ch))
}

// fileScope is the function a line no function holds is keyed under.
const fileScope = "(file scope)"

// sources reads the files of the tree and keys their lines.
type sources struct {
	tree  sourceTree
	files map[string][]string // normalized lines by file
	// places caches, by file and function span, where each text stands in it.
	places map[spanKey]map[string][]int
}

type spanKey struct {
	file       string
	start, end int
}

func newSources(t sourceTree) *sources {
	return &sources{tree: t, files: map[string][]string{}, places: map[spanKey]map[string][]int{}}
}

func (s *sources) lines(file string) ([]string, error) {
	if l, ok := s.files[file]; ok {
		return l, nil
	}
	data, err := os.ReadFile(filepath.Join(s.tree.root, filepath.FromSlash(file)))
	if err != nil {
		return nil, err
	}
	l := normalizeLines(data)
	s.files[file] = l
	return l, nil
}

// key returns the function name and key text of a line. The text is the
// line's normalized text; when the function, or for a line no function holds
// the file, has that text on more than one line, " #n" follows it, n being the
// line's place among them, counted from 1.
func (s *sources) key(id lineID, lc *lineCount) (fn, text string, err error) {
	lines, err := s.lines(id.file)
	if err != nil {
		return "", "", err
	}
	if id.line < 1 || id.line > len(lines) {
		return "", "", fmt.Errorf("%s has no line %d: the source tree is not the one the build compiled", id.file, id.line)
	}
	f, ok := lc.enclosing()
	span := spanKey{id.file, f.start, f.end}
	fn = f.name
	if !ok {
		span, fn = spanKey{id.file, 1, len(lines)}, fileScope
	}
	if span.start < 1 || span.end > len(lines) || span.start > id.line || id.line > span.end {
		return "", "", fmt.Errorf("%s:%d: function %s spans lines %d-%d, which do not hold the line in the source tree", id.file, id.line, fn, span.start, span.end)
	}
	text = lines[id.line-1]
	places := s.places[span]
	if places == nil {
		places = map[string][]int{}
		for n := span.start; n <= span.end; n++ {
			places[lines[n-1]] = append(places[lines[n-1]], n)
		}
		s.places[span] = places
	}
	if at := places[text]; len(at) > 1 {
		for i, n := range at {
			if n == id.line {
				text += " #" + strconv.Itoa(i+1)
				break
			}
		}
	}
	return fn, text, nil
}
