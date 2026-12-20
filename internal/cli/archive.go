package cli

import (
	"bytes"
	"errors"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/archive"
	"github.com/ironsheep/PNut-Fusion/internal/cli/cmdline"
	"github.com/ironsheep/PNut-Fusion/internal/p1/program"
	p2layout "github.com/ironsheep/PNut-Fusion/internal/p2/layout"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// archiveFiles places each file a compile read where a build from the unpacked
// archive looks for it. That build runs in the archive's root, on the top
// source, with no include folder, so a name is searched for in the folder of the
// file it was read beside (the root for the top source's own folder): the file
// goes at that folder's place in the archive, joined to the name the compile
// found it by. That holds for a file the compile found in an include folder or
// the library folder as for one found beside its includer: the rebuild has
// neither, and finds the file by the same name where it looks first.
//
// The files are in the order the compile read them, the data files of FILE
// statements last.
func archiveFiles(reads []source.Read) []archive.File {
	names := make([]string, len(reads))
	for i, r := range reads {
		dir := ""
		if r.Beside >= 0 {
			dir = path.Dir(names[r.Beside])
		}
		names[i] = path.Join(dir, filepath.ToSlash(r.Rel))
	}
	files := make([]archive.File, 0, len(reads))
	for _, data := range []bool{false, true} {
		for i, r := range reads {
			if (r.Kind == source.Data) == data {
				files = append(files, archive.File{Path: r.Path, Name: names[i], Data: r.Data, Modified: r.Modified})
			}
		}
	}
	return files
}

// writeArchive writes the project zip --archive asks for, in the folder of
// the build's other outputs, once the build has written them: the object tree
// of the program that was compiled and the files its compile read, the top
// source first. The zip is then unpacked into a folder of its own and compiled there; a build that fails
// or makes another image than built is refused. A file that cannot be archived
// ends the run with exit 1, and the outputs the build wrote stay; no zip is
// written.
func (s *session) writeArchive(tree *archive.Node, files []archive.File, built artifacts) int {
	now := s.now()
	project := archive.Project{
		Name:  s.paths.Base(s.source, s.paths.Ext(s.source)),
		Tree:  tree,
		Files: files,
		Tool:  s.env.program() + " v" + s.env.Version,
		Now:   now,
	}
	name := s.paths.Join(s.paths.Dir(s.outputs.listing), archive.FileName(project.Name, now))
	data, err := archive.Build(project)
	if err == nil {
		err = s.proveArchive(data, files[0].Name, built)
	}
	if err != nil {
		s.keepOutputs = true
		if refused(err) {
			s.report.error("--archive refused, no archive written: " + err.Error())
		} else {
			s.report.error("--archive: " + err.Error())
		}
		return 1
	}
	if err := os.WriteFile(s.resolve(name), data, 0o644); err != nil {
		s.keepOutputs = true
		s.report.error((&writeError{Name: name, Err: err}).Error())
		return 1
	}
	s.report.info("Wrote " + name)
	return 0
}

// refused reports whether err is a reason the archive cannot be made as the
// build asked, as opposed to a failure to read or write a file.
func refused(err error) bool {
	if _, ok := errors.AsType[*archive.ClashError](err); ok {
		return true
	}
	if _, ok := errors.AsType[*archive.OutsideError](err); ok {
		return true
	}
	_, ok := errors.AsType[*rebuildError](err)
	return ok
}

// rebuildError is an archive whose files do not make the build they came from.
type rebuildError struct {
	reason string
}

func (e *rebuildError) Error() string {
	return "a build from the files archived " + e.reason
}

// compileOptions are the options of the build that proves an archive: those of
// the build that was archived which decide its image, the top source as the
// only operand, the symbols the build defined and undefined, and no output but
// the image. The build runs quietly, in a folder of its own, with no include
// folder, since the archive holds each file where the build looks for it.
//
// Every option is either copied, set here, or left out; the test of this
// function holds each field of cmdline.Options to one of the three.
func compileOptions(opts cmdline.Options, top string, defines, undefines []string) cmdline.Options {
	return cmdline.Options{
		Debug:        opts.Debug,
		FlashFile:    opts.FlashFile,
		EepromSize:   opts.EepromSize,
		DatOnly:      opts.DatOnly,
		NoPreprocess: opts.NoPreprocess,
		Unused:       opts.Unused,

		Define:   defines,
		Undefine: undefines,
		Operands: []string{top},
		Quiet:    true,
	}
}

// proveArchive unpacks the zip data into a folder of its own and compiles the
// top source there, named top in the archive, as a user would from the unpacked archive (compileOptions),
// with its image written in that folder. It returns a *rebuildError unless the
// build succeeds and its images are built's. The folder is removed whatever the
// outcome, and the build writes to neither stream of this one.
func (s *session) proveArchive(data []byte, top string, built artifacts) error {
	dir, err := os.MkdirTemp("", "pnut-fusion-archive-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	if err := archive.Unpack(data, dir); err != nil {
		return err
	}
	defines := s.defines
	if s.target == cmdline.P1 {
		defines = s.p1Defines
	}
	opts := compileOptions(s.opts, top, defines, s.undefines)

	var out, errs bytes.Buffer
	env := Env{Stdout: &out, Stderr: &errs, Version: s.env.Version, Program: s.env.Program, Built: s.env.Built, WorkDir: dir, Clock: s.env.Clock}
	rebuild := newSession([]string{top}, opts, env, &reporter{stdout: &out, stderr: &errs, program: env.program()})
	rebuild.target, rebuild.forced = s.target, s.forced
	if rebuild.run() != 0 {
		return &rebuildError{reason: "fails: " + firstError(errs.String())}
	}
	for _, image := range []struct {
		made []byte
		name string
	}{{built.binary, rebuild.outputs.binary}, {built.flash, rebuild.outputs.flash}} {
		if !rebuilt(rebuild, image.name, image.made) {
			return &rebuildError{reason: "builds a different image (" + filepath.Base(image.name) + ")"}
		}
	}
	return nil
}

// rebuilt reports whether the file the rebuild wrote as name holds made, or
// made is nothing, because the build wrote no such image.
func rebuilt(rebuild *session, name string, made []byte) bool {
	if made == nil {
		return true
	}
	got, err := os.ReadFile(rebuild.resolve(name))
	return err == nil && bytes.Equal(got, made)
}

// firstError is the first line of a build's messages that reports an error,
// whatever its letter case, or else its first line.
func firstError(messages string) string {
	lines := strings.Split(strings.ReplaceAll(messages, "\r\n", "\n"), "\n")
	for _, l := range lines {
		if strings.Contains(strings.ToLower(l), "error") {
			return strings.TrimSpace(l)
		}
	}
	return strings.TrimSpace(lines[0])
}

// archiveFileName is the name a file is archived under, and so the name the
// README's tree gives it: the last element of the path the compile read it
// from, which is spelt as the folder spells it. A file that has no path is
// named as it was asked for.
func archiveFileName(read, asked string) string {
	if read != "" {
		return filepath.Base(read)
	}
	return path.Base(asked)
}

// p2ArchiveTree is the object tree of a P2 build, from the compile's record of
// the objects it compiled and the declarations that named them. A record names
// its file as the compile calls it, which is the name of a document of the
// build, whose path says how the folder spells it.
func (s *session) p2ArchiveTree(n *p2layout.Node) *archive.Node {
	read := map[string]string{}
	for _, doc := range s.registry.Documents() {
		read[doc.Base] = doc.Path
	}
	var tree func(n *p2layout.Node) *archive.Node
	tree = func(n *p2layout.Node) *archive.Node {
		out := &archive.Node{File: archiveFileName(read[n.Source], n.Source)}
		for _, c := range n.Children {
			out.Children = append(out.Children, tree(c))
		}
		return out
	}
	return tree(n)
}

// p1ArchiveTree is the object tree of a P1 compile, from the objects it
// compiled and the OBJ declarations of each. A declaration of an array is one
// node.
func p1ArchiveTree(o *program.Object) *archive.Node {
	out := &archive.Node{File: archiveFileName(o.Path, o.Name)}
	for _, d := range o.Names.Objects {
		if d.File >= len(o.Children) || d.File >= len(o.ChildFiles) {
			continue
		}
		out.Children = append(out.Children, p1ArchiveTree(o.Children[d.File]))
	}
	return out
}
