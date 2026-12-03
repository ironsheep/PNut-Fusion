package jsstr

import (
	"path"
	"strings"
)

// The path functions follow Node's path.posix: "/" is the only separator.
// They differ from Go's path and path/filepath in ways PNut-TS's output
// shows: a dot-file has no extension, a basename suffix is removed only
// when something is left, and join keeps a trailing slash.

// Ext is path.extname: the text from the last "." of the last path
// element to its end, ignoring trailing slashes. An element with no ".",
// or whose only "." is its first character (".hidden"), or that is ".."
// has no extension and gives "". Go's path.Ext gives ".hidden" for
// ".hidden".
func Ext(p string) string {
	startDot, startPart, end := -1, 0, -1
	matchedSlash := true
	// preDotState is the kind of character last scanned to the left of
	// the last dot: 0 none yet, 1 a dot, -1 any other character.
	preDotState := 0
	for i := len(p) - 1; i >= 0; i-- {
		c := p[i]
		if c == '/' {
			if !matchedSlash {
				startPart = i + 1
				break
			}
			continue
		}
		if end == -1 {
			matchedSlash = false
			end = i + 1
		}
		switch {
		case c == '.':
			if startDot == -1 {
				startDot = i
			} else if preDotState != 1 {
				preDotState = 1
			}
		case startDot != -1:
			preDotState = -1
		}
	}
	if startDot == -1 || end == -1 || preDotState == 0 ||
		(preDotState == 1 && startDot == end-1 && startDot == startPart+1) {
		return ""
	}
	return p[startDot:end]
}

// Base is path.basename(p, suffix): the last path element, ignoring
// trailing slashes, with suffix removed from its end when the element
// ends with it and is longer than it. The comparison is case-sensitive.
// An empty suffix removes nothing, and a suffix equal to the whole of p
// gives "".
func Base(p, suffix string) string {
	start, end := 0, -1
	matchedSlash := true
	if suffix != "" && len(suffix) <= len(p) {
		if suffix == p {
			return ""
		}
		extIdx := len(suffix) - 1
		firstNonSlashEnd := -1
		for i := len(p) - 1; i >= 0; i-- {
			c := p[i]
			if c == '/' {
				if !matchedSlash {
					start = i + 1
					break
				}
				continue
			}
			if firstNonSlashEnd == -1 {
				matchedSlash = false
				firstNonSlashEnd = i + 1
			}
			if extIdx >= 0 {
				if c == suffix[extIdx] {
					extIdx--
					if extIdx == -1 {
						end = i
					}
				} else {
					extIdx = -1
					end = firstNonSlashEnd
				}
			}
		}
		if start == end {
			end = firstNonSlashEnd
		} else if end == -1 {
			end = len(p)
		}
		return p[start:end]
	}
	for i := len(p) - 1; i >= 0; i-- {
		if p[i] == '/' {
			if !matchedSlash {
				start = i + 1
				break
			}
		} else if end == -1 {
			matchedSlash = false
			end = i + 1
		}
	}
	if end == -1 {
		return ""
	}
	return p[start:end]
}

// Join is path.join: the non-empty elements joined with "/", then
// normalised by path.normalize. That resolves "." and ".." the way Go's
// path.Clean does but keeps a trailing slash, so Join("a", "b/") is
// "a/b/" and Join("a/..", "") is "."; with no non-empty element it is ".".
func Join(elem ...string) string {
	var parts []string
	for _, e := range elem {
		if e != "" {
			parts = append(parts, e)
		}
	}
	if len(parts) == 0 {
		return "."
	}
	joined := strings.Join(parts, "/")
	cleaned := path.Clean(joined)
	if strings.HasSuffix(joined, "/") && cleaned != "/" {
		cleaned += "/"
	}
	return cleaned
}
