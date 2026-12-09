package source_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// A document whose line 4 is in both the file itself (ID 0) and a file it
// includes (ID 1), as a top file holding an #include does.
func twoFileDocument() *source.Document {
	return &source.Document{
		ID:   0,
		Dir:  ".",
		Base: "top.spin2",
		Lines: []source.Line{
			{Text: "CON", Num: 1, File: 0},
			{Text: "' #include \"inc.spin2\"", Num: 2, File: 0},
			{Text: "PUB helper() | inchelp", Num: 1, File: 1},
			{Text: "  debug(udec(inchelp))", Num: 2, File: 1},
			{Text: "", Num: 3, File: 1},
			{Text: "PUB main() | topvar", Num: 3, File: 0},
			{Text: "  debug(udec(topvar))", Num: 4, File: 0},
		},
	}
}

func TestDocumentLineAt(t *testing.T) {
	d := twoFileDocument()
	if got := d.LineAt(3); got.Text != "  debug(udec(inchelp))" || got.Num != 2 || got.File != 1 {
		t.Errorf("LineAt(3) = %+v", got)
	}
	for _, i := range []int{-1, 7, 100} {
		if got := d.LineAt(i); got != (source.Line{Num: -1, File: -1}) {
			t.Errorf("LineAt(%d) = %+v, want the empty line numbered -1", i, got)
		}
	}
	if d.LineCount() != 7 {
		t.Errorf("LineCount = %d, want 7", d.LineCount())
	}
	if got := d.Spec(); got != "top.spin2" {
		t.Errorf("Spec = %q", got)
	}
}

func TestLastLineNumberIsTheLastLinesOwn(t *testing.T) {
	d := twoFileDocument()
	if got := d.LastLineNumber(); got != 4 {
		t.Errorf("LastLineNumber = %d, want 4", got)
	}
	d.Lines = append(d.Lines, source.Line{Text: "tail", Num: 2, File: 1})
	if got := d.LastLineNumber(); got != 2 {
		t.Errorf("with an included line last, LastLineNumber = %d, want 2", got)
	}
	if got := (&source.Document{}).LastLineNumber(); got != 0 {
		t.Errorf("no lines: LastLineNumber = %d, want 0", got)
	}
}

// TestSourceLineAtKeepsFilesApart is the line map of an included file: two
// files can have a line of the same number, and the text of a DEBUG
// statement must come from the file it was written in.
func TestSourceLineAtKeepsFilesApart(t *testing.T) {
	d := twoFileDocument()
	for _, tc := range []struct {
		index, file int
		want        string
	}{
		{1, 0, "' #include \"inc.spin2\""},
		{1, 1, "  debug(udec(inchelp))"}, // line 2 of the included file
		{2, 0, "PUB main() | topvar"},    // line 3 of the top file, not the included file's empty line 3
		{2, 1, ""},
		{3, 0, "  debug(udec(topvar))"},
	} {
		got := d.SourceLineAt(tc.index, tc.file)
		if got.Text != tc.want || (tc.want != "" && got.File != tc.file) {
			t.Errorf("SourceLineAt(%d, file %d) = %+v, want text %q", tc.index, tc.file, got, tc.want)
		}
	}
	// Line 4 of the file with ID 1 does not exist, and is not line 4 of
	// the other file.
	if got := d.SourceLineAt(3, 1); got != (source.Line{Num: -1, File: -1}) {
		t.Errorf("SourceLineAt(3, 1) = %+v, want the empty line", got)
	}
	for _, i := range []int{-1, 4, 50} {
		if got := d.SourceLineAt(i, 0); got != (source.Line{Num: -1, File: -1}) {
			t.Errorf("SourceLineAt(%d, 0) = %+v, want the empty line", i, got)
		}
	}
}

// TestSourceLineAtRefusesNumbersPastTheLastLine keeps PNut-TS's bound: a
// line is looked up only if its number is below that of the document's last
// line, which is the number the last line has in its own file. A document
// ending in the lines of an included file, whose numbers are smaller, has
// no line past them. This is how PNut-TS reads it; whether it should is for
// its owner.
func TestSourceLineAtRefusesNumbersPastTheLastLine(t *testing.T) {
	d := &source.Document{Lines: []source.Line{
		{Text: "PUB main()", Num: 1, File: 0},
		{Text: "' #include \"inc\"", Num: 2, File: 0},
		{Text: "x", Num: 1, File: 1},
	}}
	if got := d.SourceLineAt(1, 0); got != (source.Line{Num: -1, File: -1}) {
		t.Errorf("SourceLineAt(1, 0) = %+v, want the empty line", got)
	}
	if got := d.SourceLineAt(0, 0); got.Text != "PUB main()" {
		t.Errorf("SourceLineAt(0, 0) = %+v", got)
	}
}

