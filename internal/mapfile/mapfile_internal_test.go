package mapfile

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/layout"
)

func TestFloatText(t *testing.T) {
	bits := math.Float32bits
	for _, tc := range []struct {
		name string
		in   uint32
		want string
	}{
		{"a float exact in single precision", bits(2.5), "2.5"},
		{"a whole float keeps its point", bits(3.0), "3.0"},
		{"one significant digit reads back", bits(1.0e-6), "0.000001"},
		{"a power of ten is written out", bits(1.0e10), "10000000000.0"},
		{"a small float is written out", bits(1.5e-7), "0.00000015"},
		{"0.1 is not its exact value", bits(0.1), "0.1"},
		{"2^24", bits(16777216), "16777216.0"},
		{"nine digits", bits(123456789), "123456790.0"},
		{"the largest float", bits(math.MaxFloat32), "340282350000000000000000000000000000000.0"},
		{"negative", bits(-2.5), "-2.5"},
		{"a hundred", bits(100), "100.0"},
		{"trailing zeros are not kept", bits(120), "120.0"},
		{"a half", bits(8.5), "8.5"},
		{"zero", 0, "0.0"},
		{"negative zero", 0x80000000, "0.0"},
		{"the smallest denormal", 1, "0." + strings.Repeat("0", 44) + "1"},
		{"not a number", 0x7FC00000, "NaN.0"},
		{"infinity", 0x7F800000, "Infinity.0"},
		{"negative infinity", 0xFF800000, "-Infinity.0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := floatText(tc.in); got != tc.want {
				t.Errorf("floatText(%#x) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

// The digits that are chosen read back as the float they were chosen for.
func TestFloatTextReadsBack(t *testing.T) {
	for _, bits := range []uint32{0x3f800001, 0x00800000, 0x4b7fffff, 0x7f7fffff, 0x33800000, 0x1a2b3c4d, 0x5d5d5d5d, 0x2f9c1b05} {
		f := math.Float32frombits(bits)
		text := floatText(bits)
		if !strings.Contains(text, ".") || strings.ContainsAny(text, "eE") {
			t.Errorf("%#x: %q is not a plain decimal", bits, text)
		}
		if back, err := strconv.ParseFloat(text, 64); err != nil || float32(back) != f {
			t.Errorf("%#x: %q reads back as %v (%v), want %v", bits, text, float32(back), err, f)
		}
	}
}

func TestOverrides(t *testing.T) {
	list := []layout.Override{
		{Name: "SIZE", Bits: 32},
		{Name: "OFFSET", Bits: 0xFFFFFFFF},
		{Name: "RATE", Bits: math.Float32bits(2.5), Float: true},
	}
	if got, want := overrides(list), "SIZE=32,OFFSET=-1,RATE=2.5"; got != want {
		t.Errorf("overrides = %q, want %q", got, want)
	}
	if got := overrides(nil); got != "-" {
		t.Errorf("overrides(nil) = %q, want -", got)
	}
}

func TestRuns(t *testing.T) {
	for _, tc := range []struct {
		items []string
		want  string
	}{
		{nil, "-"},
		{[]string{"A"}, "A"},
		{[]string{"D[0]", "D[1]"}, "D[0],D[1]"},
		{[]string{"D[0]", "D[1]", "D[2]"}, "D[0..2]"},
		{[]string{"D[0]", "D[1]", "D[2]", "D[3]"}, "D[0..3]"},
		{[]string{"A", "D[0]", "D[1]", "D[2]", "B"}, "A,D[0..2],B"},
		{[]string{"D[1]", "D[2]", "D[4]"}, "D[1],D[2],D[4]"},
		{[]string{"A[0].L[0]", "A[0].L[1]", "A[1].L[0]", "A[1].L[1]"}, "A[0].L[0],A[0].L[1],A[1].L[0],A[1].L[1]"},
		{[]string{"X[0]", "Y[1]", "Y[2]", "Y[3]"}, "X[0],Y[1..3]"},
		{[]string{"D[x]", "D[1]"}, "D[x],D[1]"},
		{[]string{"A[1][0]", "A[1][1]", "A[1][2]"}, "A[1][0..2]"},
	} {
		if got := runs(tc.items); got != tc.want {
			t.Errorf("runs(%v) = %q, want %q", tc.items, got, tc.want)
		}
	}
}

func TestEscape(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"demo_led.spin2", "demo_led.spin2"},
		{"my drv.spin2", "my%20drv.spin2"},
		{"50%.spin2", "50%25.spin2"},
		{"a,b.spin2", "a%2Cb.spin2"},
		{"tab\there", "tab%09here"},
		{"del\x7f", "del%7F"},
		{"café.spin2", "café.spin2"},
	} {
		if got := escape(tc.in); got != tc.want {
			t.Errorf("escape(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestTable(t *testing.T) {
	got := table([]string{"Name", "Size", "Note"}, [][]string{{"A", "5", "x"}, {"LONGER", "123", "-"}})
	want := []string{
		"  Name    Size  Note",
		"  ------  ----  ----",
		"  A          5  x",
		"  LONGER   123  -",
	}
	if !slices.Equal(got, want) {
		t.Errorf("table:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	for _, l := range got {
		if strings.HasSuffix(l, " ") {
			t.Errorf("%q ends in a space", l)
		}
	}
}

// A column is as wide as its widest cell in characters, not in bytes, as
// pnut-ts 1.55.13 writes the map of a program whose file name is not ASCII.
func TestTableCountsCharacters(t *testing.T) {
	got := table([]string{"Source", "Note"}, [][]string{{"drv\u00e9\u00e9\u00e9.spin2", "x"}, {"a.spin2", "-"}})
	want := []string{
		"  Source        Note",
		"  ------------  ----",
		"  drv\u00e9\u00e9\u00e9.spin2  x",
		"  a.spin2       -",
	}
	if !slices.Equal(got, want) {
		t.Errorf("table:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// The Generated line is the clock's time in UTC, with milliseconds.
func TestGeneratedLine(t *testing.T) {
	l := &layout.Layout{Pasm: true, TopSource: "p.spin2", Images: []*layout.Image{{Number: 1, Size: 4, Sources: []string{"p.spin2"}}}}
	zone := time.FixedZone("elsewhere", -5*3600)
	text := string(Render(l, "Spin2_v41", time.Date(2026, 3, 4, 5, 6, 7, 89_000_000, zone)))
	if !strings.Contains(text, "\nGenerated: 2026-03-04T10:06:07.089Z\n") {
		t.Errorf("no UTC Generated line in:\n%s", text)
	}
	if !strings.HasPrefix(text, rule+"\nPNut-Fusion Memory Map: p.spin2\nSpin2_v41\n") || !strings.HasSuffix(text, "\n\n") {
		t.Errorf("header or ending wrong:\n%s", text)
	}
}
