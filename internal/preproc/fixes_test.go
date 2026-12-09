package preproc_test

import (
	"path/filepath"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/preproc"
	"github.com/ironsheep/PNut-Fusion/internal/source"
	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// A file that includes itself, directly or through other files, is reported
// at the #include that closes the loop, as a preprocessor error that names
// each file of the loop as its #include line wrote it, with where that line
// is. These are the messages of pnut-ts 1.55.13. The file that includes the
// one that failed goes on, and fails at its end.
func TestIncludeCycleIsReported(t *testing.T) {
	t.Run("a file that includes itself", func(t *testing.T) {
		o := run(t, testkit.Files{"s.spin2": "#include \"s.spin2\"\nPUB main()\n"}, "s.spin2")
		wantLines(t, "diagnostics", diagnostics(o.Result), []string{"s.spin2:1:error:#include cycle: s.spin2 -> s.spin2 (s.spin2:1)"})
		if o.Err == nil || o.Err.Error() != "Preprocessing failed for [s.spin2]" || o.Doc != nil {
			t.Errorf("Err = %v, Doc = %v", o.Err, o.Doc)
		}
	})
	t.Run("two files that include each other, named without the extension", func(t *testing.T) {
		o := run(t, testkit.Files{
			"a.spin2": "#include \"b\"\nPUB a()\n",
			"b.spin2": "PUB b()\n#include \"a\"\n",
		}, "a.spin2")
		wantLines(t, "diagnostics", diagnostics(o.Result), []string{
			"b.spin2:2:error:#include cycle: a.spin2 -> b.spin2 (a.spin2:1) -> a.spin2 (b.spin2:2)",
		})
		if o.Err == nil || o.Err.Error() != "Preprocessing failed for [a.spin2]" {
			t.Errorf("Err = %v", o.Err)
		}
	})
	t.Run("a loop of three, and a spelling that is another way to the same file", func(t *testing.T) {
		o := run(t, testkit.Files{
			"a.spin2":     "#include \"sub/b\"\n",
			"sub/b.spin2": "#include \"../sub/c\"\n",
			"sub/c.spin2": "#include \"../sub/../a.spin2\"\n",
		}, "a.spin2")
		// Each name is looked for from the folder of the file that holds it,
		// and the last names a.spin2 by a path that goes round.
		wantLines(t, "diagnostics", diagnostics(o.Result), []string{
			"sub/c.spin2:1:error:#include cycle: a.spin2 -> sub/b.spin2 (a.spin2:1) -> ../sub/c.spin2 (sub/b.spin2:1) -> ../sub/../a.spin2 (../sub/c.spin2:1)",
		})
	})
	t.Run("the loop is found through an -I folder", func(t *testing.T) {
		files := testkit.Files{
			"main.spin2":  "#include \"lib/a\"\n",
			"lib/a.spin2": "#include \"b\"\n",
			"lib/b.spin2": "#include \"a\"\n",
		}
		dir := testkit.Dir(t, files)
		tree := source.Tree{Root: dir}
		lines, _ := tree.Load("main.spin2")
		res := preproc.Run(lines, preproc.Env{File: "main.spin2", Tree: tree, IncludeDirs: []string{filepath.Join(dir, "lib")}})
		wantLines(t, "diagnostics", diagnostics(res), []string{
			filepath.Join(dir, "lib", "b.spin2") + ":1:error:#include cycle: lib/a.spin2 (main.spin2:1) -> b.spin2 (lib/a.spin2:1) -> a.spin2 (b.spin2:1)",
		})
	})
	t.Run("a file included from two places is not a loop", func(t *testing.T) {
		o := run(t, testkit.Files{
			"top.spin2": "#include \"b\"\n#include \"c\"\n",
			"b.spin2":   "#include \"d\"\n",
			"c.spin2":   "#include \"d\"\n",
			"d.spin2":   "PUB d()\n",
		}, "top.spin2")
		if o.Err != nil || len(o.Diagnostics) != 0 {
			t.Fatalf("Err = %v, diagnostics %v", o.Err, diagnostics(o.Result))
		}
	})
	t.Run("a file may be included again after the loop that failed was left", func(t *testing.T) {
		o := run(t, testkit.Files{
			"top.spin2": "#include \"b\"\n",
			"b.spin2":   "PUB b()\n",
		}, "top.spin2")
		if o.Err != nil {
			t.Fatalf("Err = %v", o.Err)
		}
	})
}

// An #include where nothing is emitted does nothing at all: the file is not
// read, so it is not included, and what is wrong with it is not reported.
func TestIncludeInADeadBranchIsNotIncluded(t *testing.T) {
	t.Run("a file that exists", func(t *testing.T) {
		o := run(t, testkit.Files{
			"inc.spin2": "PUB extra()\n",
			"d.spin2":   "#ifdef NOTDEFINED\n#include \"inc.spin2\"\n#endif\nPUB main()\n",
		}, "d.spin2")
		wantLines(t, "report", body(t, o.Doc), []string{
			"[000] 1: ' #ifdef NOTDEFINED",
			"[001] 3: ' #endif",
			"[002] 4: PUB main()",
			"[003] 5: ",
		})
		if len(o.Docs) != 1 {
			t.Errorf("%d documents were made, want only the file itself", len(o.Docs))
		}
	})
	t.Run("a file that is not there, or is named wrongly", func(t *testing.T) {
		o := runText(t, "#ifdef NOTDEFINED\n#include \"none\"\n#include \"x.txt\"\n#include none\n#endif\nPUB main()\n")
		if o.Err != nil || len(o.Diagnostics) != 0 {
			t.Fatalf("Err = %v, diagnostics %v", o.Err, diagnostics(o.Result))
		}
	})
	t.Run("the other side of the conditional includes it", func(t *testing.T) {
		o := run(t, testkit.Files{
			"inc.spin2": "PUB extra()\n",
			"d.spin2":   "#ifdef NOTDEFINED\n#else\n#include \"inc.spin2\"\n#endif\n",
		}, "d.spin2")
		wantLines(t, "report", body(t, o.Doc), []string{
			"[000] 1: ' #ifdef NOTDEFINED",
			"[001] 2: ' #else",
			"[002] 3: ' #include \"inc.spin2\"",
			"[003] 1: PUB extra()",
			"[004] 2: ",
			"[005] 4: ' #endif",
			"[006] 5: ",
		})
	})
}

// A second #else, or an #elseifdef or #elseifndef after an #else, is an
// error: only the #endif can follow an #else. Earlier PNut-TS releases accepted
// them without a word; PNut-TS 1.55.13 stops at the line with "Expected #ENDIF".
func TestSecondElseIsExpectedEndif(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		line       string
	}{
		{"a second #else", "#ifdef A\n#else\n#else\n#endif\nPUB main()\n", "t.spin2:3:error:Expected #ENDIF"},
		{"#elseifdef after #else", "#ifdef A\n#else\n#elseifdef B\n#endif\nPUB main()\n", "t.spin2:3:error:Expected #ENDIF"},
		{"#elseifndef after #else", "#ifdef A\n#else\n#elseifndef B\n#endif\nPUB main()\n", "t.spin2:3:error:Expected #ENDIF"},
		{"after an #elseifdef too", "#ifdef A\n#elseifdef B\n#else\n  x\n#else\n#endif\n", "t.spin2:5:error:Expected #ENDIF"},
		{"in a nested conditional, and the outer one is untouched", "#ifdef A\n#ifdef B\n#else\n#else\n#endif\n#else\n#endif\n", "t.spin2:4:error:Expected #ENDIF"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := runText(t, tc.text)
			wantLines(t, "diagnostics", diagnostics(o.Result), []string{tc.line})
			if o.Err == nil || o.Err.Error() != "Preprocessing failed for [t.spin2]" {
				t.Errorf("Err = %v", o.Err)
			}
		})
	}
	t.Run("one #else after any number of #elseifdef is fine", func(t *testing.T) {
		o := runText(t, "#ifdef A\n#elseifdef B\n#elseifndef C\n#else\n#endif\n")
		if o.Err != nil || len(o.Diagnostics) != 0 {
			t.Errorf("Err = %v, diagnostics %v", o.Err, diagnostics(o.Result))
		}
	})
	t.Run("a second conditional after the first closed starts again", func(t *testing.T) {
		o := runText(t, "#ifdef A\n#else\n#endif\n#ifdef B\n#else\n#endif\n")
		if o.Err != nil || len(o.Diagnostics) != 0 {
			t.Errorf("Err = %v, diagnostics %v", o.Err, diagnostics(o.Result))
		}
	})
}

