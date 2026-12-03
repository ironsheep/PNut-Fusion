package pfloat

// Error is a failure of the float package. Its text is PNut's diagnostic for
// the condition, which the compiler reports unchanged.
type Error string

func (e Error) Error() string { return string(e) }

const (
	// ErrOverflow is PNut's error_fpo: a result does not fit a float. The
	// routines that report carry (add, subtract, multiply, divide, compare,
	// round, truncate) return it for c=1, and the ones that jump to error_fpo
	// (square root, exponentials, power) return it for that jump.
	ErrOverflow Error = "Floating-point overflow"

	// ErrNotPositive is PNut's error_fpcmbp: the operand of a square root or
	// logarithm is negative or, for a logarithm, zero.
	ErrNotPositive Error = "Floating-point constant must be positive"

	// ErrLiteralRange is PNut's error_fpcmbw: a floating-point literal is
	// malformed or outside +/- 3.4e+38.
	ErrLiteralRange Error = "Floating-point constant must be within +/- 3.4e+38"
)
