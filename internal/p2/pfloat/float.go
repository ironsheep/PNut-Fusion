// Package pfloat is the compile-time floating point of the Spin2 compiler:
// PNut's x86 float package and its integer CORDIC, reproduced bit for bit.
//
// Parity, not mathematical truth, is the goal. A constant folded here equals
// the one PNut folds, truncations and all, so these routines are deliberately
// not IEEE 754 arithmetic and must not be improved. In particular PNut v55's
// exponential keeps the x86 shift-count mask on its shift-down (erratum E2 in
// planning/PNUT-DEFECTS.md), and Go's shift operators do not mask, so every
// shift whose count is not a constant masks it explicitly.
//
// A float is its packed IEEE-754 single bit pattern in a uint32. Routines that
// set the carry flag in PNut return ErrOverflow; routines that jump to one of
// PNut's error labels return that label's error. Where PNut leaves a value in
// the result register on carry, that value is returned beside the error.
package pfloat

// unpacked is a float split the way fp_unpack does it.
type unpacked struct {
	sign     uint32 // 0 or 1
	exponent int32  // biased by 127
	mantissa uint32 // bit29-justified; 0 if the value is zero
}

// unpack is fp_unpack_eax / fp_unpack_ebx.
func unpack(packed uint32) unpacked {
	sign := packed >> 31
	eax := packed << 1
	esi := int32(eax >> 24)
	eax <<= 8
	if esi == 0 {
		if eax == 0 {
			return unpacked{sign: sign}
		}
		// Denormal: normalise, lowering the exponent for each shift.
		esi = 1
		for {
			esi--
			carry := eax>>31 != 0
			eax <<= 1
			if carry {
				break
			}
		}
	}
	eax = eax>>1 | 0x80000000 // install the leading 1
	eax >>= 2
	return unpacked{sign: sign, exponent: esi, mantissa: eax}
}

// pack is fp_pack_eax: it packs a sign, a biased exponent and a bit29-justified
// mantissa, and reports c=1 when the exponent overflows.
func pack(sign uint32, exponent int32, mantissa uint32) (uint32, bool) {
	eax := mantissa
	esi := exponent
	if eax == 0 {
		return 0, false
	}
	esi += 3
	for {
		esi--
		carry := eax>>31 != 0
		eax <<= 1
		if carry {
			break
		}
	}
	sum := uint64(eax) + 0x100 // round up by half
	eax = uint32(sum)
	if sum>>32 != 0 {
		esi++
	}
	if esi <= 0 {
		// Exponent at or below zero: an unnormalised mantissa.
		eax = eax>>1 | 0x80000000
		for esi != 0 {
			eax >>= 1
			esi++
		}
	}
	ah := byte(eax >> 8)
	ah = ah>>1<<1 | byte(sign&1)
	eax = eax&0xffff00ff | uint32(ah)<<8
	eax = eax&0xffffff00 | uint32(byte(esi))
	eax = eax>>9 | eax<<23 // ror eax,9
	return eax, uint32(esi) >= 0xff
}

// mulHigh is the high dword of the unsigned 64-bit product.
func mulHigh(a, b uint32) uint32 {
	return uint32(uint64(a) * uint64(b) >> 32)
}

// overflow converts PNut's c flag to an error.
func overflow(c bool) error {
	if c {
		return ErrOverflow
	}
	return nil
}

// Add is fp_add: a + b.
func Add(a, b uint32) (uint32, error) {
	ua, ub := unpack(a), unpack(b)
	eax, esi := ua.mantissa, ua.exponent
	ebx, edi := ub.mantissa, ub.exponent
	if ua.sign != 0 {
		eax = -eax
	}
	if ub.sign != 0 {
		ebx = -ebx
	}
	if esi < edi {
		eax, ebx = ebx, eax
		esi, edi = edi, esi
	}
	ecx := uint32(esi - edi)
	if ecx > 24 {
		ebx = 0 // out of range: the smaller operand is dropped, not rounded
	}
	ebx = uint32(int32(ebx) >> (ecx & 31))
	eax += ebx
	var sign uint32
	if int32(eax) < 0 {
		sign = 1
		eax = -eax
	}
	result, c := pack(sign, esi, eax)
	return result, overflow(c)
}

