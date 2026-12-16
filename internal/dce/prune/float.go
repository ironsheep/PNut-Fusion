package prune

import (
	"fmt"
	"math"
	"math/bits"
	"strconv"
	"strings"
)

// FloatForm is how a chip writes the arithmetic of a float expression.
type FloatForm struct {
	// Convert is the function that makes a float of an integer: FLOAT.
	Convert string
	// Mul, Sub and Div are the operators of float multiplication, subtraction
	// and division.
	Mul, Sub, Div string
}

// FloatLiteral returns source text that a chip reads as the float with bits v.
// read is the chip's literal reader: it returns the bits of the float a text, a
// number with a decimal point and an exponent, stands for, and false for text
// it does not read whole.
//
// The reader is a chip's own and does not round as the standard library does,
// so the shortest text nearest the value may not read back to it. The search
// tries the shortest decimals first, from two digits to nine, then numbers near
// the nearest one of each length from nine digits down, which a reader that
// rounds a little off can read as the value. A value no literal reaches, which
// only arithmetic gives, is written as an expression of exact steps: the
// integer of its significant bits, converted to a float, and multiplied or
// divided by powers of two, each of which is exact. A value that is not a
// number, and the minus zero, is an error naming the bits.
func FloatLiteral(v uint32, read func(text string) (uint32, bool), form FloatForm) (string, error) {
	const signBit = 1 << 31
	mag := v &^ signBit
	f := math.Float32frombits(mag)
	if math.IsNaN(float64(f)) || math.IsInf(float64(f), 0) {
		return "", fmt.Errorf("the float with bits $%08X is not a finite number", v)
	}
	if v == signBit {
		return "", fmt.Errorf("the float minus zero (bits $%08X) has no source form", v)
	}
	try := func(text string) bool {
		bits, ok := read(text)
		return ok && bits == mag
	}
	text, ok := "", false
	for prec := 1; prec <= 8 && !ok; prec++ {
		text = strconv.FormatFloat(float64(f), 'e', prec, 32)
		ok = try(text)
	}
	if !ok {
		text, ok = nearLiteral(f, try)
	}
	if v&signBit == 0 {
		if ok {
			return text, nil
		}
		return exactExpression(mag, form), nil
	}
	if ok {
		return "-" + text, nil
	}
	return "0.0 " + form.Sub + " (" + exactExpression(mag, form) + ")", nil
}

// nearLiteral searches the numbers near the nearest decimal of f of each
// length, nine digits first, for one that try accepts. A reader that multiplies
// the digits, rounded to a float, by a power of ten that is rounded too reaches
// a value from the digits of one length and not another.
func nearLiteral(f float32, try func(text string) bool) (string, bool) {
	for digitCount := 9; digitCount >= 2; digitCount-- {
		text := strconv.FormatFloat(float64(f), 'e', digitCount-1, 32)
		mantissa, expText, _ := strings.Cut(text, "e")
		digits, err := strconv.ParseInt(strings.Replace(mantissa, ".", "", 1), 10, 64)
		if err != nil {
			return "", false
		}
		exp, err := strconv.Atoi(expText)
		if err != nil {
			return "", false
		}
		low, high := int64(math.Pow10(digitCount-1)), int64(math.Pow10(digitCount))
		for delta := int64(1); delta <= searchSpan; delta++ {
			for _, d := range [...]int64{delta, -delta} {
				if n := digits + d; low <= n && n < high {
					s := strconv.FormatInt(n, 10)
					if cand := s[:1] + "." + s[1:] + "e" + strconv.Itoa(exp); try(cand) {
						return cand, true
					}
				}
			}
		}
	}
	return "", false
}

// searchSpan is how far, in units of the last digit, the search for a text a
// reader reads as a value goes from the nearest one of a length.
const searchSpan = 400

// exactExpression writes the finite float with the sign clear and bits mag, not
// zero, as m times a power of two: FLOAT(m) multiplied or divided by 2^30 as
// often as needed and by the power left over. Each step is exact, as m has
// at most 24 bits and every intermediate value has m's bits.
func exactExpression(mag uint32, form FloatForm) string {
	m, exp := int64(mag&0x7FFFFF), int(mag>>23)-150
	if mag>>23 != 0 {
		m |= 1 << 23
	} else {
		exp = -149
	}
	if m == 0 {
		return "0.0"
	}
	shift := bits.TrailingZeros64(uint64(m))
	m >>= shift
	exp += shift
	var b strings.Builder
	b.WriteString(form.Convert + "(" + strconv.FormatInt(m, 10) + ")")
	op := form.Mul
	if exp < 0 {
		op, exp = form.Div, -exp
	}
	for exp > 0 {
		k := min(exp, 30)
		b.WriteString(" " + op + " " + form.Convert + "(" + strconv.FormatInt(1<<k, 10) + ")")
		exp -= k
	}
	return b.String()
}
