package regress

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/linetable"
	"github.com/ironsheep/PNut-Fusion/internal/p2/compile"
	"github.com/ironsheep/PNut-Fusion/internal/p2/objlayout"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// lineLeg is what the line-table leg of TestP2, or of TestP1, saw: the cases,
// or runs, whose line table it checked, and, for each reason, those that did
// not compile. Of those checked, wrapped names the P1 runs whose image's
// tables are not the reference for the records of no line (p1TablesWrapped).
type lineLeg struct {
	mu          sync.Mutex
	checked     int
	notCompiled map[string]int
	wrapped     []string
	spent       time.Duration
}

// spend adds the time since start to the leg's.
func (l *lineLeg) spend(start time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.spent += time.Since(start)
}

// wrap names a run, already counted as checked, that was checked on its bytes
// and lines only.
func (l *lineLeg) wrap(name string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.wrapped = append(l.wrapped, name)
}

func (l *lineLeg) count(reason string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if reason == "" {
		l.checked++
		return
	}
	if l.notCompiled == nil {
		l.notCompiled = map[string]int{}
	}
	l.notCompiled[reason]++
}

// report is the leg's summary: what noun names, the cases or runs, checked, and
// those that did not compile, by reason. It is empty when the leg did not run.
// When some were checked on their bytes and lines only, the summary counts
// them, and a list after it names each.
func (l *lineLeg) report(target, noun string) string {
	l.mu.Lock()
	defer l.mu.Unlock()
	total := l.checked
	reasons := make([]string, 0, len(l.notCompiled))
	for r, n := range l.notCompiled {
		reasons = append(reasons, r)
		total += n
	}
	if total == 0 {
		return ""
	}
	slices.Sort(reasons)
	wrapped := ""
	if n := len(l.wrapped); n > 0 {
		have := "have"
		if n == 1 {
			have = "has"
		}
		wrapped = fmt.Sprintf("; %d of them %s wrapped 16-bit tables (ledger entry %d), checked on bytes and lines only",
			n, have, wrappedTablesEntry)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s line tables: %d of %d %s compiled, and each reassembled from its line records and again from its annotated listing%s; %d did not compile; %s:\n",
		target, l.checked, total, noun, wrapped, total-l.checked, workSeconds(l.spent))
	for _, r := range reasons {
		fmt.Fprintf(&b, "  %4d %s\n", l.notCompiled[r], r)
	}
	if len(l.wrapped) > 0 {
		fmt.Fprintf(&b, "%s line tables, checked on bytes and lines only, their tables wrapped (ledger entry %d):\n",
			target, wrappedTablesEntry)
		names := slices.Sorted(slices.Values(l.wrapped))
		for _, name := range names {
			fmt.Fprintf(&b, "  %s\n", name)
		}
	}
	return b.String()
}

// checkLines is the line-table leg of a case run by PNut-Fusion's compiler.
// The case is compiled in-process, which the in-process runner has already
// done; for the binary, it is compiled again in-process for its line table,
// and the image of that compile must be the one the binary wrote. The table
// of a compile that succeeds must then account for the program's code
// (checkLineTable), and so must the annotated listing rendered from it, read
// back from its text (checkP2Annotated). A failure fails the case whatever
// the declared list says of it. A reference compiler's run has no leg.
func (c *caseRun) checkLines(leg *lineLeg) {
	if !isOwn(c.runner) {
		return
	}
	defer leg.spend(time.Now())
	r := c.result
	if _, inProcess := c.runner.(InProcess); !inProcess {
		written, err := os.ReadFile(c.out(".bin"))
		r = InProcess{}.Run(c.dir, c.suite.CommandLine(c.file))
		switch {
		case r.Built == nil:
		case err != nil:
			c.t.Errorf("line table: the in-process compile succeeded and the binary wrote no image (exit %d)", c.result.ExitCode)
		case !bytes.Equal(r.Built.Image, written):
			c.t.Error("line table: the in-process compile's image is not the binary's")
		}
	}
	if r.Built == nil {
		reason, ok := notCompiledReason(c.suite, c.suite.CommandLine(c.file), r)
		if !ok {
			c.t.Errorf("line table: %s", reason)
		}
		leg.count(reason)
		return
	}
	leg.count("")
	if err := checkLineTable(r.Built); err != nil {
		c.t.Errorf("line table does not account for the code:\n%v", err)
	}
	if err := checkP2Annotated(r.Built); err != nil {
		c.t.Errorf("annotated listing does not account for the code:\n%v", err)
	}
}

// notCompiledReason names why a run of the suite with args compiled nothing:
// a --pass that ends the build before the image, or a build that fails. It
// reports false for a build that succeeded with neither, whose compile the leg
// should have seen: the leg would otherwise pass having checked nothing.
func notCompiledReason(suite Suite, args []string, r Result) (string, bool) {
	if i := slices.Index(args, "--pass"); i >= 0 && i+1 < len(args) {
		return fmt.Sprintf("%s: --pass %s, which ends the build before the image (exit %d)", suite.Name, args[i+1], r.ExitCode), true
	}
	if r.ExitCode != 0 {
		return fmt.Sprintf("%s: the build fails, exit %d", suite.Name, r.ExitCode), true
	}
	return fmt.Sprintf("%s: the build succeeded and its compile was not seen", suite.Name), false
}

