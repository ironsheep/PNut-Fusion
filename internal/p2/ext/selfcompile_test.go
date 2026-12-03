package ext_test

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// runtimeSrc is the folder the self-compile test reads the runtime sources
// from. It is the folder of the committed sources unless a run names another,
// as a run does to see the test fail on a source that has been changed.
var runtimeSrc = flag.String("runtime-src", ".", "folder of the runtime sources the self-compile test compiles")

// runtimes are the four runtime images, which are the objects of the four
// sources of the same names.
var runtimes = []string{"clock_setter", "flash_loader", "Spin2_debugger", "Spin2_interpreter"}

// checkRuntime compiles the source of the runtime image name, in the folder
// dir, and returns an error unless the object file the compiler writes is
// the committed image, byte for byte.
func checkRuntime(dir, name string, src []byte) error {
	if err := os.WriteFile(filepath.Join(dir, name+".spin2"), src, 0o644); err != nil {
		return err
	}
	if r := testkit.Run(dir, "-q", "-O", name+".spin2"); r.Code != 0 {
		return fmt.Errorf("%s does not compile: exit %d: %s%s", name, r.Code, r.Stdout, r.Stderr)
	}
	got, err := os.ReadFile(filepath.Join(dir, name+".obj"))
	if err != nil {
		return err
	}
	want, err := os.ReadFile(name + ".obj")
	if err != nil {
		return err
	}
	if !bytes.Equal(got, want) {
		at := 0
		for at < len(got) && at < len(want) && got[at] == want[at] {
			at++
		}
		return fmt.Errorf("%s.spin2 compiles to %d bytes, which differ from the committed %s.obj of %d bytes, the first at byte %d",
			name, len(got), name, len(want), at)
	}
	return nil
}

// The compiler builds each of the four runtime images from its source. A new
// release of the runtime is adopted by compiling its sources with -O, and this
// test is what proves the images are theirs.
func TestRuntimeSourcesCompileToTheirImages(t *testing.T) {
	for _, name := range runtimes {
		t.Run(name, func(t *testing.T) {
			src, err := os.ReadFile(filepath.Join(*runtimeSrc, name+".spin2"))
			if err != nil {
				t.Fatal(err)
			}
			if err := checkRuntime(t.TempDir(), name, src); err != nil {
				t.Error(err)
			}
		})
	}
}

// A source that is changed by one character no longer compiles to the
// committed image, and the check says so.
func TestChangedRuntimeSourceIsNotItsImage(t *testing.T) {
	src, err := os.ReadFile("Spin2_debugger.spin2")
	if err != nil {
		t.Fatal(err)
	}
	const was, now = "add\tpa,#3\t", "add\tpa,#4\t"
	if !bytes.Contains(src, []byte(was)) {
		t.Fatalf("the debugger source has no %q to change", was)
	}
	changed := bytes.Replace(src, []byte(was), []byte(now), 1)
	err = checkRuntime(t.TempDir(), "Spin2_debugger", changed)
	if err == nil || !strings.Contains(err.Error(), "differ from the committed Spin2_debugger.obj") {
		t.Errorf("a changed source: %v, want a difference from the committed image", err)
	}
}
