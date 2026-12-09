package listing

import (
	"math"
	"strings"
	"testing"
)

func TestSymbolsDump(t *testing.T) {
	var l InfoLog
	l.Add(Info{Kind: Con, Name: "_clkmode", Value: 1032})
	l.Add(Info{Kind: Con, Name: "NEG", Value: -5})
	l.Add(Info{Kind: ConFloat, Name: "F", Value: int32(math.Float32bits(1.5))})
	l.Add(Info{Kind: DatSymbol})
	l.Add(Info{Kind: Dat})
	l.Add(Info{Kind: PubParam, Name: "a", Method: "main", Index: 0, Param: 0})
	l.Add(Info{Kind: PubParam, Name: "b", Method: "main", Index: 0, Param: 1})
	l.Add(Info{Kind: PriParam, Name: "p", Method: "hidden", Index: 1, Param: 0})
	l.Add(Info{Kind: Pub, Name: "main", Index: 0, Params: 2})
	l.Add(Info{Kind: Pri, Name: "hidden", Index: 1, Params: 1})
	want := "CON, _clkmode, 1032\n" +
		"CON, NEG, -5\n" +
		"CONF, F, 1.500000\n" +
		"PARAM, main, a, 0, 0\n" +
		"PARAM, main, b, 0, 1\n" +
		"PUB, main, 0, 2\n"
	if got := string(l.Symbols()); got != want {
		t.Errorf("symbols\n got %q\nwant %q", got, want)
	}
}

// A name of no bytes or of 256 or more is shown as a star.
func TestSymbolsDumpStar(t *testing.T) {
	var l InfoLog
	l.Add(Info{Kind: Con, Name: strings.Repeat("A", 255), Value: 1})
	l.Add(Info{Kind: Con, Name: strings.Repeat("A", 256), Value: 2})
	l.Add(Info{Kind: Pub, Name: "", Index: 0, Params: 0})
	lines := strings.Split(strings.TrimSuffix(string(l.Symbols()), "\n"), "\n")
	want := []string{"CON, " + strings.Repeat("A", 255) + ", 1", "CON, *, 2", "PUB, *, 0, 0"}
	if strings.Join(lines, "|") != strings.Join(want, "|") {
		t.Errorf("symbols = %q, want %q", lines, want)
	}
}

// The log holds 1000 records, and a record entered after that replaces the
// last: the records shown are the first 999, and the last one entered.
func TestInfoLogReplacesItsLast(t *testing.T) {
	var l InfoLog
	for i := range InfoLimit - 1 {
		l.Add(Info{Kind: Con, Name: "C", Value: int32(i)})
	}
	l.Add(Info{Kind: Con, Name: "FIRSTLAST", Value: 7})
	if l.Len() != InfoLimit {
		t.Fatalf("log holds %d records, want %d", l.Len(), InfoLimit)
	}
	l.Add(Info{Kind: DatSymbol})
	l.Add(Info{Kind: Pub, Name: "main", Index: 0, Params: 0})
	if l.Len() != InfoLimit {
		t.Fatalf("log holds %d records after more, want %d", l.Len(), InfoLimit)
	}
	lines := strings.Split(strings.TrimSuffix(string(l.Symbols()), "\n"), "\n")
	if len(lines) != InfoLimit {
		t.Fatalf("%d lines, want %d", len(lines), InfoLimit)
	}
	if lines[InfoLimit-2] != "CON, C, 998" || lines[InfoLimit-1] != "PUB, main, 0, 0" {
		t.Errorf("last lines %q and %q", lines[InfoLimit-2], lines[InfoLimit-1])
	}
}

func TestCFloat(t *testing.T) {
	for _, tc := range []struct {
		bits uint32
		want string
	}{
		{0x3FC00000, "1.500000"},
		{0x00000000, "0.000000"},
		{0x80000000, "-0.000000"},
		{math.Float32bits(-123.456), "-123.456001"},
		{0x7F800000, "inf"},
		{0xFF800000, "-inf"},
		{0x7FC00000, "nan"},
		{0xFFC00000, "-nan"},
		{0x7F7FFFFF, "340282346638528859811704183484516925440.000000"},
	} {
		if got := cFloat(int32(tc.bits)); got != tc.want {
			t.Errorf("cFloat(%#08x) = %q, want %q", tc.bits, got, tc.want)
		}
	}
}
