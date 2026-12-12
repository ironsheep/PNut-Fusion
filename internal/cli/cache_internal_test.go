package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/cli/cmdline"
)

// A name is found when it is a file or folder of the folder it is given in, or
// is absolute, and the empty name is no file.
func TestExistsIn(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "here.spin"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		want bool
	}{
		{"here.spin", true},
		{filepath.Join(dir, "here.spin"), true},
		{"gone.spin", false},
		{"", false},
	} {
		if got := existsIn(dir, tc.name); got != tc.want {
			t.Errorf("existsIn(%q) = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// A run with no folder given works in the process's, and one with no clock
// stamps nothing.
func TestOpenSpinHostDefaults(t *testing.T) {
	want, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if got := workDirOf(Env{}); got != want {
		t.Errorf("workDirOf of no folder = %q, want %q", got, want)
	}
	if got := nowOf(Env{}); !got.IsZero() {
		t.Errorf("nowOf of no clock = %v, want the zero time", got)
	}
}

// A build that has no cache store has no line to say, unless its mode says why
// it did not use the cache.
func TestCacheLineWithNoStore(t *testing.T) {
	if got := cacheLine(nil, cacheMode{}); got != "" {
		t.Errorf("a build that reads the cache, with no store, says %q", got)
	}
	if got := cacheLine(nil, cacheMode{option: "-u", why: whyCompilesTwice}); !strings.Contains(got, "not used under [-u]") {
		t.Errorf("a build that does not use the cache says %q", got)
	}
}

// The reference build of --cache-verify is made from the arguments of the run
// with the cache's options taken out.
func TestReferenceArgs(t *testing.T) {
	for _, c := range []struct {
		name       string
		args, want []string
	}{
		{"strips every cache option, so the reference build uses no cache",
			[]string{"--cache-verify", "-C", "--cache-clear", "--cache-dir", "/tmp/x", "-m", "top.spin2"}, []string{"-m", "top.spin2"}},
		{"strips the --cache-dir=VALUE spelling too",
			[]string{"--cache-dir=/tmp/x", "--cache", "top.spin2"}, []string{"top.spin2"}},
		{"leaves the archive to the build that is verified",
			[]string{"--cache-verify", "--archive", "top.spin2"}, []string{"top.spin2"}},
		// A reference built under other options would differ for reasons that are
		// not the cache's fault.
		{"keeps everything that is not a cache option",
			[]string{"--cache-verify", "-d", "-O", "-I", "/libs", "-D", "SYM", "top.spin2"}, []string{"-d", "-O", "-I", "/libs", "-D", "SYM", "top.spin2"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := referenceArgs(c.args); !slices.Equal(got, c.want) {
				t.Errorf("%v, want %v", got, c.want)
			}
		})
	}
}

// The place of the first difference is read beside cmp, which numbers bytes from
// 1 and counts the end of the shorter file when it is the start of the other.
func TestFirstDifference(t *testing.T) {
	long, other := bytes.Repeat([]byte{7}, 64), bytes.Repeat([]byte{7}, 64)
	other[40] = 8
	for _, c := range []struct {
		name string
		a, b []byte
		want int
	}{
		{"is 1-based, like the cmp output a reader will compare it against", []byte{9, 2, 3}, []byte{1, 2, 3}, 1},
		{"finds a difference in the middle", []byte{1, 2, 9, 4}, []byte{1, 2, 3, 4}, 3},
		{"finds a difference in the last byte", []byte{1, 2, 9}, []byte{1, 2, 3}, 3},
		{"is the place past the end when one is the start of the other", []byte{1, 2}, []byte{1, 2, 3}, 3},
		{"handles equal-length buffers that differ, which is the case it exists for", long, other, 41},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := firstDifference(c.a, c.b); got != c.want {
				t.Errorf("%d, want %d", got, c.want)
			}
		})
	}
}

// verifySession is a session that has built "x" and holds a reference of it.
func verifySession(t *testing.T, bin, mapText []byte) (*session, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	dir := t.TempDir()
	var stdout, stderr bytes.Buffer
	s := &session{
		report:  &reporter{stdout: &stdout, stderr: &stderr},
		workDir: dir,
		outputs: outputFiles{binary: "x.bin", mapFile: "x.map"},
		opts:    cmdline.Options{Map: true},
	}
	if bin != nil {
		if err := os.WriteFile(filepath.Join(dir, "x.bin"), bin, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if mapText != nil {
		if err := os.WriteFile(filepath.Join(dir, "x.map"), mapText, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return s, &stdout, &stderr
}

func TestVerifyAgainstTheReference(t *testing.T) {
	ref := func(bin []byte, m string) *reference { return &reference{binary: bin, mapped: &m} }

	t.Run("passes on the same binary and a map that differs only in its Generated line", func(t *testing.T) {
		s, stdout, stderr := verifySession(t, []byte{1, 2, 3}, []byte("Generated: today\nbody\n"))
		if !s.verifyAgainst(ref([]byte{1, 2, 3}, "body\n")) {
			t.Errorf("refused: %s", stderr)
		}
		if got := stdout.String(); got != "pnut-fusion: Object cache verified: output matches an uncached build\r\n" {
			t.Errorf("stdout %q", got)
		}
	})

	// Each leg below is the negative control of the pass above: the verification
	// can fail, so its passing means something.
	failures := []struct {
		name     string
		bin      []byte
		mapText  []byte
		ref      *reference
		problems []string
	}{
		{"a binary of the same size that differs", []byte{1, 2, 9, 4}, []byte("body\n"), ref([]byte{1, 2, 3, 4}, "body\n"),
			[]string{"binary differs — same size (4 bytes), first difference at byte 3"}},
		{"a binary of another size", []byte{1, 2, 3}, []byte("body\n"), ref([]byte{1, 2, 3, 4}, "body\n"),
			[]string{"binary differs — cached 3 bytes, uncached 4 bytes"}},
		{"no binary", nil, []byte("body\n"), ref([]byte{1, 2, 3, 4}, "body\n"),
			[]string{"the cached build produced no binary, the uncached one produced 4 bytes"}},
		{"a map that differs", []byte{1}, []byte("other\n"), ref([]byte{1}, "body\n"),
			[]string{"map differs from the uncached build"}},
		{"no map", []byte{1}, nil, ref([]byte{1}, "body\n"),
			[]string{"the cached build produced no map, the uncached one did"}},
		{"a binary and a map that both differ", []byte{2}, []byte("other\n"), ref([]byte{1}, "body\n"),
			[]string{"binary differs — same size (1 bytes), first difference at byte 1", "map differs from the uncached build"}},
	}
	for _, c := range failures {
		t.Run("fails on "+c.name, func(t *testing.T) {
			s, stdout, stderr := verifySession(t, c.bin, c.mapText)
			if s.verifyAgainst(c.ref) {
				t.Fatal("passed")
			}
			if stdout.Len() != 0 {
				t.Errorf("stdout %q", stdout)
			}
			// The message is one write, so only its last line ends with CRLF.
			want := "pnut-fusion: ERROR- Object cache VERIFICATION FAILED — a cached build did not reproduce the uncached result:\n"
			for _, p := range c.problems {
				want += "  - " + p + "\n"
			}
			want = strings.TrimSuffix(want, "\n") +
				"\n  Rebuild with --cache-clear to recover, and please report this: a cache hit served content a fresh compile would not have produced.\r\n"
			if got := stderr.String(); got != want {
				t.Errorf("stderr\n%q\nwant\n%q", got, want)
			}
		})
	}
}