// Each line knows the file it came from, and the text of a line of a file is
// looked up by the number it has in that file. A DEBUG statement in an
// included file reads its own text, and one in the includer reads its own,
// whichever file the other line number is in.
func TestLinesCarryTheirFile(t *testing.T) {
	t.Run("the included file is named by its lines", func(t *testing.T) {
		o := run(t, testkit.Files{
			"top.spin2": "CON\n#include \"inc.spin2\"\nPUB main() | topvar\n  debug(udec(topvar))\n",
			"inc.spin2": "CON _clkfreq = 200_000_000\n\nPUB helper() | inchelp\n  debug(udec(inchelp))\n",
		}, "top.spin2")
		if o.Err != nil {
			t.Fatal(o.Err)
		}
		top := o.Doc
		inc := o.Docs[0] // the included file is complete first
		if inc.Base != "inc.spin2" || top.Base != "top.spin2" || o.Docs[1] != top {
			t.Fatalf("documents = %v, %v", inc.Spec(), top.Spec())
		}
		if top.ID == inc.ID {
			t.Fatalf("both documents are numbered %d", top.ID)
		}
		// Two lines of the includer, the five lines of the included file
		// (the last is empty, after its final newline), then three more of
		// the includer (the last empty too).
		for i, line := range top.Lines {
			want := top.ID
			if i >= 2 && i < 7 {
				want = inc.ID
			}
			if line.File != want {
				t.Errorf("line %d %q (number %d) is of file %d, want %d", i, line.Text, line.Num, line.File, want)
			}
		}
		if len(top.Lines) != 10 {
			t.Errorf("the document has %d lines, want 10", len(top.Lines))
		}
		// Line 4 is in both files. Taking the last line numbered 4 gave the
		// includer's text for the included file's DEBUG statement.
		if got := top.SourceLineAt(3, inc.ID).Text; got != "  debug(udec(inchelp))" {
			t.Errorf("line 4 of the included file reads %q", got)
		}
		if got := top.SourceLineAt(3, top.ID).Text; got != "  debug(udec(topvar))" {
			t.Errorf("line 4 of the including file reads %q", got)
		}
	})
	t.Run("an include at the end, whose empty last line has the number of a line before it", func(t *testing.T) {
		o := run(t, testkit.Files{
			"top.spin2": "CON _clkfreq = 200_000_000\nPUB main() | topvar\n  debug(udec(topvar))\n#include \"inc.spin2\"",
			"inc.spin2": "PUB helper() | inchelp\n  debug(udec(inchelp))\n",
		}, "top.spin2")
		if o.Err != nil {
			t.Fatal(o.Err)
		}
		top, inc := o.Doc, o.Docs[0]
		// The included file ends in a newline, so its line 3 is empty, and it
		// is a line numbered 3 after the includer's own.
		if got := top.SourceLineAt(2, top.ID).Text; got != "  debug(udec(topvar))" {
			t.Errorf("line 3 of the including file reads %q", got)
		}
		if got := top.SourceLineAt(1, inc.ID).Text; got != "  debug(udec(inchelp))" {
			t.Errorf("line 2 of the included file reads %q", got)
		}
		if got := top.SourceLineAt(2, inc.ID); got.Text != "" || got.Num != 3 {
			t.Errorf("line 3 of the included file = %+v, want its empty line", got)
		}
	})
	t.Run("a note the preprocessor adds is of the file it was added for", func(t *testing.T) {
		o := run(t, testkit.Files{
			"top.spin2": "#include \"inc.spin2\"\n#ifdef A\n#endif\n",
			"inc.spin2": "#ifdef A\n#endif\n",
		}, "top.spin2", defines("A"))
		inc := o.Docs[0]
		for _, line := range o.Doc.Lines {
			if len(line.Text) > 6 && line.Text[:6] == "' NOTE" && line.File != o.Doc.ID && line.File != inc.ID {
				t.Errorf("note %q is of file %d", line.Text, line.File)
			}
		}
	})
}

