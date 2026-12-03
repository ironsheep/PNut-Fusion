package listing

import (
	"fmt"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
)

// pasmListing is the listing pnut-ts 1.55.12 writes (pnut-ts -l) for
//
//	CON
//	  #$FFFF_FFFF, A, B, C
//	  D = B + 1
//	  #-1[-1], E, F
//	DAT
//	  long 0
const pasmListing = `TYPE: CON_INT           VALUE: FFFFFFFF          NAME: A
TYPE: CON_INT           VALUE: 00000000          NAME: B
TYPE: CON_INT           VALUE: 00000001          NAME: C
TYPE: CON_INT           VALUE: 00000001          NAME: D
TYPE: CON_INT           VALUE: FFFFFFFF          NAME: E
TYPE: CON_INT           VALUE: FFFFFFFE          NAME: F
TYPE: CON_INT           VALUE: 00000000          NAME: CLKMODE_
TYPE: CON_INT           VALUE: 01312D00          NAME: CLKFREQ_

Spin2_v41

CLKMODE:   $00000000
CLKFREQ:  20_000_000
XINFREQ:           0


Hub bytes:           4

00000- 00 00 00 00                                       '....'
`

func TestRenderPasm(t *testing.T) {
	con := func(name string, v uint32) Symbol { return Symbol{Type: spin2.TypeConInt, Value: v, Name: name} }
	got := string(Render(Listing{
		Symbols: []Symbol{
			con("A", 0xFFFFFFFF), con("B", 0), con("C", 1), con("D", 1), con("E", 0xFFFFFFFF), con("F", 0xFFFFFFFE),
			con("CLKMODE_", 0), con("CLKFREQ_", 20_000_000),
		},
		Version:  41,
		PasmMode: true,
		Image:    []byte{0, 0, 0, 0},
	}))
	if got != pasmListing {
		t.Errorf("listing:\n%s\nwant:\n%s", got, pasmListing)
	}
}

// spinListing is the listing pnut-ts 1.55.12 writes (pnut-ts -l -d) for
//
//	VAR
//	  long v[3]
//	PUB go()
//	  debug("hi")
const spinListing = `TYPE: CON_INT           VALUE: 0000000A          NAME: CLKMODE_
TYPE: CON_INT           VALUE: 01312D00          NAME: CLKFREQ_
TYPE: VAR_LONG          VALUE: 00000004          NAME: V
TYPE: METHOD            VALUE: 00000000          NAME: GO

Spin2_v41

CLKMODE:   $0000000A
CLKFREQ:  20_000_000
XINFREQ:  20_000_000


OBJ bytes:          16
VAR bytes:          16

DEBUG records:           1 of 255 (0.4%)
DEBUG data:              6 of 10748 bytes (0.1%)

00000- 08 00 00 80 0D 00 00 00 00 41 00 01 04 00 00 00   '.........A......'


DEBUG data

00000- 0A 00 04 00 04 06 68 69 00 00                     '......hi..'
`

func TestRenderSpin(t *testing.T) {
	got := string(Render(Listing{
		Symbols: []Symbol{
			{Type: spin2.TypeConInt, Value: 0x0A, Name: "CLKMODE_"},
			{Type: spin2.TypeConInt, Value: 20_000_000, Name: "CLKFREQ_"},
			{Type: spin2.TypeVarLong, Value: 4, Name: "V"},
			{Type: spin2.TypeMethod, Value: 0, Name: "GO"},
		},
		Version:   41,
		XinFreq:   20_000_000,
		Image:     []byte{0x08, 0, 0, 0x80, 0x0D, 0, 0, 0, 0, 0x41, 0, 0x01, 0x04, 0, 0, 0},
		VarBytes:  16,
		Debug:     &DebugUse{Records: 1, MaxRecords: 255, Bytes: 6, MaxBytes: 10748},
		DebugData: []byte{0x0A, 0, 0x04, 0, 0x04, 0x06, 'h', 'i', 0, 0},
	}))
	if got != spinListing {
		t.Errorf("listing:\n%s\nwant:\n%s", got, spinListing)
	}
}

// The duplicate-object line, written only when the linker removed bytes.
func TestRenderRemovedBytes(t *testing.T) {
	got := string(Render(Listing{Version: 41, RemovedBytes: 1234}))
	const want = "\nSpin2_v41\n\nXINFREQ:           0\n\n\nRedundant OBJ bytes removed:       1_234\n\nOBJ bytes:           0\nVAR bytes:           0\n\n"
	if got != want {
		t.Errorf("listing %q, want %q", got, want)
	}
}

// A child object's symbols carry the instance in hex up to 32, and as a
// byte of that value above; a type the listing has no name for shows its
// number.
func TestSymbolLines(t *testing.T) {
	got := Render(Listing{Symbols: []Symbol{
		{Type: spin2.TypeObjConInt, Value: 1, Name: "K", Instance: 1},
		{Type: spin2.TypeObjPub, Value: 2, Name: "M", Instance: 32},
		{Type: spin2.TypeObj, Value: 3, Name: "O", Instance: 0xC1},
		{Type: spin2.TypeEnd, Value: 4, Name: "Q"},
	}})
	want := "TYPE: OBJ_CON_INT       VALUE: 00000001          NAME: K,01\n" +
		"TYPE: OBJ_PUB           VALUE: 00000002          NAME: M,20\n" +
		"TYPE: OBJ               VALUE: 00000003          NAME: O\xC1\n" +
		fmt.Sprintf("TYPE: %-17s VALUE: 00000004          NAME: Q\n", fmt.Sprintf("?? %d ??", spin2.TypeEnd))
	if g := string(got[:len(want)]); g != want {
		t.Errorf("symbol lines %q, want %q", g, want)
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

// decimal groups as en-US toLocaleString, with underscores, right-aligned
// in 11 columns and never cut. The figures are node's.
func TestDecimal(t *testing.T) {
	for n, want := range map[int]string{
		0: "          0", 7: "          7", 999: "        999", 1000: "      1_000",
		20_000_000: " 20_000_000", 4_294_967_295: "4_294_967_295",
	} {
		if got := decimal(n); got != want {
			t.Errorf("decimal(%d) = %q, want %q", n, got, want)
		}
	}
}