// TestSourceLineAtTakesTheLastOfSeveral: a line the preprocessor changed is
// in the document twice, as a comment of what was written and then as what it
// became. The later one is the line.
func TestSourceLineAtTakesTheLastOfSeveral(t *testing.T) {
	d := &source.Document{Lines: []source.Line{
		{Text: "' x = ONE", Num: 1, File: 0},
		{Text: "x = 5", Num: 1, File: 0},
		{Text: "y", Num: 2, File: 0},
	}}
	if got := d.SourceLineAt(0, 0); got.Text != "x = 5" {
		t.Errorf("SourceLineAt(0, 0) = %q, want the substituted line", got.Text)
	}
}

// TestRegistryFindsAFileByItsPath is the loader of documents: a document is
// reused only for the file at the same path.
func TestRegistryFindsAFileByItsPath(t *testing.T) {
	var reg source.Registry
	a := &source.Document{ID: reg.NewID(), Base: "x.spin2", Path: "/p/a/x.spin2"}
	b := &source.Document{ID: reg.NewID(), Base: "x.spin2", Path: "/p/b/x.spin2"}
	reg.Add(a)
	reg.Add(b)
	if got, ok := reg.Lookup("/p/a/x.spin2"); !ok || got != a {
		t.Errorf("Lookup(a/x) = %v, %v; want a", got, ok)
	}
	if got, ok := reg.Lookup("/p/b/x.spin2"); !ok || got != b {
		t.Errorf("Lookup(b/x) = %v, %v; want b", got, ok)
	}
	// An object named "x", which is the file x.spin2 beside the top file, is
	// neither of them.
	if _, ok := reg.Lookup("/p/x.spin2"); ok {
		t.Error("Lookup found a document for a path nothing was registered at")
	}
	if len(reg.Documents()) != 2 {
		t.Errorf("Documents = %d, want 2", len(reg.Documents()))
	}
}

func TestRegistryIgnoresASecondDocumentForAPath(t *testing.T) {
	var reg source.Registry
	first := &source.Document{ID: reg.NewID(), Path: "/p/x.spin2"}
	again := &source.Document{ID: reg.NewID(), Path: "/p/x.spin2"}
	reg.Add(first)
	reg.Add(again)
	if got, _ := reg.Lookup("/p/x.spin2"); got != first {
		t.Error("the second document replaced the first")
	}
	if len(reg.Documents()) != 1 {
		t.Errorf("Documents = %d, want 1", len(reg.Documents()))
	}
}

func TestRegistryPutsTheTopFileFirstAndNumbersFromZero(t *testing.T) {
	var reg source.Registry
	inc := &source.Document{ID: 1, Path: "/p/inc.spin2"}
	top := &source.Document{ID: 0, Path: "/p/top.spin2"}
	if id := reg.NewID(); id != 0 {
		t.Errorf("first ID = %d, want 0", id)
	}
	if id := reg.NewID(); id != 1 {
		t.Errorf("second ID = %d, want 1", id)
	}
	reg.Add(inc)
	reg.AddTop(top)
	docs := reg.Documents()
	if len(docs) != 2 || docs[0] != top || docs[1] != inc {
		t.Errorf("Documents = %v, want the top file then the included one", docs)
	}
	if got, ok := reg.ByID(1); !ok || got != inc {
		t.Errorf("ByID(1) = %v, %v", got, ok)
	}
	if _, ok := reg.ByID(9); ok {
		t.Error("ByID found a document that was never added")
	}
}

