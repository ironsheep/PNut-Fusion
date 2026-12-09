package token

import (
	"math"
	"strconv"
)

// floatLimit is how many characters a float literal is read into. A literal
// that fills it is out of range.
const floatLimit = 127

// minNormal is the smallest normal float64. A literal whose float64 value is
// smaller but not zero, or that is zero only because it is too small, is out of
// range.
const minNormal = 0x1p-1022

// float32Overflow is the smallest float64 that rounds to infinity as a
// float32: halfway between the largest float32 and 2**128. A literal at or
// above it is out of range, where OpenSpin accepts it as infinity (ledger entry
// 24).
const float32Overflow = 0x1.ffffffp127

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

// floatBits converts the longest prefix of s that is a decimal number, with
// an exponent only when a digit follows its "e" and sign, to a float64 and then
// to a float32, and returns the float32's bits. It is false when no prefix is a
// number, or the float64 is out of range: too large for a float64 or for a
// float32, or too small and not zero.
func floatBits(s []byte) (uint32, bool) {
	i, digits := 0, 0
	nonZero := false
	mantissa := func() {
		for ; i < len(s) && '0' <= s[i] && s[i] <= '9'; i++ {
			digits++
			nonZero = nonZero || s[i] != '0'
		}
	}
	mantissa()
	if i < len(s) && s[i] == '.' {
		i++
		mantissa()
	}
	if digits == 0 {
		return 0, false
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		j := i + 1
		if j < len(s) && (s[j] == '+' || s[j] == '-') {
			j++
		}
		if j < len(s) && '0' <= s[j] && s[j] <= '9' {
			for j < len(s) && '0' <= s[j] && s[j] <= '9' {
				j++
			}
			i = j
		}
	}
	f, err := strconv.ParseFloat(string(s[:i]), 64)
	if err != nil || (f == 0 && nonZero) || (f != 0 && f < minNormal) || f >= float32Overflow {
		return 0, false
	}
	return math.Float32bits(float32(f)), true
}
