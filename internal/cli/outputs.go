package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"

	"github.com/ironsheep/PNut-Fusion/internal/cli/cmdline"
	"github.com/ironsheep/PNut-Fusion/internal/docgen"
	"github.com/ironsheep/PNut-Fusion/internal/jsstr"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// outputFiles names every file a build of one source can write, as the
// user sees them: derived from the source name as it was typed, with Node's
// path rules for the platform.
type outputFiles struct {
	listing string // .lst; every other name derives from it
	mapFile string // .map
	flash   string // .flash; for P1 the EEPROM image, .eeprom
	object  string // .obj
	binary  string // .bin, .binary with -a, or the -o name; for P1 .binary, or .dat with --dat-only
	doc     string // .txt, the interface document; empty without --doc
}

// nameOutputs names the outputs of building source for target. Each name is
// the listing name with its extension replaced; -o names the binary instead,
// relative to the source's folder unless it is absolute. The folder -o names
// holds every output: when it is not the source's folder, each other output
// keeps its name and moves there. The document is named only under --doc, so
// a build without it never removes a .txt file.
//
// Only the extension of the last path element is replaced, whatever its
// case, so an upper-case "OK.SPIN2" gives "OK.lst" rather than itself, and
// a folder named "x.spin2dir" is left alone.
func nameOutputs(paths jsstr.Flavor, source string, opts *cmdline.Options, target cmdline.Target) outputFiles {
	listing := withExtension(paths, source, ".lst")
	var binary string
	if opts.Output != "" {
		binary = opts.Output
		if !paths.IsAbs(binary) {
			binary = paths.Join(paths.Dir(listing), binary)
		}
		if dir := paths.Dir(binary); paths.Join(dir) != paths.Join(paths.Dir(listing)) {
			listing = paths.Join(dir, paths.Base(listing, ""))
		}
	}
	suffix, flash := ".bin", ".flash"
	switch {
	case target == cmdline.P1 && opts.DatOnly:
		suffix, flash = ".dat", ".eeprom"
	case target == cmdline.P1:
		suffix, flash = ".binary", ".eeprom"
	case opts.AltBin:
		suffix = ".binary"
	}
	if binary == "" {
		binary = withExtension(paths, listing, suffix)
	}
	names := outputFiles{
		listing: listing,
		mapFile: withExtension(paths, listing, ".map"),
		flash:   withExtension(paths, listing, flash),
		object:  withExtension(paths, listing, ".obj"),
		binary:  binary,
	}
	if opts.Doc {
		names.doc = withExtension(paths, listing, ".txt")
	}
	return names
}

// withExtension is p with the extension of its last element, as Ext finds
// it, replaced by ext.
func withExtension(paths jsstr.Flavor, p, ext string) string {
	return p[:len(p)-len(paths.Ext(p))] + ext
}

// removalOrder lists the outputs in the order a failed build removes them.
func (o outputFiles) removalOrder() []string {
	names := []string{o.listing, o.mapFile, o.flash, o.object, o.binary}
	if o.doc != "" {
		names = append(names, o.doc)
	}
	return names
}

// overwrites returns the first output, in removal order, that is the same
// file as source, where resolve turns a name into an absolute path. Two names
// are the same file when they resolve to one path, and also when the file
// system says they reach one file: a link to the source is the source.
func (o outputFiles) overwrites(source string, resolve func(string) string) (string, bool) {
	src := resolve(source)
	srcInfo, srcErr := os.Stat(src)
	for _, name := range o.removalOrder() {
		path := resolve(name)
		if path == src {
			return name, true
		}
		if srcErr != nil {
			continue
		}
		if info, err := os.Stat(path); err == nil && os.SameFile(info, srcInfo) {
			return name, true
		}
	}
	return "", false
}

// artifacts are the bytes a build produced, one per output kind; nil for
// an output the build did not produce.
type artifacts struct {
	object, listing, mapFile, binary, flash, doc []byte
}

