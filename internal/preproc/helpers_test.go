package preproc_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/p2/regression"
	"github.com/ironsheep/PNut-Fusion/internal/preproc"
	"github.com/ironsheep/PNut-Fusion/internal/source"
	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// outcome is a preprocessing run and what it was run over.
type outcome struct {
	preproc.Result
	Dir string
	Reg *source.Registry
}

// run writes files into a fresh folder and preprocesses the one called top
// there, as the command does: relative to the folder, with the folder's
// files for #include. adjust changes the environment before the run.
func run(t *testing.T, files testkit.Files, top string, adjust ...func(*preproc.Env)) outcome {
	t.Helper()
	dir := testkit.Dir(t, files)
	tree := source.Tree{Root: dir}
	lines, err := tree.Load(top)
	if err != nil {
		t.Fatalf("loading %s: %v", top, err)
	}
	reg := &source.Registry{}
	env := preproc.Env{
		File:     top,
		Tree:     tree,
		Registry: reg,
		Version:  "1.2.3",
		Clock:    func() time.Time { return testkit.FixedTime },
	}
	for _, f := range adjust {
		f(&env)
	}
	return outcome{Result: preproc.Run(lines, env), Dir: dir, Reg: reg}
}

// runText preprocesses text as the file t.spin2.
func runText(t *testing.T, text string, adjust ...func(*preproc.Env)) outcome {
	t.Helper()
	return run(t, testkit.Files{"t.spin2": text}, "t.spin2", adjust...)
}

// defines gives the run the -D symbols.
func defines(names ...string) func(*preproc.Env) {
	return func(e *preproc.Env) { e.Defines = names }
}

// undefines gives the run the -U symbols.
func undefines(names ...string) func(*preproc.Env) {
	return func(e *preproc.Env) { e.Undefines = names }
}

// record asks the run to keep the activity of each document.
func record(e *preproc.Env) { e.Record = true }

// body is the lines of the document as the preprocessor report shows them,
// "[index] number: text", without the report's header and footer.
func body(t *testing.T, doc *source.Document) []string {
	t.Helper()
	if doc == nil {
		t.Fatal("no document: the run failed")
	}
	report := strings.Split(string(regression.PreReport(doc.Lines, testkit.FixedTime)), "\n")
	const header, footer = 4, 2 // the header lines; the closing rule and the empty piece after it
	return report[header : len(report)-footer]
}

// diagnostics are the messages of the run as printed, one each.
func diagnostics(res preproc.Result) []string {
	var out []string
	for _, d := range res.Diagnostics {
		out = append(out, d.String())
	}
	return out
}

// wantLines fails the test unless got is want.
func wantLines(t *testing.T, what string, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s:\n got:\n  %s\nwant:\n  %s", what, strings.Join(got, "\n  "), strings.Join(want, "\n  "))
	}
}
