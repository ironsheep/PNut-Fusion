package regress

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/regress/p1run"
)

// writeArea makes an area directory in a folder of t's: its manifest, a top
// for each case named by files, and the goldens, by slash path under the area.
func writeArea(t *testing.T, manifest string, files map[string]string) string {
	t.Helper()
	area := filepath.Join(t.TempDir(), "AREA-tests")
	write := func(rel, content string) {
		path := filepath.Join(area, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("MANIFEST", manifest)
	for rel, content := range files {
		write(rel, content)
	}
	return area
}

func mustLoad(t *testing.T, area string) *p1corpus.Manifest {
	t.Helper()
	m, err := p1corpus.Load(area)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// TestP1PlainRunExitMustMatchItsExitGolden holds a plain run that fails with
// a code other than 1 to its Exit golden, and a plain failure without one to
// exit 1.
func TestP1PlainRunExitMustMatchItsExitGolden(t *testing.T) {
	const manifest = "case alpha\n\tfile top.spin\n\trun top.spin quiet\n"
	files := map[string]string{
		"alpha/top.spin":        "PUB main\n",
		"alpha/top.errout.GOLD": "Too many files!\n",
		"alpha/top.exit.GOLD":   "254\n",
	}
	answer := func(exit int) map[string]cannedAnswer {
		return map[string]cannedAnswer{"alpha: -q top.spin": {result: Result{ExitCode: exit, Stdout: []byte("Too many files!\n")}}}
	}
	t.Run("the golden's code passes", func(t *testing.T) {
		area := writeArea(t, manifest, files)
		if problems := judgeCase(t, area, p1run.Focused, "alpha", p1Full, answer(p1run.ExitTooManyFiles)); len(problems) != 0 {
			t.Errorf("problems %q", problems)
		}
	})
	t.Run("another code fails", func(t *testing.T) {
		area := writeArea(t, manifest, files)
		requireProblem(t, judgeCase(t, area, p1run.Focused, "alpha", p1Full, answer(1)), "alpha/top.exit.GOLD: exit code differs")
	})
	t.Run("without an Exit golden only 1 passes", func(t *testing.T) {
		bare := map[string]string{"alpha/top.spin": "PUB main\n", "alpha/top.errout.GOLD": "Too many files!\n"}
		area := writeArea(t, manifest, bare)
		requireProblem(t, judgeCase(t, area, p1run.Focused, "alpha", p1Full, answer(p1run.ExitTooManyFiles)),
			"alpha/top.errout.GOLD: the compile must fail with exit 1")
		if problems := judgeCase(t, writeArea(t, manifest, bare), p1run.Focused, "alpha", p1Full, answer(1)); len(problems) != 0 {
			t.Errorf("exit 1 without an Exit golden: %q", problems)
		}
	})
}

// TestP1BigDefaultCompileIsJudgedOnItsBinaryOnly judges a default compile whose
// binary is 64 KiB or more on that binary alone: no eeprom compile is made.
func TestP1BigDefaultCompileIsJudgedOnItsBinaryOnly(t *testing.T) {
	big := make([]byte, 140028)
	binary.LittleEndian.PutUint16(big[8:], uint16(len(big)&0xFFFF))
	area := writeArea(t, "case big\n\tfile top.spin\n\trun top.spin quiet eeprom-size=262144\n", map[string]string{
		"big/top.spin":                 "PUB main\n",
		"big/top.M=262144.binary.GOLD": string(big),
	})
	runner := &cannedRunner{answers: map[string]cannedAnswer{
		"big: -q -M 262144 top.spin": {files: map[string]string{"top.binary": string(big)}},
	}}
	judged, _, _ := p1Legs(area, mustLoad(t, area), p1run.Focused, p1Full)
	for _, leg := range judged {
		if problems := leg.judge(t, runner, nil); len(problems) != 0 {
			t.Errorf("problems %q", problems)
		}
	}
	if len(runner.calls) != 1 {
		t.Errorf("compiled %q; the eeprom of a 64 KiB image is neither made nor judged", runner.calls)
	}
	// a smaller binary is held to its eeprom too: the runner has no answer for
	// the eeprom compile, so the leg fails.
	small := make([]byte, 64)
	binary.LittleEndian.PutUint16(small[8:], 64)
	binary.LittleEndian.PutUint16(small[10:], 80)
	area = writeArea(t, "case big\n\tfile top.spin\n\trun top.spin quiet eeprom-size=262144\n", map[string]string{
		"big/top.spin":                 "PUB main\n",
		"big/top.M=262144.binary.GOLD": string(small),
	})
	runner = &cannedRunner{answers: map[string]cannedAnswer{
		"big: -q -M 262144 top.spin": {files: map[string]string{"top.binary": string(small)}},
	}}
	judged, _, _ = p1Legs(area, mustLoad(t, area), p1run.Focused, p1Full)
	var problems []string
	for _, leg := range judged {
		problems = append(problems, leg.judge(t, runner, nil)...)
	}
	requireProblem(t, problems, "big/top.M=262144.binary.GOLD (derived eeprom)")
}
