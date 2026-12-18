package regress

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p1/program"
	p1symbols "github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	p2symbols "github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/regress/p1run"
	"github.com/ironsheep/PNut-Fusion/internal/tools/langcov"
)

// languageEnv names the file the golden suites write the language record to:
// which names and forms of the two languages they compiled to output that
// equalled an expected file. Unset, nothing is recorded. Only the in-process
// compiler tells what it compiled, so a run of a binary writes no file.
const languageEnv = "PNUT_FUSION_LANGUAGE"

// languageRun collects the language record of one run of the tests.
type languageRun struct {
	// path is the file to write, "" for a run that records nothing.
	path string
	// suites are the tests that feed the record. The file is written when the
	// last of them is done, and only if each ran whole and passed: a partial
	// record would show what the rest covers as not covered.
	suites []string
	// partial says that the run selects part of the tests.
	partial bool

	judged langcov.Collector
	start  sync.Once
	mu     sync.Mutex
	done   map[string]bool
}

// language is this run's record.
var language = &languageRun{path: os.Getenv(languageEnv), suites: []string{"TestP1", "TestP2", "TestP2Include"}}

// selectsPart reports whether go test's -run and -skip flags leave out some of a
// test's subtests.
func selectsPart(run, skip string) bool { return strings.Contains(run, "/") || skip != "" }

// begin enters the test t, one of the run's suites, which compiles with runner,
// and returns the record for it to add its cases to, nil when there is none. The
// file of an earlier run is deleted.
func (l *languageRun) begin(t *testing.T, runner Runner) *languageRun {
	t.Helper()
	if l.path == "" {
		return nil
	}
	l.start.Do(func() {
		if err := os.RemoveAll(l.path); err != nil {
			t.Fatal(err)
		}
	})
	if _, inProcess := runner.(InProcess); !inProcess {
		return nil
	}
	t.Cleanup(func() { l.finish(t) })
	return l
}

// recording returns the runner for a compile whose names the record is to be
// given: runner, told to record them when there is a record.
func (l *languageRun) recording(runner Runner) Runner {
	if p, inProcess := runner.(InProcess); inProcess && l != nil {
		p.Forms = true
		return p
	}
	return runner
}

// finish is the end of the test t and its subtests.
func (l *languageRun) finish(t *testing.T) {
	if l.partial || selectsPart(flagValue("test.run"), flagValue("test.skip")) || t.Failed() {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.done == nil {
		l.done = make(map[string]bool)
	}
	l.done[t.Name()] = true
	if slices.ContainsFunc(l.suites, func(name string) bool { return !l.done[name] }) {
		return
	}
	items := l.judged.Items()
	for _, k := range unlistedNames(items) {
		t.Errorf("the compiler recorded the name %v, and the list of the language's names does not have it", k)
	}
	if t.Failed() {
		return
	}
	if err := langcov.Write(l.path, items); err != nil {
		t.Error(err)
	}
}

// unlistedNames are the names among items that are on neither chip's list.
func unlistedNames(items []langcov.Item) []langform.Key {
	var names []langform.Key
	for _, it := range items {
		if it.Key.Form == "" {
			names = append(names, it.Key)
		}
	}
	return langform.Except(names, slices.Concat(p1symbols.LanguageNames(), p2symbols.LanguageNames()))
}

// addP2 adds what the P2 case with the given name compiled, if it was judged.
func (l *languageRun) addP2(name string, c *caseRun, declared Declarations) {
	if l == nil || c.result.Built == nil || !c.compared || declared.Verdict(name, len(c.problems) > 0) != Match {
		return
	}
	l.judged.Add(name, langcov.Golden, c.result.Built.Forms)
}

// addP1 adds what a run of the P1 case with the given name compiled, if it was
// judged.
func (l *languageRun) addP1(name string, j *p1Judgement) {
	if l == nil || j.result.BuiltP1 == nil || !j.compared || len(j.problems) > 0 {
		return
	}
	basis := langcov.Golden
	if j.leg.run.Corrected() {
		basis = langcov.Reviewed
	}
	l.judged.Add(name, basis, j.result.BuiltP1.Forms)
}

// recordLanguage runs body as the only suite of a record of its own, and returns
// the items of the file it wrote.
func recordLanguage(t *testing.T, body func(t *testing.T, l *languageRun)) []langcov.Item {
	t.Helper()
	l := &languageRun{path: filepath.Join(t.TempDir(), "language.tsv"), suites: []string{t.Name() + "/suite"}}
	t.Run("suite", func(t *testing.T) { body(t, l.begin(t, InProcess{})) })
	items, err := langcov.Read(l.path)
	if err != nil {
		t.Fatal(err)
	}
	return items
}

// writeP2Case writes a case of its own for the suite, with the goldens the
// compiler makes of it now, and returns its source file. edit changes the
// goldens before they are compared.
func writeP2Case(t *testing.T, suite Suite, src string, edit func(stem string)) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "c.spin2")
	if err := os.WriteFile(file, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if r := (InProcess{}).Run(filepath.Dir(file), suite.CommandLine(file)); r.ExitCode != 0 {
		t.Fatalf("compile: %s", r.Stderr)
	}
	stem := strings.TrimSuffix(file, ".spin2")
	for _, ext := range []string{".lst", ".obj", ".bin", ".pre"} {
		if err := os.Rename(stem+ext, stem+ext+".GOLD"); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
	}
	if edit != nil {
		edit(stem)
	}
	return file
}

