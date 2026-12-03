package pfloat

import "testing"

type cordicCase struct {
	input, want uint32
	source      string
}

func TestQLog(t *testing.T) {
	cases := []cordicCase{
		{0x439eb72f, 0xf0a290cc, "folded by PNut v55 into a golden object"},
		{0xd83790b2, 0xfe0cfa26, "recorded beside a coverage source"},
		{0x00000000, 0x00000000, "resolver table"},
		{0x00000001, 0x00000000, "resolver table"},
		{0x0001e5e0, 0x87654187, "resolver table"},
		{0xffffffff, 0xffffffff, "resolver table"},
	}
	for _, c := range cases {
		t.Run(hex(c.input), func(t *testing.T) {
			if got := QLog(c.input); got != c.want {
				t.Errorf("QLog(%s) = %s, want %s (%s)", hex(c.input), hex(got), hex(c.want), c.source)
			}
		})
	}
}

func TestQExp(t *testing.T) {
	cases := []cordicCase{
		{0xf73d41fd, 0x77d5e078, "folded by PNut v55 into a golden object"},
		{0xe3a3b5b6, 0x15ee7a9e, "recorded beside a coverage source"},
		{0xe6c6723e, 0x1cc72f24, "recorded beside a coverage source"},
		{0x00000000, 0x00000001, "resolver table"},
		{0x87654321, 0x0001e5e0, "resolver table"},
		{0xedcba987, 0x34df5949, "resolver table, corrected by the v55 golden"},
	}
	for _, c := range cases {
		t.Run(hex(c.input), func(t *testing.T) {
			if got := QExp(c.input); got != c.want {
				t.Errorf("QExp(%s) = %s, want %s (%s)", hex(c.input), hex(got), hex(c.want), c.source)
			}
		})
	}
}

// TestCordicRange runs the operand extremes through both functions. The
// expected values are what the reference compiler folds for QLOG and QEXP of
// the same constants.
func TestCordicRange(t *testing.T) {
	cases := []struct {
		input      uint32
		qlog, qexp uint32
	}{
		{0x00000000, 0x00000000, 0x00000001},
		{0x00000001, 0x00000000, 0x00000001},
		{0x7fffffff, 0xf8000000, 0x00010000},
		{0x80000000, 0xf8000000, 0x00010000},
		{0xfffffffe, 0xffffffff, 0xffffffd4},
		{0xffffffff, 0xffffffff, 0xffffffe8},
	}
	for _, c := range cases {
		t.Run(hex(c.input), func(t *testing.T) {
			if got := QLog(c.input); got != c.qlog {
				t.Errorf("QLog(%s) = %s, want %s", hex(c.input), hex(got), hex(c.qlog))
			}
			if got := QExp(c.input); got != c.qexp {
				t.Errorf("QExp(%s) = %s, want %s", hex(c.input), hex(got), hex(c.qexp))
			}
		})
	}
}
