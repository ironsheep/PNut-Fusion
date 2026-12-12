package source_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/source"
)

func TestDecode(t *testing.T) {
	// utf16le is the bytes of text as UTF-16 little-endian units.
	utf16le := func(units ...uint16) []byte {
		var b []byte
		for _, u := range units {
			b = append(b, byte(u), byte(u>>8))
		}
		return b
	}
	for _, tc := range []struct {
		name string
		in   []byte
		want string
	}{
		{"ASCII is itself", []byte("PUB main()"), "PUB main()"},
		{"every byte is the character of its value", []byte{'a', 0xE9, 0xFF, 0x85}, "a\U000000E9\U000000FF\U00000085"},
		{"UTF-8 text is read as two characters per accented one",
			[]byte("\xc3\xa9"), "\U000000C3\U000000A9"},
		{"ASCII with a NUL in every odd byte is UTF-16LE with no mark", utf16le('A', 'B', 0xE9), "AB\U000000E9"},
		{"the UTF-16LE mark is dropped", utf16le(0xFEFF, 'A'), "A"},
		{"a mark that is not first is kept", utf16le('A', 'B', 'C', 'D', 0xFEFF), "ABCD\U0000FEFF"},
		{"an odd last byte of UTF-16 is dropped", append(utf16le('A'), 'B'), "A"},
		{"a surrogate pair is one character", utf16le(0xFEFF, 0xD83D, 0xDE00), "\U0001F600"},
		{"a NUL at an even offset is not UTF-16LE with no mark", []byte("AB\x00"), "AB\x00"},
		{"one stray NUL in 8-bit text is not UTF-16", []byte("PUB main()\x00 x"), "PUB main()\x00 x"},
		{"the UTF-8 mark is dropped, and the rest is Latin-1", []byte("\xEF\xBB\xBFa\xC3\xA9"), "a\U000000C3\U000000A9"},
		{"the UTF-16BE mark is dropped, and the units are big-endian", []byte{0xFE, 0xFF, 0, 'A', 0, 'B', 0xD8, 0x3D, 0xDE, 0x00}, "AB\U0001F600"},
		{"a mark alone is nothing", []byte{0xFE, 0xFF}, ""},
		{"nothing is nothing", nil, ""},
	} {
		if got := source.Decode(tc.in); got != tc.want {
			t.Errorf("%s: Decode(% x) = %q, want %q", tc.name, tc.in, got, tc.want)
		}
	}
}

func TestDecodeUnicode(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   []byte
		want string
	}{
		{"UTF-8 is read as UTF-8", []byte("a\xe2\x95\x90b"), "a═b"},
		{"the UTF-8 mark is dropped", []byte("\xEF\xBB\xBFa\xC3\xA9"), "aé"},
		{"the UTF-16LE mark is dropped", []byte{0xFF, 0xFE, 'A', 0, 0x50, 0x25}, "A═"},
		{"the UTF-16BE mark is dropped", []byte{0xFE, 0xFF, 0, 'A', 0x25, 0x50}, "A═"},
		{"UTF-16LE with no mark", []byte{'A', 0, 'B', 0}, "AB"},
		{"a Latin-1 byte is one U+FFFD", []byte("a\xA9b"), "a�b"},
		{"a cut-off sequence is one U+FFFD", []byte("a\xE2\x95b"), "a�b"},
		{"a cut-off sequence at the end is one U+FFFD", []byte("a\xF0\x9F\x98"), "a�"},
		{"a surrogate's encoding is one U+FFFD per byte", []byte("\xED\xA0\x80"), "���"},
		{"an overlong form is one U+FFFD per byte", []byte("\xE0\x80\x80"), "���"},
		{"a two-byte lead with no continuation is one U+FFFD", []byte("a\xC3b"), "a�b"},
		{"a cut-off four-byte sequence is one U+FFFD", []byte("a\xF1\x80b"), "a�b"},
		{"a sequence past U+10FFFF is one U+FFFD per byte", []byte("\xF4\x90\x80\x80"), "����"},
		{"U+FFFD itself is kept", []byte("\xEF\xBF\xBD"), "�"},
		{"nothing is nothing", nil, ""},
	} {
		if got := source.DecodeUnicode(tc.in); got != tc.want {
			t.Errorf("%s: DecodeUnicode(% x) = %q, want %q", tc.name, tc.in, got, tc.want)
		}
	}
}

