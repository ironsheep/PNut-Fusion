package preproc

import (
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/jsstr"
)

// versionTag returns N for the first "{Spin2_vNN}" in text, N being the two
// digits, in any case of the letters.
func versionTag(text string) (int, bool) {
	for from := 0; from < len(text); {
		at := strings.IndexByte(text[from:], '{')
		if at < 0 {
			return 0, false
		}
		start := from + at
		from = start + 1
		rest := text[start+1:]
		const tag = "spin2_v"
		if !jsstr.HasPrefixFold(rest, tag) {
			continue
		}
		rest = rest[len(tag):]
		if len(rest) >= 3 && isDigit(rest[0]) && isDigit(rest[1]) && rest[2] == '}' {
			return int(rest[0]-'0')*10 + int(rest[1]-'0'), true
		}
	}
	return 0, false
}

func isDigit(c byte) bool { return '0' <= c && c <= '9' }

// isNameByte reports whether c is an ASCII letter or underscore: [A-Za-z_].
func isNameByte(c byte) bool {
	return ('A' <= c && c <= 'Z') || ('a' <= c && c <= 'z') || c == '_'
}

// isWordByte reports whether c can continue a word: [A-Za-z0-9_].
func isWordByte(c byte) bool { return isNameByte(c) || isDigit(c) }
