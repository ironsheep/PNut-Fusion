package regress

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	p1symbols "github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	p1token "github.com/ironsheep/PNut-Fusion/internal/p1/token"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	p2token "github.com/ironsheep/PNut-Fusion/internal/p2/token"
	"github.com/ironsheep/PNut-Fusion/internal/preproc"
	"github.com/ironsheep/PNut-Fusion/internal/source"
	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// markerForm is a keep marker as the test writes it, and a comment of the same
// length that is not one.
type markerForm struct {
	marker, plain string
	kind          source.KeepKind
}

var markerForms = []markerForm{
	{"{Spin2_Keep}", "{Spin2_Kept}", source.KeepOne},
	{"  { SPIN2_KEEP_BEGIN }", "  { SPIN2_KEEP_BEGINS}", source.KeepBegin},
	{"'' spin2_keep_end", "'x spin2_keep_end", source.KeepEnd},
	{"'' Spin2_Keep", "'x Spin2_Keep", source.KeepOne},
}

// insertion is a marker line put into a text: the line it has there, from 1.
type insertion struct {
	line int
	form markerForm
}

// markerPlaces are the lines of a text before which the test puts a marker:
// each PUB, PRI, VAR, DAT, OBJ and CON line, and each line of a doc comment
// of two apostrophes, that eligible says is outside any block comment.
func markerPlaces(lines []string, eligible func(i int) bool) []int {
	var at []int
	for i, l := range lines {
		t := strings.ToLower(strings.TrimSpace(l))
		if !eligible(i) || strings.HasSuffix(strings.TrimSpace(lineBefore(lines, i)), "...") {
			continue
		}
		switch {
		case strings.HasPrefix(t, "''"):
		case l == "" || l[0] == ' ' || l[0] == '\t':
			continue
		default:
			word, _, _ := strings.Cut(t, " ")
			if !slices.Contains([]string{"pub", "pri", "var", "dat", "obj", "con"}, strings.TrimRight(word, "\t")) {
				continue
			}
		}
		at = append(at, i)
	}
	return at
}

func lineBefore(lines []string, i int) string {
	if i == 0 {
		return ""
	}
	return lines[i-1]
}

// withMarkers is lines with a marker line put before each line of at, in the
// forms in turn, or a comment of the same length that is no marker: the text,
// and where each marker line is in it.
func withMarkers(lines []string, at []int, plain bool) ([]string, []insertion) {
	var out []string
	var ins []insertion
	next := 0
	for i, l := range lines {
		if next < len(at) && at[next] == i {
			form := markerForms[next%len(markerForms)]
			text := form.marker
			if plain {
				text = form.plain
			}
			out = append(out, text)
			ins = append(ins, insertion{len(out), form})
			next++
		}
		out = append(out, l)
	}
	return out, ins
}

// A keep marker is a comment: the tokens of a text with marker lines put in
// are those of the text with other comments of the same length put in their
// place, comment lists, doc comments and all, and, less the ends of lines,
// those of the text with nothing put in. The markers a lexer reports are the
// ones put in. Over every source of both corpora.
//
//	PNUT_FUSION_REGRESS=1 go -C internal/regress test -run '^TestMarkersChangeNoToken$'
func TestMarkersChangeNoToken(t *testing.T) {
	if os.Getenv("PNUT_FUSION_REGRESS") == "" {
		t.Skip("regression suite is opt-in: set PNUT_FUSION_REGRESS=1 (see make regress)")
	}
	t.Run("P1", func(t *testing.T) { markersChangeNoTokenP1(t, p1CorpusRoot(t)) })
	t.Run("P2", func(t *testing.T) { markersChangeNoTokenP2(t, corpusRoot) })
}

