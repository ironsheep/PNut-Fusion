package source_test

import (
	"bytes"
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
		{"a NUL selects UTF-16LE with no mark", utf16le('A', 'B', 0xE9), "AB\U000000E9"},
		{"the UTF-16LE mark is dropped", utf16le(0xFEFF, 'A'), "A"},
		{"a mark that is not first is kept", utf16le('A', 0xFEFF), "A\U0000FEFF"},
		{"an odd last byte of UTF-16 is dropped", append(utf16le('A'), 'B'), "A"},
		{"a surrogate pair is one character", utf16le(0xD83D, 0xDE00), "\U0001F600"},
		{"a NUL anywhere selects UTF-16LE", []byte("AB\x00"), "\U00004241"},
		{"nothing is nothing", nil, ""},
	} {
		if got := source.Decode(tc.in); got != tc.want {
			t.Errorf("%s: Decode(% x) = %q, want %q", tc.name, tc.in, got, tc.want)
		}
	}
}

// TestDecodeKeepsAUTF8Mark and TestDecodeReadsUTF16BEAsLE reproduce what
// pnut-ts 1.55.12 does with the two encodings it does not recognise.
// Measured by running it on each file with -i; the intermediate source it
// wrote is quoted below (bytes in hex).
func TestDecodeKeepsAUTF8Mark(t *testing.T) {
	// bom.spin2 = EF BB BF "{Spin2_v46}\nPUB main()\n  repeat\n". pnut-ts
	// wrote c3 af c2 bb c2 bf 7b 53 ... : the three bytes became three
	// characters, written in UTF-8 as six, and the {Spin2_v46} line was
	// therefore a code line. It then stopped with
	// "bom.spin2:1:error:Unrecognized character".
	got := source.Decode([]byte("\xEF\xBB\xBF{Spin2_v46}\nPUB main()\n  repeat\n"))
	want := "\U000000EF\U000000BB\U000000BF{Spin2_v46}\nPUB main()\n  repeat\n"
	if got != want {
		t.Errorf("Decode = %q, want %q", got, want)
	}
}

func TestDecodeReadsUTF16BEAsLE(t *testing.T) {
	// be.spin2 = FE FF then "{Spin2_v46}\n..." as UTF-16 big-endian. Read as
	// little-endian the mark is U+FFFE, which is not dropped, and every
	// following unit has its bytes swapped: pnut-ts wrote the characters
	// U+FFFE, U+7B00, U+5300, U+7000, U+6900, U+6E00, ... and stopped with
	// "be.spin2:1:error:Unrecognized character".
	src := "{Spin2_v46}\n"
	var be []byte
	be = append(be, 0xFE, 0xFF)
	for _, c := range src {
		be = append(be, 0, byte(c))
	}
	got := []rune(source.Decode(be))
	want := []rune{0xFFFE, 0x7B00, 0x5300, 0x7000, 0x6900, 0x6E00, 0x3200, 0x5F00, 0x7600, 0x3400, 0x3600, 0x7D00, 0x0A00}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Decode = %U, want %U", got, want)
	}
}

func TestDecodeOneNULMakesTheFileUTF16(t *testing.T) {
	// nul.spin2 = "{Spin2_v46}\nPUB main()\n  repeat\n" and one NUL byte at
	// the end, 33 bytes. pnut-ts read it as UTF-16LE, dropping the odd byte,
	// and wrote the single line U+537B U+6970 U+326E U+765F U+3634 U+0A7D
	// U+5550 ...; it stopped with "nul.spin2:1:error:Unrecognized character".
	got := []rune(source.Decode([]byte("{Spin2_v46}\nPUB main()\n  repeat\n\x00")))
	want := []rune{0x537B, 0x6970, 0x326E, 0x765F, 0x3634, 0x0A7D, 0x5550, 0x2042, 0x616D, 0x6E69, 0x2928, 0x200A, 0x7220, 0x7065, 0x6165, 0x0A74}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Decode = %U, want %U", got, want)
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