// interfaceDocument is the --doc document of the source the build compiled,
// or nil without --doc. The source is read again, as an editor reads it.
// What it states of the compile, which lines are active and which features
// the conditionals tested among them, is facts.
func (s *session) interfaceDocument(facts docgen.Facts) ([]byte, error) {
	if s.outputs.doc == "" {
		return nil, nil
	}
	path := s.resolve(s.source)
	data, err := source.LoadBinary(path)
	if err != nil {
		return nil, &source.ReadError{Path: path, Err: err}
	}
	name := s.paths.Base(s.source, s.paths.Ext(s.source))
	return docgen.Generate(name, source.DecodeUnicode(data), facts), nil
}

// writeError is an output file that could not be written. Its text is the
// reason as a Node.js program reports it, which is how the compiler shows
// it: "EACCES: permission denied, open 'name'". A reason with no entry in
// nodeReasons keeps the operating system's own text.
type writeError struct {
	Name string // the file as the output was named
	Err  error
}

func (e *writeError) Error() string {
	for _, r := range nodeReasons {
		if errors.Is(e.Err, r.errno) {
			return r.code + ": " + r.text + ", open '" + e.Name + "'"
		}
	}
	return e.Err.Error()
}

func (e *writeError) Unwrap() error { return e.Err }

// nodeReasons are the failures of opening a file for writing, with the code
// and text Node.js gives each.
var nodeReasons = []struct {
	errno syscall.Errno
	code  string
	text  string
}{
	{syscall.EACCES, "EACCES", "permission denied"},
	{syscall.ENOENT, "ENOENT", "no such file or directory"},
	{syscall.EISDIR, "EISDIR", "illegal operation on a directory"},
	{syscall.ENOTDIR, "ENOTDIR", "not a directory"},
	{syscall.EROFS, "EROFS", "read-only file system"},
	{syscall.ENOSPC, "ENOSPC", "no space left on device"},
	{syscall.EPERM, "EPERM", "operation not permitted"},
	{syscall.ENAMETOOLONG, "ENAMETOOLONG", "name too long"},
	{syscall.ELOOP, "ELOOP", "too many symbolic links encountered"},
	{syscall.EMFILE, "EMFILE", "too many open files"},
	{syscall.EBUSY, "EBUSY", "resource busy or locked"},
}

// writeOutputs writes the build's artifacts to their files, in the order
// pnut-ts writes them: object, listing, map, binary, flash; then the
// document, which pnut-ts does not write. Each write is announced with its
// name and, for the object, binary and flash images, its size. The first
// write that fails stops the rest.
func (s *session) writeOutputs(names outputFiles, a artifacts) error {
	for _, out := range []struct {
		name     string
		data     []byte
		showSize bool
	}{
		{names.object, a.object, true},
		{names.listing, a.listing, false},
		{names.mapFile, a.mapFile, false},
		{names.binary, a.binary, true},
		{names.flash, a.flash, true},
		{names.doc, a.doc, false},
	} {
		if out.data == nil {
			continue
		}
		if err := os.WriteFile(s.resolve(out.name), out.data, 0o644); err != nil {
			return &writeError{Name: out.name, Err: err}
		}
		msg := "Wrote " + out.name
		if out.showSize {
			msg += fmt.Sprintf(" (%d bytes)", len(out.data))
		}
		s.report.info(msg)
	}
	return nil
}

// removeOutputs deletes what a failed build may have left behind, so no
// stale output from an earlier build survives to look current. Nothing is
// removed until the source has resolved: a run naming a missing source owns
// no outputs. The source itself is never removed, whatever an output is
// named, and neither is a folder.
func (s *session) removeOutputs() {
	if s.outputs.listing == "" {
		return
	}
	source := s.resolve(s.source)
	for _, name := range s.outputs.removalOrder() {
		path := s.resolve(name)
		if path == source {
			continue
		}
		info, err := os.Lstat(path)
		if err != nil || info.IsDir() {
			continue
		}
		s.report.verboseLine("* Build failed, removing " + name)
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			s.report.error(err.Error())
		}
	}
}

// resolve makes name, relative to the working directory, absolute.
func (s *session) resolve(name string) string {
	if filepath.IsAbs(name) {
		return filepath.Clean(name)
	}
	return filepath.Join(s.workDir, name)
}
