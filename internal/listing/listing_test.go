package listing

import "testing"

// A listing is a header of symbols, heading and settings, then the sizes, then
// the dump; every text in it is the target's.
func TestRenderShape(t *testing.T) {
	got := string(Render(Listing{
		Symbols:      []Symbol{{Type: "CON_INT", Value: 0x2A, Name: "K"}, {Type: "OBJ", Value: 3, Name: "C\x01"}},
		Heading:      "Spin1",
		Settings:     []Setting{{"CLKMODE", Hex(0x6F)}, {"CLKFREQ", Decimal(80_000_000)}},
		Image:        []byte{0x08, 0x00, 'A'},
		RemovedBytes: 8,
		VarBytes:     4,
	}))
	const want = "TYPE: CON_INT           VALUE: 0000002A          NAME: K\n" +
		"TYPE: OBJ               VALUE: 00000003          NAME: C\x01\n" +
		"\nSpin1\n\n" +
		"CLKMODE:   $0000006F\n" +
		"CLKFREQ:  80_000_000\n" +
		"\n\nRedundant OBJ bytes removed:           8\n" +
		"\nOBJ bytes:           3\n" +
		"VAR bytes:           4\n\n" +
		"00000- 08 00 41                                          '..A'\n"
	if got != want {
		t.Errorf("listing %q, want %q", got, want)
	}
}

// percent rounds as JavaScript's toFixed(1): from the float quotient's
// exact value, a half up. The figures are node's.
func TestPercent(t *testing.T) {
	for _, c := range []struct {
		n, limit int
		want     string
	}{
		{1, 255, "0.4"}, {6, 10748, "0.1"}, {1, 400, "0.3"}, {1, 8, "12.5"}, {5, 16, "31.3"},
		{255, 255, "100.0"}, {0, 255, "0.0"}, {1, 40, "2.5"}, {3, 40, "7.5"}, {100, 255, "39.2"},
	} {
		if got := percent(c.n, c.limit); got != c.want {
			t.Errorf("percent(%d, %d) = %q, want %q", c.n, c.limit, got, c.want)
		}
	}
}

// Decimal groups as en-US toLocaleString, with underscores, right-aligned
// in 11 columns and never cut. The figures are node's.
func TestDecimal(t *testing.T) {
	for n, want := range map[int]string{
		0: "          0", 7: "          7", 999: "        999", 1000: "      1_000",
		20_000_000: " 20_000_000", 4_294_967_295: "4_294_967_295",
	} {
		if got := Decimal(n); got != want {
			t.Errorf("Decimal(%d) = %q, want %q", n, got, want)
		}
	}
}