// checkLineTable requires a compile's line table to account for its code
// (linetable.Check): the records' bytes, read from the downloaded image at
// their hub addresses, reproduce the code exactly, each source record names
// a line of the compile's documents, and the records of no line are where
// the code's own tables put them.
func checkLineTable(res *compile.Result) error {
	if res.Lines == nil {
		return fmt.Errorf("the compile recorded no line table")
	}
	var structure []linetable.Record
	if res.Lines.Spin {
		var err error
		if structure, err = objlayout.Structure(res.Record.Image); err != nil {
			return err
		}
	}
	return linetable.Check(res.Lines.Records, res.Record.Image, res.Image, res.Record.HubBase, linesOf(res.Lines.Sources), structure)
}

// compileCase compiles a case of a suite in-process, in a staged copy of the
// suite, and returns the result of its compile.
func compileCase(t *testing.T, suiteName, base string) *compile.Result {
	t.Helper()
	i := slices.IndexFunc(P2Suites, func(s Suite) bool { return s.Name == suiteName })
	if i < 0 {
		t.Fatalf("no suite %s", suiteName)
	}
	suite := P2Suites[i]
	dir := stageCorpus(t, suite.Dir)
	r := InProcess{}.Run(dir, suite.CommandLine(filepath.Join(dir, base+".spin2")))
	if r.Built == nil || r.Built.Lines == nil {
		t.Fatalf("%s/%s: no line table (exit %d)\n%s", suiteName, base, r.ExitCode, r.Stderr)
	}
	return r.Built
}

// TestLineCheckFindsAnOmittedRecord checks the check: a PASM-only case and a
// case with methods and a child object, compiled in-process, account for
// their code, and with any one record left out they do not.
func TestLineCheckFindsAnOmittedRecord(t *testing.T) {
	for _, c := range []struct{ suite, base string }{
		{"DAT-PASM", "gen_cor_dat_rcslow_autoclk"},
		{"OBJ", "spin_test14"},
	} {
		res := compileCase(t, c.suite, c.base)
		recs := res.Lines.Records
		if err := checkLineTable(res); err != nil {
			t.Fatalf("%s/%s: the whole table fails: %v", c.suite, c.base, err)
		}
		if len(recs) < 2 {
			t.Fatalf("%s/%s: %d line records", c.suite, c.base, len(recs))
		}
		requireRecordsMatter(t, c.suite+"/"+c.base, &res.Lines.Records, false, func() error { return checkLineTable(res) })
	}
}

// requireRecordsMatter requires check, which reads the records at records, to
// fail with any one of them left out, for bytes in no record, and, when shift
// is set, with any one of them one byte on. The records are restored after.
func requireRecordsMatter(t *testing.T, name string, records *[]linetable.Record, shift bool, check func() error) {
	t.Helper()
	recs := *records
	defer func() { *records = recs }()
	for k := range recs {
		*records = slices.Delete(slices.Clone(recs), k, k+1)
		if err := check(); err == nil || !strings.Contains(err.Error(), "in no record") {
			t.Errorf("%s: with %v left out: %v, want bytes in no record", name, recs[k], err)
		}
		if !shift {
			continue
		}
		moved := slices.Clone(recs)
		moved[k].Offset++
		*records = moved
		if err := check(); err == nil {
			t.Errorf("%s: with %v one byte on, the check passes", name, recs[k])
		}
	}
}

// A child object's lines are linked into its parent's table at the place its
// program takes, the duplicate copies the distiller removes go with their
// bytes, and the bytes linking patched, the child table's offsets, are read
// from the final code: the table of a case whose distiller removed bytes
// accounts for its code, and holds the child's lines.
func TestLineTableOfALinkedDistilledChild(t *testing.T) {
	res := compileCase(t, "OBJ", "spin_test14")
	if res.Listing.RemovedBytes == 0 {
		t.Fatal("OBJ/spin_test14: the distiller removed nothing")
	}
	if err := checkLineTable(res); err != nil {
		t.Fatal(err)
	}
	top := res.Lines.Sources[0].ID
	if !slices.ContainsFunc(res.Lines.Records, func(r linetable.Record) bool {
		return r.Kind == linetable.Source && r.File != top
	}) {
		t.Error("no record of a child's line")
	}
}

// linesOf reports whether one of docs has the line numbered line of the
// file whose ID is file.
func linesOf(docs []*source.Document) func(file, line int) bool {
	type key struct{ file, line int }
	have := map[key]bool{}
	for _, d := range docs {
		if d == nil {
			continue
		}
		for _, l := range d.Lines {
			have[key{l.File, l.Num}] = true
		}
	}
	return func(file, line int) bool { return have[key{file, line}] }
}
