package jsstr

import (
	"strings"
	"unicode/utf8"
)

// This file holds the parts of path.win32 that differ in shape from
// path.posix, not just in their separator: the root a path starts with
// (a drive "C:", "C:\", a UNC share "\\server\share\", or a device
// "\\.\NAME"), and the guards Node 24 applies to names Windows reserves for
// devices.

// isWin32Sep reports whether c is "\" or "/".
func isWin32Sep(c byte) bool { return c == '/' || c == '\\' }

// win32Dir is path.win32.dirname.
func win32Dir(p string) string {
	n := len(p)
	if n == 0 {
		return "."
	}
	rootEnd, offset := -1, 0
	if n == 1 {
		if isWin32Sep(p[0]) {
			return p
		}
		return "."
	}
	switch {
	case isWin32Sep(p[0]):
		rootEnd, offset = 1, 1
		if isWin32Sep(p[1]) {
			// A possible UNC root: two separators, a server, separators,
			// a share.
			j := 2
			last := j
			for j < n && !isWin32Sep(p[j]) {
				j++
			}
			if j < n && j != last {
				last = j
				for j < n && isWin32Sep(p[j]) {
					j++
				}
				if j < n && j != last {
					last = j
					for j < n && !isWin32Sep(p[j]) {
						j++
					}
					if j == n {
						return p // the UNC root alone
					}
					if j != last {
						rootEnd, offset = j+1, j+1
					}
				}
			}
		}
	case isDriveLetter(p[0]) && p[1] == ':':
		rootEnd = 2
		if n > 2 && isWin32Sep(p[2]) {
			rootEnd = 3
		}
		offset = rootEnd
	}
	end := -1
	matchedSlash := true
	for i := n - 1; i >= offset; i-- {
		if isWin32Sep(p[i]) {
			if !matchedSlash {
				end = i
				break
			}
		} else {
			matchedSlash = false
		}
	}
	if end == -1 {
		if rootEnd == -1 {
			return "."
		}
		end = rootEnd
	}
	return p[:end]
}