func TestLocateSearchOrders(t *testing.T) {
	root := t.TempDir()
	write := func(name string) {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// The same name in every place a search can look.
	write("here/n.spin2")
	write("lib/n.spin2")
	write("inc1/n.spin2")
	write("inc2/n.spin2")
	write("inc2/only2.spin2")
	write("here/data.bin")
	write("inc2/data2.bin")
	write("upper/N.SPIN2")
	files := source.Tree{Root: root}
	at := func(name string) string { return filepath.Join(root, name) }
	roots := source.Roots{Folder: at("here"), Library: at("lib"), Includes: []string{at("inc1"), at("inc2")}}

	for _, tc := range []struct {
		name string
		kind source.Kind
		file string
		want string
	}{
		// #include: the -I folders in order, then the including file's folder.
		{"include prefers -I over the including folder", source.Include, "n.spin2", "inc1/n.spin2"},
		{"include falls to the later -I folder", source.Include, "only2.spin2", "inc2/only2.spin2"},
		// OBJ: the compile's folder, then the library, then the -I folders.
		{"object prefers the compile's folder", source.Object, "n.spin2", "here/n.spin2"},
		{"object finds a file only in an -I folder", source.Object, "only2.spin2", "inc2/only2.spin2"},
		// FILE: the same places, and any name.
		{"data file in the compile's folder", source.Data, "data.bin", "here/data.bin"},
		{"data file in an -I folder", source.Data, "data2.bin", "inc2/data2.bin"},
	} {
		got, err := source.Locate(tc.kind, roots, tc.file, files)
		if err != nil || got != exact(at(tc.want)) {
			t.Errorf("%s: Locate(%q) = %+v, %v; want %q", tc.name, tc.file, got, err, at(tc.want))
		}
	}

	// The library is searched before an -I folder.
	lib := source.Roots{Folder: at("none"), Library: at("lib"), Includes: []string{at("inc1")}}
	if got, err := source.Locate(source.Object, lib, "n.spin2", files); err != nil || got != exact(at("lib/n.spin2")) {
		t.Errorf("object: Locate = %+v, %v; want lib/n.spin2", got, err)
	}
	// An #include does not look in the library.
	if got, err := source.Locate(source.Include, lib, "n.spin2", files); err != nil || got != exact(at("inc1/n.spin2")) {
		t.Errorf("include: Locate = %+v, %v; want inc1/n.spin2", got, err)
	}
	// A relative -I folder is relative to the compile's folder for an object.
	rel := source.Roots{Folder: root, Includes: []string{"inc2"}}
	if got, err := source.Locate(source.Object, rel, "only2.spin2", files); err != nil || got != exact(at("inc2/only2.spin2")) {
		t.Errorf("object, relative -I: Locate = %+v, %v; want inc2/only2.spin2", got, err)
	}
	noInc := source.Roots{Folder: at("none"), Library: at("lib")}
	if _, err := source.Locate(source.Include, noInc, "n.spin2", files); !errors.Is(err, source.ErrNotFound) {
		t.Errorf("an #include found a file in the library (%v)", err)
	}
	// Only a .spin2 name is searched for as an include or an object, in any
	// case; a data file may be any name.
	if _, err := source.Locate(source.Include, roots, "n.txt", files); !errors.Is(err, source.ErrNotFound) {
		t.Errorf("an #include of a name that does not end in .spin2 was searched for (%v)", err)
	}
	if _, err := source.Locate(source.Object, roots, "data.bin", files); !errors.Is(err, source.ErrNotFound) {
		t.Errorf("an object named data.bin was searched for (%v)", err)
	}
	upper := source.Roots{Includes: []string{at("upper")}}
	if got, err := source.Locate(source.Include, upper, "N.SPIN2", files); err != nil || got != exact(at("upper/N.SPIN2")) {
		t.Errorf("an upper-case .SPIN2 name: Locate = %+v, %v", got, err)
	}
}

// exact is a file found by the spelling the program gave it.
func exact(spec string) source.Found { return source.Found{Spec: spec, Path: spec} }

func TestLocateSkipsAnIncludeFolderThatDoesNotExist(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "x.spin2"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	files := source.Tree{Root: root}
	// The folder must exist for a search to join a name onto it, so a name
	// that climbs out of a missing folder is not found by way of it.
	roots := source.Roots{Includes: []string{"missing"}}
	if got, err := source.Locate(source.Include, roots, "../x.spin2", files); !errors.Is(err, source.ErrNotFound) {
		t.Errorf("found %+v through a folder that does not exist (%v)", got, err)
	}
	// An object's compile folder need not exist as a folder to be tried.
	obj := source.Roots{Folder: "missing"}
	if got, err := source.Locate(source.Object, obj, "../x.spin2", files); err != nil || got != exact("x.spin2") {
		t.Errorf("object: Locate = %+v, %v; want x.spin2", got, err)
	}
}
