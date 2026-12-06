package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// wroteLines returns the lines of text that announce a written file.
func wroteLines(text string) []string {
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		if strings.Contains(line, "Wrote ") {
			lines = append(lines, strings.TrimRight(line, "\r"))
		}
	}
	return lines
}

// A build that fails after its outputs are composed deletes them, so it must
// not say that it wrote them. The hub RAM check runs once the object, the
// listing and the map are complete; pnut-ts 1.55.13 announces all three with a
// "Wrote" line and then removes them. pnut-fusion prints only the diagnostic:
// its stderr and exit code are those of pnut-ts, its stdout carries no "Wrote"
// line, and nothing is left on disk. The control is the same options on a
// program that builds, which does announce every file it writes.
func TestAFailedBuildReportsNoFileAsWritten(t *testing.T) {
	flags := []string{"-l", "-O", "-m"}

	t.Run("a late failure", func(t *testing.T) {
		dir := testkit.StageFiles(t, "p2/EXCEPT-tests", "gen_err_f_hub_ram.spin2")
		r := testkit.Run(dir, append(flags, "gen_err_f_hub_ram.spin2")...)
		if r.Code != 1 {
			t.Errorf("exit code %d, want 1", r.Code)
		}
		const wantStderr = "gen_err_f_hub_ram.spin2:6:error:Program requirement exceeds 512KB hub RAM by 7320 bytes\r\n"
		if r.Stderr != wantStderr {
			t.Errorf("stderr\n got: %q\nwant: %q", r.Stderr, wantStderr)
		}
		if lines := wroteLines(r.Stdout); len(lines) != 0 {
			t.Errorf("a failed build announced %q", lines)
		}
		if got := existing(dir, "gen_err_f_hub_ram.obj", "gen_err_f_hub_ram.lst", "gen_err_f_hub_ram.map", "gen_err_f_hub_ram.bin"); len(got) != 0 {
			t.Errorf("the failed build left %q", got)
		}
	})

	t.Run("control: a build that succeeds", func(t *testing.T) {
		dir := testkit.Dir(t, testkit.Files{"ok.spin2": goodSource})
		r := testkit.Run(dir, append(flags, "ok.spin2")...)
		if r.Code != 0 {
			t.Fatalf("exit code %d, want 0\n%s", r.Code, output(r))
		}
		lines := wroteLines(r.Stdout)
		for _, name := range []string{"ok.obj", "ok.lst", "ok.map", "ok.bin"} {
			found := false
			for _, line := range lines {
				found = found || strings.HasPrefix(line, "pnut-fusion: Wrote "+name)
			}
			if !found {
				t.Errorf("no \"Wrote %s\" line in %q", name, lines)
			}
		}
		if got := existing(dir, "ok.obj", "ok.lst", "ok.map", "ok.bin"); len(got) != 4 {
			t.Errorf("the build wrote only %q", got)
		}
	})
}

// An output name that is a folder cannot be written. The diagnostic is the
// first line pnut-ts prints, and the clean-up that follows leaves the folder
// alone: pnut-ts 1.55.13 tries to unlink it and ends with a Node stack trace.
func TestAnOutputThatIsAFolderIsReportedOnceAndLeftAlone(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"r.spin2": goodSource})
	if err := os.Mkdir(filepath.Join(dir, "r.bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	r := testkit.Run(dir, "-q", "r.spin2")
	if r.Code != 1 {
		t.Errorf("exit code %d, want 1", r.Code)
	}
	const want = "r.spin2:3:error:EISDIR: illegal operation on a directory, open 'r.bin'\r\n"
	if r.Stderr != want {
		t.Errorf("stderr\n got: %q\nwant: %q", r.Stderr, want)
	}
	if info, err := os.Stat(filepath.Join(dir, "r.bin")); err != nil || !info.IsDir() {
		t.Errorf("r.bin is no longer a folder: %v", err)
	}
}
