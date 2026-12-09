package listing

import (
	"strings"
	"testing"
)

func TestBufferFillsExactlyThenRefuses(t *testing.T) {
	b := NewBuffer(5)
	if !b.PutString("abcde") {
		t.Fatal("five bytes into a buffer of five were refused")
	}
	if b.Refused() {
		t.Error("a buffer filled exactly has refused nothing")
	}
	if !b.PutString("") || !b.PutBytes(nil) {
		t.Error("writing nothing to a full buffer was refused")
	}
	if b.Refused() {
		t.Error("writing nothing refused")
	}
	if b.Put('f') {
		t.Error("a byte past the limit fit")
	}
	if !b.Refused() || string(b.Bytes()) != "abcde" {
		t.Errorf("refused=%v bytes=%q, want refused and abcde", b.Refused(), b.Bytes())
	}
}

func TestBufferWritesWhatFitsOfALongerWrite(t *testing.T) {
	b := NewBuffer(4)
	b.Put('x')
	if b.PutString("yzzy") {
		t.Fatal("a write of four into room for three fit")
	}
	if got := string(b.Bytes()); got != "xyzz" {
		t.Errorf("bytes = %q, want xyzz", got)
	}
	if !b.Refused() {
		t.Error("not refused")
	}
}

func TestSymbolLine(t *testing.T) {
	b := NewBuffer(Limit)
	b.Symbol("MAIN", 0x53, 0x201, 4)
	b.Symbol("NEG", 0x43, -1, -2)
	want := "TYPE: 53   VALUE: 00000201 (00000004)   NAME: MAIN\r" +
		"TYPE: 43   VALUE: FFFFFFFF (fffffffe)   NAME: NEG\r"
	if got := string(b.Bytes()); got != want {
		t.Errorf("symbol lines\n got %q\nwant %q", got, want)
	}
}

// A name is printed up to its first NUL, as C's %s does, so a symbol with a
// byte of 0 in its name costs the bytes before it.
func TestSymbolNameEndsAtNul(t *testing.T) {
	b := NewBuffer(Limit)
	b.Symbol("AB\x00CD", 0x4A, 0, 0)
	if got, want := string(b.Bytes()), "TYPE: 4A   VALUE: 00000000 (00000000)   NAME: AB\r"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// Each symbol costs 47 bytes and the length of its name: the listing takes
// as many whole lines as fit, takes the bytes of the line after them that
// fit, and refuses it.
func TestSymbolsFillTheListingByTheirSize(t *testing.T) {
	const name = "ABCDEFGH"
	perSymbol := 47 + len(name)
	b := NewBuffer(Limit)
	n := 0
	for !b.Refused() {
		b.Symbol(name, 0x43, 0, 0)
		n++
	}
	if want := Limit/perSymbol + 1; n != want {
		t.Errorf("the listing refused the symbol number %d, want %d", n, want)
	}
	if b.Len() != Limit {
		t.Errorf("listing holds %d bytes, want it full at %d", b.Len(), Limit)
	}
}

// A listing that just fits the budget is not refused, and one byte less room
// is.
func TestListingJustFits(t *testing.T) {
	obj := make([]byte, 20)
	write := func(b *Buffer) bool {
		return b.Distilled(0) && b.Object(obj, 0x6F, 0x04C4B400)
	}
	probe := NewBuffer(Limit)
	write(probe)
	need := probe.Len()

	fits := NewBuffer(need)
	if !write(fits) || fits.Refused() || fits.Len() != need {
		t.Fatalf("a buffer of exactly %d bytes refused the listing (len %d, refused %v)", need, fits.Len(), fits.Refused())
	}
	short := NewBuffer(need - 1)
	if write(short) || !short.Refused() {
		t.Errorf("a buffer one byte short took the listing")
	}
}

func TestObjectDump(t *testing.T) {
	obj := []byte{
		0x08, 0x00, 0x3C, 0x00, 0x28, 0x00, 0x03, 0x01, 0x18, 0x00, 0x04, 0x00, 0x25, 0x00, 0x00, 0x00,
		0x77, 0x5F, 0x43, 0x4C, 0x4B, 0x7F, 0x4D, 0x41, 0x49, 0x4E, 0x02,
	}
	b := NewBuffer(Limit)
	if !b.Object(obj, 0x6F, 0x04C4B400) {
		t.Fatal("refused")
	}
	// A row of sixteen bytes has one blank column after them; a row of eleven
	// has six.
	want := "\rOBJ bytes: 27\r\r_CLKMODE: 6F\r_CLKFREQ: 04C4B400\r\r" +
		"0000- 08 00 3C 00 28 00 03 01 18 00 04 00 25 00 00 00   ..<.(.......%...\r" +
		"0010- 77 5F 43 4C 4B 7F 4D 41 49 4E 02" + strings.Repeat(" ", 6*3) + "w_CLK.MAIN.\r"
	if got := string(b.Bytes()); got != want {
		t.Errorf("dump\n got %q\nwant %q", got, want)
	}
}

func TestLines(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"", ""},
		{"a\rb\r", "a\nb\n"},
		{"a\r\rb\r", "a\n\nb\n"},
		{"\rx\r", "\nx\n"},
		{"tail", "tail\n"},
		{"a\rtail", "a\ntail\n"},
	} {
		b := NewBuffer(Limit)
		b.PutString(tc.in)
		if got := string(b.Lines()); got != tc.want {
			t.Errorf("Lines of %q = %q, want %q", tc.in, got, tc.want)
		}
	}
	if got := (*Buffer)(nil).Lines(); got != nil {
		t.Errorf("Lines of no buffer = %q", got)
	}
}

// A text written over a longer one in the same array, and ending with no CR,
// is printed on into what the longer text left, up to its next CR.
func TestLinesReadOnIntoStaleBytes(t *testing.T) {
	array := make([]byte, 64)
	NewBufferOn(array).PutString("first text, long enough\rto leave a second line\r")
	b := NewBufferOn(array)
	b.PutString("short\rtail")
	// "tail" overwrote "text, long enough" up to byte 9; what is left of the
	// older text after it, up to its CR, is printed with it.
	want := "short\ntail" + string(array[len("short\rtail"):len("first text, long enough")]) + "\n"
	if got := string(b.Lines()); got != want {
		t.Errorf("Lines = %q, want %q", got, want)
	}
	if got := string(NewBufferOn(array).Lines()); got != "" {
		t.Errorf("Lines of an empty buffer = %q", got)
	}
}

// A buffer made on an array writes in it and keeps to its length.
func TestBufferOnArray(t *testing.T) {
	array := make([]byte, 4)
	b := NewBufferOn(array)
	if b.PutString("abcde") {
		t.Fatal("five bytes fit an array of four")
	}
	if string(array) != "abcd" || !b.Refused() {
		t.Errorf("array %q refused %v", array, b.Refused())
	}
}

func TestAppendHex(t *testing.T) {
	for _, tc := range []struct {
		v     uint32
		width int
		upper bool
		want  string
	}{
		{0, 2, true, "00"},
		{0xAB, 2, true, "AB"},
		{0xAB, 2, false, "ab"},
		{0x1F, 4, true, "001F"},
		{0x10000, 4, true, "10000"},
		{0xFFFFFFFF, 8, true, "FFFFFFFF"},
		{0x2A, 8, true, "0000002A"},
	} {
		if got := string(appendHex(nil, tc.v, tc.width, tc.upper)); got != tc.want {
			t.Errorf("appendHex(%#x, %d, %v) = %q, want %q", tc.v, tc.width, tc.upper, got, tc.want)
		}
	}
}