// sources are the files below root with the extension ext.
func sources(t *testing.T, root, ext string) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.EqualFold(filepath.Ext(path), ext) {
			files = append(files, path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func markersChangeNoTokenP1(t *testing.T, root string) {
	type element struct {
		kind  p1symbols.Type
		value int32
		name  string
	}
	code := func(f *p1token.File) (out []element) {
		for _, tok := range f.Tokens {
			if tok.Type != p1symbols.End {
				out = append(out, element{tok.Type, tok.Value, tok.Name})
			}
		}
		return out
	}
	var files, inserted int
	for _, path := range sources(t, root, ".spin") {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
		lex := func(lines []string) *p1token.File {
			return p1token.Lex("top.spin", p1token.FromUTF8(strings.Join(lines, "\n")))
		}
		orig := lex(lines)
		if orig.Err != nil {
			continue
		}
		inside := map[int]bool{}
		for _, c := range orig.Comments {
			inside[c.Line] = true
		}
		at := markerPlaces(lines, func(i int) bool { return !inside[i+1] })
		if len(at) == 0 {
			continue
		}
		files++
		marked, ins := withMarkers(lines, at, false)
		control, _ := withMarkers(lines, at, true)
		m, c := lex(marked), lex(control)
		name := strings.TrimPrefix(path, root)
		if m.Err != nil || c.Err != nil {
			t.Errorf("%s: a comment line changed the lexing: %v, %v", name, m.Err, c.Err)
			continue
		}
		if !reflect.DeepEqual(m.Tokens, c.Tokens) || !reflect.DeepEqual(m.Comments, c.Comments) || m.DocComments != c.DocComments {
			t.Errorf("%s: the tokens with markers are not those with other comments", name)
		}
		for i := range m.Tokens {
			if m.HasDoc(i) != c.HasDoc(i) || m.Doc(i) != c.Doc(i) {
				t.Errorf("%s: token %d: the doc comments with markers are not those with other comments", name, i)
				break
			}
		}
		if !slices.Equal(code(m), code(orig)) {
			t.Errorf("%s: markers changed the tokens, less the ends of lines", name)
		}
		var got, want []string
		for _, mk := range m.Markers {
			got = append(got, markerKey(mk.Kind, mk.Pos.Line))
		}
		for _, in := range ins {
			want = append(want, markerKey(in.form.kind, in.line))
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: markers %v, want %v", name, got, want)
		}
		if len(c.Markers) != 0 {
			t.Errorf("%s: a comment that is no marker was read as one", name)
		}
		inserted += len(ins)
	}
	if files < 100 {
		t.Fatalf("only %d P1 sources took markers", files)
	}
	t.Logf("%d P1 sources, %d markers", files, inserted)
}

func markerKey(kind source.KeepKind, line int) string {
	return map[source.KeepKind]string{source.KeepOne: "keep", source.KeepBegin: "begin", source.KeepEnd: "end"}[kind] + "@" + strconv.Itoa(line)
}

func markersChangeNoTokenP2(t *testing.T, root string) {
	type element struct {
		kind  spin2.ElementType
		value int64
		name  string
	}
	preprocess := func(dir, name string, lines []string) *source.Document {
		reg := &source.Registry{}
		res := preproc.Run(lines, preproc.Env{
			File: name, Tree: source.Tree{Root: dir}, Registry: reg, Version: testkit.DefaultVersion, Record: true,
			Clock: func() time.Time { return testkit.FixedTime },
		})
		if res.Err != nil {
			return nil
		}
		reg.AddTop(res.Doc)
		return res.Doc
	}
	code := func(toks []p2token.Token) (out []element) {
		for _, tok := range toks {
			if tok.Type != spin2.TypeEnd && tok.Type != spin2.TypeEndFile {
				out = append(out, element{tok.Type, tok.Value, tok.Name})
			}
		}
		return out
	}
	var files, inserted int
	for _, path := range sources(t, root, ".spin2") {
		dir, name := filepath.Split(path)
		lines, err := source.Tree{Root: dir}.Load(name)
		if err != nil {
			t.Fatal(err)
		}
		doc := preprocess(dir, name, lines)
		if doc == nil {
			continue
		}
		orig, err := p2token.Lex(doc)
		if err != nil {
			continue
		}
		at := markerPlaces(lines, func(i int) bool {
			return doc.Activity.LineActive(i+1) && doc.Activity.CommentAt(i+1).Kind == source.NoComment
		})
		if len(at) == 0 {
			continue
		}
		files++
		marked, ins := withMarkers(lines, at, false)
		control, _ := withMarkers(lines, at, true)
		md, cd := preprocess(dir, name, marked), preprocess(dir, name, control)
		if md == nil || cd == nil {
			t.Errorf("%s: a comment line stopped the preprocessing", name)
			continue
		}
		mt, merr := p2token.Lex(md)
		ct, cerr := p2token.Lex(cd)
		if merr != nil || cerr != nil {
			t.Errorf("%s: a comment line changed the lexing: %v, %v", name, merr, cerr)
			continue
		}
		if !reflect.DeepEqual(stripFiles(mt), stripFiles(ct)) {
			t.Errorf("%s: the tokens with markers are not those with other comments", name)
		}
		if !slices.Equal(code(mt), code(orig)) {
			t.Errorf("%s: markers changed the tokens, less the ends of lines", name)
		}
		var got, want []string
		for _, mk := range p2token.Markers(md) {
			if mk.Pos.File == md.ID {
				got = append(got, markerKey(mk.Kind, mk.Pos.Line))
			}
		}
		for _, in := range ins {
			// A marker on a side of a conditional that is left out is not read.
			if md.Activity.LineActive(in.line) {
				want = append(want, markerKey(in.form.kind, in.line))
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: markers %v, want %v", name, got, want)
		}
		if n := len(p2token.Markers(cd)); n != 0 {
			t.Errorf("%s: %d comments that are no marker were read as one", name, n)
		}
		inserted += len(want)
	}
	if files < 100 {
		t.Fatalf("only %d P2 sources took markers", files)
	}
	t.Logf("%d P2 sources, %d markers", files, inserted)
}

// stripFiles is toks with the document IDs, which a preprocess numbers anew
// each time, taken out.
func stripFiles(toks []p2token.Token) []p2token.Token {
	out := slices.Clone(toks)
	for i := range out {
		out[i].Pos.File = 0
	}
	return out
}
