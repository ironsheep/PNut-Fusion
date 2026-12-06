package cli_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// A report or intermediate file that cannot be written is reported in the
// wording and at the place pnut-ts reports it. Each case makes a folder of the
// file's name, so the write fails with EISDIR, and compiles spin_test10, which
// declares one object, spin_test10_child.
//
// The expected texts are what pnut-ts v1.55.13 wrote to stderr for the same
// folders, with the program name its own: the top file's report fails while the
// source is preprocessed and is an "ERROR-" line; the resolver report and an
// object's reports fail during the compile and are reported at a line, the
// resolver's at line 1 and an object's at the end of the file that declares it
// (the file has 6 lines and a last empty one).
func TestReportWriteFailures(t *testing.T) {
	const eisdir = "EISDIR: illegal operation on a directory, open '"
	for _, tc := range []struct {
		name    string
		blocked string
		args    []string
		want    string
	}{
		{"preprocessor report of the source", "spin_test10.pre", []string{"--regression", "preproc"},
			"pnut-fusion: ERROR- " + eisdir + "spin_test10.pre'\r\n"},
		{"preprocessor report of an object", "spin_test10_child.pre", []string{"--regression", "preproc"},
			"spin_test10.spin2:7:error:" + eisdir + "spin_test10_child.pre'\r\n"},
		{"resolver report", "spin_test10.resolv", []string{"--regression", "resolver"},
			"spin_test10.spin2:1:error:" + eisdir + "spin_test10.resolv'\r\n"},
		{"preprocessed source of the source", "spin_test10__pre.spin2", []string{"-i"},
			"pnut-fusion: ERROR- " + eisdir + "spin_test10__pre.spin2'\r\n"},
		{"preprocessed source of an object", "spin_test10_child__pre.spin2", []string{"-i"},
			"spin_test10.spin2:7:error:" + eisdir + "spin_test10_child__pre.spin2'\r\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := testkit.StageFiles(t, "p2/OBJ-tests", "spin_test10.spin2", "spin_test10_child.spin2")
			if err := os.Mkdir(filepath.Join(dir, tc.blocked), 0o755); err != nil {
				t.Fatal(err)
			}
			r := testkit.Run(dir, append([]string{"spin_test10.spin2", "-q"}, tc.args...)...)
			if r.Code != 1 || r.Stderr != tc.want {
				t.Errorf("exit %d, stderr %q, want exit 1, stderr %q", r.Code, r.Stderr, tc.want)
			}
		})
	}
}

// The report of an included file that cannot be written ends the preprocessing
// of the source, so it is an "ERROR-" line like the source's own, and names the
// file as the #include reached it (as pnut-ts v1.55.13 does).
func TestReportWriteFailureInAnIncludeFolder(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"top.spin2":        "#include \"sub/inc.spin2\"\nPUB go()\n  return\n",
		"sub/inc.spin2":    "CON\n  X = 1\n",
		"sub/inc.pre/keep": "",
	})
	r := testkit.Run(dir, "top.spin2", "-q", "--regression", "preproc")
	want := "pnut-fusion: ERROR- EISDIR: illegal operation on a directory, open 'sub/inc.pre'\r\n"
	if r.Code != 1 || r.Stderr != want {
		t.Errorf("exit %d, stderr %q, want exit 1, stderr %q", r.Code, r.Stderr, want)
	}
}
