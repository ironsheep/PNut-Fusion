package mapfile

import (
	"math"
	"math/big"
	"strconv"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/p2/layout"
)

// overrides is the Overrides cell of an instance: NAME=VALUE for each constant
// its declaration set, in the order written, or - for none. An integer is
// written in signed decimal and a float in the shortest decimal that is the
// same single-precision value.
func overrides(list []layout.Override) string {
	if len(list) == 0 {
		return "-"
	}
	items := make([]string, len(list))
	for i, o := range list {
		value := strconv.FormatInt(int64(int32(o.Bits)), 10)
		if o.Float {
			value = floatText(o.Bits)
		}
		items[i] = o.Name + "=" + value
	}
	return strings.Join(items, ",")
}

// floatText writes the single-precision float with the given bits as a plain
// decimal with a decimal point: the first of 1 to 9 significant digits that
// reads back as the same float. Digits are chosen as JavaScript's toPrecision
// chooses them, rounding a tie up, which is not always the shortest decimal
// Go would give and is not always the nearest one to the float, so the search
// runs digit count by digit count.
func floatText(bits uint32) string {
	f := math.Float32frombits(bits)
	switch {
	case f != f:
		return "NaN.0"
	case math.IsInf(float64(f), 1):
		return "Infinity.0"
	case math.IsInf(float64(f), -1):
		return "-Infinity.0"
	}
	x := float64(f)
	for p := 1; p <= 9; p++ {
		d := roundTo(x, p)
		// float32 of a float64 rounds as Math.fround does.
		if float32(d.value()) == f {
			return d.plain()
		}
	}
	// Nine digits always read back; this is not reached for a finite float.
	return strconv.FormatFloat(x, 'f', -1, 32)
}

// decimal is a number as digits and an exponent: digits[0].digits[1:] * 10^exp.
// Its sign is kept apart; a zero has the digit 0 and exponent 0.
type decimal struct {
	neg    bool
	digits string
	exp    int
}

// roundTo is x rounded to p significant digits, a tie going to the larger
// magnitude. x must be a float32 value held in a float64: its decimal
// expansion is then complete in the digits asked of big.Float below.
func roundTo(x float64, p int) decimal {
	if x == 0 {
		// A zero has no sign here, as toPrecision writes it.
		return decimal{digits: strings.Repeat("0", p)}
	}
	neg := x < 0
	// 'e' format of a float32 value with 110 digits after the point is exact.
	text := new(big.Float).SetFloat64(math.Abs(x)).Text('e', 110)
	mantissa, expText, _ := strings.Cut(text, "e")
	exp, _ := strconv.Atoi(expText)
	all := strings.Replace(mantissa, ".", "", 1)
	digits := []byte(all[:p])
	if all[p] >= '5' {
		i := p - 1
		for ; i >= 0 && digits[i] == '9'; i-- {
			digits[i] = '0'
		}
		if i >= 0 {
			digits[i]++
		} else {
			digits = append([]byte{'1'}, digits[:p-1]...)
			exp++
		}
	}
	return decimal{neg: neg, digits: string(digits), exp: exp}
}

// value is the decimal as a float64.
func (d decimal) value() float64 {
	text := d.digits[:1] + "." + d.digits[1:] + "e" + strconv.Itoa(d.exp)
	v, _ := strconv.ParseFloat(text, 64)
	if d.neg {
		v = -v
	}
	return v
}

// plain writes the decimal with no exponent and a decimal point, as the map
// shows it. Digits toPrecision would put in exponent form are written out.
func (d decimal) plain() string {
	sign := ""
	if d.neg {
		sign = "-"
	}
	digits := strings.TrimRight(d.digits, "0")
	if digits == "" {
		digits = "0"
	}
	p := len(d.digits)
	switch {
	case d.exp >= 0 && d.exp < p:
		// Fixed form: the point falls inside the digits, or just past them.
		whole := d.digits[:d.exp+1]
		frac := strings.TrimRight(d.digits[d.exp+1:], "0")
		if frac == "" {
			frac = "0"
		}
		return sign + whole + "." + frac
	case d.exp < 0 && d.exp >= -6:
		return sign + "0." + strings.Repeat("0", -d.exp-1) + digits
	}
	// Exponent form: written out from the digits without their trailing zeros.
	if d.exp >= 0 {
		whole := digits
		if len(whole) < d.exp+1 {
			whole += strings.Repeat("0", d.exp+1-len(whole))
		}
		frac := "0"
		if len(digits) > d.exp+1 {
			frac = digits[d.exp+1:]
		}
		return sign + whole[:d.exp+1] + "." + frac
	}
	return sign + "0." + strings.Repeat("0", -d.exp-1) + digits
}
