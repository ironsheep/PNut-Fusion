package regress

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// writingRunner stands in for a compiler: it writes outputs, named by
// extension, beside the source and exits 0.
type writingRunner struct{ outputs map[string]string }

func (writingRunner) Name() string { return "writing stub" }

func (w writingRunner) Run(_ string, args []string) Result {
	src := args[len(args)-1]
	stem := strings.TrimSuffix(src, ".spin2")
	for ext, content := range w.outputs {
		if err := os.WriteFile(stem+ext, []byte(content), 0o644); err != nil {
			return Result{ExitCode: -1, Stderr: []byte(err.Error())}
		}
	}
	return Result{}
}

// recorder captures what settle reports without failing the test.
type recorder struct{ errors, logs []string }

func (*recorder) Helper() {}
func (r *recorder) Errorf(format string, args ...any) {
	r.errors = append(r.errors, fmt.Sprintf(format, args...))
}
func (r *recorder) Logf(format string, args ...any) {
	r.logs = append(r.logs, fmt.Sprintf(format, args...))
}

const golden = "\x01\x02\x03"

// runStubCase runs one FlowGolden case, whose .bin.GOLD is golden, against
// a compiler that writes bin, then settles it against declared.
func runStubCase(t *testing.T, declared Declarations, bin string) (*recorder, string) {
	t.Helper()
	dir := testkit.Dir(t, testkit.Files{
		"case.spin2":    "PUB go()\n",
		"case.bin.GOLD": golden,
	})
	suite := Suite{Name: "STUB", Flow: FlowGolden, Args: fixed(), Compare: []string{".bin"}}
	c := newCaseRun(t, writingRunner{outputs: map[string]string{".bin": bin}}, suite, filepath.Join(dir, "case.spin2"))
	c.run()
	var rec recorder
	var out bytes.Buffer
	declared.settle(&rec, &out, "STUB/"+caseName(dir, c.file), c.problems)
	return &rec, out.String()
}

func TestDeclaredDifferencePasses(t *testing.T) {
	rec, out := runStubCase(t, Declarations{"STUB/case": "A99"}, "\x01\x02\xff")
	if len(rec.errors) != 0 {
		t.Errorf("declared difference failed the case: %q", rec.errors)
	}
	if want := "declared: STUB/case (A99)\n"; out != want {
		t.Errorf("declared line %q, want %q", out, want)
	}
	if len(rec.logs) != 1 || !strings.Contains(rec.logs[0], "first difference at byte 2") {
		t.Errorf("the difference itself was not logged: %q", rec.logs)
	}
}

func TestDeclaredMatchFails(t *testing.T) {
	rec, out := runStubCase(t, Declarations{"STUB/case": "A99"}, golden)
	if len(rec.errors) != 1 || !strings.Contains(rec.errors[0], "declared as A99 but matches its golden") {
		t.Errorf("stale declaration did not fail the case: errors %q", rec.errors)
	}
	if out != "" {
		t.Errorf("stale declaration printed a declared line: %q", out)
	}
}

func TestDeclaredUndeclaredDifferenceFails(t *testing.T) {
	rec, out := runStubCase(t, Declarations{}, "\x01\x02\xff")
	if len(rec.errors) != 1 || !strings.Contains(rec.errors[0], "first difference at byte 2") {
		t.Errorf("undeclared difference did not fail the case: errors %q", rec.errors)
	}
	if out != "" {
		t.Errorf("undeclared difference printed a declared line: %q", out)
	}
}

func TestDeclaredUndeclaredMatchPasses(t *testing.T) {
	rec, out := runStubCase(t, Declarations{}, golden)
	if len(rec.errors) != 0 || out != "" {
		t.Errorf("matching case reported: errors %q, out %q", rec.errors, out)
	}
}

func TestDeclaredVerdict(t *testing.T) {
	d := Declarations{"OBJ/x": "A1"}
	for _, tc := range []struct {
		casePath string
		differs  bool
		want     Verdict
	}{
		{"OBJ/x", true, DeclaredDifference},
		{"OBJ/x", false, StaleDeclaration},
		{"OBJ/y", true, UndeclaredDifference},
		{"OBJ/y", false, Match},
	} {
		got := d.Verdict(tc.casePath, tc.differs)
		if got != tc.want {
			t.Errorf("Verdict(%s, differs=%v) = %d, want %d", tc.casePath, tc.differs, got, tc.want)
		}
		if wantFail := tc.want == StaleDeclaration || tc.want == UndeclaredDifference; got.Fails() != wantFail {
			t.Errorf("Verdict(%s, differs=%v).Fails() = %v", tc.casePath, tc.differs, got.Fails())
		}
	}
}

func TestDeclaredUnknownEntries(t *testing.T) {
	d := Declarations{"OBJ/x": "A1", "OBJ/typo": "A2", "CON/gone": "A3"}
	got := d.Unknown([]string{"OBJ/x", "OBJ/y"})
	if want := []string{"CON/gone", "OBJ/typo"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Unknown = %q, want %q", got, want)
	}
}

func TestDeclaredIgnoredForExternalCompiler(t *testing.T) {
	if d := declarationsFor(External{Path: "/usr/local/bin/pnut-ts"}); d != nil {
		t.Errorf("an external compiler gets declarations %v, want none", d)
	}
	if d := declarationsFor(Identified{Runner: External{Path: "/usr/local/bin/pnut-ts"}}); d != nil {
		t.Errorf("a reference compiler gets declarations %v, want none", d)
	}
	own := declarationsFor(Identified{Runner: External{Path: "dist/pnut-fusion"}, Own: true})
	if own == nil || reflect.ValueOf(own).UnsafePointer() != reflect.ValueOf(Declared).UnsafePointer() {
		t.Errorf("PNut-Fusion's binary does not get the Declared list")
	}
	d := declarationsFor(InProcess{})
	if d == nil || reflect.ValueOf(d).UnsafePointer() != reflect.ValueOf(Declared).UnsafePointer() {
		t.Errorf("the in-process compiler does not get the Declared list")
	}
}
