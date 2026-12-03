package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// A child object that fails to preprocess has said why, once, in its own
// file, and the run ends with no more. Measured on pnut-ts 1.55.12: the
// diagnostic is the only line after the echo.
func TestChildThatFailsToPreprocessIsReportedOnce(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"top.spin2":   "OBJ\n  c : \"child\"\nPUB main()\n  c.go()\n",
		"child.spin2": "PUB go()\n  return\n#error the child is broken\n",
	})
	r := testkit.Run(dir, "top.spin2")
	if r.Code != 1 || r.Stderr != "child.spin2:3:error:the child is broken\r\n" {
		t.Errorf("exit %d, stderr %q", r.Code, r.Stderr)
	}
	if strings.Contains(r.Stdout, "Done") || strings.Contains(r.Stdout, "Aborted") {
		t.Errorf("stdout %q has a summary", r.Stdout)
	}
}

// A child object's preprocessor reports are written beside the top's, as
// pnut-ts writes them: -i gives each object's __pre.spin2 and --regression
// preproc each object's .pre. Measured on pnut-ts 1.55.12, whose files for
// this tree are identical to these.
func TestChildPreprocessorReports(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"top.spin2": "OBJ\n  c : \"kid\"\nPUB go()\n  c.go()\n",
		"kid.spin2": "#define K 3\nPUB go() : r\n  r := K\n",
	})
	if r := testkit.Run(dir, "-q", "-i", "--regression", "preproc", "--", "top.spin2"); r.Code != 0 {
		t.Fatalf("exit %d, stderr %q", r.Code, r.Stderr)
	}
	want := map[string]string{
		"kid__pre.spin2": "' #define K 3\nPUB go() : r\n'   r := K\n  r := 3\n\n",
		"kid.pre": "[000] 1: ' #define K 3\n[001] 2: PUB go() : r\n" +
			"[002] 3: '   r := K\n[003] 3:   r := 3\n[004] 4: \n",
	}
	for name, body := range want {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Errorf("%s not written: %v", name, err)
			continue
		}
		if !strings.Contains(string(data), body) {
			t.Errorf("%s:\n%s\nwant it to hold:\n%s", name, data, body)
		}
	}
	for _, name := range []string{"top__pre.spin2", "top.pre"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("%s not written: %v", name, err)
		}
	}
}

// An object is searched for in the folder of the source, then the library
// folder, then the include folders: the first file of the name wins.
func TestObjectSearchOrder(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"top.spin2":     "OBJ\n  c : \"c\"\n  d : \"d\"\nPUB main()\n  c.go()\n  d.go()\n",
		"c.spin2":       "PUB go()\n  return\n",
		"lib/c.spin2":   "PUB wrong()\n  return\n",
		"lib/d.spin2":   "PUB go()\n  return\n",
		"inc/d.spin2":   "PUB wrong()\n  return\n",
		"inc/zzz.spin2": "PUB go()\n  return\n",
	})
	if r := testkit.Run(dir, "-q", "-I", "inc", "--", "top.spin2"); r.Code != 0 {
		t.Errorf("exit %d, stderr %q", r.Code, r.Stderr)
	}
}
