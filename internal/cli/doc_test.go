package cli_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// expectedDoc is the expected document under testdata/docgen.
func expectedDoc(t *testing.T, rel string) string {
	t.Helper()
	data, err := os.ReadFile(testkit.Corpus(t, "docgen/"+rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// --doc writes <name>.txt beside the source, on both chips, after the
// compile's other outputs. It reads the lines the compile's preprocessor
// passed on, with the symbols the compile defined, its own and those of -D,
// and the values, structure sizes and language version it states are the
// compile's. Compiled as written, every line is the compile's.
func TestDocWritesTheDocument(t *testing.T) {
	for _, c := range []struct {
		name, folder, source, expected string
		args                           []string
	}{
		{"P2", "docgen/p2", "docgen_sensors.spin2", "p2/docgen_sensors.txt.expected", nil},
		{"P2 enumerations", "docgen/p2", "docgen_palette.spin2", "p2/docgen_palette.txt.expected", nil},
		{"P2 enumeration starts and version", "docgen/p2", "docgen_starts.spin2", "p2/docgen_starts.txt.expected", nil},
		{"P2 structure sizes", "docgen/p2", "docgen_packets.spin2", "p2/docgen_packets.txt.expected", nil},
		{"P2 constant values", "docgen/p2", "docgen_values.spin2", "p2/docgen_values.txt.expected", nil},
		{"P2 as written", "docgen/p2", "docgen_starts.spin2", "p2/docgen_starts.txt.expected", []string{"--no-preprocess"}},
		{"P1 enumerations", "docgen/p1", "docgen_modes.spin", "p1/docgen_modes.txt.expected", nil},
		{"P1 as written", "docgen/p1", "docgen_modes.spin", "p1/docgen_modes.txt.expected", []string{"--no-preprocess"}},
		{"P1 constant values", "docgen/p1", "docgen_values.spin", "p1/docgen_values.txt.expected", nil},
		{"P1 directive on line 1", "docgen/p1", "docgen_line_one_directive.spin", "p1/docgen_line_one_directive.txt.expected", nil},
		{"P1 block comments", "docgen/p1", "docgen_comments.spin", "p1/docgen_comments.txt.expected", nil},
		{"P2 block comments", "docgen/p2", "docgen_comments.spin2", "p2/docgen_comments.txt.expected", nil},
		{"P1 code after a comment closes", "docgen/p1", "docgen_after_close.spin", "p1/docgen_after_close.txt.expected", nil},
		{"P2 code after a comment closes", "docgen/p2", "docgen_after_close.spin2", "p2/docgen_after_close.txt.expected", nil},
		{"P2 with -D", "docgen/p2", "docgen_motor.spin2", "defined/docgen_motor.txt.expected", []string{"-D", "MOTOR_DEBUG"}},
		{"P2 built-in symbols", "docgen/defined", "docgen_target.spin2", "defined/docgen_target.txt.expected", nil},
		{"P2 built-in symbols, -U removes none", "docgen/defined", "docgen_target.spin2", "defined/docgen_target.txt.expected", []string{"-U", "__P2__"}},
		{"P1", "p1/PROGRAMS/lib", "FullDuplexSerial.spin", "p1/FullDuplexSerial.txt.expected", nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := testkit.StageFiles(t, c.folder, c.source)
			r := testkit.Run(dir, append(append([]string{"--doc"}, c.args...), c.source)...)
			if r.Code != 0 {
				t.Fatalf("exit %d\n%s", r.Code, output(r))
			}
			doc := strings.TrimSuffix(c.source, filepath.Ext(c.source)) + ".txt"
			if got := string(readFile(t, dir, doc)); got != expectedDoc(t, c.expected) {
				t.Errorf("%s is not the expected document", doc)
			}
			wrote := "pnut-fusion: Wrote " + doc + "\r\npnut-fusion: Done\r\n"
			if !strings.HasSuffix(r.Stdout, wrote) {
				t.Errorf("stdout does not end with %q:\n%s", wrote, r.Stdout)
			}
		})
	}
}

// OpenSpin's own symbols are defined for a P1 document, as for the P1
// compile.
func TestDocP1BuiltinSymbols(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"top.spin": "' The methods OpenSpin's symbols choose.\n#ifdef __SPIN__\nPUB shown\n#endif\n" +
		"#ifndef __TARGET__\nPUB hidden\n#endif\n"})
	if r := testkit.Run(dir, "-q", "--doc", "top.spin"); r.Code != 0 {
		t.Fatalf("exit %d\n%s", r.Code, output(r))
	}
	doc := string(readFile(t, dir, "top.txt"))
	if !strings.Contains(doc, "PUB shown") || strings.Contains(doc, "PUB hidden") ||
		!strings.Contains(doc, "(Active features: __SPIN__, __TARGET__)") {
		t.Errorf("the document does not follow __SPIN__ and __TARGET__:\n%s", doc)
	}
}

