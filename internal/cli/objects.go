package cli

import (
	"github.com/ironsheep/PNut-Fusion/internal/p2/compile"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
	"github.com/ironsheep/PNut-Fusion/internal/preproc"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// objectFiles supplies the object files of OBJ blocks to a compile: it finds
// each in the folders an object is searched for, and reads and preprocesses it
// as the source was. A file is one document of the build, however many OBJ
// lines name it, and is lexed once.
type objectFiles struct {
	s      *session
	tokens map[string][]token.Token // by the document's path
}

func newObjectFiles(s *session) *objectFiles {
	return &objectFiles{s: s, tokens: make(map[string][]token.Token)}
}

// Replay adds the symbols a cached object's subtree exported to those the
// files read from now on are preprocessed with, as the reading of the
// subtree's files would have.
func (f *objectFiles) Replay(symbols []string) { f.s.exports = append(f.s.exports, symbols...) }

// Find returns where the object file called name is: in the folder of the
// source, then the library folder, then the include folders.
func (f *objectFiles) Find(name string) (string, bool) {
	s := f.s
	roots := source.Roots{Folder: s.document.Dir, Library: s.resolve("lib"), Includes: s.includes}
	return source.Locate(source.Object, roots, name, s.exists)
}

// Load returns the object file at spec, preprocessed. A file the build has
// read already as an object is that document and is not read again; one it
// only included is text in its includer, not an object, and is read afresh. A
// file that fails to preprocess has said why, and ends the build.
func (f *objectFiles) Load(spec string) (compile.ObjectSource, error) {
	s := f.s
	tree := source.Tree{Root: s.workDir}
	path := tree.Resolve(spec)
	s.noteDuplicate(path)
	doc, known := s.registry.Lookup(path)
	var exports []string
	if !known {
		res := preproc.Run(nil, preproc.Env{
			File:        spec,
			Tree:        tree,
			Registry:    s.registry,
			Version:     s.env.Version,
			Debug:       s.opts.Debug,
			Clock:       s.env.Clock,
			Defines:     s.defines,
			Exported:    s.exports,
			Undefines:   s.undefines,
			IncludeDirs: s.includes,
			Trace:       s.trace,
		})
		for _, d := range res.Diagnostics {
			s.report.diagnostic(d)
		}
		if err := s.writeReports(res.Docs); err != nil {
			return compile.ObjectSource{}, err
		}
		if res.Err != nil {
			return compile.ObjectSource{}, compile.ErrReported
		}
		s.registry.Add(res.Doc)
		s.exports = append(s.exports, res.Exports...)
		doc, exports = res.Doc, res.Exports
	}
	return compile.ObjectSource{
		Name:    doc.Base,
		Source:  doc,
		Exports: exports,
		Lex: func() ([]token.Token, error) {
			if toks, ok := f.tokens[path]; ok {
				return toks, nil
			}
			toks, err := s.lex(doc)
			if err == nil {
				f.tokens[path] = toks
			}
			return toks, err
		},
	}, nil
}
