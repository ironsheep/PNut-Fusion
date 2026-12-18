package compile_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/linetable"
	"github.com/ironsheep/PNut-Fusion/internal/p2/compile"
	"github.com/ironsheep/PNut-Fusion/internal/p2/objfile"
	"github.com/ironsheep/PNut-Fusion/internal/p2/objlayout"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
	"github.com/ironsheep/PNut-Fusion/internal/preproc"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// files is a tree of source files, by name.
type files map[string]string

// built is the outcome of compiling a tree.
type built struct {
	res *compile.Result
	err error
	reg *source.Registry
}

// where names the file and line a compile error is reported at.
func (b built) where() (file string, line int) {
	e, ok := errors.AsType[*compile.Error](b.err)
	if !ok {
		return "", 0
	}
	doc, _ := b.reg.ByID(e.Pos.File)
	return doc.Base, e.Pos.Line
}

// diskObjects supplies the object files of a tree in a folder.
type diskObjects struct {
	tree source.Tree
	reg  *source.Registry
}

func (d *diskObjects) Find(name string) (string, error) {
	if !d.tree.Exists(name) {
		return "", source.ErrNotFound
	}
	return name, nil
}

func (d *diskObjects) Load(spec string) (compile.ObjectSource, error) {
	path := d.tree.Resolve(spec)
	doc, ok := d.reg.Lookup(path)
	if !ok {
		lines, err := d.tree.Load(spec)
		if err != nil {
			return compile.ObjectSource{}, err
		}
		res := preproc.Run(lines, preproc.Env{File: spec, Tree: d.tree, Registry: d.reg, Version: "test"})
		if res.Err != nil {
			return compile.ObjectSource{}, res.Err
		}
		d.reg.Add(res.Doc)
		doc = res.Doc
	}
	return compile.ObjectSource{Name: doc.Base, Source: doc, Lex: func() ([]token.Token, error) { return token.Lex(doc) }}, nil
}

// compileTree writes the files in a folder and compiles top, the plain build
// of it unless set changes the options, with its OBJ and FILE names searched
// for in the folder.
func compileTree(t testing.TB, fs files, top string, set ...func(*compile.Options)) built {
	t.Helper()
	dir := t.TempDir()
	for name, content := range fs {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	tree := source.Tree{Root: dir}
	reg := &source.Registry{}
	lines, err := tree.Load(top)
	if err != nil {
		t.Fatal(err)
	}
	res := preproc.Run(lines, preproc.Env{File: top, Tree: tree, Registry: reg, Version: "test",
		Clock: func() time.Time { return time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC) }})
	if res.Err != nil {
		t.Fatalf("preprocess: %v", res.Err)
	}
	reg.AddTop(res.Doc)
	toks, err := token.Lex(res.Doc)
	if err != nil {
		t.Fatalf("lex: %v", err)
	}
	s := compile.NewSession()
	opts := compile.Options{
		Source:  res.Doc,
		Objects: &diskObjects{tree: tree, reg: reg},
		DataFile: func(name string) (compile.DataFile, error) {
			data, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil {
				return compile.DataFile{}, source.ErrNotFound
			}
			return compile.DataFile{Path: filepath.Join(dir, name), Data: data, Readable: true}, nil
		},
	}
	for _, f := range set {
		f(&opts)
	}
	s.Configure(opts)
	out, err := s.Compile(toks)
	return built{res: out, err: err, reg: reg}
}

// mustCompile compiles the tree and fails the test if it does not compile.
func mustCompile(t testing.TB, fs files, top string, set ...func(*compile.Options)) *compile.Result {
	t.Helper()
	b := compileTree(t, fs, top, set...)
	if b.err != nil {
		file, line := b.where()
		t.Fatalf("compile: %v (%s:%d)", b.err, file, line)
	}
	return b.res
}

// numbered is a source of count lines, each the template with %d replaced by
// its number from first.
func numbered(template string, first, count int) string {
	var b strings.Builder
	for i := first; i < first+count; i++ {
		fmt.Fprintf(&b, template, i)
	}
	return b.String()
}

