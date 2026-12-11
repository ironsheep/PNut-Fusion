package cli

import (
	"os"
	"slices"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/p2/regression"
	"github.com/ironsheep/PNut-Fusion/internal/preproc"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// preprocess reads and preprocesses the source, reports what the
// preprocessor said, and writes the reports the options ask for: the
// preprocessor report (--regression preproc) and the preprocessed source
// (-i), each for every file the source brought in as well as for the source.
// It reports whether the source can go on to be compiled.
//
// The reports are written for each file that preprocessed, even when the
// source itself then fails, which is how a failing run leaves them.
func (s *session) preprocess() bool {
	s.registry = &source.Registry{}
	res := preproc.Run(nil, preproc.Env{
		File:        s.source,
		Tree:        source.Tree{Root: s.workDir},
		Registry:    s.registry,
		Version:     s.env.Version,
		Debug:       s.opts.Debug,
		Clock:       s.env.Clock,
		Defines:     s.defines,
		Undefines:   s.undefines,
		IncludeDirs: s.includes,
		AsWritten:   s.opts.NoPreprocess,
		Record:      s.opts.Doc,
		Trace:       s.trace,
	})
	for _, d := range res.Diagnostics {
		s.report.diagnostic(d)
	}
	if err := s.writeReports(res.Docs); err != nil {
		s.report.error(err.Error())
		return false
	}
	if res.Err != nil {
		return false
	}
	s.registry.AddTop(res.Doc)
	s.document = res.Doc
	s.exports = res.Exports
	return true
}

// writeReports writes the preprocessor reports of docs, in the order they
// completed. It returns the first write that failed, as a *writeError.
func (s *session) writeReports(docs []*source.Document) error {
	for _, doc := range docs {
		if slices.Contains(s.opts.Regression, "preproc") {
			var now time.Time
			if s.env.Clock != nil {
				now = s.env.Clock()
			}
			if err := s.writeFile(regression.PreName(doc.Dir, doc.Base), regression.PreReport(doc.Lines, now)); err != nil {
				return err
			}
		}
		if s.opts.Intermediate {
			if err := s.writeFile(regression.IntermediateName(doc.Dir, doc.Base), regression.Intermediate(doc.Lines)); err != nil {
				return err
			}
		}
	}
	return nil
}

// writeFile writes a report file, returning a failure as a *writeError that
// names the file as it was named, in Node's wording.
func (s *session) writeFile(name string, data []byte) error {
	if err := os.WriteFile(s.resolve(name), data, 0o644); err != nil {
		return &writeError{Name: name, Err: err}
	}
	return nil
}