// The byte order marks of UTF-8 and of UTF-16 in both orders are dropped, and
// the text under them is the source, as pnut-ts 1.55.13 reads it. PNut itself
// reads neither the UTF-8 mark nor big-endian UTF-16.
func TestDecodeDropsTheByteOrderMarks(t *testing.T) {
	const src = "{Spin2_v46}\nPUB main()\n  repeat\n"
	var be, le []byte
	be = append(be, 0xFE, 0xFF)
	le = append(le, 0xFF, 0xFE)
	for _, c := range src {
		be = append(be, 0, byte(c))
		le = append(le, byte(c), 0)
	}
	for name, in := range map[string][]byte{
		"UTF-8":    append([]byte{0xEF, 0xBB, 0xBF}, src...),
		"UTF-16BE": be,
		"UTF-16LE": le,
	} {
		if got := source.Decode(in); got != src {
			t.Errorf("%s: Decode = %q, want %q", name, got, src)
		}
	}
}

// OpenSpin decides a file's encoding from its first bytes: a UTF-16 mark or a
// NUL second byte is UTF-16, a UTF-8 mark is UTF-8, and anything else is read
// a byte at a time.
func TestSniffOpenSpin(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   []byte
		want source.Encoding
	}{
		{"UTF-16 with its mark", []byte{0xFF, 0xFE, '\'', 0, 'x', 0}, source.UTF16},
		{"UTF-16 with no mark", []byte{'\'', 0, 'x', 0}, source.UTF16NoMark},
		{"any NUL second byte", []byte{0xFF, 0x00, 'a', 'b'}, source.UTF16NoMark},
		{"the mark alone", []byte{0xFF, 0xFE}, source.UTF16},
		{"UTF-8 with its mark", []byte("\xEF\xBB\xBFPUB main"), source.UTF8},
		{"UTF-8 with no mark", []byte("\xC3\xA9 x"), source.Latin1},
		{"the UTF-16BE mark is not one OpenSpin knows", []byte{0xFE, 0xFF, 0, 'A'}, source.Latin1},
		{"an 8-bit file", []byte("PUB main\n"), source.Latin1},
		{"a NUL past the second byte", []byte("PU\x00B"), source.Latin1},
		{"a 2-byte file", []byte("5\n"), source.Latin1},
		{"a 2-byte file ending in NUL", []byte{'5', 0}, source.UTF16NoMark},
		{"a 1-byte file", []byte("5"), source.Latin1},
		{"a 1-byte NUL", []byte{0}, source.Latin1},
		{"nothing", nil, source.Latin1},
	} {
		if got := source.SniffOpenSpin(tc.in); got != tc.want {
			t.Errorf("%s: SniffOpenSpin(% x) = %d, want %d", tc.name, tc.in, got, tc.want)
		}
	}
}

// Every open counts toward the limit, the same file again included, and the
// open past it is refused and not noted.
func TestOpenLogLimit(t *testing.T) {
	const limit = 2048
	log := &source.OpenLog{Max: limit}
	for i := 1; i <= limit; i++ {
		if err := log.Record("same.spin"); err != nil {
			t.Fatalf("open %d of %d: %v", i, limit, err)
		}
	}
	if err := log.Record("same.spin"); !errors.Is(err, source.ErrTooManyFiles) {
		t.Errorf("open %d: %v, want ErrTooManyFiles", limit+1, err)
	}
	if n := len(log.Opened()); n != limit {
		t.Errorf("%d opens noted, want %d", n, limit)
	}
	unlimited := &source.OpenLog{}
	for range limit + 1 {
		if err := unlimited.Record("x.spin"); err != nil {
			t.Fatalf("an OpenLog with no Max refused an open: %v", err)
		}
	}
}

// A NUL that no mark or UTF-16 text explains is not source: Load names the
// line it is on, and still returns the lines.
func TestLoadReportsAStrayNUL(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nul.spin2")
	if err := os.WriteFile(path, []byte("{Spin2_v46}\nPUB main()\n  repeat\n\x00"), 0o644); err != nil {
		t.Fatal(err)
	}
	lines, err := source.Load(path)
	nul, ok := errors.AsType[*source.NulError](err)
	if !ok || nul.Line != 4 || nul.Error() != "File contains NUL bytes at line 4" {
		t.Errorf("Load error = %v, want a NUL at line 4", err)
	}
	if len(lines) != 4 {
		t.Errorf("Load gave %d lines, want 4", len(lines))
	}
}