// A document is found again only by the file's path: two files of one name in
// two folders are two documents, and an object of that name is neither.
func TestSameNamedFilesInDifferentFoldersAreTwoFiles(t *testing.T) {
	t.Run("two includes", func(t *testing.T) {
		o := run(t, testkit.Files{
			"a/x.spin2": "PUB fa()\n",
			"b/x.spin2": "PUB fb()\n",
			"t.spin2":   "#include \"a/x.spin2\"\n#include \"b/x.spin2\"\nPUB main()\n",
		}, "t.spin2")
		if o.Err != nil {
			t.Fatalf("Err = %v %v", o.Err, diagnostics(o.Result))
		}
		var texts []string
		for _, l := range o.Doc.Lines {
			if len(l.Text) > 3 && l.Text[:3] == "PUB" {
				texts = append(texts, l.Text)
			}
		}
		wantLines(t, "methods", texts, []string{"PUB fa()", "PUB fb()", "PUB main()"})
		if len(o.Docs) != 3 {
			t.Errorf("%d documents were made, want 3", len(o.Docs))
		}
	})
	t.Run("an include and an object of the same name", func(t *testing.T) {
		// An include is text in its includer, never an object. The object "c"
		// is the file c.spin2 beside the top file, not a/c.spin2, which was
		// included, and no spelling of either path finds the include.
		o := run(t, testkit.Files{
			"a/c.spin2": "PUB incfn()\n",
			"c.spin2":   "CON K = 5\nPUB p()\n",
			"z.spin2":   "#include \"a/c.spin2\"\nOBJ\n  o : \"c\"\nPUB main() | v\n  v := o.K\n",
		}, "z.spin2")
		if o.Err != nil {
			t.Fatalf("Err = %v", o.Err)
		}
		tree := source.Tree{Root: o.Dir}
		for _, name := range []string{"c.spin2", "a/c.spin2", "./a/../a/c.spin2"} {
			if d, ok := o.Reg.Lookup(tree.Resolve(name)); ok {
				t.Errorf("%s was found as the object file %s", name, d.Path)
			}
		}
		inc := o.Docs[0]
		if got, ok := o.Reg.ByID(inc.ID); !ok || got != inc || inc.Dir != "a" {
			t.Errorf("the included file is not found by its ID: %v %v", got, ok)
		}
	})
}