// The top object's own constants and structures are found by name in any case,
// each as the kind it is, and a name that is of another kind or of none is not.
func TestResultConstantAndStructSize(t *testing.T) {
	res := mustCompile(t, files{"top.spin2": "{Spin2_v45}\nCON\n  Size = 12\n  Scale = 1.5\n  STRUCT Pt(long x, long y)\nPUB go()\n"}, "top.spin2")
	for _, tc := range []struct {
		name string
		want int32
		ok   bool
	}{{"size", 12, true}, {"SIZE", 12, true}, {"pt", 0, false}, {"nothing", 0, false}} {
		if got, ok := res.Constant(tc.name); got != tc.want || ok != tc.ok {
			t.Errorf("Constant(%q) = %d, %v; want %d, %v", tc.name, got, ok, tc.want, tc.ok)
		}
	}
	for _, tc := range []struct {
		name string
		want int
		ok   bool
	}{{"pt", 8, true}, {"PT", 8, true}, {"size", 0, false}, {"nothing", 0, false}} {
		if got, ok := res.StructSize(tc.name); got != tc.want || ok != tc.ok {
			t.Errorf("StructSize(%q) = %d, %v; want %d, %v", tc.name, got, ok, tc.want, tc.ok)
		}
	}
}

// A DAT line's label may be followed by the member of a child object, and a
// member the child does not have is an error of the line.
func TestDatLabelBeforeAMissingObjectMember(t *testing.T) {
	got := compileTree(t, files{
		"top.spin2":   "OBJ\n  c : \"child\"\nDAT\nlbl c.nothing\n",
		"child.spin2": "PUB get()\n",
	}, "top.spin2")
	if got.err == nil || got.err.Error() != "No PUB method or DAT block found" {
		t.Errorf("error %v, want that the child has no such member", got.err)
	}
}

// A child's interface and the table of child instances are in the image as
// PNut lays them out: the parent's program starts with a pair of longs for
// the instance, the child's program offset from the parent's and its
// variables' offset, and the child's program, with its own tables, follows
// the parent's code.
func TestChildLinkedIntoItsParent(t *testing.T) {
	res := mustCompile(t, files{
		"top.spin2":   "OBJ\n  c : \"child\"\nVAR\n  long t\nPUB go() : r\n  r := c.get()\n",
		"child.spin2": "VAR\n  long v\nPUB get() : r\n  r := v + 12345\n",
	}, "top.spin2")
	f, err := objfile.Parse(res.Object())
	if err != nil {
		t.Fatal(err)
	}
	top, err := objlayout.Read(f.Program, 0)
	if err != nil {
		t.Fatal(err)
	}
	if top.Subs != 1 || top.Methods != 1 {
		t.Fatalf("top has %d children and %d methods, want 1 and 1", top.Subs, top.Methods)
	}
	rel, _ := top.SubOffset(f.Program, 0)
	child, err := objlayout.Read(f.Program, int(rel))
	if err != nil || child.Subs != 0 || child.Methods != 1 {
		t.Fatalf("child at %d: %+v, %v", rel, child, err)
	}
	if int(rel) != (top.Size+3)&^3 {
		t.Errorf("the child starts at %d, want the long after the parent's %d bytes", rel, top.Size)
	}
	if v := binary.LittleEndian.Uint32(f.Program[4:]); v != 8 {
		t.Errorf("the child's variables are at %d, want 8, after the parent's long and its own", v)
	}
	if f.VarSize != 16 {
		t.Errorf("the object's variables take %d bytes, want 16: its own 8 and the child's 8", f.VarSize)
	}
	if len(f.Program) != int(rel)+(child.Size+3)&^3 {
		t.Errorf("the program is %d bytes, want the parent's and the child's", len(f.Program))
	}
}

// The data a FILE statement names belongs to the object that names it.
// Two objects naming one data file each get its bytes. pnut-ts 1.55.13 gives
// the top, which names a.dat first, "AAAA" and then all of x.dat.
func TestDataFileIsPerObject(t *testing.T) {
	res := mustCompile(t, files{
		"top.spin2":   "OBJ\n  c : \"child\"\nPUB main()\n  c.go()\nDAT\n  ad FILE \"a.dat\"\n  xd2 FILE \"x.dat\"\n",
		"child.spin2": "PUB go()\nDAT\n  xd FILE \"x.dat\"\n",
		"x.dat":       "XXXXXXXX",
		"a.dat":       "AAAA",
	}, "top.spin2")
	obj := res.Object()
	if !bytes.Contains(obj, []byte("AAAAXXXXXXXX")) {
		t.Errorf("the top's data is not \"AAAA\" and then \"XXXXXXXX\"")
	}
	if bytes.Contains(obj, []byte("AAAAAAAA")) {
		t.Errorf("the top holds the bytes of a.dat in place of those of x.dat")
	}
	if n := bytes.Count(obj, []byte("XXXXXXXX")); n != 2 {
		t.Errorf("x.dat is in the object %d times, want 2: the child's and the top's", n)
	}
}

