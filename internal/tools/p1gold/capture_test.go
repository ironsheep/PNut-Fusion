package main

import (
	"bytes"
	"encoding/binary"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/regress/p1run"
)

const banner = "Propeller Spin/PASM Compiler 'OpenSpin' (c)2012-2018 Parallax Inc. DBA Parallax Semiconductor.\n" +
	"Version 1.00.81 Compiled on Dec  7 2026 09:15:42\n"

// image is a 64-byte program image whose header says vbase 64, dbase 80.
func image() []byte {
	p := make([]byte, 64)
	binary.LittleEndian.PutUint16(p[8:], 64)
	binary.LittleEndian.PutUint16(p[10:], 80)
	p[20] = 0x5A
	return p
}

// eepromOf is the eeprom image OpenSpin writes for image().
func eepromOf(t testing.TB) []byte {
	t.Helper()
	e, err := p1run.DeriveEeprom(image(), p1run.DefaultEepromSize)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// fakeRunner answers command lines as a compiler would, by the command line
// in the working folder's own terms, and records each call.
type fakeRunner struct {
	mu      sync.Mutex
	calls   []string
	answers map[string]func(dir string) result
}

func (f *fakeRunner) run(dir string, args []string) result {
	key := strings.Join(args, " ")
	f.mu.Lock()
	f.calls = append(f.calls, key)
	f.mu.Unlock()
	if key == p1run.LevelTop {
		return result{stdout: []byte(banner + "Compiling...\nreference.spin\nDone.\nProgram size is 8 bytes\n")}
	}
	answer, ok := f.answers[key]
	if !ok {
		return result{exit: -1, stderr: []byte("fake runner: no answer for " + key)}
	}
	return answer(dir)
}

// answer is a compile that writes the file name with content, and returns res.
func answer(name string, content []byte, res result) func(string) result {
	return func(dir string) result {
		if name != "" {
			if err := os.WriteFile(filepath.Join(dir, name), content, 0o644); err != nil {
				return result{exit: -1, stderr: []byte(err.Error())}
			}
		}
		return res
	}
}

// fixtureLedger is the defect ledger of the fixture corpus: entry 3, which
// names a case, is the one the fixture manifests mark runs with.
const fixtureLedger = "| # | Defect | Class | `-u`-only | Legs with no golden |\n" +
	"|---|---|---|---|---|\n" +
	"| 3 | a defect of the fixture | UB | | `UNUSED/alpha` |\n"

// corpus writes a corpus under a new folder: its REFERENCE, its defect ledger,
// and the manifest and files of the area directory areaName. files are by
// slash path under the area directory.
func corpus(t *testing.T, areaName, manifest string, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	write := func(rel, content string) {
		path := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("REFERENCE", "openspin 1.00.81\n")
	write(p1corpus.LedgerName, fixtureLedger)
	write(areaName+"/MANIFEST", manifest)
	for rel, content := range files {
		write(areaName+"/"+rel, content)
	}
	return root
}

// treeOf returns every file under dir by slash path with its content.
func treeOf(t *testing.T, dir string) map[string]string {
	t.Helper()
	tree := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		tree[filepath.ToSlash(rel)] = string(data)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return tree
}

func keys(m map[string]string) []string {
	var k []string
	for name := range m {
		k = append(k, name)
	}
	slices.Sort(k)
	return k
}

const focusedManifest = `case alpha
	file top.spin
	run top.spin quiet
	run top.spin quiet unused
	run top.spin unused listing
	run no-golden=3 top.spin quiet symbols
`

var focusedFiles = map[string]string{"alpha/top.spin": "PUB main\n"}

// focusedAnswers answers the runs of focusedManifest as a compiler would: the
// default compile succeeds and its eeprom compile agrees with the rule, the
// unused compile fails, and the listing run prints a banner, a block and a
// warning on stderr.
func focusedAnswers(t *testing.T) map[string]func(string) result {
	return map[string]func(string) result{
		"-q top.spin":    answer("top.binary", image(), result{}),
		"-q -e top.spin": answer("top.eeprom", eepromOf(t), result{}),
		"-q -u top.spin": answer("", nil, result{exit: 1, stdout: []byte("top.spin(1:1) : error : x\n")}),
		"-u -v top.spin": answer("top.binary", image(), result{
			stdout: []byte(banner + "Compiling...\ntop.spin\nDone.\nUnused Method Elimination:\nNothing removed.\n--------------------------\nProgram size is 64 bytes\n"),
			stderr: []byte("top.spin:1: warning: w\n"),
		}),
	}
}

// loadArea reads the one area directory of the fixture corpus root.
func loadArea(t *testing.T, root string) area {
	t.Helper()
	areas, err := loadAreas(config{corpus: root, areas: []string{"UNUSED-tests"}})
	if err != nil {
		t.Fatal(err)
	}
	return *areas[0]
}

func newCapturer(r runner, t *testing.T) *capturer {
	return &capturer{runner: r, work: t.TempDir()}
}

func TestCaptureCaseWritesTheGoldens(t *testing.T) {
	root := corpus(t, "UNUSED-tests", focusedManifest, focusedFiles)
	out := filepath.Join(t.TempDir(), "alpha")
	r := &fakeRunner{answers: focusedAnswers(t)}
	a := loadArea(t, root)
	got, err := newCapturer(r, t).captureCase(a, a.m.Cases[0], out)
	if err != nil {
		t.Fatal(err)
	}
	if got.runs != 4 || got.noGolden != 1 {
		t.Errorf("runs %d, no-golden %d; want 4 and 1", got.runs, got.noGolden)
	}
	want := map[string]string{
		"top.binary.GOLD":          string(image()),
		"top.u.errout.GOLD":        "top.spin(1:1) : error : x\n",
		"top.loud.u.v.binary.GOLD": string(image()),
		"top.loud.u.v.exit.GOLD":   "0\n",
		"top.loud.u.v.stderr.GOLD": "top.spin:1: warning: w\n",
		"top.loud.u.v.stdout.GOLD": "Compiling...\ntop.spin\nDone.\nUnused Method Elimination:\nNothing removed.\n--------------------------\nProgram size is 64 bytes\n",
	}
	tree := treeOf(t, out)
	if !slices.Equal(keys(tree), keys(want)) {
		t.Fatalf("goldens %v, want %v", keys(tree), keys(want))
	}
	for name, content := range want {
		if tree[name] != content {
			t.Errorf("%s = %q, want %q", name, tree[name], content)
		}
	}
	for _, call := range r.calls {
		if strings.Contains(call, "-s") {
			t.Errorf("the no-golden leg was run: %s", call)
		}
	}
	// the default compile is compiled once more, for its eeprom.
	if n := strings.Count(strings.Join(r.calls, "\n"), "-q -e top.spin"); n != 1 {
		t.Errorf("eeprom compiled %d times, want 1; calls %v", n, r.calls)
	}
}

func TestCaptureNeverOverwritesAGolden(t *testing.T) {
	root := corpus(t, "UNUSED-tests", focusedManifest, focusedFiles)
	a := loadArea(t, root)
	out := filepath.Join(t.TempDir(), "alpha")
	r := &fakeRunner{answers: focusedAnswers(t)}
	if _, err := newCapturer(r, t).captureCase(a, a.m.Cases[0], out); err != nil {
		t.Fatal(err)
	}
	before := treeOf(t, out)

	t.Run("a second capture over the first", func(t *testing.T) {
		r := &fakeRunner{answers: focusedAnswers(t)}
		_, err := newCapturer(r, t).captureCase(a, a.m.Cases[0], out)
		if err == nil || !strings.Contains(err.Error(), "never overwritten") {
			t.Fatalf("got %v, want a refusal", err)
		}
		if len(r.calls) != 0 {
			t.Errorf("OpenSpin ran before the refusal: %v", r.calls)
		}
		if after := treeOf(t, out); !slices.Equal(keys(after), keys(before)) {
			t.Errorf("files changed: %v -> %v", keys(before), keys(after))
		}
		for name, content := range before {
			if treeOf(t, out)[name] != content {
				t.Errorf("%s was overwritten", name)
			}
		}
	})
	t.Run("one golden of the case exists", func(t *testing.T) {
		out := filepath.Join(t.TempDir(), "alpha")
		if err := os.MkdirAll(out, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(out, "top.u.errout.GOLD"), []byte("keep"), 0o644); err != nil {
			t.Fatal(err)
		}
		r := &fakeRunner{answers: focusedAnswers(t)}
		if _, err := newCapturer(r, t).captureCase(a, a.m.Cases[0], out); err == nil {
			t.Fatal("captured over an existing golden")
		}
		if tree := treeOf(t, out); len(tree) != 1 || tree["top.u.errout.GOLD"] != "keep" {
			t.Errorf("the case folder changed: %v", tree)
		}
	})
	t.Run("a golden that appears after the check is not replaced", func(t *testing.T) {
		out := filepath.Join(t.TempDir(), "alpha")
		if err := os.MkdirAll(out, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(out, "top.u.errout.GOLD"), []byte("keep"), 0o644); err != nil {
			t.Fatal(err)
		}
		err := writeGoldens(out, map[string][]byte{"top.binary.GOLD": []byte("new"), "top.u.errout.GOLD": []byte("new")})
		if err == nil {
			t.Fatal("wrote over an existing golden")
		}
		if tree := treeOf(t, out); len(tree) != 1 || tree["top.u.errout.GOLD"] != "keep" {
			t.Errorf("the case folder changed, or a file written before the refusal remains: %v", tree)
		}
	})
}

func TestCaptureStopsACaseWhoseRemovalBlockDoesNotParse(t *testing.T) {
	manifest := "case prog\n\tfile top.spin\n\trun top.spin quiet\n\trun top.spin quiet unused\n\trun top.spin unused listing\n"
	root := corpus(t, "PROGRAMS", manifest, map[string]string{"prog/top.spin": "PUB main\n"})
	out := t.TempDir()
	bad := "Unused Method Elimination:\nUnused Methods:\nA.x\n---------------\n    9 methods removed\n    0 objects removed\n   40 bytes saved\n--------------------------\n"
	r := &fakeRunner{answers: map[string]func(string) result{
		"-q top.spin":    answer("top.binary", image(), result{}),
		"-q -e top.spin": answer("top.eeprom", eepromOf(t), result{}),
		"-q -u top.spin": answer("top.binary", image(), result{}),
		"-u -v top.spin": answer("top.binary", image(), result{stdout: []byte(banner + "Done.\n" + bad + "Program size is 64 bytes\n")}),
	}}
	var stdout, stderr bytes.Buffer
	err := capture(config{corpus: root, out: out, work: t.TempDir(), jobs: 2, areas: []string{"PROGRAMS"}}, r, &stdout, &stderr)
	if err == nil || !strings.Contains(err.Error(), "1 cases stopped") {
		t.Fatalf("got %v, want the case stopped", err)
	}
	for _, want := range []string{"STOPPED PROGRAMS/prog", "the removal block is malformed", "the counts say 9 methods", "--- stdout ---", "Unused Methods:\nA.x\n"} {
		if !strings.Contains(stderr.String(), want) {
			t.Errorf("the report lacks %q:\n%s", want, stderr.String())
		}
	}
	if tree := treeOf(t, out); len(tree) != 0 {
		t.Errorf("a stopped case wrote %v", keys(tree))
	}
}

func TestCaptureRemovalLegKeepsOnlyItsBlock(t *testing.T) {
	manifest := "case prog\n\tfile top.spin\n\trun top.spin quiet unused\n\trun top.spin unused listing\n"
	root := corpus(t, "PROGRAMS", manifest, map[string]string{"prog/top.spin": "PUB main\n"})
	out := t.TempDir()
	block := "Unused Method Elimination:\nUnused Methods:\nA.x\n---------------\n    1 methods removed\n    0 objects removed\n   40 bytes saved\n--------------------------\n"
	r := &fakeRunner{answers: map[string]func(string) result{
		"-q -u top.spin": answer("top.binary", image(), result{}),
		"-u -v top.spin": answer("top.binary", image(), result{stdout: []byte(banner + "Done.\n" + block + "Program size is 24 bytes\nOBJ\n")}),
	}}
	var stdout, stderr bytes.Buffer
	if err := capture(config{corpus: root, out: out, work: t.TempDir(), jobs: 1, areas: []string{"PROGRAMS"}}, r, &stdout, &stderr); err != nil {
		t.Fatalf("%v\n%s", err, stderr.String())
	}
	tree := treeOf(t, filepath.Join(out, "PROGRAMS", "prog"))
	if tree["top.u.removed.GOLD"] != block {
		t.Errorf("removal golden %q, want %q", tree["top.u.removed.GOLD"], block)
	}
	for name := range tree {
		if strings.HasSuffix(name, ".stdout.GOLD") {
			t.Errorf("a removal leg has a stdout golden: %s", name)
		}
	}
}

func TestCaptureRemovalLegAgreesWithItsQuietRun(t *testing.T) {
	manifest := "case prog\n\tfile top.spin\n\trun top.spin quiet unused\n\trun top.spin unused listing\n"
	root := corpus(t, "PROGRAMS", manifest, map[string]string{"prog/top.spin": "PUB main\n"})
	out := t.TempDir()
	r := &fakeRunner{answers: map[string]func(string) result{
		"-q -u top.spin": answer("", nil, result{exit: 1, stdout: []byte("top.spin(1:1) : error : x\n")}),
		"-u -v top.spin": answer("top.binary", image(), result{stdout: []byte(banner + "Done.\nUnused Method Elimination:\nNothing removed.\n--------------------------\nProgram size is 64 bytes\n")}),
	}}
	var stdout, stderr bytes.Buffer
	err := capture(config{corpus: root, out: out, work: t.TempDir(), jobs: 1, areas: []string{"PROGRAMS"}}, r, &stdout, &stderr)
	if err == nil || !strings.Contains(stderr.String(), "disagree") {
		t.Fatalf("got %v; stderr %s", err, stderr.String())
	}
	if tree := treeOf(t, out); len(tree) != 0 {
		t.Errorf("wrote %v", keys(tree))
	}
}

func TestCaptureStopsWhenTheEepromRuleBreaks(t *testing.T) {
	root := corpus(t, "UNUSED-tests", "case alpha\n\tfile top.spin\n\trun top.spin quiet\n", focusedFiles)
	a := loadArea(t, root)
	broken := eepromOf(t)
	broken[100] ^= 0xFF
	badHeader := image() // its header's vbase is not its length
	binary.LittleEndian.PutUint16(badHeader[8:], 99)
	for _, tc := range []struct {
		name   string
		binary []byte
		eeprom []byte
		want   []string
	}{
		{"a broken rule", image(), broken, []string{"derivation rule is broken", "first difference at byte 100", "p1run.DeriveEeprom", "must be reconsidered"}},
		{"a header that is not the image's", badHeader, eepromOf(t), []string{"refused", "no eeprom image can be derived"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := &fakeRunner{answers: map[string]func(string) result{
				"-q top.spin":    answer("top.binary", tc.binary, result{}),
				"-q -e top.spin": answer("top.eeprom", tc.eeprom, result{}),
			}}
			out := filepath.Join(t.TempDir(), "alpha")
			_, err := newCapturer(r, t).captureCase(a, a.m.Cases[0], out)
			if err == nil {
				t.Fatal("the case was captured")
			}
			for _, want := range tc.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("the error lacks %q: %v", want, err)
				}
			}
			if tree := treeOf(t, filepath.Dir(out)); len(tree) != 0 {
				t.Errorf("a stopped case wrote %v", keys(tree))
			}
		})
	}
}