// A directive on a P1 source's first line is done, as on any other line, and
// the document follows the compile: the line is not active, and the branch it
// chooses is the one shown. The same line read as text, as OpenSpin reads a
// first line, is "#ifdef" opening a conditional that is never closed, which
// fails the compile and writes no document (ledger entry 29).
func TestDocP1DirectiveOnLineOne(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"top.spin":     "#ifndef HIDE\nCON ' modes {Spin2_Doc_CON}\n  SHOWN = 1\n#else\n  HIDDEN = 2\n#endif\nPUB go\n",
		"refused.spin": "#ifdef, FIRST_A, FIRST_B\nCON\n  SHOWN = 1\nPUB go\n",
	})
	if r := testkit.Run(dir, "-q", "--doc", "top.spin"); r.Code != 0 {
		t.Fatalf("exit %d\n%s", r.Code, output(r))
	}
	doc := string(readFile(t, dir, "top.txt"))
	if !strings.Contains(doc, "  SHOWN = 1\n") || strings.Contains(doc, "HIDDEN") || strings.Contains(doc, "ifndef") {
		t.Errorf("the document does not follow the directive on line 1:\n%s", doc)
	}
	r := testkit.Run(dir, "-q", "--doc", "refused.spin")
	if r.Code == 0 || !strings.Contains(r.Stderr, "Unterminated #if starting at line 1") {
		t.Errorf("exit %d\n%s", r.Code, output(r))
	}
	if _, err := os.Stat(filepath.Join(dir, "refused.txt")); err == nil {
		t.Error("a document was written for a compile that failed")
	}
}

// A P1 line that starts in column 1 with '#' and no directive's word starts an
// enumeration, as the P1 preprocessor passes it to the compiler. The values
// are those of OpenSpin 1.00.81's symbol dump (-v).
func TestDocP1EnumerationAtColumnOne(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"top.spin": "' An enumeration that starts in column 1.\n" +
		"CON ' modes {Spin2_Doc_CON}\n#0, IDLE, BUSY\n#5, LATE\nPUB main\n"})
	if r := testkit.Run(dir, "-q", "--doc", "top.spin"); r.Code != 0 {
		t.Fatalf("exit %d\n%s", r.Code, output(r))
	}
	doc := string(readFile(t, dir, "top.txt"))
	if !strings.Contains(doc, "\n  IDLE = 0\n  BUSY = 1\n  LATE = 5\n") {
		t.Errorf("the document does not list the enumeration with OpenSpin's values:\n%s", doc)
	}
}

// Without --doc no document is written, and a failed build leaves a .txt file
// beside the source alone: it is not the build's.
func TestNoDocWithoutTheOption(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"good.spin2": "PUB main()\n",
		"bad.spin2":  "PUB main()\n  undefined_name := 1\n",
		"notes.spin": "PUB main\n",
		"bad.txt":    "my notes\n",
	})
	if r := testkit.Run(dir, "-q", "good.spin2"); r.Code != 0 {
		t.Fatalf("exit %d\n%s", r.Code, output(r))
	}
	if r := testkit.Run(dir, "-q", "notes.spin"); r.Code != 0 {
		t.Fatalf("exit %d\n%s", r.Code, output(r))
	}
	for _, name := range []string{"good.txt", "notes.txt"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			t.Errorf("%s was written without --doc", name)
		}
	}
	if r := testkit.Run(dir, "-q", "bad.spin2"); r.Code == 0 {
		t.Fatal("the build of bad.spin2 succeeded")
	}
	if got := string(readFile(t, dir, "bad.txt")); got != "my notes\n" {
		t.Errorf("bad.txt holds %q after a failed build without --doc", got)
	}
}

// A source that cannot be read fails with the compile's error, and leaves no
// document, not even one an earlier build wrote.
func TestDocUnreadableSource(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no read permission to take away")
	}
	if os.Geteuid() == 0 {
		t.Skip("running as root: a file with no read permission can still be read")
	}
	for _, source := range []string{"locked.spin2", "locked.spin"} {
		t.Run(source, func(t *testing.T) {
			dir := testkit.Dir(t, testkit.Files{source: "PUB main()\n", "locked.txt": "an earlier document\n"})
			path := filepath.Join(dir, source)
			if err := os.Chmod(path, 0); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(path, 0o644) })
			plain := testkit.Run(dir, "-q", source)
			r := testkit.Run(dir, "-q", "--doc", source)
			if r.Code != 1 || plain.Code != 1 {
				t.Fatalf("exit %d with --doc, %d without\n%s", r.Code, plain.Code, output(r))
			}
			if r.Stderr != plain.Stderr || r.Stderr == "" {
				t.Errorf("stderr with --doc:\n%s\nwithout:\n%s", r.Stderr, plain.Stderr)
			}
			if _, err := os.Stat(filepath.Join(dir, "locked.txt")); err == nil {
				t.Error("a document is left beside the source")
			}
		})
	}
}
