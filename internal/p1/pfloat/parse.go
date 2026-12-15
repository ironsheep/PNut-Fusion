package pfloat

import (
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/p2/pfloat"
)

// Parse reads the float literal s as Parallax's compiler reads one, and
// returns its bits. s is decimal digits with at most one ".", then optionally
// an "e" or "E", a sign and at least one digit; an "_" among the digits is
// skipped. Parse is false when s is not such a literal, when its exponent is
// past 255, and when its value is out of a float's range.
//
// The first nine significant digits are read as an integer, and later ones
// only scale it, by a power of ten each before the point and not at all after
// it. The integer is rounded to a float as FromInt rounds it, and then
// multiplied by Mul, by the float nearest to the power of ten it stands for:
// first by that of 10**-37 for as long as the power is below -37, then once
// by the rest. So a literal is not always the float nearest to its value:
// 9.4 is 94 times the float of 0.1, $41166667, one place above the nearest.
// A zero is +0.0, whatever its exponent.
func Parse(s string) (uint32, bool) {
	// Scan reads a literal its caller has already seen start; one with no
	// digit before its exponent is none.
	mantissa, _, _ := strings.Cut(strings.ToLower(s), "e")
	if !strings.ContainsAny(mantissa, "0123456789") {
		return 0, false
	}
	f, n, err := pfloat.Scan(s)
	return f, err == nil && n == len(s)
}