// A default compile that writes preprocessor messages on stderr writes the
// same messages in its eeprom compile; one whose eeprom compile writes others,
// or fails, stops the case.
func TestCaptureEepromCompileStderr(t *testing.T) {
	root := corpus(t, "UNUSED-tests", "case alpha\n\tfile top.spin\n\trun top.spin quiet\n", focusedFiles)
	a := loadArea(t, root)
	warn := []byte("top.spin:1: warning: w\n")
	for _, tc := range []struct {
		name string
		eep  result
		ok   bool
	}{
		{"the same stderr", result{stderr: warn}, true},
		{"no stderr", result{}, false},
		{"another stderr", result{stderr: []byte("top.spin:1: warning: other\n")}, false},
		{"stdout", result{stderr: warn, stdout: []byte("x")}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := &fakeRunner{answers: map[string]func(string) result{
				"-q top.spin":    answer("top.binary", image(), result{stderr: warn}),
				"-q -e top.spin": answer("top.eeprom", eepromOf(t), tc.eep),
			}}
			out := filepath.Join(t.TempDir(), "alpha")
			got, err := newCapturer(r, t).captureCase(a, a.m.Cases[0], out)
			if (err == nil) != tc.ok {
				t.Fatalf("got %v, want ok=%t", err, tc.ok)
			}
			if tc.ok && string(got.files["top.stderr.GOLD"]) != string(warn) {
				t.Errorf("stderr golden %q", got.files["top.stderr.GOLD"])
			}
		})
	}
}

