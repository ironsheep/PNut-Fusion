package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// block is one basic block of a coverage profile.
type block struct {
	file      string // module-relative, slash-separated
	startLine int
	startCol  int
	endLine   int
	endCol    int
	stmts     int
	count     int64
}

type blockPos struct {
	file                                 string
	startLine, startCol, endLine, endCol int
}

// readProfile parses a Go coverage profile. Blocks that appear more than
// once, as they do when several test binaries report the same package, are
// merged by summing their counts. File names are returned relative to the
// module, whose import path is module.
func readProfile(r io.Reader, module string) (mode string, blocks []block, err error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	index := map[blockPos]int{}
	for n := 1; sc.Scan(); n++ {
		line := sc.Text()
		if n == 1 {
			m, ok := strings.CutPrefix(line, "mode: ")
			if !ok || (m != "set" && m != "count" && m != "atomic") {
				return "", nil, fmt.Errorf("profile line 1 is %q, not a coverage mode line", line)
			}
			mode = m
			continue
		}
		if line == "" {
			continue
		}
		b, err := parseBlock(line, module)
		if err != nil {
			return "", nil, fmt.Errorf("profile line %d: %w", n, err)
		}
		pos := blockPos{b.file, b.startLine, b.startCol, b.endLine, b.endCol}
		if i, seen := index[pos]; seen {
			blocks[i].count += b.count
			continue
		}
		index[pos] = len(blocks)
		blocks = append(blocks, b)
	}
	if err := sc.Err(); err != nil {
		return "", nil, err
	}
	if mode == "" {
		return "", nil, fmt.Errorf("profile is empty")
	}
	return mode, blocks, nil
}

// parseBlock reads "file:l.c,l.c stmts count".
func parseBlock(line, module string) (block, error) {
	colon := strings.LastIndex(line, ":")
	if colon < 0 {
		return block{}, fmt.Errorf("%q has no file name", line)
	}
	file := line[:colon]
	var b block
	if _, err := fmt.Sscanf(line[colon+1:], "%d.%d,%d.%d %d %d", &b.startLine, &b.startCol, &b.endLine, &b.endCol, &b.stmts, &b.count); err != nil {
		return block{}, fmt.Errorf("%q is not a profile block: %w", line, err)
	}
	rel, ok := strings.CutPrefix(file, module+"/")
	if !ok {
		return block{}, fmt.Errorf("%q is outside module %s", file, module)
	}
	b.file = rel
	return b, nil
}

// moduleOf returns the module path named by root/go.mod.
func moduleOf(root string) (string, error) {
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return "", err
	}
	for _, l := range strings.Split(string(data), "\n") {
		if m, ok := strings.CutPrefix(strings.TrimSpace(l), "module "); ok {
			return strings.Trim(strings.TrimSpace(m), `"`), nil
		}
	}
	return "", fmt.Errorf("%s/go.mod names no module", root)
}

// key identifies an unexecuted block across edits elsewhere in the file: its
// file, the function that holds it, and its normalized text.
type key struct {
	File string `json:"file"`
	Func string `json:"func"`
	Text string `json:"text"`
}

func (k key) less(o key) bool {
	if k.File != o.File {
		return k.File < o.File
	}
	if k.Func != o.Func {
		return k.Func < o.Func
	}
	return k.Text < o.Text
}

// maxText is how much normalized text a key keeps before it is cut and
// followed by a hash of the whole.
const maxText = 100

// keyer computes keys for the blocks of source files read from root.
type keyer struct {
	root  string
	files map[string]*sourceFile
}

type sourceFile struct {
	src   []byte
	fset  *token.FileSet
	file  *token.File
	funcs []funcSpan
}

type funcSpan struct {
	name       string
	start, end int
}

func newKeyer(root string) *keyer {
	return &keyer{root: root, files: map[string]*sourceFile{}}
}

func (k *keyer) load(file string) (*sourceFile, error) {
	if sf, ok := k.files[file]; ok {
		return sf, nil
	}
	src, err := os.ReadFile(filepath.Join(k.root, filepath.FromSlash(file)))
	if err != nil {
		return nil, err
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, src, 0)
	if err != nil {
		return nil, err
	}
	sf := &sourceFile{src: src, fset: fset, file: fset.File(f.Pos())}
	for _, d := range f.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok {
			sf.funcs = append(sf.funcs, funcSpan{funcName(fd), sf.file.Offset(fd.Pos()), sf.file.Offset(fd.End())})
		}
	}
	k.files[file] = sf
	return sf, nil
}

