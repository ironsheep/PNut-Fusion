package regress

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// Expected values below were worked out from the JavaScript semantics of
// the expressions named in each test (String.split with the given regex).

func TestSplitReportLines(t *testing.T) {
	// "a  \r\n\n  b\nc".split(/\s*\r?\n/) -> ["a", "  b", "c"]
	got := splitReportLines("a  \r\n\n  b\nc")
	want := []string{"a", "  b", "c"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	// trailing newline leaves an empty last piece
	if got := splitReportLines("x\n"); !reflect.DeepEqual(got, []string{"x", ""}) {
		t.Errorf("got %q", got)
	}
}

func TestSplitGoldErrorLines(t *testing.T) {
	// a bare \n never splits
	if got := splitGoldErrorLines("a\nb"); !reflect.DeepEqual(got, []string{"a\nb"}) {
		t.Errorf("bare LF: got %q", got)
	}
	// "a \r\n\r\nb\rc".split(/\s*\r\n|\s*\r/) -> ["a", "b", "c"]
	if got := splitGoldErrorLines("a \r\n\r\nb\rc"); !reflect.DeepEqual(got, []string{"a", "b", "c"}) {
		t.Errorf("got %q", got)
	}
	// "a\r\n\rb": the \r\n alternative ends the match, the lone \r then
	// splits again -> ["a", "", "b"]
	if got := splitGoldErrorLines("a\r\n\rb"); !reflect.DeepEqual(got, []string{"a", "", "b"}) {
		t.Errorf("got %q", got)
	}
}

func TestJSTrim(t *testing.T) {
	if got := jsTrim("\uFEFF\u00A0 x \u3000"); got != "x" {
		t.Errorf("got %q", got)
	}
	// U+0085 (NEL) is not JS whitespace
	if got := jsTrim("\u0085x"); got != "\u0085x" {
		t.Errorf("got %q", got)
	}
}

func TestNormalizeErrorLine(t *testing.T) {
	cases := map[string]string{
		"/tmp/x/foo.spin2:12:error:Bad thing (m123)":  "foo.spin2:12:error:Bad thing",
		`C:\a\b\foo.spin2:3:warning:careful  (m45)  `: "foo.spin2:3:warning:careful",
		"  plain text  ": "plain text",
	}
	for in, want := range cases {
		if got := normalizeErrorLine(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

func write(t *testing.T, dir, name, content string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestCompareListing(t *testing.T) {
	dir := t.TempDir()
	gold := write(t, dir, "a.lst.GOLD", "one\r\n\r\n  two  \r\nDEBUG data: 12\r\n")
	same := write(t, dir, "a.lst", "one\ntwo\nDEBUG data: 99\n\n")
	if err := CompareListing(same, gold, nil); err != nil {
		t.Errorf("expected match: %v", err)
	}
	diff := write(t, dir, "b.lst", "one\nthree\n")
	if err := CompareListing(diff, gold, nil); err == nil {
		t.Error("expected mismatch")
	}
	// an explicit list replaces the defaults, so DEBUG data now counts
	if err := CompareListing(same, gold, []string{"zzz"}); err == nil {
		t.Error("expected mismatch with explicit exclusions")
	}
}

func TestCompareException(t *testing.T) {
	dir := t.TempDir()
	gold := write(t, dir, "e.errout.GOLD", "C:\\w\\e.spin2:4:error:Expected a constant\r\n\r\n")
	ok := write(t, dir, "e.errout", "/tmp/s/e.spin2:4:error:Expected a constant (m100)\n")
	if err := CompareException(ok, gold); err != nil {
		t.Errorf("expected match: %v", err)
	}
	bad := write(t, dir, "f.errout", "/tmp/s/e.spin2:5:error:Expected a constant\n")
	if err := CompareException(bad, gold); err == nil {
		t.Error("expected mismatch")
	}
	// rejection-only gold: any :error: line satisfies it
	reject := write(t, dir, "r.errout.GOLD", "serial_error\r\n")
	if err := CompareException(bad, reject); err != nil {
		t.Errorf("rejection-only gold: %v", err)
	}
	clean := write(t, dir, "c.errout", "all good\n")
	if err := CompareException(clean, reject); err == nil {
		t.Error("rejection-only gold must fail when no error was reported")
	}
}

func TestCompareBinary(t *testing.T) {
	dir := t.TempDir()
	gold := write(t, dir, "x.bin.GOLD", "\x01\x02\x03")
	if err := CompareBinary(write(t, dir, "x.bin", "\x01\x02\x03"), gold); err != nil {
		t.Error(err)
	}
	if err := CompareBinary(write(t, dir, "y.bin", "\x01\x02"), gold); err == nil {
		t.Error("expected mismatch on length")
	}
}
