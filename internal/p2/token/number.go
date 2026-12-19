package token

import (
	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p2/pfloat"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
)

// decimal reads a number that starts with a digit. After the digits and
// underscores, a '.' followed by a digit, or an 'E' or 'e', makes it a float
// literal, which pfloat reads from the first digit. Anything else ends an
// integer, so "1." is 1 followed by a dot.
func (l *lexer) decimal() error {
	end := l.run(0, isDigit)
	if next := l.unit(end); next == '.' && isDigit(l.unit(end+1)) || next == 'E' || next == 'e' {
		bits, n, err := pfloat.Scan(l.ascii())
		if err != nil {
			return l.lexical(errtext.Error(err.Error()), l.floatLen(end))
		}
		text := l.upperText(n)
		l.skip(n)
		l.emit(Token{Type: spin2.TypeConFloat, Value: int64(bits), Name: text, Len: n})
		return nil
	}
	return l.integer(0, end, 10)
}

// dollar reads a hexadecimal number ($1F), or $$ or $ alone.
func (l *lexer) dollar() error {
	switch {
	case isHex(l.unit(1)):
		return l.integer(1, l.run(1, isHex), 16)
	case l.unit(1) == '$':
		l.skip(2)
		l.emit(Token{Type: spin2.TypeDollar2})
	default:
		l.skip(1)
		l.emit(Token{Type: spin2.TypeDollar})
	}
	return nil
}

// percent reads a binary (%0101) or quaternary (%%0123) number, a packed
// character literal (%"abcd"), or % alone. A '[' ends a number as any other
// character does.
func (l *lexer) percent() error {
	switch {
	case l.unit(1) == '%':
		if !isQuat(l.unit(2)) {
			n := 2
			for isNameChar(l.unit(n)) {
				n++
			}
			return l.lexical(errtext.BadQuaternary, n)
		}
		return l.integer(2, l.run(2, isQuat), 4)
	case isBin(l.unit(1)):
		return l.integer(1, l.run(1, isBin), 2)
	case l.unit(1) == '"' && l.indexOf('"', 2) >= 0:
		return l.packed()
	}
	l.skip(1)
	l.emit(Token{Type: spin2.TypePercent})
	return nil
}

// packed reads %"abcd": up to four characters packed into a long, the first
// in the low byte. Each character is shifted as a 32-bit signed number,
// and the shifted values are ORed, so a character that reaches bit 31 makes
// the value negative.
func (l *lexer) packed() error {
	n := l.indexOf('"', 2) - 2
	switch {
	case n == 0:
		return l.lexical(errtext.EmptyPacked, n+3)
	case n > 4:
		return l.lexical(errtext.PackedTooLong, n+3)
	}
	var v int64
	for i := range n {
		v |= int64(int32(uint32(l.unit(2+i)) << (8 * i)))
	}
	text := l.upperText(n + 3)
	l.skip(n + 3)
	l.emit(Token{Type: spin2.TypeConInt, Value: v, Name: text, Len: n + 3})
	return nil
}

// integer reads the digits from start to end of the rest, in the given
// radix with underscores ignored, as an integer token whose text runs from
// the start of the rest to end.
func (l *lexer) integer(start, end int, radix uint64) error {
	var v uint64
	for i := start; i < end; i++ {
		c := l.unit(i)
		if c == '_' {
			continue
		}
		v = v*radix + digitValue(c)
		if v > 0xFFFFFFFF {
			return l.lexical(errtext.IntegerTooBig, end)
		}
	}
	text := l.upperText(end)
	l.skip(end)
	l.emit(Token{Type: spin2.TypeConInt, Value: int64(v), Name: text, Len: end})
	return nil
}

// floatLen is the length of the float literal that starts the rest, whose
// integer digits end at index end: a fraction, then an exponent with its sign,
// as far as they are there. It is the element a float in error is.
func (l *lexer) floatLen(end int) int {
	n := end
	if l.unit(n) == '.' && isDigit(l.unit(n+1)) {
		n++
		for isDigit(l.unit(n)) || l.unit(n) == '_' {
			n++
		}
	}
	if c := l.unit(n); c == 'E' || c == 'e' {
		n++
		if c := l.unit(n); c == '+' || c == '-' {
			n++
		}
		for isDigit(l.unit(n)) || l.unit(n) == '_' {
			n++
		}
	}
	return n
}

// run returns the end of the digit run that starts at index start of the
// rest: a digit, then digits and underscores.
func (l *lexer) run(start int, digit func(uint16) bool) int {
	end := start + 1
	for c := l.unit(end); digit(c) || c == '_'; c = l.unit(end) {
		end++
	}
	return end
}

// ascii returns the rest up to its first character outside ASCII, which
// can neither start nor continue a number.
func (l *lexer) ascii() string {
	b := make([]byte, 0, l.restLen())
	for i := 0; i < l.restLen() && l.unit(i) < 0x80; i++ {
		b = append(b, byte(l.unit(i)))
	}
	return string(b)
}

func isHex(c uint16) bool  { return isDigit(c) || c >= 'A' && c <= 'F' || c >= 'a' && c <= 'f' }
func isBin(c uint16) bool  { return c == '0' || c == '1' }
func isQuat(c uint16) bool { return c >= '0' && c <= '3' }

func digitValue(c uint16) uint64 {
	switch {
	case c >= 'a':
		return uint64(c-'a') + 10
	case c >= 'A':
		return uint64(c-'A') + 10
	}
	return uint64(c - '0')
}
