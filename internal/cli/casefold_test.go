package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// caseSensitiveFiles returns testkit.Dir of files, and skips the test when
// the host's temporary folder ignores letter case: there, a name in another
// case finds its file whether the compiler ignores case or not.
func caseSensitiveFiles(t *testing.T, files testkit.Files) string {
	t.Helper()
	dir := testkit.Dir(t, files)
	if err := os.WriteFile(filepath.Join(dir, "case-probe"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "CASE-PROBE")); err == nil {
		t.Skipf("the temporary folder %s ignores letter case, so it cannot hold names that differ only in case", dir)
	}
	return dir
}

// A program's OBJ, #include and FILE names find their files in another case.
func TestFileNamesIgnoreCase(t *testing.T) {
	const data = "\xca\xfe\xf0\x0d"
	dir := caseSensitiveFiles(t, testkit.Files{
		"top.spin2": "#include \"MY_DEFS\"\n" +
			"OBJ\n  t : \"TV_Text\"\n" +
			"PUB main()\n  t.main()\n" +
			"DAT\n  orgh\n  byte X\n  file \"DATA.BIN\"\n",
		"tv_text.spin2": minimalSource,
		"my_defs.spin2": "CON\n  X = 7\n",
		"data.bin":      data,
	})
	r := testkit.Run(dir, "-m", "-l", "--", "top.spin2")
	if r.Code != 0 {
		t.Fatalf("exit %d\n%s", r.Code, output(r))
	}
	binaryHolds(t, filepath.Join(dir, "top.bin"), "\x07"+data)
	// A file found in another case is named as the program wrote it, as
	// pnut-ts names it on a file system that ignores case.
	for _, out := range []string{"top.map", "top.lst"} {
		text, err := os.ReadFile(filepath.Join(dir, out))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(text), "tv_text") {
			t.Errorf("%s names the object as the folder spells it:\n%s", out, text)
		}
		if out == "top.map" && !strings.Contains(string(text), "TV_Text.spin2") {
			t.Errorf("%s does not name the object TV_Text.spin2:\n%s", out, text)
		}
	}
}

// An error in a file found in another case names the file as the program
// wrote it.
func TestAFoldedFileIsNamedAsWritten(t *testing.T) {
	dir := caseSensitiveFiles(t, testkit.Files{
		"top.spin2":     "OBJ\n  t : \"TV_Text\"\nPUB main()\n  t.main()\n",
		"tv_text.spin2": "PUB main()\n  x := 1\n",
	})
	r := testkit.Run(dir, "--", "top.spin2")
	if r.Code != 1 || !strings.Contains(output(r), "TV_Text.spin2:2:error:") || strings.Contains(output(r), "tv_text") {
		t.Errorf("exit %d\n%s\nwant the error at TV_Text.spin2:2", r.Code, output(r))
	}
}

// A name two files answer to, neither of them spelt as it is, is an error
// that names both, for each kind of name a program gives.
func TestAmbiguousFileNamesAreErrors(t *testing.T) {
	for _, tc := range []struct {
		name, top, ext string
	}{
		{"OBJ", "OBJ\n  t : \"TV\"\nPUB main()\n  t.main()\n", ".spin2"},
		{"#include", "#include \"TV\"\nPUB main()\n", ".spin2"},
		{"FILE", "PUB main()\nDAT\n  orgh\n  file \"TV.bin\"\n", ".bin"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := caseSensitiveFiles(t, testkit.Files{
				"top.spin2":   tc.top,
				"Tv" + tc.ext: minimalSource,
				"tV" + tc.ext: minimalSource,
			})
			r := testkit.Run(dir, "--", "top.spin2")
			want := "File [TV" + tc.ext + "] is ambiguous: Tv" + tc.ext + " and tV" + tc.ext +
				" differ from it only in letter case"
			if r.Code != 1 || !strings.Contains(output(r), want) {
				t.Errorf("exit %d\n%s\nwant the message %q", r.Code, output(r), want)
			}
			if _, err := os.Stat(filepath.Join(dir, "top.bin")); err == nil {
				t.Error("top.bin was written")
			}
		})
	}
}
