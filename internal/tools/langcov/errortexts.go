package langcov

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
)

// errorPackages are the packages that hold the texts of each chip's errors, each
// as a constant of the package's type Error or as what a function of that type
// returns. They are the errors of the language: those of the preprocessor and of
// the files on the command line are none of it.
var errorPackages = map[langform.Chip][]string{
	langform.P1: {"internal/p1/errtext"},
	langform.P2: {"internal/p2/errtext", "internal/p2/pfloat"},
}

// hole stands, in the text of an error, for what the compiler fills in: a name
// or a number.
const hole = "…"

// messageCode is the number pnut-ts gives the place in it that raised an error,
// at the end of the text. The expected files do not have it, so that texts that
// differ in it alone are one.
var messageCode = regexp.MustCompile(`\s*\(m\d+\)$`)

// ErrorTexts are the texts of the errors of a chip's compiler, read from its
// source.
type ErrorTexts struct {
	chip  langform.Chip
	texts []string                  // in order, each with a hole where the compiler fills it in
	holed map[string]*regexp.Regexp // what matches each text that has a hole
}

// ReadErrorTexts reads the texts of the chip's errors from the source of the
// repository at root.
func ReadErrorTexts(root string, chip langform.Chip) (*ErrorTexts, error) {
	all := map[string]struct{}{}
	for _, dir := range errorPackages[chip] {
		files, err := filepath.Glob(filepath.Join(root, filepath.FromSlash(dir), "*.go"))
		if err != nil {
			return nil, err
		}
		found := len(all)
		for _, file := range files {
			if strings.HasSuffix(file, "_test.go") {
				continue
			}
			texts, err := errorTextsIn(file)
			if err != nil {
				return nil, err
			}
			for _, text := range texts {
				all[messageCode.ReplaceAllString(text, "")] = struct{}{}
			}
		}
		if len(all) == found {
			return nil, fmt.Errorf("%s holds no text of an error", filepath.Join(root, dir))
		}
	}
	e := &ErrorTexts{chip: chip, texts: slices.Sorted(maps.Keys(all)), holed: map[string]*regexp.Regexp{}}
	for _, text := range e.texts {
		if strings.Contains(text, hole) {
			e.holed[text] = regexp.MustCompile("^" + strings.ReplaceAll(regexp.QuoteMeta(text), hole, ".+") + "$")
		}
	}
	return e, nil
}

// errorTextsIn reads the texts in a Go file. A declaration it cannot read is an
// error, for the list to lack no text unseen.
func errorTextsIn(path string) ([]string, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, src, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	var texts []string
	add := func(e ast.Expr) {
		text, ok := textOf(e)
		if !ok || strings.Trim(text, hole) == "" {
			err = cmp.Or(err, fmt.Errorf("%v: this error has no text the list can give", fset.Position(e.Pos())))
			return
		}
		texts = append(texts, text)
	}
	for _, d := range file.Decls {
		switch d := d.(type) {
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				if v, ok := spec.(*ast.ValueSpec); ok && isErrorType(v.Type) {
					for _, e := range v.Values {
						add(e)
					}
				}
			}
		case *ast.FuncDecl:
			if d.Type.Results == nil || len(d.Type.Results.List) != 1 || !isErrorType(d.Type.Results.List[0].Type) {
				continue
			}
			ast.Inspect(d.Body, func(n ast.Node) bool {
				ret, ok := n.(*ast.ReturnStmt)
				if !ok {
					return true
				}
				if _, constant := ret.Results[0].(*ast.Ident); !constant {
					add(ret.Results[0])
				}
				return false
			})
		}
	}
	return texts, err
}

func isErrorType(e ast.Expr) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == "Error"
}

// textOf is the text of an expression: its strings, joined, with a hole for each
// part that is no string. It is false for one that is no text.
func textOf(e ast.Expr) (string, bool) {
	switch e := e.(type) {
	case *ast.BasicLit:
		text, err := strconv.Unquote(e.Value)
		return text, err == nil && e.Kind == token.STRING
	case *ast.BinaryExpr:
		return part(e.X) + part(e.Y), e.Op == token.ADD
	case *ast.CallExpr:
		if !isErrorType(e.Fun) || len(e.Args) != 1 {
			return "", false
		}
		return textOf(e.Args[0])
	}
	return "", false
}

func part(e ast.Expr) string {
	if text, ok := textOf(e); ok {
		return text
	}
	return hole
}

// Keys are the texts as elements of the language, in order.
func (e *ErrorTexts) Keys() []langform.Key {
	keys := make([]langform.Key, len(e.texts))
	for i, text := range e.texts {
		keys[i] = e.key(text)
	}
	return keys
}

func (e *ErrorTexts) key(text string) langform.Key {
	return langform.Key{Chip: e.chip, Kind: langform.Diagnostic, Name: "error", Form: text}
}

// Key is the element the text of an error the compiler printed is. A text that
// could be two, for what is filled in, is neither.
func (e *ErrorTexts) Key(printed string) (langform.Key, bool) {
	printed = messageCode.ReplaceAllString(strings.TrimSpace(printed), "")
	if _, found := slices.BinarySearch(e.texts, printed); found && e.holed[printed] == nil {
		return e.key(printed), true
	}
	var matched []string
	for text, re := range e.holed {
		if re.MatchString(printed) {
			matched = append(matched, text)
		}
	}
	if len(matched) != 1 {
		return langform.Key{}, false
	}
	return e.key(matched[0]), true
}
