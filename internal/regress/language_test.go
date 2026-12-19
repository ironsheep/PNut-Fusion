package regress

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p1/program"
	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	p2symbols "github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/regress/p1run"
	"github.com/ironsheep/PNut-Fusion/internal/tools/langcov"
)

// languageEnv names the file the golden suites write the language record to:
// which names and forms of the two languages they compiled to output that
// equalled an expected file, and which errors they were refused with as one says.
// Unset, nothing is recorded. Only the in-process compiler tells what it
// compiled, so a run of a binary writes no file.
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

	// errors are the texts of the errors of each chip's compiler.
	errors map[langform.Chip]*langcov.ErrorTexts
	judged langcov.Collector
	start  sync.Once
	mu     sync.Mutex
	done   map[string]bool
}

// language is this run's record.
var language = &languageRun{path: os.Getenv(languageEnv), suites: []string{
	"TestP1", "TestP2", "TestP2Include", "TestMultiError/" + TargetP1.Name, "TestMultiError/" + TargetP2.Name,
}}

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
		l.errors = make(map[langform.Chip]*langcov.ErrorTexts)
		for _, chip := range []langform.Chip{langform.P1, langform.P2} {
			texts, err := langcov.ReadErrorTexts(repoRoot, chip)
			if err != nil {
				t.Fatal(err)
			}
			l.errors[chip] = texts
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
	elements, err := langcov.Elements(repoRoot)
	if err != nil {
		t.Error(err)
		return
	}
	items := l.judged.Items()
	for _, k := range langcov.Unlisted(items, elements) {
		t.Errorf("the compiler recorded %v, and the list of the language's elements does not have it", k)
	}
	if t.Failed() {
		return
	}
	if err := langcov.Write(l.path, items); err != nil {
		t.Error(err)
	}
}

// addP2 adds what the P2 case with the given name compiled, if it was judged,
// and the errors it was refused with. A name that a version of the language adds
// is a use of that version.
func (l *languageRun) addP2(name string, c *caseRun, declared Declarations) {
	if l == nil || declared.Verdict(name, len(c.problems) > 0) != Match {
		return
	}
	l.addErrors(name, langcov.Golden, langform.P2, c.errors)
	if c.result.Built == nil || !c.compared {
		return
	}
	keys := slices.Clone(c.result.Built.Forms)
	for _, k := range c.result.Built.Forms {
		if version, ok := p2symbols.VersionForm(k.Name, p2symbols.VersionUsed); ok && k.Form == "" {
			keys = append(keys, version)
		}
	}
	l.judged.Add(name, langcov.Golden, keys)
}

// versionRefusal matches the error of a name that a later version of the
// language adds.
var versionRefusal = regexp.MustCompile(`^"([^"]+)" requires \{Spin2_v\d+\} or later$`)

// addErrors adds the errors, judged on basis, that the case with the given name
// was refused with. An error that is none of the language's, as the
// preprocessor's are, is not added.
func (l *languageRun) addErrors(name string, basis langcov.Basis, chip langform.Chip, errs []listError) {
	if l == nil {
		return
	}
	var keys []langform.Key
	for _, e := range errs {
		if k, ok := l.errors[chip].Key(e.Text); ok {
			keys = append(keys, k)
		}
		if m := versionRefusal.FindStringSubmatch(e.Text); m != nil && chip == langform.P2 {
			if version, ok := p2symbols.VersionForm(m[1], p2symbols.VersionRefused); ok {
				keys = append(keys, version)
			}
		}
	}
	l.judged.Add(name, basis, keys)
}