// An object's FILE data is loaded into a 24 MB buffer of its own before the
// object is assembled, so data that cannot fit it is refused there, at the
// end of the object's file, before the hub limit is met. Measured on pnut-ts:
// 23 files of 1 MB give "Hub address exceeds limit (m371)" at the first FILE
// line; 24 give "t.spin2:28:error:Child Object exceeds 24576KB (m490)".
func TestFileDataOverflowsItsBuffer(t *testing.T) {
	mb := strings.Repeat("\x00", 1<<20)
	tree := func(n int) files {
		fs := files{}
		var src strings.Builder
		src.WriteString("DAT\n  orgh\n")
		for i := 1; i <= n; i++ {
			fs[fmt.Sprintf("f%d.bin", i)] = mb
			fmt.Fprintf(&src, "  file \"f%d.bin\"\n", i)
		}
		src.WriteString("PUB go()\n")
		fs["t.spin2"] = src.String()
		return fs
	}
	for _, tc := range []struct {
		n    int
		msg  string
		line int
	}{
		{23, "Hub address exceeds limit (m371)", 3},
		{24, "Child Object exceeds 24576KB (m490)", 28},
	} {
		b := compileTree(t, tree(tc.n), "t.spin2")
		if b.err == nil || b.err.Error() != tc.msg {
			t.Errorf("%d MB: error %v, want %q", tc.n, b.err, tc.msg)
			continue
		}
		if _, line := b.where(); line != tc.line {
			t.Errorf("%d MB: error at line %d, want %d", tc.n, line, tc.line)
		}
	}
}

// The FILE data of an object loads after its children are compiled: of a
// parent whose data overflows its buffer and a child that fails, the child's
// error is the one reported.
func TestFileDataOfTheParentLoadsAfterTheChildren(t *testing.T) {
	fs := files{"child.spin2": "PUB go()\n  return nosuchname\n"}
	var top strings.Builder
	top.WriteString("OBJ\n  c : \"child\"\nDAT\n  orgh\n")
	for i := 1; i <= 24; i++ {
		fs[fmt.Sprintf("f%d.bin", i)] = strings.Repeat("\x00", 1<<20)
		fmt.Fprintf(&top, "  file \"f%d.bin\"\n", i)
	}
	top.WriteString("PUB go()\n  c.go()\n")
	fs["top.spin2"] = top.String()
	b := compileTree(t, fs, "top.spin2")
	if b.err == nil {
		t.Fatal("no error")
	}
	if file, _ := b.where(); file != "child.spin2" {
		t.Errorf("error %v in %s, want the child's, in child.spin2", b.err, file)
	}
}

// A line of an #include file that the preprocessor changed reads, through an
// annotation given no document finder, as it was written in its file, and not
// as the preprocessor passed it on or as the comment it keeps of the original.
func TestAnnotationTextOfAChangedIncludeLine(t *testing.T) {
	res := mustCompile(t, files{
		"top.spin2": "#include \"inc.spin2\"\nPUB main()\n  go()\n",
		"inc.spin2": "#define K 7\nPUB go() | a\n  a := K\n",
	}, "top.spin2", func(o *compile.Options) { o.Lines = true })
	if res.Lines == nil {
		t.Fatal("no line table")
	}
	top := res.Lines.Sources[0].ID
	inc := -1
	for _, r := range res.Lines.Records {
		if r.Kind == linetable.Source && r.File != top && r.Line == 3 {
			inc = r.File
		}
	}
	if inc < 0 {
		t.Fatalf("no record of line 3 of the include:\n%v", res.Lines.Records)
	}
	a := res.Annotation(nil)
	if got, ok := a.Text(inc, 3); !ok || got != "  a := K" {
		t.Errorf("Text(%d, 3) = %q, %v; want %q", inc, got, ok, "  a := K")
	}
}

