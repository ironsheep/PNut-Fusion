package token

import (
	"math"
	"math/big"
	"strconv"
)

// floatLimit is how many characters a float literal is read into. A literal
// that fills it is out of range.
const floatLimit = 127

// minNormal is the smallest normal float64. A literal whose float64 value is
// smaller but not zero, or that is zero only because it is too small, is out of
// range.
const minNormal = 0x1p-1022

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
// an exponent only when a digit follows its "e" and sign, to a float32, and
// returns its bits. It is false when no prefix is a number, or the number is
// out of range: too large for a float32, or so small that its float64 is not
// normal, and not zero, which OpenSpin's strtod refuses.
//
// The number is rounded once, from its exact value to 24 significant bits,
// and of two equally near floats to the one farther from zero, as Parallax's
// compiler converts a literal (ledger entries 49 and 50). OpenSpin rounds it
// to a float64 first, and then to a float32, and takes the even float of two.
// A number below the smallest normal float32 is converted OpenSpin's way, through
// a float64 (ledger entry 52).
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
	if err != nil || (f == 0 && nonZero) || (f != 0 && f < minNormal) {
		return 0, false
	}
	if !nonZero {
		return 0, true
	}
	g := new(big.Float).SetPrec(24).SetMode(big.ToNearestAway).SetRat(exactDecimal(s[:i]))
	switch exp := g.MantExp(nil); {
	case exp > 128:
		// 2**128 or more, where the float32s end: the number is at least
		// halfway between the largest float32 and 2**128. OpenSpin accepts
		// such a literal as infinity (ledger entry 24).
		return 0, false
	case exp <= -126:
		// Below 2**-126, the smallest normal float32.
		return math.Float32bits(float32(f)), true
	}
	v, _ := g.Float32() // exact: g has the precision of a float32, in its range
	return math.Float32bits(v), true
}

// exactDecimal returns the value of the decimal number s, whose digits, "."
// and exponent floatBits has checked, as a fraction.
func exactDecimal(s []byte) *big.Rat {
	var digits []byte
	scale := 0 // the power of ten the digits are multiplied by
	i, dot := 0, false
	for ; i < len(s) && s[i] != 'e' && s[i] != 'E'; i++ {
		if s[i] == '.' {
			dot = true
			continue
		}
		digits = append(digits, s[i])
		if dot {
			scale--
		}
	}
	if i < len(s) {
		// The exponent is short: a longer one puts a number that is not zero
		// out of a float64's range, and floatBits has refused it.
		e, _ := strconv.Atoi(string(s[i+1:]))
		scale += e
	}
	mantissa, _ := new(big.Int).SetString(string(digits), 10)
	r := new(big.Rat).SetInt(mantissa)
	if scale < 0 {
		return r.Quo(r, new(big.Rat).SetInt(powerOfTen(-scale)))
	}
	return r.Mul(r, new(big.Rat).SetInt(powerOfTen(scale)))
}

// powerOfTen returns 10**n.
func powerOfTen(n int) *big.Int {
	return new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil)
}