// addP1 adds what a run of the P1 case with the given name compiled, if it was
// judged, or the error it was refused with.
func (l *languageRun) addP1(name string, j *p1Judgement) {
	if l == nil || len(j.problems) > 0 {
		return
	}
	if j.refused != nil {
		basis := langcov.Golden
		if _, _, expected := j.leg.expectPath(j.names.Errout, isOwn(j.runner)); expected {
			basis = langcov.Reviewed
		}
		l.addErrors(name, basis, langform.P1, []listError{*j.refused})
	}
	if j.result.BuiltP1 == nil || !j.compared {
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
	l := &languageRun{path: filepath.Join(t.TempDir(), "language.tsv")}
	t.Run("suite", func(t *testing.T) {
		l.suites = []string{t.Name()}
		body(t, l.begin(t, InProcess{}))
	})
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

// recordP2Case returns what is recorded of the suite's case in file, which is to
// have problems or none.
func recordP2Case(t *testing.T, suite Suite, file string, declared Declarations, problems bool) []langcov.Item {
	t.Helper()
	return recordLanguage(t, func(t *testing.T, l *languageRun) {
		c := newCaseRun(t, l.recording(InProcess{}), suite, file)
		c.run()
		if (len(c.problems) > 0) != problems {
			t.Fatalf("problems %q, want any: %v", c.problems, problems)
		}
		l.addP2("S/c", c, declared)
	})
}

// p1Top compiles src as top.spin and returns what it printed and the folder its
// image is in.
func p1Top(t *testing.T, src string) (printed, dir string) {
	t.Helper()
	dir = t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "top.spin"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return string(InProcess{}.Run(dir, []string{ownOpenSpinSwitch, "-q", "top.spin"}).Stdout), dir
}

// p1Image is the image src compiles to.
func p1Image(t *testing.T, src string) string {
	t.Helper()
	printed, dir := p1Top(t, src)
	image, err := os.ReadFile(filepath.Join(dir, "top.binary"))
	if err != nil {
		t.Fatalf("compile: %s", printed)
	}
	return string(image)
}

// recordP1Run returns what is recorded of the manifest's line run in a case that
// holds files, which is to have problems or none.
func recordP1Run(t *testing.T, run string, files map[string]string, problems bool) []langcov.Item {
	t.Helper()
	area := writeArea(t, "case c\n\tfile top.spin\n\trun "+run+"\n", files)
	copyLedger(t, filepath.Dir(area))
	m, err := p1run.Load(area, p1run.Focused)
	if err != nil {
		t.Fatal(err)
	}
	return recordLanguage(t, func(t *testing.T, l *languageRun) {
		judged, _, _ := p1Legs(area, m, p1run.Focused, p1Full)
		j := judged[0].judgement(t, InProcess{}, &ownLegs{lines: &lineLeg{}, cache: &cacheLeg{}, language: l})
		if (len(j.problems) > 0) != problems {
			t.Fatalf("problems %q, want any: %v", j.problems, problems)
		}
		l.addP1("S/c", j)
	})
}

// A P2 case gives its names when it compared an image or a listing with its
// golden and they are equal, and is not a declared difference.
func TestLanguageOfAP2Case(t *testing.T) {
	const src = "PUB main() | x\n  waitms(x)\n"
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
		edit     func(stem string)
		declared Declarations
		problems bool
		want     bool
	}{
		{name: "judged", suite: goldenSuite, want: true},
		{name: "its golden altered", suite: goldenSuite, edit: alter, problems: true},
		{name: "its golden altered and declared", suite: goldenSuite, edit: alter, declared: Declarations{"S/c": "x"}, problems: true},
		{name: "declared and equal", suite: goldenSuite, declared: Declarations{"S/c": "x"}},
		{name: "only .pre compared", suite: pre},
	} {
		t.Run(tc.name, func(t *testing.T) {
			items := recordP2Case(t, tc.suite, writeP2Case(t, tc.suite, src, tc.edit), tc.declared, tc.problems)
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
	image := p1Image(t, src)
	for _, tc := range []struct {
		name, run, golden string
		image             string
		want              langcov.Basis // "" for nothing recorded
	}{
		{"judged", "top.spin quiet", "top.binary.GOLD", image, langcov.Golden},
		{"its golden altered", "top.spin quiet", "top.binary.GOLD", image[:len(image)-1] + "\x7f", ""},
		{"corrected", "corrects=47 top.spin quiet", "top.binary.EXPECT", image, langcov.Reviewed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{"c/top.spin": src, "c/" + tc.golden: tc.image}
			if tc.want == langcov.Reviewed {
				files["c/top.binary.GOLD"] = "what the reference makes"
			}
			items := recordP1Run(t, tc.run, files, tc.want == "")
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

// The errors of a P2 case that fails as its golden says are recorded, and with
// the error of a name a later version adds, that version's refusal; those of a
// case that differs from its golden, or is declared to, are not.
func TestLanguageOfAP2CasesErrors(t *testing.T) {
	const (
		above    = "{Spin2_v52}\nCON\n  offsetof 5\n"
		required = `p2 diagnostic error "…" requires {Spin2_v…} or later`
		refused  = "p2 version v53 a name it adds, refused below it"
	)
	except := Suite{Name: "S", Args: fixed("-O"), Flow: FlowExcept, CheckAbsent: true}
	for _, tc := range []struct {
		name, src, golden string
		declared          Declarations
		problems          bool
		want              []string
	}{
		{name: "a name of a later version", src: above, golden: `c.spin2:3:error:"OFFSETOF" requires {Spin2_v53} or later`, want: []string{refused, required}},
		{name: "another text", src: above, golden: `c.spin2:3:error:Expected ","`, problems: true},
		{name: "declared", src: above, golden: `c.spin2:3:error:"OFFSETOF" requires {Spin2_v53} or later`, declared: Declarations{"S/c": "x"}},
		{name: "an error of the preprocessor", src: "#endif\nPUB main()\n", golden: "c.spin2:1:error:Must be preceeded by #IFDEF or #IFNDEF"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "c.spin2")
			for path, text := range map[string]string{file: tc.src, strings.TrimSuffix(file, ".spin2") + ".errout.GOLD": tc.golden + "\r\n"} {
				if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			var got []string
			for _, it := range recordP2Case(t, except, file, tc.declared, tc.problems) {
				got = append(got, it.Key.String())
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("recorded %q, want %q", got, tc.want)
			}
		})
	}
}

// The error of a P1 run that fails as its file says is recorded, on the kind of
// file that is.
func TestLanguageOfAP1RunsError(t *testing.T) {
	const (
		src  = "PUB main\nDAT\n  fit x\n"
		text = "p1 diagnostic error Undefined symbol"
	)
	printed, _ := p1Top(t, src)
	for _, tc := range []struct {
		name, run, golden, text string
		want                    langcov.Basis
	}{
		{"judged", "top.spin quiet", "top.errout.GOLD", printed, langcov.Golden},
		{"another place", "top.spin quiet", "top.errout.GOLD", strings.Replace(printed, "(3:", "(4:", 1), ""},
		{"corrected", "corrects=47 top.spin quiet", "top.errout.EXPECT", printed, langcov.Reviewed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{"c/top.spin": src, "c/" + tc.golden: tc.text}
			if tc.want == langcov.Reviewed {
				files["c/top.errout.GOLD"] = "top.spin(2:3) : error : What the reference says\n"
			}
			items := recordP1Run(t, tc.run, files, tc.want == "")
			switch {
			case tc.want == "" && len(items) > 0:
				t.Errorf("recorded %v, want nothing", items)
			case tc.want != "" && (len(items) != 1 || items[0].Key.String() != text || items[0].Basis != tc.want):
				t.Errorf("recorded %v, want %q on the basis %q", items, text, tc.want)
			}
		})
	}
}

// The errors a multi-error case is judged on are those its limit lets be
// reported, of the expected list where it has one.
func TestJudgedList(t *testing.T) {
	const list = "top.spin:1:error:First\ntop.spin:2:error:Second\ntop.spin:3:error:Third\n"
	for _, tc := range []struct {
		name  string
		run   p1corpus.Run
		files map[string]string
		want  []string
		basis langcov.Basis
	}{
		{"every error", p1corpus.Run{}, map[string]string{".GOLD": list}, []string{"First", "Second", "Third"}, langcov.Golden},
		{"a limit", p1corpus.Run{MaxErrors: 2}, map[string]string{".GOLD": list}, []string{"First", "Second"}, langcov.Golden},
		{"an expected list", p1corpus.Run{Corrects: []int{d9Entry}}, map[string]string{".GOLD": list, p1corpus.ExpectSuffix: "top.spin:1:error:Other\n"}, []string{"Other"}, langcov.Reviewed},
	} {
		tc.run.Top = "top.spin"
		a, c := &multiErrorArea{dir: t.TempDir()}, p1corpus.Case{Name: "c", Runs: []p1corpus.Run{tc.run}}
		for suffix, text := range tc.files {
			path := strings.TrimSuffix(a.goldPath(c), ".GOLD") + suffix
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		errs, basis, err := a.judgedList(c)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, e := range errs {
			got = append(got, e.Text)
		}
		if !slices.Equal(got, tc.want) || basis != tc.basis {
			t.Errorf("%s: %q on the basis %q, want %q on %q", tc.name, got, basis, tc.want, tc.basis)
		}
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

// goldenSuite is a suite that compares the listing, the object and the image, of
// a compile with DEBUG.
var goldenSuite = Suite{Name: "S", Args: fixed("-l", "-O", "-d"), Flow: FlowGolden, Compare: lstObjBin}

// recordOf returns the keys recorded of a case whose source for the chip is src,
// and which equals its golden.
func recordOf(t *testing.T, chip langform.Chip, src string) []langform.Key {
	t.Helper()
	var items []langcov.Item
	if chip == langform.P1 {
		items = recordP1Run(t, "top.spin quiet", map[string]string{"c/top.spin": src, "c/top.binary.GOLD": p1Image(t, src)}, false)
	} else {
		items = recordP2Case(t, goldenSuite, writeP2Case(t, goldenSuite, src, nil), nil, false)
	}
	keys := make([]langform.Key, len(items))
	for i, it := range items {
		keys[i] = it.Key
	}
	return keys
}

// An element of any kind is recorded when a program uses it once, and is not
// when that use is taken out.
func TestAnElementGoesWithItsOnlyUse(t *testing.T) {
	// Each line stands for the % of its program.
	const (
		p1Method = "VAR\n  long v[4]\nPUB main(a) | x\n  %\nPRI helper(y)\n"
		p1Dat    = "PUB main\nDAT\n  org 0\n  %\n"
		p1Con    = "CON\n  %\nPUB main | x\n  x := K\n"
		p2Method = p1Method
		p2Dat    = "PUB main()\nDAT\n  org 0\n  %\n"
		p2Var    = "VAR\n  %\nPUB main()\n"
		v45      = "{Spin2_v45}\nPUB main() | x, y\n  %\n"
	)
	tested := make(map[langform.Key]bool) // by chip and kind
	for _, tc := range []struct {
		program, with, without string
		keys                   []string
	}{
		{p1Dat, "add 1, #2", "mov 1, #2", []string{"p1 instruction ADD", "p1 instruction ADD S #"}},
		{p1Dat, "if_c mov 1, 2", "mov 1, 2", []string{"p1 condition IF_C"}},
		{p1Dat, "mov 1, 2 wz", "mov 1, 2", []string{"p1 effect WZ", "p1 effect WZ first or only"}},
		{p1Dat, "mov 1, ina", "mov 1, 2", []string{"p1 register INA"}},
		{p1Dat, "fit 9", "long 9", []string{"p1 directive FIT", "p1 directive FIT with an operand"}},
		{p1Dat, "mov 1, $", "mov 1, 2", []string{"p1 operand term $"}},
		{p1Dat, "byte 1[2]", "byte 1", []string{"p1 keyword BYTE DAT, repeat count"}},
		{p1Method, "x := a * 3", "x := a", []string{"p1 operator *", "p1 operator * run time"}},
		{p1Method, "x := v[a]", "x := a", []string{"p1 variable VAR offset and index, read"}},
		{p1Method, "waitcnt(a)", "x := a", []string{"p1 method WAITCNT"}},
		{p1Method, "\\helper(a)", "x := a", []string{"p1 method method with \\, statement"}},
		{p1Method, "x := cnt", "x := a", []string{"p1 register CNT"}},
		{p1Method, "x := posx", "x := a", []string{"p1 constant POSX"}},
		{p1Method, "abort a", "x := a", []string{"p1 keyword ABORT", "p1 keyword ABORT with a value"}},
		{p1Method, "x := 1.5e3", "x := 1", []string{"p1 literal float exponent"}},
		{p1Method, "x := a == 1", "x := a", []string{"p1 operator =="}},
		{p1Con, "#4, K", "K = 4", []string{"p1 declaration CON enumerated from #start"}},
		{p1Dat, "long 1, 2", "long 1", []string{"p1 separator ,"}},
		{p1Con, "K = 4, _stack = 9", "K = 4", []string{"p1 constant _STACK set"}},

		{p2Dat, "add 1, #2", "mov 1, #2", []string{"p2 instruction ADD", "p2 instruction ADD S #"}},
		{p2Dat, "if_c mov 1, 2", "mov 1, 2", []string{"p2 condition IF_C"}},
		{p2Dat, "add 1, 2 wcz", "add 1, 2", []string{"p2 effect WCZ", "p2 instruction ADD effect WCZ"}},
		{p2Dat, "mov 1, ptra", "mov 1, 2", []string{"p2 register PTRA"}},
		{p2Dat, "orgh", "long 9", []string{"p2 directive ORGH", "p2 directive ORGH DAT, no operand"}},
		{p2Dat, "rdlong 1, ptra[3]", "rdlong 1, 2", []string{"p2 operand pointer PTRx[index]"}},
		{p2Dat, "long 1, 2", "long 1", []string{"p2 separator ,"}},
		{p2Method, "x := a * 3", "x := a", []string{"p2 operator *", "p2 operator * run time"}},
		{p2Method, "x := byte[a][a]", "x := a", []string{"p2 variable BYTE[address] with an index, read"}},
		{p2Method, "waitms(a)", "x := a", []string{"p2 method WAITMS"}},
		{p2Method, "\\helper(a)", "x := a", []string{"p2 method method with \\, statement"}},
		{p2Method, "x := p_oe", "x := a", []string{"p2 constant P_OE"}},
		{p2Method, "abort a", "x := a", []string{"p2 keyword ABORT", "p2 keyword ABORT with a value"}},
		{p2Method, "debug(udec(a))", "x := a", []string{"p2 debug-command UDEC", "p2 keyword DEBUG"}},
		{p2Method, "x := 1.5e3", "x := 1", []string{"p2 literal float exponent"}},
		{p2Method, "pinh(4 addpins 1)", "pinh(4)", []string{"p2 operator ADDPINS"}},
		{p2Var, "word w", "long w", []string{"p2 declaration VAR WORD"}},
		{v45, "byteswap(@x, @y, 4)", "bytemove(@x, @y, 4)", []string{"p2 version v44 a name it adds, used", "p2 method BYTESWAP"}},
	} {
		t.Run(tc.keys[0], func(t *testing.T) {
			var keys []langform.Key
			for _, line := range tc.keys {
				k, err := langform.Parse(line)
				if err != nil {
					t.Fatal(err)
				}
				keys = append(keys, k)
				tested[langform.Key{Chip: k.Chip, Kind: k.Kind}] = true
			}
			with := recordOf(t, keys[0].Chip, strings.Replace(tc.program, "%", tc.with, 1))
			without := recordOf(t, keys[0].Chip, strings.Replace(tc.program, "%", tc.without, 1))
			if missing := langform.Except(keys, with); len(missing) > 0 {
				t.Errorf("with its use, %v not recorded; recorded %v", missing, with)
			}
			if left := langform.Except(keys, without); len(left) != len(keys) {
				t.Errorf("with its use taken out, only %v of %v not recorded", left, keys)
			}
		})
	}

	elements, err := langcov.Elements(repoRoot)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range elements {
		kind := langform.Key{Chip: k.Chip, Kind: k.Kind}
		// A program that has an error compiles to nothing.
		if k.Kind != langform.Diagnostic && !tested[kind] {
			t.Errorf("no line here uses a %v %v", k.Chip, k.Kind)
			tested[kind] = true
		}
	}
}

// A name in a comment, a string, or text a condition leaves out is no use of it.
func TestANameInNoCodeIsNotRecorded(t *testing.T) {
	const code = "PUB main(a) | x\n  x := a\n"
	for _, tc := range []struct {
		chip        langform.Chip
		where       string
		plain, with string
	}{
		{langform.P1, "a comment", code, code + "  ' waitcnt(cnt)\n  { waitcnt(cnt) }\n"},
		{langform.P1, "a string", "PUB main(a)\n  a := string(\"xxxxxxx\")\n", "PUB main(a)\n  a := string(\"waitcnt\")\n"},
		{langform.P1, "an inactive condition", code, code + "#ifdef NOSUCH\n  waitcnt(cnt)\n#endif\n"},
		{langform.P2, "a comment", code, code + "  ' waitms(a)\n  { waitms(a) }\n"},
		{langform.P2, "a string", "PUB main(a)\n  a := string(\"xxxxxx\")\n", "PUB main(a)\n  a := string(\"waitms\")\n"},
		{langform.P2, "an inactive condition", code, code + "#ifdef NOSUCH\n  waitms(a)\n#endif\n"},
	} {
		t.Run(tc.chip.String()+" "+tc.where, func(t *testing.T) {
			plain, with := recordOf(t, tc.chip, tc.plain), recordOf(t, tc.chip, tc.with)
			if !slices.Equal(with, plain) {
				t.Errorf("recorded %v more and %v less than without the name", langform.Except(with, plain), langform.Except(plain, with))
			}
		})
	}
}
