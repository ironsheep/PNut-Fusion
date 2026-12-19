package langcov

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
)

// writeP1Errors writes the files of a P1 text package, by their names, under a
// root of its own, and returns the root.
func writeP1Errors(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "internal", "p1", "errtext")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, src := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("package errtext\n"+src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// The texts are those of the constants and the functions of the type Error, in
// every file but a test's, each without its number and once.
func TestReadErrorTexts(t *testing.T) {
	root := writeP1Errors(t, map[string]string{
		"a.go": `
type Error string
func (e Error) Error() string { return string(e) }
const limit = 3
const (
	Colon       Error = "Expected \":\""
	Colon2      Error = "Expected \":\" (m012)"
	Joined, Raw Error = "Expected " + "this", ` + "`Expected \"that\"`" + `
)
func Missing(name string, found bool) Error {
	if found {
		return Colon
	}
	if name == "" {
		return "No file"
	}
	return Error("File [" + name + "] not found (m630)")
}
func Place(n int) string { return "no error" }
`,
		"b.go":      "const Other Error = \"Other\"\n",
		"a_test.go": "const OfTheTest Error = \"Of the test\"\n",
	})
	e, err := ReadErrorTexts(root, langform.P1)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{`Expected ":"`, `Expected "that"`, "Expected this", "File […] not found", "No file", "Other"}
	var got []string
	for _, k := range e.Keys() {
		if k.Chip != langform.P1 || k.Kind != langform.Diagnostic || k.Name != "error" {
			t.Errorf("%v is no error of P1", k)
		}
		if parsed, err := langform.Parse(k.String()); err != nil || parsed != k {
			t.Errorf("%v is read back as %v, %v", k, parsed, err)
		}
		got = append(got, k.Form)
	}
	if !slices.Equal(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// A source the reader does not know the form of, or with nothing to read, is an
// error: the list would lack a text unseen.
func TestReadErrorTextsRefuses(t *testing.T) {
	for _, tc := range []struct{ name, src, want string }{
		{"a constant of another constant", "const A Error = \"a\"\nconst B Error = A\n", "a.go:3:17: this error has no text"},
		{"a text made by a call", "func A() Error { return Error(text()) }\n", "no text"},
		{"a text of holes alone", "func A(a, b string) Error { return Error(a + b) }\n", "no text"},
		{"a file that is no Go", "const A Error = \n", "a.go"},
		{"no error", "const a = \"a\"\n", "holds no text"},
	} {
		if _, err := ReadErrorTexts(writeP1Errors(t, map[string]string{"a.go": tc.src}), langform.P1); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error %v, want one with %q", tc.name, err, tc.want)
		}
	}
	if _, err := ReadErrorTexts(t.TempDir(), langform.P2); err == nil {
		t.Error("a root with no such package is read")
	}
}

// A printed error is the text it equals, or the one it is with what the compiler
// filled in; a text that only starts another, or is only part of it, is not it.
func TestErrorTextKey(t *testing.T) {
	e, err := ReadErrorTexts(writeP1Errors(t, map[string]string{"a.go": `
const (
	Integer   Error = "Expected integer constant"
	IntStruct Error = "Expected integer constant or structure"
	Dot       Error = "Expected a.b"
	Big       Error = "Object exceeds 128k"
)
func Exceeds(n string) Error { return Error("Object exceeds " + n) }
func File(n string) Error { return Error("File [" + n + "] not found") }
func Preload(n string) Error { return Error("File [" + n + "] not found (preload)") }
func Any(n string) Error { return Error("File " + n + " not found") }
`}), langform.P1)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ printed, want string }{
		{"Expected integer constant", "Expected integer constant"},
		{"Expected integer constant (m290)", "Expected integer constant"},
		{"Expected integer constant or structure", "Expected integer constant or structure"},
		{"Expected integer constant or", ""},
		{"An Expected integer constant", ""},
		{"Expected aXb", ""},
		{"Object exceeds 128k", "Object exceeds 128k"},
		{"Object exceeds 99", "Object exceeds …"},
		{"Object exceeds ", ""},
		{"Object exceeds …", "Object exceeds …"},
		{"File [a.bin] not found (preload)", "File […] not found (preload)"},
		{"File [a.bin] not found", ""}, // as File's and as Any's
		{"File a.bin not found", "File … not found"},
		{"File [] not found (preload)", ""},
		{"The Object exceeds 99", ""},
		{"", ""},
	} {
		k, ok := e.Key(tc.printed)
		if ok != (tc.want != "") || k.Form != tc.want {
			t.Errorf("%q is %q, %v, want %q", tc.printed, k.Form, ok, tc.want)
		}
	}
}

// The compilers' own packages are read, and each text is the key of itself.
func TestErrorTextsOfTheCompilers(t *testing.T) {
	for chip, some := range map[langform.Chip][]string{
		langform.P1: {"Undefined symbol", "Object exceeds … bytes (before distilling)", "Invalid object file ….OBJ"},
		langform.P2: {`Expected "}"`, "Floating-point constant must be positive", `"…" requires {Spin2_v…} or later`, "DAT file not found […] (preload)"},
	} {
		e, err := ReadErrorTexts(filepath.Join("..", "..", ".."), chip)
		if err != nil {
			t.Fatal(err)
		}
		keys := e.Keys()
		for _, text := range some {
			if !slices.Contains(keys, e.key(text)) {
				t.Errorf("%v lacks %q", chip, text)
			}
		}
		for _, k := range keys {
			if got, ok := e.Key(strings.ReplaceAll(k.Form, hole, "7")); !ok || got != k {
				t.Errorf("%v: %q is %v, %v", chip, k.Form, got, ok)
			}
		}
	}
}
