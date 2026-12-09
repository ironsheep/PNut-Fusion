package testkit

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/cache"
	"github.com/ironsheep/PNut-Fusion/internal/p2/compile"
	"github.com/ironsheep/PNut-Fusion/internal/p2/listing"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
	"github.com/ironsheep/PNut-Fusion/internal/preproc"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// Compiled is a program compiled in process.
type Compiled struct {
	Result *compile.Result
	// Doc is the preprocessed top file.
	Doc *source.Document
}

// Listing is the text of the listing the command writes for the program, which
// is latin-1 bytes in a string.
func (c *Compiled) Listing() string {
	l := c.Result.Listing
	l.Version = c.Doc.Version
	return string(listing.Render(l))
}

// Compile compiles top, a file of dir, without the command: the files its OBJ
// and FILE lines name are searched for in dir. debug builds as -d does. A
// program that does not compile fails the test.
func Compile(t testing.TB, dir, top string, debug bool) *Compiled {
	t.Helper()
	return CompileCached(t, dir, top, debug, "")
}

// CompileCached is Compile with the object cache in the folder cacheDir, which
// is made if it is not there. With no folder, it uses no cache.
func CompileCached(t testing.TB, dir, top string, debug bool, cacheDir string) *Compiled {
	t.Helper()
	tree := source.Tree{Root: dir}
	reg := &source.Registry{}
	lines, err := tree.Load(top)
	if err != nil {
		t.Fatalf("testkit: %v", err)
	}
	res := preproc.Run(lines, preproc.Env{
		File: top, Tree: tree, Registry: reg, Version: DefaultVersion, Debug: debug,
		Clock: func() time.Time { return FixedTime },
	})
	if res.Err != nil {
		t.Fatalf("testkit: preprocessing %s: %v", top, res.Err)
	}
	reg.AddTop(res.Doc)
	toks, err := token.Lex(res.Doc)
	if err != nil {
		t.Fatalf("testkit: lexing %s: %v", top, err)
	}
	var objectCache *compile.CacheOptions
	if cacheDir != "" {
		store, err := cache.Open(cacheDir)
		if err != nil {
			t.Fatalf("testkit: %v", err)
		}
		objectCache = &compile.CacheOptions{Store: store, Version: DefaultVersion, Now: FixedTime}
	}
	s := compile.NewSession()
	s.Configure(compile.Options{
		Debug:   debug,
		Source:  res.Doc,
		Cache:   objectCache,
		Objects: &objects{tree: tree, reg: reg},
		DataFile: func(name string) (compile.DataFile, error) {
			path := filepath.Join(dir, name)
			data, err := os.ReadFile(path)
			if err != nil {
				return compile.DataFile{}, source.ErrNotFound
			}
			return compile.DataFile{Path: path, Data: data, Readable: true}, nil
		},
	})
	out, err := s.Compile(toks)
	if err != nil {
		t.Fatalf("testkit: compiling %s: %v", top, err)
	}
	return &Compiled{Result: out, Doc: res.Doc}
}

// objects supplies the object files a program's OBJ lines name, from the folder
// of the tree.
type objects struct {
	tree source.Tree
	reg  *source.Registry
}

func (o *objects) Find(name string) (string, error) {
	if !o.tree.Exists(name) {
		return "", source.ErrNotFound
	}
	return name, nil
}

func (o *objects) Load(spec string) (compile.ObjectSource, error) {
	doc, ok := o.reg.Lookup(o.tree.Resolve(spec))
	if !ok {
		lines, err := o.tree.Load(spec)
		if err != nil {
			return compile.ObjectSource{}, err
		}
		res := preproc.Run(lines, preproc.Env{File: spec, Tree: o.tree, Registry: o.reg, Version: DefaultVersion})
		if res.Err != nil {
			return compile.ObjectSource{}, res.Err
		}
		o.reg.Add(res.Doc)
		doc = res.Doc
	}
	return compile.ObjectSource{
		Name: doc.Base, Source: doc,
		Lex: func() ([]token.Token, error) { return token.Lex(doc) },
	}, nil
}