// A P2 case gives its names when it compared an image or a listing with its
// golden and they are equal, and is not a declared difference.
func TestLanguageOfAP2Case(t *testing.T) {
	const src = "PUB main() | x\n  waitms(x)\n"
	golden := Suite{Name: "S", Args: fixed("-l", "-O"), Flow: FlowGolden, Compare: lstObjBin}
	pre := Suite{Name: "S", Args: fixed("--regression", "preproc"), Flow: FlowFullPreproc}
	alter := func(stem string) {
		path := stem + ".bin.GOLD"
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		data[0]++
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		name     string
		suite    Suite
		src      string
		edit     func(stem string)
		declared Declarations
		problems bool
		want     bool
	}{
		{name: "judged", suite: golden, src: src, want: true},
		{name: "its golden altered", suite: golden, src: src, edit: alter, problems: true},
		{name: "its golden altered and declared", suite: golden, src: src, edit: alter, declared: Declarations{"S/c": "x"}, problems: true},
		{name: "declared and equal", suite: golden, src: src, declared: Declarations{"S/c": "x"}},
		{name: "only .pre compared", suite: pre, src: src},
	} {
		t.Run(tc.name, func(t *testing.T) {
			items := recordLanguage(t, func(t *testing.T, l *languageRun) {
				c := newCaseRun(t, l.recording(InProcess{}), tc.suite, writeP2Case(t, tc.suite, tc.src, tc.edit))
				c.run()
				if c.result.Built == nil || (len(c.problems) > 0) != tc.problems {
					t.Fatalf("problems %q, want any: %v", c.problems, tc.problems)
				}
				l.addP2("S/c", c, tc.declared)
			})
			found := slices.ContainsFunc(items, func(it langcov.Item) bool { return it.Key.Name == "WAITMS" })
			if found != tc.want || !tc.want && len(items) > 0 {
				t.Errorf("recorded %v, want WAITMS: %v", items, tc.want)
			}
		})
	}
}

// A P1 run gives the names of its first compile when its image equals its
// golden, and one that corrects the reference is marked as judged on its
// expected file.
func TestLanguageOfAP1Run(t *testing.T) {
	const src = "PUB main\n  waitcnt(0)\n"
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "top.spin"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if r := (InProcess{}).Run(dir, []string{ownOpenSpinSwitch, "-q", "top.spin"}); r.ExitCode != 0 {
		t.Fatalf("compile: %s%s", r.Stdout, r.Stderr)
	}
	image, err := os.ReadFile(filepath.Join(dir, "top.binary"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, run, golden string
		image             string
		want              langcov.Basis // "" for nothing recorded
	}{
		{"judged", "top.spin quiet", "top.binary.GOLD", string(image), langcov.Golden},
		{"its golden altered", "top.spin quiet", "top.binary.GOLD", string(image[:len(image)-1]) + "\x7f", ""},
		{"corrected", "corrects=47 top.spin quiet", "top.binary.EXPECT", string(image), langcov.Reviewed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{"c/top.spin": src, "c/" + tc.golden: tc.image}
			if tc.want == langcov.Reviewed {
				files["c/top.binary.GOLD"] = "what the reference makes"
			}
			area := writeArea(t, "case c\n\tfile top.spin\n\trun "+tc.run+"\n", files)
			copyLedger(t, filepath.Dir(area))
			m, err := p1run.Load(area, p1run.Focused)
			if err != nil {
				t.Fatal(err)
			}
			items := recordLanguage(t, func(t *testing.T, l *languageRun) {
				judged, _, _ := p1Legs(area, m, p1run.Focused, p1Full)
				own := &ownLegs{lines: &lineLeg{}, cache: &cacheLeg{}, language: l}
				j := judged[0].judgement(t, InProcess{}, own)
				if (len(j.problems) > 0) != (tc.want == "") {
					t.Fatalf("problems %q", j.problems)
				}
				l.addP1("S/c", j)
			})
			i := slices.IndexFunc(items, func(it langcov.Item) bool { return it.Key.Name == "WAITCNT" })
			switch {
			case tc.want == "" && len(items) > 0:
				t.Errorf("recorded %v, want nothing", items)
			case tc.want != "" && (i < 0 || items[i].Basis != tc.want || items[i].Case != "S/c"):
				t.Errorf("recorded %v, want WAITCNT on the basis %q", items, tc.want)
			}
		})
	}
}