// A folder cannot be read, and is reported as Node.js reports it.
func TestLoadOfAFolderIsAReadError(t *testing.T) {
	_, err := source.Load(t.TempDir())
	if err == nil || err.Error() != "EISDIR: illegal operation on a directory, read" {
		t.Errorf("Load of a folder: %v", err)
	}
	if re, ok := errors.AsType[*source.ReadError](err); !ok || re.Unwrap() == nil {
		t.Errorf("the error is not a *ReadError: %T", err)
	}
}

func TestSplitLines(t *testing.T) {
	for _, tc := range []struct {
		name, in string
		want     []string
	}{
		{"empty", "", []string{""}},
		{"no ending", "a", []string{"a"}},
		{"LF", "a\nb", []string{"a", "b"}},
		{"CRLF", "a\r\nb", []string{"a", "b"}},
		{"CR", "a\rb", []string{"a", "b"}},
		{"a final ending leaves an empty last line", "a\n", []string{"a", ""}},
		{"CRLF wins, so a lone LF stays inside a line", "a\r\nb\nc", []string{"a", "b\nc"}},
		{"CRLF wins, so a lone CR stays inside a line", "a\r\nb\rc", []string{"a", "b\rc"}},
		{"LF wins over CR", "a\rb\nc", []string{"a\rb", "c"}},
	} {
		if got := source.SplitLines(tc.in); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: SplitLines(%q) = %q, want %q", tc.name, tc.in, got, tc.want)
		}
	}
}

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.spin2")
	if err := os.WriteFile(path, []byte("one\r\ntwo\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := source.Load(path)
	if want := []string{"one", "two", ""}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Load = %q, %v; want %q", got, err, want)
	}
	if _, err := source.Load(filepath.Join(dir, "missing.spin2")); err == nil {
		t.Error("Load of a missing file gave no error")
	}
	if _, err := source.Load(dir); err == nil {
		t.Error("Load of a folder gave no error")
	}
}

// TestLoadBinaryReadsDataStartingWithTheOldMarker: PNut-TS's binary loader
// returned the seven characters "XY$$ZZY" when a read failed, so a data file
// that began with them was taken to be missing and its contents dropped.
// Failure is the error here, and the contents are returned whatever they are.
func TestLoadBinaryReadsDataStartingWithTheOldMarker(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{
		"marker.dat": "XY$$ZZYreal",
		"alone.dat":  "XY$$ZZY",
		"empty.dat":  "",
		"binary.dat": "\x00\xff\r\n\x80",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		got, err := source.LoadBinary(filepath.Join(dir, name))
		if err != nil || !bytes.Equal(got, []byte(content)) {
			t.Errorf("LoadBinary(%s) = %q, %v; want %q", name, got, err, content)
		}
	}
	if got, err := source.LoadBinary(filepath.Join(dir, "missing.dat")); err == nil || got != nil {
		t.Errorf("LoadBinary of a missing file = %q, %v; want an error and no data", got, err)
	}
}

func TestSpecFromURI(t *testing.T) {
	for in, want := range map[string]string{
		"a.spin2":           "a.spin2",
		"file:///x/a.spin2": "/x/a.spin2",
		"FILE://x/a.spin2":  "x/a.spin2",
		"my%20dir/a.spin2":  "my dir/a.spin2",
		"xfile://a":         "xfile://a",
	} {
		if got := source.SpecFromURI(in); got != want {
			t.Errorf("SpecFromURI(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestTreeResolvesAgainstItsRoot(t *testing.T) {
	root := t.TempDir()
	tree := source.Tree{Root: root}
	if got, want := tree.Resolve("a/../b.spin2"), filepath.Join(root, "b.spin2"); got != want {
		t.Errorf("Resolve = %q, want %q", got, want)
	}
	abs := filepath.Join(root, "x")
	if got := tree.Resolve(abs + "/."); got != abs {
		t.Errorf("Resolve of an absolute path = %q, want %q", got, abs)
	}
	if err := os.WriteFile(filepath.Join(root, "f.spin2"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !tree.Exists("f.spin2") || !tree.Exists(".") || tree.Exists("g.spin2") || tree.Exists("") {
		t.Error("Exists must be true for a file and a folder under the root, false for what is not there and for no name")
	}
}
