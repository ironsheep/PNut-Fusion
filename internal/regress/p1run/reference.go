package p1run

import (
	"fmt"
	"os"
	"regexp"
)

// The program a compiler is given to prove its level (CheckLevel), and the
// file it is staged as. It is compiled without quiet, so the compiler prints
// its banner.
const (
	LevelTop     = "reference.spin"
	LevelProgram = "PUB main\n"
)

// stampLine is the P1 corpus's REFERENCE: one line, "openspin
// <major>.<minor>.<patch>", the OpenSpin release whose output the P1 goldens
// are.
var stampLine = regexp.MustCompile(`^openspin (\d+\.\d+\.\d+)\r?\n?$`)

// ReadReference returns the level the P1 stamp at path names, such as
// "1.00.81".
func ReadReference(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	m := stampLine.FindSubmatch(data)
	if m == nil {
		return "", fmt.Errorf("%s: want one line %q, got %q", path, "openspin <major>.<minor>.<patch>", data)
	}
	return string(m[1]), nil
}

// CheckLevel requires what a compiler gave for compiling LevelProgram, its
// exit code, stdout and stderr, to be a compile that succeeds with a banner
// reporting level.
func CheckLevel(level string, exit int, stdout, stderr []byte) error {
	if exit != 0 {
		return fmt.Errorf("the level check's compile exited %d\n--- stdout ---\n%s--- stderr ---\n%s", exit, stdout, stderr)
	}
	version, ok := BannerVersion(stdout)
	if !ok {
		return fmt.Errorf("the level check's compile printed no banner version: %q", stdout)
	}
	if version != level {
		return fmt.Errorf("the banner reports version %s; the corpus REFERENCE needs %s", version, level)
	}
	return nil
}
