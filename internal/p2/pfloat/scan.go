package pfloat

// Scan is PNut's get_float: it reads a floating-point literal from the start
// of text and returns its float bits and the number of characters it
// consumed. The caller has already decided that a literal starts here; Scan
// reads on while the characters can continue one and stops at the first that
// cannot, exactly as PNut does, so a '.' after the point or a character after
// the exponent ends the literal. A read past the end of text sees a NUL,
// which continues nothing.
//
// The literal is digits (nine significant at most; any further ones only
// scale the value), with '_' ignored anywhere in the digits and the exponent,
// an optional '.', and an optional 'e' or 'E' with an optional sign and at
// least one digit. When the literal is malformed, or its value is outside
// +/- 3.4e+38, Scan returns ErrLiteralRange; length is still the number of
// characters read.
//
// Scan is a bit-exact port, not strconv: its results differ from IEEE
// rounding in the last place for many literals (3.14159, for one).
func Scan(text string) (bits uint32, length int, err error) {
	index := 0
	next := func() byte {
		var c byte
		if index < len(text) {
			c = text[index]
		}
		index++
		return c
	}

	var (
		digits byte   // dl: significant digits so far
		flags  byte   // dh: decimal point seen; later exponent sign (bit 0) and overflow (bit 1)
		ebx    uint32 // mantissa, below 2^30 with nine digits
		edi    int32  // base-10 exponent
	)

mantissa:
	for {
		c := next()
		switch {
		case c == '_':
			continue
		case isDigit(c):
			digit := c - '0'
			if digits == 0 && digit == 0 {
				// No significant digit yet: a zero right of the point
				// lowers the exponent, one left of it is dropped.
				if flags != 0 {
					edi--
				}
				continue
			}
			if digits == 9 {
				// Past nine digits: those before the point still count a
				// power of ten each, those after it are dropped.
				if flags == 0 {
					edi++
				}
				continue
			}
			digits++
			if flags != 0 {
				edi--
			}
			ebx = ebx*10 + uint32(digit)
			continue
		case c == '.':
			if flags == 1 {
				break mantissa // a second point ends the literal
			}
			flags = 1
			continue
		case c == 'E' || c == 'e':
			c = next()
			flags = 1 // exponent negative
			if c != '-' {
				if c != '+' {
					index-- // neither sign: positive, back up
				}
				flags = 0
			}
			c = next()
			if !isDigit(c) {
				return 0, index - 1, ErrLiteralRange
			}
			exp := c - '0'
			for {
				c = next()
				if c == '_' {
					continue
				}
				if !isDigit(c) {
					break
				}
				scaled := uint16(exp) * 10
				exp = c - '0'
				if scaled > 0xff {
					flags |= 2
					continue
				}
				sum := uint16(exp) + scaled
				exp = byte(sum)
				if sum > 0xff {
					flags |= 2
				}
			}
			if flags&2 != 0 {
				return 0, index - 1, ErrLiteralRange
			}
			if flags&1 != 0 {
				edi -= int32(exp)
			} else {
				edi += int32(exp)
			}
		}
		break
	}
	length = index - 1

	if ebx == 0 {
		return 0, length, nil
	}

	// Justify the mantissa and take the base-2 exponent from the shifts.
	ecx := int32(32)
	for {
		ecx--
		carry := ebx>>31 != 0
		ebx <<= 1
		if carry {
			break
		}
	}
	sum := uint64(ebx) + 0x100 // round to the nearest mantissa lsb
	ebx = uint32(sum)
	if sum>>32 != 0 {
		ecx++
	}
	ebx &= 0xfffffeff // clear the sign
	ebx = ebx&0xffffff00 | uint32(byte(ecx+127))
	ebx = ebx>>9 | ebx<<23 // ror ebx,9

	for edi < -37 {
		ebx, _ = Mul(tens[0].bits, ebx)
		edi += 37
	}
	if edi > 38 {
		return 0, length, ErrLiteralRange
	}
	result, err := Mul(tens[37+edi].bits, ebx)
	if err != nil {
		return 0, length, ErrLiteralRange
	}
	return result, length, nil
}

// isDigit is PNut's check_digit in base 10.
func isDigit(c byte) bool { return '0' <= c && c <= '9' }
