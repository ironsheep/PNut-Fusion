package pfloat

// The integer CORDIC behind QLOG and QEXP, and behind the LOG and EXP
// operators of the float package. It reproduces PNut's x86 fixed-point
// arithmetic bit for bit, so a constant folded here equals the one PNut
// folds. It is not an approximation of the mathematical function and must
// not be improved.
//
// The three working values x, y and z are 64-bit two's-complement numbers
// (PNut keeps them as edx:eax pairs); uint64 wraps exactly as add/adc,
// sub/sbb and not/add/adc do, and the arithmetic right shift goes through
// int64.

// step is one call of the unrolled iteration sequence.
type step uint8

const (
	stepSec     step = iota // one rotation at the current index
	stepSecNext             // advance the index, then rotate
	stepAdjNext             // advance the index, then scale x and y
)

// qexpXInit is the start value of x for QEXP.
const qexpXInit uint64 = 0x0000007f_42e61c5a

// zdeltas are the hyperbolic CORDIC deltas, indexed by shift count minus one.
var zdeltas = [31]uint64{
	0x32b803473f,
	0x179538dea7,
	0x0b9a2c912f,
	0x05c73f7233,
	0x02e2e683f7,
	0x01715c285f,
	0x00b8ab3164,
	0x005c553c5c,
	0x002e2a92a3,
	0x00171547e0,
	0x000b8aa3c2,
	0x0005c551db,
	0x0002e2a8ed,
	0x0001715476,
	0x0000b8aa3b,
	0x00005c551e,
	0x00002e2a8f,
	0x0000171547,
	0x00000b8aa4,
	0x000005c552,
	0x000002e2a9,
	0x0000017154,
	0x000000b8aa,
	0x0000005c55,
	0x0000002e2b,
	0x0000001715,
	0x0000000b8b,
	0x00000005c5,
	0x00000002e3,
	0x0000000171,
	0x00000000b9,
}

// iterations is the call sequence of the unrolled loop, in source order.
var iterations = [...]step{
	stepSec,     // sec01
	stepAdjNext, // adj02
	stepSec,     // sec02
	stepAdjNext, // adj03
	stepSec,     // sec03
	stepAdjNext, // adj04
	stepSec,     // sec04
	stepSec,     // sec04x
	stepSecNext, // sec05
	stepSecNext, // sec06
	stepAdjNext, // adj07
	stepSec,     // sec07
	stepAdjNext, // adj08
	stepSec,     // sec08
	stepSecNext, // sec09
	stepAdjNext, // adj10
	stepSec,     // sec10
	stepSecNext, // sec11
	stepAdjNext, // adj12
	stepSec,     // sec12
	stepSecNext, // sec13
	stepSec,     // sec13x
	stepAdjNext, // adj14
	stepSec,     // sec14
	stepSecNext, // sec15
	stepAdjNext, // adj16
	stepSec,     // sec16
	stepSecNext, // sec17
	stepSecNext, // sec18
	stepAdjNext, // adj19
	stepSec,     // sec19
	stepAdjNext, // adj20
	stepSec,     // sec20
	stepSecNext, // sec21
	stepAdjNext, // adj22
	stepSec,     // sec22
	stepAdjNext, // adj23
	stepSec,     // sec23
	stepAdjNext, // adj24
	stepSec,     // sec24
	stepAdjNext, // adj25
	stepSec,     // sec25
	stepSecNext, // sec26
	stepSecNext, // sec27
	stepSecNext, // sec28
	stepSecNext, // sec29
	stepAdjNext, // adj30
	stepSec,     // sec30
	stepSecNext, // sec31
}

// QLog is PNut's compile-time QLOG of a 32-bit value.
func QLog(value uint32) uint32 { return cordic(value, false) }

// QExp is PNut's compile-time QEXP of a 32-bit value.
func QExp(value uint32) uint32 { return cordic(value, true) }

// sar64 is the 64-bit arithmetic right shift by count, which the hardware
// takes modulo 32.
func sar64(v uint64, count uint) uint64 {
	return uint64(int64(v) >> (count & 31))
}

// cordic is the resolver shared by QLOG (exp false) and QEXP (exp true).
func cordic(eax uint32, exp bool) uint32 {
	var x, y, z uint64
	var mag uint // complement of the magnitude (QLOG) or exponent (QEXP), 0..31

	if !exp {
		// Count the leading zeros of the operand; a zero operand counts 31.
		ebx := eax
		ecx := uint32(31)
		for {
			carry := ebx>>31 != 0
			ebx <<= 1
			if carry {
				break
			}
			ecx--
			if ecx == 0 {
				break
			}
		}
		mag = uint(ecx&0xff) ^ 0x1f

		eax <<= mag & 31
		eax &= 0x7fffffff
		y = uint64(eax) << 6
		x = y | 0b010<<37
		z = 0
	} else {
		mag = uint(eax>>(32-5)) ^ 0x1f
		x = qexpXInit
		y = 0
		z = uint64(eax&0x07ffffff) << 11
	}

	shift := uint(1) // the index: both the shift count and the table position
	for _, s := range iterations {
		if s == stepAdjNext {
			shift++
			x -= sar64(x, shift)
			y -= sar64(y, shift)
			continue
		}
		if s == stepSecNext {
			shift++
		}
		xd := sar64(y, shift)
		yd := sar64(x, shift)
		zd := zdeltas[shift-1]
		var flip bool
		if exp {
			flip = int64(z) >= 0
		} else {
			flip = int64(y) < 0
		}
		if flip {
			xd, yd, zd = -xd, -yd, -zd
		}
		x -= xd
		y -= yd
		z += zd
	}

	x = sar64(x, mag)
	y = sar64(y, mag)

	var v uint64
	var count uint
	if !exp {
		v = sar64(z, 9-7)
		v &= 0xffffffff_ffffff80
		v += 0x80 + uint64((mag^0x1f)<<3)<<32
		if mag == 0 && v&(1<<39) == 0 {
			v = ^uint64(0) // saturate
		}
		count = 8
	} else {
		v = x + y + 0x40
		count = 7
	}
	return uint32(sar64(v, count))
}