// A default compile whose binary is 64 KiB or more is captured on its binary:
// the eeprom rule cannot judge it, so no eeprom compile is run for it.
func TestCaptureBigDefaultCompileIsJudgedOnItsBinary(t *testing.T) {
	root := corpus(t, "UNUSED-tests", "case alpha\n\tfile top.spin\n\trun top.spin quiet eeprom-size=262144\n", focusedFiles)
	a := loadArea(t, root)
	big := make([]byte, 140028) // the header's vbase keeps the low 16 bits only
	binary.LittleEndian.PutUint16(big[8:], uint16(len(big)&0xFFFF))
	r := &fakeRunner{answers: map[string]func(string) result{
		"-q -M 262144 top.spin": answer("top.binary", big, result{}),
	}}
	out := filepath.Join(t.TempDir(), "alpha")
	got, err := newCapturer(r, t).captureCase(a, a.m.Cases[0], out)
	if err != nil {
		t.Fatal(err)
	}
	if want := "top.M=262144.binary.GOLD"; len(got.files) != 1 || !bytes.Equal(got.files[want], big) {
		t.Errorf("goldens %v, want only %s", got.files, want)
	}
	if len(r.calls) != 1 {
		t.Errorf("OpenSpin ran %v; no eeprom compile is asked for", r.calls)
	}
}