// A P1 run that matches its goldens and compared no image gives nothing.
func TestLanguageOfAP1RunWithNoImage(t *testing.T) {
	for _, compared := range []bool{false, true} {
		l := &languageRun{}
		built := &program.Result{Forms: []langform.Key{{Chip: langform.P1, Kind: langform.Instruction, Name: "ADD"}}}
		l.addP1("S/c", &p1Judgement{result: Result{BuiltP1: built}, compared: compared})
		if got := len(l.judged.Items()) > 0; got != compared {
			t.Errorf("image compared: %v, recorded: %v", compared, got)
		}
	}
}

// The file is written by the last of the suites, when every one ran whole, and
// the file of an earlier run is gone as soon as one starts.
func TestLanguageFileIsOfAWholeRun(t *testing.T) {
	newRun := func(t *testing.T, partial bool) *languageRun {
		path := filepath.Join(t.TempDir(), "language.tsv")
		if err := langcov.Write(path, nil); err != nil {
			t.Fatal(err)
		}
		return &languageRun{path: path, suites: []string{t.Name() + "/a", t.Name() + "/b"}, partial: partial}
	}
	suite := func(t *testing.T, l *languageRun, name string, runner Runner) {
		t.Run(name, func(t *testing.T) { l.begin(t, runner) })
	}
	t.Run("whole", func(t *testing.T) {
		l := newRun(t, false)
		suite(t, l, "a", InProcess{})
		if exists(l.path) {
			t.Error("the file is there after one suite of two")
		}
		suite(t, l, "b", InProcess{})
		if !exists(l.path) {
			t.Error("the file is not there after both suites")
		}
	})
	t.Run("partial", func(t *testing.T) {
		l := newRun(t, true)
		suite(t, l, "a", InProcess{})
		suite(t, l, "b", InProcess{})
		if exists(l.path) {
			t.Error("a run of some of the cases leaves a file")
		}
	})
	t.Run("a binary", func(t *testing.T) {
		l := newRun(t, false)
		suite(t, l, "a", InProcess{})
		suite(t, l, "b", External{Path: "pnuts"})
		if exists(l.path) {
			t.Error("a run of a binary leaves a file")
		}
	})
	t.Run("not asked for", func(t *testing.T) {
		l := (&languageRun{}).begin(t, InProcess{})
		if l != nil || l.recording(InProcess{}) != (InProcess{}) {
			t.Error("a run not asked for the record has one")
		}
	})
	for _, tc := range []struct {
		run, skip string
		want      bool
	}{{"", "", false}, {"^(TestP1|TestP2)$", "", false}, {"TestP2/OBJ", "", true}, {"", "TestP2/OBJ", true}} {
		if got := selectsPart(tc.run, tc.skip); got != tc.want {
			t.Errorf("selectsPart(%q, %q) = %v", tc.run, tc.skip, got)
		}
	}
}

// A name the compiler records that its list does not have is reported, and a
// form is not a name.
func TestUnlistedNames(t *testing.T) {
	key := func(chip langform.Chip, name, form string) langcov.Item {
		return langcov.Item{Key: langform.Key{Chip: chip, Kind: langform.Instruction, Name: name, Form: form}}
	}
	items := []langcov.Item{key(langform.P1, "HUBOP", ""), key(langform.P1, "GETCT", ""), key(langform.P2, "GETCT", ""), key(langform.P2, "NONE", "S register")}
	if got := unlistedNames(items); len(got) != 1 || got[0] != items[1].Key {
		t.Errorf("got %v, want only %v", got, items[1].Key)
	}
}
