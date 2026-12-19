package langform

import "strings"

// Numbers as the source writes them, which both chips' languages write alike: the
// names of the kind Literal.
const (
	Decimal     = "decimal"
	Hexadecimal = "hexadecimal"
	Binary      = "binary"
	Quaternary  = "quaternary"
	Float       = "float"
)

// The forms of those.
const (
	Plain      = "plain"
	Underscore = "with _"

	FloatPoint         = "point"
	FloatExponent      = "exponent"
	FloatExponentPlus  = "exponent with +"
	FloatExponentMinus = "exponent with -"
)

// ByteCounts are the forms of a value by the bytes it takes in the code, each at
// the index of the bytes.
var ByteCounts = [...]string{1: "1 byte", 2: "2 bytes", 3: "3 bytes", 4: "4 bytes"}

// Numbers are the names of the numbers with the forms each has.
func Numbers() map[string][]string {
	digits := []string{Plain, Underscore}
	return map[string][]string{
		Decimal:     digits,
		Hexadecimal: digits,
		Binary:      digits,
		Quaternary:  digits,
		Float:       {FloatPoint, FloatExponent, FloatExponentPlus, FloatExponentMinus, Underscore},
	}
}

// NumberForms are the name and the forms of the number whose text, in upper case,
// is text.
func NumberForms(text string) (name string, forms []string) {
	digits := []string{Plain}
	if strings.Contains(text, "_") {
		digits = []string{Underscore}
	}
	switch {
	case strings.HasPrefix(text, "%%"):
		return Quaternary, digits
	case strings.HasPrefix(text, "%"):
		return Binary, digits
	case strings.HasPrefix(text, "$"):
		return Hexadecimal, digits
	case !strings.ContainsAny(text, ".E"):
		return Decimal, digits
	}
	if strings.Contains(text, ".") {
		forms = append(forms, FloatPoint)
	}
	switch _, exponent, ok := strings.Cut(text, "E"); {
	case !ok:
	case strings.HasPrefix(exponent, "+"):
		forms = append(forms, FloatExponentPlus)
	case strings.HasPrefix(exponent, "-"):
		forms = append(forms, FloatExponentMinus)
	default:
		forms = append(forms, FloatExponent)
	}
	if strings.Contains(text, "_") {
		forms = append(forms, Underscore)
	}
	return Float, forms
}