// A plain run that exits with the "Too many files!" code keeps it in an Exit
// golden beside its Errout; any other code is refused.
func TestCapturePlainRunKeepsAnUnusualExitCode(t *testing.T) {
	root := corpus(t, "UNUSED-tests", "case alpha\n\tfile top.spin\n\trun top.spin quiet\n", focusedFiles)
	a := loadArea(t, root)
	for _, tc := range []struct {
		exit int
		ok   bool
	}{{p1run.ExitTooManyFiles, true}, {2, false}, {255, false}, {-1, false}} {
		r := &fakeRunner{answers: map[string]func(string) result{
			"-q top.spin": answer("", nil, result{exit: tc.exit, stdout: []byte("Too many files!\n")}),
		}}
		out := filepath.Join(t.TempDir(), "alpha")
		got, err := newCapturer(r, t).captureCase(a, a.m.Cases[0], out)
		if (err == nil) != tc.ok {
			t.Fatalf("exit %d: %v, want ok=%t", tc.exit, err, tc.ok)
		}
		if !tc.ok {
			if tree := treeOf(t, filepath.Dir(out)); len(tree) != 0 {
				t.Errorf("exit %d: wrote %v", tc.exit, keys(tree))
			}
			continue
		}
		tree := treeOf(t, out)
		if !slices.Equal(keys(tree), []string{"top.errout.GOLD", "top.exit.GOLD"}) || tree["top.exit.GOLD"] != "254\n" || tree["top.errout.GOLD"] != "Too many files!\n" {
			t.Errorf("goldens %v from %v", tree, got.files)
		}
	}
}

