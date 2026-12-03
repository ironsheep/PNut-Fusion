package jsstr

import (
	"path"
	"runtime"
	"strings"
)

// Flavor is one of Node's two path implementations. PNut-TS runs Node's
// native one: path.win32 on Windows and path.posix everywhere else, so the
// output names it shows depend on the platform it runs on.
//
// Both differ from Go's path and path/filepath in ways PNut-TS's output
// shows: a dot-file has no extension, a basename suffix is removed only when
// something is left, and join keeps a trailing separator.
type Flavor uint8

const (
	// Posix is path.posix: "/" is the only separator.
	Posix Flavor = iota
	// Win32 is path.win32: "\" and "/" both separate, a drive letter
	// ("C:") or a UNC prefix ("\\server\share") is a root, and Join
	// writes "\".
	Win32
)

// Native is the flavor Node's path module uses on this platform.
func Native() Flavor {
	if runtime.GOOS == "windows" {
		return Win32
	}
	return Posix
}

// Ext is Native().Ext.
func Ext(p string) string { return Native().Ext(p) }

// Base is Native().Base.
func Base(p, suffix string) string { return Native().Base(p, suffix) }

// Join is Native().Join.
func Join(elem ...string) string { return Native().Join(elem...) }

// Dir is Native().Dir.
func Dir(p string) string { return Native().Dir(p) }

// IsAbs is Native().IsAbs.
func IsAbs(p string) bool { return Native().IsAbs(p) }

// isSep reports whether c separates path elements in this flavor.
func (f Flavor) isSep(c byte) bool {
	return c == '/' || (f == Win32 && c == '\\')
}

// driveLen is the length of a leading drive letter and colon ("C:"), which
// Win32 skips when looking for the last element; 0 when there is none.
func (f Flavor) driveLen(p string) int {
	if f == Win32 && len(p) >= 2 && isDriveLetter(p[0]) && p[1] == ':' {
		return 2
	}
	return 0
}

// isDriveLetter reports whether c can name a Windows drive.
func isDriveLetter(c byte) bool {
	return ('A' <= c && c <= 'Z') || ('a' <= c && c <= 'z')
}

// Ext is path.extname: the text from the last "." of the last path
// element to its end, ignoring trailing separators. An element with no
// ".", or whose only "." is its first character (".hidden"), or that is
// ".." has no extension and gives "". Go's path.Ext gives ".hidden" for
// ".hidden". The case of the extension is kept.
func (f Flavor) Ext(p string) string {
	start := f.driveLen(p)
	startDot, startPart, end := -1, start, -1
	matchedSlash := true
	// preDotState is the kind of character last scanned to the left of
	// the last dot: 0 none yet, 1 a dot, -1 any other character.
	preDotState := 0
	for i := len(p) - 1; i >= start; i-- {
		c := p[i]
		if f.isSep(c) {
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
// trailing separators, with suffix removed from its end when the element
// ends with it and is longer than it. The comparison is case-sensitive.
// An empty suffix removes nothing, and a suffix equal to the whole of p
// gives "".
func (f Flavor) Base(p, suffix string) string {
	start, end := f.driveLen(p), -1
	matchedSlash := true
	if suffix != "" && len(suffix) <= len(p) {
		if suffix == p {
			return ""
		}
		extIdx := len(suffix) - 1
		firstNonSlashEnd := -1
		for i := len(p) - 1; i >= start; i-- {
			c := p[i]
			if f.isSep(c) {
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
	for i := len(p) - 1; i >= start; i-- {
		if f.isSep(p[i]) {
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

// Dir is path.dirname: p without its last element and the separators
// before it. A path with no separator gives "."; a root gives itself.
func (f Flavor) Dir(p string) string {
	if f == Win32 {
		return win32Dir(p)
	}
	if p == "" {
		return "."
	}
	hasRoot := p[0] == '/'
	end := -1
	matchedSlash := true
	for i := len(p) - 1; i >= 1; i-- {
		if p[i] == '/' {
			if !matchedSlash {
				end = i
				break
			}
		} else {
			matchedSlash = false
		}
	}
	switch {
	case end == -1 && hasRoot:
		return "/"
	case end == -1:
		return "."
	case hasRoot && end == 1:
		return "//"
	}
	return p[:end]
}

// IsAbs is path.isAbsolute. In Win32 a path starting with either separator
// is absolute, as is a drive letter followed by a colon and a separator;
// "C:x" is relative to drive C's current directory.
func (f Flavor) IsAbs(p string) bool {
	if p == "" {
		return false
	}
	if f == Posix {
		return p[0] == '/'
	}
	return f.isSep(p[0]) || (len(p) > 2 && isDriveLetter(p[0]) && p[1] == ':' && f.isSep(p[2]))
}

// Join is path.join: the non-empty elements joined with the separator,
// then normalised by path.normalize. With no non-empty element it is ".".
//
// Posix normalising resolves "." and ".." the way Go's path.Clean does but
// keeps a trailing slash, so Join("a", "b/") is "a/b/" and Join("a/..", "")
// is ".". Win32 also keeps a drive or UNC root, writes every separator as
// "\", and guards names Windows reserves (see win32Normalize).
func (f Flavor) Join(elem ...string) string {
	var parts []string
	for _, e := range elem {
		if e != "" {
			parts = append(parts, e)
		}
	}
	if len(parts) == 0 {
		return "."
	}
	if f == Win32 {
		return win32Join(parts)
	}
	joined := strings.Join(parts, "/")
	cleaned := path.Clean(joined)
	if strings.HasSuffix(joined, "/") && cleaned != "/" {
		cleaned += "/"
	}
	return cleaned
}