// Sub is fp_sub: a - b.
func Sub(a, b uint32) (uint32, error) {
	return Add(a, b^0x80000000)
}

// Mul is fp_mul: a * b.
func Mul(a, b uint32) (uint32, error) {
	ua, ub := unpack(a), unpack(b)
	sign := (ua.sign ^ ub.sign) & 1
	esi := ua.exponent + ub.exponent - 127
	eax := mulHigh(ua.mantissa, ub.mantissa) << 3
	result, c := pack(sign, esi, eax)
	return result, overflow(c)
}

// Div is fp_div: a / b. Division by zero reports carry.
func Div(a, b uint32) (uint32, error) {
	ua, ub := unpack(a), unpack(b)
	ebx := ub.mantissa
	if ebx == 0 {
		return 0, ErrOverflow
	}
	sign := (ua.sign ^ ub.sign) & 1
	esi := ua.exponent - ub.exponent + 127
	eax := ua.mantissa
	var edi uint32
	for range 30 {
		var bit uint32
		if eax >= ebx {
			eax -= ebx
			bit = 1
		}
		edi = edi<<1 | bit
		eax <<= 1
	}
	result, c := pack(sign, esi, edi)
	return result, overflow(c)
}

// Cmp is fp_cmp: the sign of a - b as fp_sub packs it. Like Add it drops an
// operand more than 24 exponent steps below the other.
func Cmp(a, b uint32) (int32, error) {
	diff, err := Sub(a, b)
	if err != nil {
		return 0, err
	}
	return int32(diff), nil
}

// Fge is fp_fge: the greater of a and b.
func Fge(a, b uint32) (uint32, error) {
	diff, err := Cmp(a, b)
	if err != nil {
		return a, err
	}
	if diff >= 0 {
		return a, nil
	}
	return b, nil
}

// Fle is fp_fle: the lesser of a and b.
func Fle(a, b uint32) (uint32, error) {
	diff, err := Cmp(a, b)
	if err != nil {
		return a, err
	}
	if diff <= 0 {
		return a, nil
	}
	return b, nil
}

// Sqrt is fp_sqrt.
func Sqrt(a uint32) (uint32, error) {
	if a > 0x80000000 {
		return 0, ErrNotPositive
	}
	ua := unpack(a)
	eax := ua.mantissa
	esi := ua.exponent - 127
	odd := esi&1 != 0
	esi >>= 1
	if !odd {
		eax >>= 1
	}
	esi += 127 - 1
	if eax != 0 {
		sqr := eax
		ebx := uint32(0x80000000)
		var ecx uint32
		for {
			ecx |= ebx
			if mulHigh(ecx, ecx) > sqr {
				ecx ^= ebx
			}
			last := ebx&1 != 0
			ebx >>= 1
			if last {
				break
			}
		}
		eax = ecx
	}
	result, c := pack(0, esi, eax)
	if c {
		return 0, ErrOverflow
	}
	return result, nil
}

// Result scales of LOG10 and LOG: 2^32 * log10(2.0) and 2^32 * log(2.0).
const (
	log10Scale = 0x4d104d42
	logScale   = 0xb17217f8
)

// Log2 is fp_log2.
func Log2(a uint32) (uint32, error) { return logx(a, 0) }

// Log10 is fp_log10.
func Log10(a uint32) (uint32, error) { return logx(a, log10Scale) }

// Log is fp_log, the natural logarithm.
func Log(a uint32) (uint32, error) { return logx(a, logScale) }

// logx is fp_logx: log2 of a, scaled by scale when it is not zero.
func logx(a, scale uint32) (uint32, error) {
	ua := unpack(a)
	if ua.sign != 0 || ua.mantissa == 0 {
		return 0, ErrNotPositive
	}
	sign := ua.sign
	eax := QLog(ua.mantissa) << 5
	esi := ua.exponent - 127
	if esi < 0 {
		sign |= 1
		esi = ^esi
		eax = ^eax
	}
	// Count the exponent bits that head the mantissa (8..1).
	ecx := 8
	edi := int32(0x80)
	found := false
	for ecx != 0 {
		if esi&edi != 0 {
			found = true
			break
		}
		edi >>= 1
		ecx--
	}
	if !found {
		ecx++ // the exponent was 0: a single bit
	}
	cl := uint32(ecx) & 31
	eax >>= cl
	esiBits := uint32(esi)
	eax |= esiBits>>cl | esiBits<<((32-cl)&31) // ror esi,cl
	eax >>= 3
	if scale != 0 {
		eax = mulHigh(eax, scale)
	}
	result, _ := pack(sign, int32(ecx)+127, eax)
	return result, nil
}