// funcName is "Name", or "Type.Name" for a method, without pointer stars or
// type parameters.
func funcName(fd *ast.FuncDecl) string {
	if fd.Recv == nil || len(fd.Recv.List) == 0 {
		return fd.Name.Name
	}
	t := fd.Recv.List[0].Type
	for {
		switch x := t.(type) {
		case *ast.StarExpr:
			t = x.X
			continue
		case *ast.ParenExpr:
			t = x.X
			continue
		case *ast.IndexExpr:
			t = x.X
			continue
		case *ast.IndexListExpr:
			t = x.X
			continue
		case *ast.Ident:
			return x.Name + "." + fd.Name.Name
		}
		return fd.Name.Name
	}
}

// offset converts a profile position (1-based line, 1-based byte column) to a
// byte offset in the file.
func (sf *sourceFile) offset(line, col int) (int, error) {
	if line < 1 || line > sf.file.LineCount() {
		return 0, fmt.Errorf("line %d is outside the file", line)
	}
	off := sf.file.Offset(sf.file.LineStart(line)) + col - 1
	if off < 0 || off > len(sf.src) {
		return 0, fmt.Errorf("position %d.%d is outside the file", line, col)
	}
	return off, nil
}

// keyOf computes the key of b. It fails when the source does not match the
// profile, which means the profile is older than the tree.
func (k *keyer) keyOf(b block) (key, error) {
	sf, err := k.load(b.file)
	if err != nil {
		return key{}, err
	}
	start, err := sf.offset(b.startLine, b.startCol)
	if err != nil {
		return key{}, fmt.Errorf("%s: %w", b.file, err)
	}
	end, err := sf.offset(b.endLine, b.endCol)
	if err != nil || end < start {
		return key{}, fmt.Errorf("%s:%d: block does not fit the source", b.file, b.startLine)
	}
	fn := "(package)"
	for _, f := range sf.funcs {
		if start >= f.start && start < f.end {
			fn = f.name
			break
		}
	}
	return key{File: b.file, Func: fn, Text: normalize(sf.src[start:end])}, nil
}

// normalize reduces source text to its tokens joined by single spaces, with
// comments dropped, so that reformatting or re-commenting a block does not
// change its key. Text longer than maxText is cut and carries a hash.
func normalize(src []byte) string {
	var s scanner.Scanner
	fset := token.NewFileSet()
	s.Init(fset.AddFile("", fset.Base(), len(src)), src, func(token.Position, string) {}, 0)
	var parts []string
	endsInInserted := false // the last token is a semicolon the scanner inserted
	for {
		_, tok, lit := s.Scan()
		if tok == token.EOF {
			break
		}
		endsInInserted = tok == token.SEMICOLON && lit == "\n"
		switch {
		case tok == token.SEMICOLON:
			parts = append(parts, ";")
		case lit != "":
			parts = append(parts, lit)
		default:
			parts = append(parts, tok.String())
		}
	}
	// The scanner ends a block's last statement with a semicolon as it would
	// a line; the block does not have one in its text.
	if endsInInserted {
		parts = parts[:len(parts)-1]
	}
	text := strings.Join(parts, " ")
	if r := []rune(text); len(r) > maxText {
		sum := sha256.Sum256([]byte(text))
		return string(r[:maxText]) + " ~" + hex.EncodeToString(sum[:4])
	}
	return text
}

// region is a compiler region: one package directory.
type region struct {
	dir     string
	stmts   int
	covered int
}

func (r region) percent() float64 {
	if r.stmts == 0 {
		return 100
	}
	return 100 * float64(r.covered) / float64(r.stmts)
}

// regions totals statements per package directory, sorted by directory.
func regions(blocks []block) []region {
	byDir := map[string]*region{}
	for _, b := range blocks {
		dir := path.Dir(b.file)
		r := byDir[dir]
		if r == nil {
			r = &region{dir: dir}
			byDir[dir] = r
		}
		r.stmts += b.stmts
		if b.count > 0 {
			r.covered += b.stmts
		}
	}
	out := make([]region, 0, len(byDir))
	for _, r := range byDir {
		out = append(out, *r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].dir < out[j].dir })
	return out
}

// gap is one distinct unexecuted block key.
type gap struct {
	key    key
	line   int // of the first block with the key
	blocks int // how many unexecuted blocks share the key
	entry  *entry
}

func (g gap) at() string { return g.key.File + ":" + strconv.Itoa(g.line) }