// The forms of a program are those of every object linked in it, each once
// however many parents an object has.
func TestFormsOfAnObjectTree(t *testing.T) {
	res := mustCompile(t, files{
		"top.spin2":  "OBJ\n  a : \"mid\"\n  b : \"leaf\"\nPUB main() | x\n  x := 5-1\n  a.go()\n",
		"mid.spin2":  "OBJ\n  b : \"leaf\"\nPUB go() : r\n  r := 2*3\n",
		"leaf.spin2": "PUB go() : r\n  r := 1+2\n",
	}, "top.spin2", func(o *compile.Options) { o.Forms = true })
	var got []string
	for _, k := range res.Forms {
		if k.Kind == langform.Operator && strings.HasPrefix(k.Form, "folded") {
			got = append(got, k.Name)
		}
	}
	if want := []string{"*", "+", "-"}; !slices.Equal(got, want) {
		t.Errorf("operators %q, want %q", got, want)
	}
}

// The address of a method of an object, and of one of an object of an array.
func TestFormsOfAnObjectsMethodAddress(t *testing.T) {
	for address, want := range map[string]string{
		"@a.go":    symbols.AtObjectMethod,
		"@b.go":    symbols.AtObjectMethod,
		"@b[x].go": symbols.AtIndexMethod,
	} {
		res := mustCompile(t, files{
			"top.spin2":  "OBJ\n  a : \"leaf\"\n  b[2] : \"leaf\"\nPUB main() | x\n  x := " + address + "\n",
			"leaf.spin2": "PUB go() : r\n  r := 1\n",
		}, "top.spin2", func(o *compile.Options) { o.Forms = true })
		var got []string
		for _, k := range res.Forms {
			if k.Name == "@" && k.Form != "" {
				got = append(got, k.Form)
			}
		}
		if !slices.Equal(got, []string{want}) {
			t.Errorf("%s: got %q, want %q", address, got, want)
		}
	}
}

// An OBJ line uses the names its count is made of. Those of a constant it sets
// are not known to be used, and those of the child's own value for the constant
// are not, nor those of a line the preprocessor leaves out.
func TestNamesOfAnObjectLine(t *testing.T) {
	res := mustCompile(t, files{
		"top.spin2":  "OBJ\n  a[1 << 1] : \"leaf\" | SIZE = 3 - 1\nPUB main()\n  a.go()\n#ifdef NOSUCH\n  waitms(1)\n#endif\n",
		"leaf.spin2": "CON\n  SIZE = P_HIGH_FAST\nPUB go() : r\n  r := SIZE\n",
	}, "top.spin2", func(o *compile.Options) { o.Forms = true })
	var got []string
	for _, k := range res.Forms {
		if k.Form == "" && k.Kind != langform.Separator {
			got = append(got, k.Name)
		}
	}
	if want := []string{":=", "<<", "CON", "OBJ", "PUB"}; !slices.Equal(got, want) {
		t.Errorf("names %q, want %q", got, want)
	}
}

// The listing reports PNut's total of the bytes the distiller
// removed, from the top's image and from the image of every object compiled
// below it, as the "Redundant OBJ bytes removed" lines of the corpus
// listings show (OBJ spin_test15: 140, the top's 92 and its children's 32
// and 16). Nothing that was never duplicated is counted.
func TestRemovedBytesTotalEveryObjectCompiled(t *testing.T) {
	g := "PUB go()\n  return\n"
	f, err := objfile.Parse(mustCompile(t, files{"g.spin2": g}, "g.spin2").Object())
	if err != nil {
		t.Fatal(err)
	}
	gSize := len(f.Program)
	for _, tc := range []struct {
		name string
		fs   files
		want int
	}{
		{"nothing shared", files{
			"top.spin2": "OBJ\n  a : \"a\"\n  b : \"b\"\nPUB main()\n  a.go()\n  b.go()\n",
			"a.spin2":   "OBJ\n  g : \"g\"\nPUB go()\n  g.go()\n",
			"b.spin2":   "PUB go() : r\n  r := 2\n",
			"g.spin2":   g,
		}, 0},
		{"a child declaring a child twice", files{
			"top.spin2": "OBJ\n  c : \"c\"\nPUB main()\n  c.go()\n",
			"c.spin2":   "OBJ\n  g1 : \"g\"\n  g2 : \"g\"\nPUB go()\n  g1.go()\n  g2.go()\n",
			"g.spin2":   g,
		}, gSize},
		{"the top declaring a child twice", files{
			"top.spin2": "OBJ\n  g1 : \"g\"\n  g2 : \"g\"\nPUB main()\n  g1.go()\n  g2.go()\n",
			"g.spin2":   g,
		}, gSize},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := mustCompile(t, tc.fs, "top.spin2").Listing.RemovedBytes; got != tc.want {
				t.Errorf("%d bytes removed, want %d", got, tc.want)
			}
		})
	}
}