// Input scales of EXP10 and EXP: 2^30 / log10(2.0) and 2^30 / log(2.0).
const (
	exp10Scale = 0xd49a784c
	expScale   = 0x5c551d95
)

// Exp2 is fp_exp2.
func Exp2(a uint32) (uint32, error) { return expn(a, 0) }

// Exp10 is fp_exp10.
func Exp10(a uint32) (uint32, error) { return expn(a, exp10Scale) }

// Exp is fp_exp, e raised to a.
func Exp(a uint32) (uint32, error) { return expn(a, expScale) }

// expn is fp_expn: 2^a, with a scaled by scale when it is not zero.
func expn(a, scale uint32) (uint32, error) {
	ua := unpack(a)
	sign := ua.sign
	eax := ua.mantissa
	esi := ua.exponent - 127
	if scale != 0 {
		product := uint64(eax) * uint64(scale)
		eax = uint32(product >> 30) // shld edx,eax,2
		if eax&0x80000000 != 0 {
			eax >>= 1
			esi++
		}
		if eax&0x40000000 != 0 {
			eax >>= 1
			esi++
		}
	}
	eax <<= 2
	esi++ // the number of whole exponent bits in the mantissa head
	if esi > 8 {
		return 0, ErrOverflow
	}
	ecx := esi
	if ecx >= 1 {
		cl := uint32(ecx) & 31
		esi = int32(eax >> ((32 - cl) & 31)) // shld esi,eax,cl with esi = 0
		eax <<= cl
	} else {
		// No whole exponent bits. The count is taken modulo 32, as the
		// hardware takes it, so an exponent below -31 shifts by a smaller
		// amount than its size (erratum E2).
		cl := uint32(-ecx) & 31
		eax >>= cl
		esi = 0
	}
	if sign != 0 {
		sign = 0
		esi = ^esi
		eax = ^eax
	}
	eax = eax>>5 | 29<<27
	eax = QExp(eax)
	result, c := pack(sign, esi+127, eax)
	if c {
		return 0, ErrOverflow
	}
	return result, nil
}

// Pow is fp_pow: a raised to b.
func Pow(a, b uint32) (uint32, error) {
	log, err := Log2(a)
	if err != nil {
		return 0, err
	}
	product, err := Mul(log, b)
	if err != nil {
		return 0, err
	}
	return Exp2(product)
}

// FromInt is fp_float: a signed 32-bit integer as a float.
func FromInt(n int32) uint32 {
	eax := uint32(n)
	sign := eax >> 31
	if eax == 0 {
		return 0
	}
	if sign != 0 {
		eax = -eax
	}
	esi := int32(32 + 127)
	for {
		esi--
		carry := eax>>31 != 0
		eax <<= 1
		if carry {
			break
		}
	}
	eax = eax>>1 | 0x80000000
	eax >>= 2
	result, _ := pack(sign, esi, eax)
	return result
}

// Round is fp_round: a to the nearest signed 32-bit integer, halves away from
// zero. Carry (ErrOverflow) means the value is too large.
func Round(a uint32) (int32, error) { return roundTrunc(a, true) }

// Trunc is fp_trunc: a to a signed 32-bit integer, towards zero.
func Trunc(a uint32) (int32, error) { return roundTrunc(a, false) }

// roundTrunc is fp_rt.
func roundTrunc(a uint32, round bool) (int32, error) {
	var roundBit uint32
	if round {
		roundBit = 1
	}
	ua := unpack(a)
	eax := ua.mantissa << 2
	esi := ua.exponent
	ecx := 30 + 127 - esi
	if ecx < 0 {
		return int32(eax), ErrOverflow
	}
	switch {
	case esi > -1+127:
		eax >>= uint32(ecx) & 31
		eax += roundBit
		eax >>= 1
	case esi < -1+127:
		return 0, nil
	default:
		eax = roundBit // exponent -1: one half rounds to one
	}
	if ua.sign != 0 {
		eax = -eax
	}
	return int32(eax), nil
}