// win32Join is path.win32.join over parts, which are all non-empty.
func win32Join(parts []string) string {
	first := parts[0]
	joined := strings.Join(parts, `\`)

	// Two leading separators would read as a UNC root, so a run of them is
	// collapsed to one, unless the first part plainly is a UNC path:
	// exactly two separators and then something else.
	needsReplace := true
	slashCount := 0
	if isWin32Sep(first[0]) {
		slashCount++
		if len(first) > 1 && isWin32Sep(first[1]) {
			slashCount++
			if len(first) > 2 {
				if isWin32Sep(first[2]) {
					slashCount++
				} else {
					needsReplace = false
				}
			}
		}
	}
	if needsReplace {
		for slashCount < len(joined) && isWin32Sep(joined[slashCount]) {
			slashCount++
		}
		if slashCount >= 2 {
			joined = `\` + joined[slashCount:]
		}
	}

	// A path element naming a reserved device ("CON:", "com1:x") is not
	// normalised: only its "/" become "\".
	for _, part := range strings.Split(joined, `\`) {
		if colon := strings.IndexByte(part, ':'); part != "" && colon != -1 && isReservedName(part, colon) {
			return strings.ReplaceAll(joined, "/", `\`)
		}
	}
	return win32Normalize(joined)
}

// win32Normalize is path.win32.normalize.
func win32Normalize(p string) string {
	n := len(p)
	if n == 0 {
		return "."
	}
	if n == 1 {
		if p[0] == '/' {
			return `\`
		}
		return p
	}
	rootEnd := 0
	device, hasDevice := "", false
	isAbs := false

	if isWin32Sep(p[0]) {
		isAbs = true
		if isWin32Sep(p[1]) {
			// A possible UNC root, or a device root "\\.\" or "\\?\".
			j := 2
			last := j
			for j < n && !isWin32Sep(p[j]) {
				j++
			}
			if j < n && j != last {
				firstPart := p[last:j]
				last = j
				for j < n && isWin32Sep(p[j]) {
					j++
				}
				if j < n && j != last {
					last = j
					for j < n && !isWin32Sep(p[j]) {
						j++
					}
					switch {
					case j != n && j == last:
						// no share name: not a root
					case firstPart == "." || firstPart == "?":
						device, hasDevice = `\\`+firstPart, true
						rootEnd = 4
						// "\\?\COM1:" names a reserved device.
						possible := ""
						if colon := strings.IndexByte(p, ':'); colon+1 > 4 {
							possible = p[4 : colon+1]
						}
						if isReservedName(possible, len(possible)-1) {
							device = `\\?\` + possible
							rootEnd = 4 + len(possible)
						}
					case j == n:
						// The UNC root alone.
						return `\\` + firstPart + `\` + p[last:] + `\`
					default:
						device, hasDevice = `\\`+firstPart+`\`+p[last:j], true
						rootEnd = j
					}
				}
			}
		} else {
			rootEnd = 1
		}
	} else if colon := strings.IndexByte(p, ':'); colon > 0 {
		switch {
		case isDriveLetter(p[0]) && colon == 1:
			device, hasDevice = p[:2], true
			rootEnd = 2
			if n > 2 && isWin32Sep(p[2]) {
				isAbs = true
				rootEnd = 3
			}
		case isReservedName(p, colon):
			device, hasDevice = p[:colon+1], true
			rootEnd = colon + 1
		}
	}

	tail := ""
	if rootEnd < n {
		tail = normalizeString(p[rootEnd:], !isAbs, '\\', isWin32Sep)
	}
	if tail == "" && !isAbs {
		tail = "."
	}
	if tail != "" && isWin32Sep(p[n-1]) {
		tail += `\`
	}
	if !isAbs && !hasDevice && strings.Contains(p, ":") {
		// A relative path must not normalise into one Windows would read
		// as rooted on a drive or a device.
		if len(tail) >= 2 && isDriveLetter(tail[0]) && tail[1] == ':' {
			return `.\` + tail
		}
		for i := strings.IndexByte(p, ':'); i != -1; {
			if i == n-1 || isWin32Sep(p[i+1]) {
				return `.\` + tail
			}
			next := strings.IndexByte(p[i+1:], ':')
			if next == -1 {
				break
			}
			i += 1 + next
		}
	}
	if isReservedName(p, strings.IndexByte(p, ':')) {
		return `.\` + device + tail
	}
	switch {
	case !hasDevice && isAbs:
		return `\` + tail
	case !hasDevice:
		return tail
	case isAbs:
		return device + `\` + tail
	}
	return device + tail
}

// normalizeString resolves "." and ".." elements of p, which has no root,
// and joins what is left with sep. With allowAboveRoot a ".." that climbs
// past the start is kept; otherwise it is dropped.
func normalizeString(p string, allowAboveRoot bool, sep byte, isSep func(byte) bool) string {
	var res strings.Builder
	lastSegmentLength := 0
	lastSlash := -1
	dots := 0
	var c byte
	for i := 0; i <= len(p); i++ {
		switch {
		case i < len(p):
			c = p[i]
		case isSep(c):
			return res.String()
		default:
			c = '/'
		}
		if !isSep(c) {
			if c == '.' && dots != -1 {
				dots++
			} else {
				dots = -1
			}
			continue
		}
		switch {
		case lastSlash == i-1 || dots == 1:
			// an empty element or "."
		case dots == 2:
			r := res.String()
			if len(r) < 2 || lastSegmentLength != 2 || r[len(r)-1] != '.' || r[len(r)-2] != '.' {
				if len(r) > 2 {
					k := strings.LastIndexByte(r, sep)
					res.Reset()
					if k == -1 {
						lastSegmentLength = 0
					} else {
						res.WriteString(r[:k])
						lastSegmentLength = k - 1 - strings.LastIndexByte(r[:k], sep)
					}
					lastSlash, dots = i, 0
					continue
				}
				if len(r) != 0 {
					res.Reset()
					lastSegmentLength = 0
					lastSlash, dots = i, 0
					continue
				}
			}
			if allowAboveRoot {
				if res.Len() > 0 {
					res.WriteByte(sep)
				}
				res.WriteString("..")
				lastSegmentLength = 2
			}
		default:
			if res.Len() > 0 {
				res.WriteByte(sep)
			}
			res.WriteString(p[lastSlash+1 : i])
			lastSegmentLength = i - lastSlash - 1
		}
		lastSlash, dots = i, 0
	}
	return res.String()
}

// isReservedName is Node's isWindowsReservedName: whether the text of p
// before index colon, in upper case, is a device name Windows reserves
// (CON, PRN, AUX, NUL, COM1-COM9, LPT1-LPT9, and COM or LPT followed by a
// superscript 1, 2 or 3). Like JavaScript's slice, a colon of -1 takes all
// of p but its last character, so "NULL" (with no colon at all) counts.
func isReservedName(p string, colon int) bool {
	var device string
	if colon >= 0 {
		device = p[:colon]
	} else {
		_, size := utf8.DecodeLastRuneInString(p)
		device = p[:len(p)-size]
	}
	device = strings.ToUpper(device)
	switch device {
	case "CON", "PRN", "AUX", "NUL":
		return true
	}
	if len(device) < 4 {
		return false
	}
	prefix, unit := device[:3], device[3:]
	if prefix != "COM" && prefix != "LPT" {
		return false
	}
	switch unit {
	case "1", "2", "3", "4", "5", "6", "7", "8", "9", "\u00b9", "\u00b2", "\u00b3":
		return true
	}
	return false
}
