package source_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// caseSensitiveDir returns a new empty folder whose file system tells names
// apart by letter case, and skips the test when the host's temporary folder
// does not: there, every spelling of a name is one file, and a lookup that
// ignores case cannot be told from one that does not.
func caseSensitiveDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	probe := filepath.Join(dir, "case-probe")
	if err := os.WriteFile(probe, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "CASE-PROBE")); err == nil {
		t.Skipf("the temporary folder %s ignores letter case, so it cannot hold names that differ only in case", dir)
	}
	if err := os.Remove(probe); err != nil {
		t.Fatal(err)
	}
	return dir
}

// makeFiles writes an empty file at each slash-separated name under dir.
func makeFiles(t *testing.T, dir string, names ...string) {
	t.Helper()
	for _, name := range names {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// foldSearch is one search a program's file names go through: its kind, the
// roots that make it look in a folder, the extension its names carry, and
// how it joins the folder to a name.
type foldSearch struct {
	name  string
	kind  source.Kind
	roots func(dir string) source.Roots
	ext   string
	join  func(dir, name string) string
}

func pnutRoots(dir string) source.Roots { return source.Roots{Folder: dir, Includes: []string{dir}} }

func openSpinRoots(dir string) source.Roots {
	return source.Roots{Order: source.OpenSpin, Includes: []string{dir}}
}

func rawJoin(dir, name string) string { return dir + "/" + name }

func pnutJoin(dir, name string) string { return filepath.Join(dir, name) }

var foldSearches = []foldSearch{
	{"P2 OBJ", source.Object, pnutRoots, ".spin2", pnutJoin},
	{"P2 #include", source.Include, pnutRoots, ".spin2", pnutJoin},
	{"P2 DAT FILE", source.Data, pnutRoots, ".bin", pnutJoin},
	{"P1 OBJ", source.Object, openSpinRoots, ".spin", rawJoin},
	{"P1 #include", source.Include, openSpinRoots, ".spin", rawJoin},
	{"P1 DAT FILE", source.Data, openSpinRoots, ".bin", rawJoin},
}

func TestLocateFindsANameSpeltInAnotherCase(t *testing.T) {
	for _, s := range foldSearches {
		t.Run(s.name, func(t *testing.T) {
			dir := caseSensitiveDir(t)
			makeFiles(t, dir, "tv_text"+s.ext)
			got, err := source.Locate(s.kind, s.roots(dir), "TV_Text"+s.ext, source.Tree{})
			// Named as the program wrote it, opened as the folder spells it.
			want := source.Found{Spec: s.join(dir, "TV_Text"+s.ext), Path: s.join(dir, "tv_text"+s.ext)}
			if err != nil || got != want {
				t.Errorf("Locate(TV_Text%s) = %+v, %v; want %+v", s.ext, got, err, want)
			}
		})
	}
}

func TestLocatePrefersTheExactSpelling(t *testing.T) {
	for _, s := range foldSearches {
		t.Run(s.name, func(t *testing.T) {
			dir := caseSensitiveDir(t)
			makeFiles(t, dir, "TV"+s.ext, "tv"+s.ext)
			got, err := source.Locate(s.kind, s.roots(dir), "TV"+s.ext, source.Tree{})
			if want := exact(s.join(dir, "TV"+s.ext)); err != nil || got != want {
				t.Errorf("Locate(TV%s) = %+v, %v; want %+v", s.ext, got, err, want)
			}
		})
	}
}

func TestLocateRefusesToChooseAmongSpellings(t *testing.T) {
	for _, s := range foldSearches {
		t.Run(s.name, func(t *testing.T) {
			dir := caseSensitiveDir(t)
			makeFiles(t, dir, "tV"+s.ext, "Tv"+s.ext)
			got, err := source.Locate(s.kind, s.roots(dir), "TV"+s.ext, source.Tree{})
			amb, ok := errors.AsType[*source.AmbiguousError](err)
			if !ok {
				t.Fatalf("Locate(TV%s) = %+v, %v; want an *AmbiguousError", s.ext, got, err)
			}
			if amb.Name != "TV"+s.ext {
				t.Errorf("the error names %q; want %q", amb.Name, "TV"+s.ext)
			}
			// Sorted by byte, so the same on every host whatever order the
			// folder lists them in.
			if want := []string{"Tv" + s.ext, "tV" + s.ext}; !slices.Equal(amb.Matches, want) {
				t.Errorf("the error names %q; want %q", amb.Matches, want)
			}
			// The candidates are named as the folder spells them: they are
			// what the author must rename.
			want := "File [TV" + s.ext + "] is ambiguous: " + filepath.Join(dir, "Tv"+s.ext) + " and " +
				filepath.Join(dir, "tV"+s.ext) + " differ from it only in letter case"
			if err.Error() != want {
				t.Errorf("message %q\nwant    %q", err.Error(), want)
			}
		})
	}
}

func TestLocateFoldsEachPlaceInTurn(t *testing.T) {
	dir := caseSensitiveDir(t)
	makeFiles(t, dir, "first/tv.spin2", "second/TV.spin2", "third/Tv.spin2", "third/tV.spin2", "fourth/TV.spin2")
	at := func(name string) string { return filepath.Join(dir, filepath.FromSlash(name)) }
	// A spelling in another case in an earlier place is found before the
	// exact spelling in a later one, as a file system that ignores case
	// would find it.
	roots := source.Roots{Includes: []string{at("first"), at("second")}}
	got, err := source.Locate(source.Include, roots, "TV.spin2", source.Tree{})
	if err != nil || got.Path != at("first/tv.spin2") {
		t.Errorf("Locate = %+v, %v; want first/tv.spin2", got, err)
	}
	// Two spellings in a place end the search there, with no guess and no
	// look at a later place.
	roots = source.Roots{Includes: []string{at("third"), at("fourth")}}
	if _, err := source.Locate(source.Include, roots, "TV.spin2", source.Tree{}); !isAmbiguous(err) {
		t.Errorf("Locate = %v; want an *AmbiguousError from the third folder", err)
	}
	// A place with no spelling of the name passes the search on.
	roots = source.Roots{Includes: []string{at("first"), at("fourth")}}
	got, err = source.Locate(source.Include, roots, "Tv.SPIN2", source.Tree{})
	if err != nil || got.Path != at("first/tv.spin2") {
		t.Errorf("Locate = %+v, %v; want first/tv.spin2", got, err)
	}
	if _, err := source.Locate(source.Include, roots, "other.spin2", source.Tree{}); !errors.Is(err, source.ErrNotFound) {
		t.Errorf("Locate(other.spin2) = %v; want ErrNotFound", err)
	}
}

func TestLocateFoldsEveryElementOfAName(t *testing.T) {
	dir := caseSensitiveDir(t)
	makeFiles(t, dir, "lib/Sub/data.bin", "lib/x/aB/a.bin", "lib/x/Ab/b.bin")
	at := func(name string) string { return filepath.Join(dir, filepath.FromSlash(name)) }
	roots := source.Roots{Folder: at("lib")}
	// The folder element is spelt as its parent spells it.
	got, err := source.Locate(source.Data, roots, "SUB/DATA.BIN", source.Tree{})
	if want := (source.Found{Spec: at("lib/SUB/DATA.BIN"), Path: at("lib/Sub/data.bin")}); err != nil || got != want {
		t.Errorf("Locate(SUB/DATA.BIN) = %+v, %v; want %+v", got, err, want)
	}
	// ".." keeps its meaning and is not looked up.
	got, err = source.Locate(source.Data, roots, "sub/../SUB/Data.bin", source.Tree{})
	if err != nil || got.Path != at("lib/Sub/data.bin") || got.Spec != at("lib/SUB/Data.bin") {
		t.Errorf("Locate(sub/../SUB/Data.bin) = %+v, %v; want lib/Sub/data.bin", got, err)
	}
	// Two spellings of a folder are as ambiguous as two of a file, and the
	// error names the whole name and the folders.
	_, err = source.Locate(source.Data, roots, "x/AB/c.bin", source.Tree{})
	amb, ok := errors.AsType[*source.AmbiguousError](err)
	if !ok || amb.Name != "x/AB/c.bin" || amb.Dir != at("lib/x") || !slices.Equal(amb.Matches, []string{"Ab", "aB"}) {
		t.Errorf("Locate(x/AB/c.bin) = %v; want an *AmbiguousError naming Ab and aB in lib/x", err)
	}
}

func TestLocateLeavesAnExactNameAsItIs(t *testing.T) {
	dir := caseSensitiveDir(t)
	makeFiles(t, dir, "here/n.spin2")
	files := source.Tree{Root: dir}
	want := filepath.FromSlash("here/n.spin2")
	// The spec is the folder joined to the name as given, with the
	// normalising of the join, as it was before case was ignored.
	roots := source.Roots{Folder: "here/./"}
	if got, err := source.Locate(source.Object, roots, ".//n.spin2", files); err != nil || got != exact(want) {
		t.Errorf("Locate = %+v, %v; want %q", got, err, want)
	}
	// An element that ".." takes back is not looked for, so it need not be
	// there, as the join never asked for it.
	if got, err := source.Locate(source.Object, roots, "nothing/../n.spin2", files); err != nil || got != exact(want) {
		t.Errorf("Locate(nothing/../n.spin2) = %+v, %v; want %q", got, err, want)
	}
	got, err := source.Locate(source.Object, roots, "nothing/../N.spin2", files)
	if err != nil || got.Path != want || got.Spec != filepath.FromSlash("here/N.spin2") {
		t.Errorf("Locate(nothing/../N.spin2) = %+v, %v; want %q", got, err, want)
	}
}

// An OpenSpin search tries the name as it is in the working folder, then each
// folder of its list in turn, joined with a "/" and nothing resolved, and never
// the folder of the file that names it.
func TestLocateOpenSpinOrder(t *testing.T) {
	dir := caseSensitiveDir(t)
	makeFiles(t, dir, "x.spin", "lib1/x.spin", "lib1/y.spin", "lib2/y.spin", "lib2/z.spin", "sub/w.spin", "note.txt")
	files := source.Tree{Root: dir}
	roots := source.Roots{Order: source.OpenSpin, Includes: []string{"lib1", "lib2"}}
	for _, tc := range []struct {
		kind             source.Kind
		name, spec, path string
	}{
		{source.Object, "x.spin", "x.spin", "x.spin"},                // the working folder first
		{source.Object, "y.spin", "lib1/y.spin", "lib1/y.spin"},      // then the folders in the order given
		{source.Object, "z.spin", "lib2/z.spin", "lib2/z.spin"},      // the later folder
		{source.Include, "note.txt", "note.txt", "note.txt"},         // an #include names any file
		{source.Data, "note.txt", "note.txt", "note.txt"},            // and so does a FILE
		{source.Object, "LIB2/Z.spin", "LIB2/Z.spin", "lib2/z.spin"}, // a folder in the name is folded too
		{source.Object, "Y.spin", "lib1/Y.spin", "lib1/y.spin"},      // in each folder of the list
	} {
		got, err := source.Locate(tc.kind, roots, tc.name, files)
		if want := (source.Found{Spec: tc.spec, Path: tc.path}); err != nil || got != want {
			t.Errorf("Locate(%q) = %+v, %v; want %+v", tc.name, got, err, want)
		}
	}
	// ".spin" is looked for as OpenSpin looks for it, in that case: the
	// compiler adds it to a name that has none.
	if _, err := source.Locate(source.Object, roots, "Z.SPIN", files); !errors.Is(err, source.ErrNotFound) {
		t.Errorf("an OpenSpin OBJ of Z.SPIN was searched for (%v)", err)
	}
	// A folder is joined as written, with nothing resolved.
	slash := source.Roots{Order: source.OpenSpin, Includes: []string{"lib1/"}}
	if got, err := source.Locate(source.Object, slash, "y.spin", files); err != nil || got != exact("lib1//y.spin") {
		t.Errorf("Locate through lib1/ = %+v, %v; want lib1//y.spin", got, err)
	}
	// The folder of the compile's file is not looked in unless it is in the
	// list, and an OBJ names only a file with ".spin" in its name.
	if _, err := source.Locate(source.Object, source.Roots{Order: source.OpenSpin, Folder: "sub"}, "w.spin", files); !errors.Is(err, source.ErrNotFound) {
		t.Errorf("an OpenSpin search looked in Folder (%v)", err)
	}
	if _, err := source.Locate(source.Object, roots, "note.txt", files); !errors.Is(err, source.ErrNotFound) {
		t.Errorf("an OpenSpin OBJ of note.txt was searched for (%v)", err)
	}
	// ".." is a folder the file system climbs out of, so the folder before it
	// must be there, as it must for OpenSpin.
	if _, err := source.Locate(source.Object, roots, "nothing/../x.spin", files); !errors.Is(err, source.ErrNotFound) {
		t.Errorf("found nothing/../x.spin through a folder that is not there (%v)", err)
	}
	if got, err := source.Locate(source.Object, roots, "lib1/../X.spin", files); err != nil || got.Path != "lib1/../x.spin" {
		t.Errorf("Locate(lib1/../X.spin) = %+v, %v; want it opened as lib1/../x.spin", got, err)
	}
}

// LocateAs says the name a file was found by, below the folder it was found in,
// spelt as that folder spells it: a PNut search leaves out "." and ".." where
// it has to respell the name, and an OpenSpin search keeps the name as written.
func TestLocateAsNamesTheFileBelowThePlaceItWasFoundIn(t *testing.T) {
	dir := caseSensitiveDir(t)
	makeFiles(t, dir, "inc/Deep/Thing.spin2", "lib/Other.spin2")
	files := source.Tree{Root: dir}
	pnut := source.Roots{Folder: dir, Library: filepath.Join(dir, "lib"), Includes: []string{filepath.Join(dir, "inc")}}
	for _, tc := range []struct {
		kind  source.Kind
		roots source.Roots
		name  string
		rel   string
	}{
		{source.Include, pnut, "deep/THING.spin2", "Deep/Thing.spin2"},
		{source.Include, pnut, "inc/Deep/../deep/THING.spin2", "inc/Deep/Thing.spin2"},
		{source.Object, pnut, "other.spin2", "Other.spin2"},
		{source.Include, source.Roots{Order: source.OpenSpin, Includes: []string{filepath.Join(dir, "inc")}}, "deep/./THING.spin2", "Deep/./Thing.spin2"},
	} {
		got, err := source.LocateAs(tc.kind, tc.roots, tc.name, files)
		if err != nil || got.Rel != tc.rel {
			t.Errorf("LocateAs(%q) = %q, %v; want the name %q", tc.name, got.Rel, err, tc.rel)
		}
	}
}

// A name with a separator first is read below the folder, and a separator last
// is kept, each element spelt as the folder above it spells it.
func TestLocateKeepsTheSeparatorsAtTheEndsOfAName(t *testing.T) {
	dir := caseSensitiveDir(t)
	makeFiles(t, dir, "lib/Sub/data.bin")
	at := func(name string) string { return filepath.Join(dir, filepath.FromSlash(name)) }
	roots := source.Roots{Folder: at("lib")}
	got, err := source.Locate(source.Data, roots, "/SUB/DATA.BIN", source.Tree{})
	if err != nil || got.Path != at("lib/Sub/data.bin") {
		t.Errorf("Locate(/SUB/DATA.BIN) = %+v, %v; want lib/Sub/data.bin", got, err)
	}
	got, err = source.Locate(source.Data, roots, "SUB/", source.Tree{})
	if err != nil || got.Path != at("lib/Sub")+"/" {
		t.Errorf("Locate(SUB/) = %+v, %v; want lib/Sub/", got, err)
	}
}

// listsNothing is a file system whose folders list no entry, though their files
// are there.
type listsNothing struct{ source.Tree }

func (listsNothing) Names(string) ([]string, error) { return nil, nil }

// A file that a folder's listing does not show is found by its exact spelling,
// as it would be without the listing.
func TestLocateFindsAFileTheListingDoesNotShow(t *testing.T) {
	dir := t.TempDir()
	makeFiles(t, dir, "hidden.bin")
	got, err := source.Locate(source.Data, source.Roots{Folder: dir}, "hidden.bin", listsNothing{})
	if want := exact(filepath.Join(dir, "hidden.bin")); err != nil || got != want {
		t.Errorf("Locate(hidden.bin) = %+v, %v; want %+v", got, err, want)
	}
	if _, err := source.Locate(source.Data, source.Roots{Folder: dir}, "Hidden.bin", listsNothing{}); !errors.Is(err, source.ErrNotFound) {
		t.Errorf("Locate(Hidden.bin) = %v; want ErrNotFound", err)
	}
}

// An -I folder written in another case is found, and the file in it is named
// by the folder as written and opened by the folder as the disk spells it.
func TestLocateFindsAFolderSpeltInAnotherCase(t *testing.T) {
	for _, s := range foldSearches {
		t.Run(s.name, func(t *testing.T) {
			dir := caseSensitiveDir(t)
			makeFiles(t, dir, "lib/Deep/tv"+s.ext)
			written := rawJoin(dir, "LIB/deep")
			roots := source.Roots{Order: s.roots(dir).Order, Includes: []string{written}}
			got, err := source.Locate(s.kind, roots, "TV"+s.ext, source.Tree{})
			want := source.Found{Spec: s.join(written, "TV"+s.ext), Path: s.join(rawJoin(dir, "lib/Deep"), "tv"+s.ext)}
			if err != nil || got != want {
				t.Errorf("Locate(TV%s) in -I %s = %+v, %v; want %+v", s.ext, written, got, err, want)
			}
		})
	}
}

// The folder of the compile's file, written in another case, is found for an
// object and a data file.
func TestLocateFindsTheCompileFolderSpeltInAnotherCase(t *testing.T) {
	dir := caseSensitiveDir(t)
	makeFiles(t, dir, "proj/tv.spin2", "proj/tv.bin")
	written := rawJoin(dir, "PROJ")
	for _, k := range []struct {
		kind source.Kind
		name string
	}{{source.Object, "tv.spin2"}, {source.Data, "tv.bin"}} {
		got, err := source.Locate(k.kind, source.Roots{Folder: written}, k.name, source.Tree{})
		want := source.Found{Spec: pnutJoin(written, k.name), Path: filepath.Join(dir, "proj", k.name)}
		if err != nil || got != want {
			t.Errorf("Locate(%s) = %+v, %v; want %+v", k.name, got, err, want)
		}
	}
}

// An include inside a file that was found through a folder written in another
// case is searched for beside the file as the disk spells that folder.
func TestLocateSearchesBesideAnIncluderInAFolderSpeltInAnotherCase(t *testing.T) {
	dir := caseSensitiveDir(t)
	makeFiles(t, dir, "inc_nested/mid.spin2", "inc_nested/sub/leaf.spin2")
	written := filepath.Join(dir, "INC_NESTED")
	roots := source.Roots{Folder: written, OnDisk: filepath.Join(dir, "inc_nested")}
	got, err := source.Locate(source.Include, roots, "sub/leaf.spin2", source.Tree{})
	want := source.Found{Spec: filepath.Join(written, "sub/leaf.spin2"), Path: filepath.Join(dir, "inc_nested/sub/leaf.spin2")}
	if err != nil || got != want {
		t.Errorf("Locate(sub/leaf.spin2) = %+v, %v; want %+v", got, err, want)
	}
}

// A folder that two spellings answer to, neither exact, ends the search with
// the ambiguity, naming the folder and the spellings.
func TestLocateRefusesToChooseAmongFolders(t *testing.T) {
	for _, s := range foldSearches {
		t.Run(s.name, func(t *testing.T) {
			dir := caseSensitiveDir(t)
			makeFiles(t, dir, "Lib/tv"+s.ext, "lIB/tv"+s.ext)
			written := rawJoin(dir, "LIB")
			roots := source.Roots{Order: s.roots(dir).Order, Includes: []string{written}}
			_, err := source.Locate(s.kind, roots, "tv"+s.ext, source.Tree{})
			amb, ok := errors.AsType[*source.AmbiguousError](err)
			if !ok {
				t.Fatalf("Locate in -I %s = %v; want an *AmbiguousError", written, err)
			}
			if want := []string{"Lib", "lIB"}; !slices.Equal(amb.Matches, want) || amb.Name != written {
				t.Errorf("the error names %q for %q; want %q for %q", amb.Matches, amb.Name, want, written)
			}
		})
	}
}

func isAmbiguous(err error) bool {
	_, ok := errors.AsType[*source.AmbiguousError](err)
	return ok
}