func TestCaptureRefusesALedgerLeg(t *testing.T) {
	root := corpus(t, "UNUSED-tests", focusedManifest, focusedFiles)
	a := loadArea(t, root)
	c := a.m.Cases[0]
	ledger := c.Runs[3]
	if ledger.NoGolden != 3 {
		t.Fatalf("the fixture's last run is %+v", ledger)
	}
	r := &fakeRunner{answers: focusedAnswers(t)}
	if _, err := newCapturer(r, t).captureRun(a, c, ledger); err == nil || !strings.Contains(err.Error(), "entry 3 of the committed ledger") {
		t.Errorf("a forced capture of a ledger leg: %v", err)
	}
	if len(r.calls) != 0 {
		t.Errorf("OpenSpin ran for a ledger leg: %v", r.calls)
	}
}

func TestCaptureRefusesAReferenceOfAnotherLevel(t *testing.T) {
	root := corpus(t, "UNUSED-tests", focusedManifest, focusedFiles)
	if err := os.WriteFile(filepath.Join(root, "REFERENCE"), []byte("openspin 1.00.80\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	r := &fakeRunner{answers: focusedAnswers(t)}
	err := capture(config{corpus: root, out: out, work: t.TempDir(), jobs: 1}, r, &bytes.Buffer{}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "needs 1.00.80") {
		t.Fatalf("got %v, want a refusal naming the stamp's level", err)
	}
	if len(r.calls) != 1 || r.calls[0] != p1run.LevelTop {
		t.Errorf("only the level check may run: %v", r.calls)
	}
	if tree := treeOf(t, out); len(tree) != 0 {
		t.Errorf("wrote %v", keys(tree))
	}
}

func TestCaptureRefusesAStagingRootThatFoldsCase(t *testing.T) {
	root := corpus(t, "UNUSED-tests", focusedManifest, focusedFiles)
	defer func(old func(string) (bool, error)) { foldsCase = old }(foldsCase)
	foldsCase = func(string) (bool, error) { return true, nil }
	r := &fakeRunner{answers: focusedAnswers(t)}
	err := capture(config{corpus: root, out: t.TempDir(), work: t.TempDir(), jobs: 1}, r, &bytes.Buffer{}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "without regard to case") {
		t.Fatalf("got %v, want a refusal", err)
	}
	if len(r.calls) != 0 {
		t.Errorf("OpenSpin ran: %v", r.calls)
	}
}

func TestCaptureSelectsCases(t *testing.T) {
	var b strings.Builder
	files := map[string]string{}
	answers := map[string]func(string) result{}
	for _, name := range []string{"c0", "c1", "c2", "c3", "c4"} {
		b.WriteString("case " + name + "\n\tfile top.spin\n\trun top.spin quiet unused\n")
		files[name+"/top.spin"] = "PUB main\n"
	}
	answers["-q -u top.spin"] = answer("top.binary", image(), result{})
	root := corpus(t, "PROGRAMS", b.String(), files)
	for _, tc := range []struct {
		cfg  config
		want []string
	}{
		{config{every: 2}, []string{"c0", "c2", "c4"}},
		{config{every: 1}, []string{"c0", "c1", "c2", "c3", "c4"}},
		{config{cases: []string{"c3", "c1"}}, []string{"c1", "c3"}},
		{config{every: 2, cases: []string{"c1", "c2"}}, []string{"c2"}},
	} {
		out := t.TempDir()
		tc.cfg.corpus, tc.cfg.out, tc.cfg.work, tc.cfg.jobs, tc.cfg.areas = root, out, t.TempDir(), 3, []string{"PROGRAMS"}
		var stdout, stderr bytes.Buffer
		if err := capture(tc.cfg, &fakeRunner{answers: answers}, &stdout, &stderr); err != nil {
			t.Fatalf("%v\n%s", err, stderr.String())
		}
		var got []string
		entries, _ := os.ReadDir(filepath.Join(out, "PROGRAMS"))
		for _, e := range entries {
			got = append(got, e.Name())
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%+v: captured %v, want %v", tc.cfg, got, tc.want)
		}
	}
}
