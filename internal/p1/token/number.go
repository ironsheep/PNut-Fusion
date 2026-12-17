package token

import "github.com/ironsheep/PNut-Fusion/internal/p1/pfloat"

// floatLimit is how many characters a float literal is read into. A literal
// that fills it is out of range.
const floatLimit = 127

// float reads a float literal from the lexer's offset: its digits, one ".",
// one "e" or "E", and one sign after the "e", skipping every "_", up to the
// first other character, which is read too. It returns the float32 bits of
// the literal's value, and false when the literal is out of range.
func (l *lexer) float() (uint32, bool) {
	var buf [floatLimit]byte
	n := 0
	dot, exp, sign := false, false, false
read:
	for n < floatLimit {
		c := l.read()
		switch {
		case c == '_':
			continue
		case '0' <= c && c <= '9':
		case c == '.' && !dot:
			dot = true
		case (c == 'e' || c == 'E') && !exp:
			exp = true
		case (c == '+' || c == '-') && exp && !sign:
			sign = true
		default:
			break read
		}
		buf[n] = c
		n++
	}
	if n == floatLimit {
		return 0, false
	}
	return floatBits(buf[:n])
}

// skipFloat moves the lexer past the characters float reads, without reading
// their value: the lexer is left at the first other character.
func (l *lexer) skipFloat() {
	dot, exp, sign := false, false, false
	for {
		switch c := l.at(l.off); {
		case c == '_', '0' <= c && c <= '9':
		case c == '.' && !dot:
			dot = true
		case (c == 'e' || c == 'E') && !exp:
			exp = true
		case (c == '+' || c == '-') && exp && !sign:
			sign = true
		default:
			return
		}
		l.off++
	}
}

// floatBits converts the longest prefix of s that is a decimal number, with
// an exponent only when a digit follows its "e" and sign, to a float, and
// returns its bits. The number is read as Parallax's compiler reads a float
// literal (pfloat.Parse). It is false when no prefix is a number, or the number
// is out of range: an exponent past 255, or a value beyond the largest float.
//
// Which characters the literal takes is OpenSpin's rule, and so is an "e"
// with no digit after it, which ends the number and is not refused.
func floatBits(s []byte) (uint32, bool) {
	isDigit := func(i int) bool { return i < len(s) && '0' <= s[i] && s[i] <= '9' }
	i := 0
	for isDigit(i) {
		i++
	}
	if i < len(s) && s[i] == '.' {
		i++
		for isDigit(i) {
			i++
		}
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		j := i + 1
		if j < len(s) && (s[j] == '+' || s[j] == '-') {
			j++
		}
		if isDigit(j) {
			for isDigit(j) {
				j++
			}
			i = j
		}
	}
	return pfloat.Parse(string(s[:i]))
}
