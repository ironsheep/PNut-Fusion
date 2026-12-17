// Package p1corpus describes the P1 golden corpus under testdata/p1: the
// manifest each area directory carries, the checks that hold a directory to
// its manifest, and the portability rules every committed path obeys.
//
// The manifest is the one place a case's runs are written down. The P1
// harness, the golden capture tool, the generator of large inputs, the import
// tool and the reference coverage run all read it, and none keeps a list of
// its own.
//
// # Area directories
//
// An area directory (testdata/p1/UNUSED-tests, for example) holds a file named
// MANIFEST and one folder per case that names a committed input. A case whose
// inputs are all generated has no folder in the repository, since git holds
// no empty folder; the harness makes it in its staging copy. Folders the
// manifest declares as shared include data (by convention under _shared/)
// are not cases. The manifest is an allow-list: every file in the directory
// is named by it, except the MANIFEST itself, the .GOLD files a capture
// writes beside a case's files, the expected files beside them and their
// provenance record (below), and hidden files, which are never inputs. Generated inputs are named but not
// committed: the folder must not hold them.
//
// # Syntax
//
// A manifest is UTF-8 text, read line by line. A line whose first non-blank
// character is # is a comment, and blank lines are ignored. Every other line
// is a keyword followed by tokens separated by spaces or tabs. A token that
// begins with a double quote is a Go string literal, for a name holding a
// space, an empty argument, or a token that would otherwise begin with a
// quote. Indenting the lines of an entry is the convention, not a rule.
//
//	case <name>
//		file <path>
//		gen <path> <sha256> <generator> [<arg>...]
//		run [dir=<folder>] [no-golden=<entry>] [corrects=<entry>[,<entry>...]] <top> [<option>...]
//		run [dir=<folder>] [no-golden=<entry>] [corrects=<entry>[,<entry>...]] raw: [<arg>...]
//		step <place> <rewrite>
//		stop <place> <class> <text>
//	shared <folder>
//		file <path>
//
// case starts the entry of the case folder <name>, a single path component.
// Cases appear in byte order of their names, each once.
//
// file names an input file of the case, relative to the case folder: a
// source, a child object, a DAT FILE input, a file in an include folder.
// Only named files are committed.
//
// gen names an input that is not committed because the repository can make
// it: <generator> and its arguments say how, and <sha256> (64 lower-case hex
// digits) is the digest the generated file must have. The harness makes the
// file in its staging copy before the case's first compile.
//
// run is one compile of the case. A case has one or more runs, and no two of
// a case's runs are the same (Run.ID).
//   - dir=<folder> is the working folder of the run, relative to the case
//     folder. Without it the run starts in the case folder.
//   - no-golden=<entry> marks a leg whose reference output rests on undefined
//     behaviour in the reference compiler. <entry> is the number of its entry
//     in the defect ledger, testdata/p1/OPENSPIN-DEFECTS.md (LedgerName). Load
//     requires the ledger to hold that entry and the entry's column "Legs with
//     no golden" to name at least one case (ReadLedger, Manifest.Check); the
//     set of such entries is the ledger's, and no code carries it. Such a run
//     never gets a golden and is never compared with the reference.
//   - corrects=<entry>,... marks a run whose reference output PNut-Fusion
//     corrects, by the entries of the defect ledger named, each once. Load
//     requires each entry to be in the ledger and of a class a run may
//     correct (Ledger.Correctable), and a run that also carries no-golden=
//     to name that entry among them. The run keeps its goldens, if it has
//     any; its expected files say what PNut-Fusion's compiler must produce
//     instead.
//   - the attributes before the top or raw: may come in any order.
//   - <top> is the file the compiler is given, relative to the working
//     folder. Joined to dir= it must name a file or gen of the case.
//   - each <option> is a neutral term (Term), passed in the order written.
//     Order matters to the reference compiler: eeprom before binary differs
//     from binary before eeprom, and a define before no-preprocessor differs
//     from one after it.
//   - raw: ends the run's own fields. Every token after it is an argument
//     for the reference compiler, verbatim, for a run that tests the
//     reference's own option parsing. Such a run cannot be put in neutral
//     terms and runs against the reference only. An output path is written
//     as OutPlaceholder, which the harness replaces with a path in its
//     staging copy. A raw argument never holds a host path.
//
// shared declares a folder of include data, relative to the area directory,
// and file names its files relative to that folder. Shared folders appear in
// byte order, each once. A run reaches one through an include option.
//
// # Multi-error cases
//
// The multi-error areas (testdata/p2/MULTI-ERROR-tests and
// testdata/p1/MULTI-ERROR-tests) use the same format, with three more terms.
// A golden area uses none of them (Manifest.UsesMultiError).
//   - max-errors=<n> is an attribute of a run: the limit PNut-Fusion's
//     compiler is given as --max-errors. Without it every error is reported.
//   - step is one step of the case's certification, in the order the
//     reference reports the errors. <place> is file:line, the file relative
//     to the run's working folder, or the file alone for an error the
//     reference reports with no place: the reference's next error must be
//     there. <rewrite> is the recovery the step then applies, written as
//     source; every rewrite keeps each file's line count:
//     blank <line>[-<line>] empties lines of the place's file;
//     replace <line> <old> <new> replaces the one occurrence of <old> on a
//     line of the place's file with <new>; replace-all <name> <literal>
//     replaces every use of a name in the place's file with a numeric
//     literal; file <stub> adds the stub <stub> from the case's StubDir to
//     the working folder.
//   - stop is the case's last step, for an error the reference reports once
//     the earlier ones are repaired and PNut-Fusion's compiler rightly does
//     not report (StopClass): the reference's next error must be at <place>
//     with the message <text>.
//
// The rules a rewrite must keep, so that it repairs and never deletes a
// definition, are the harness's (package regress), which applies the steps.
//
// # Expected files
//
// A golden records what the reference compiler did, right or wrong. Where an
// entry of the defect ledger says the reference is wrong, the run that shows
// it carries corrects=, and beside its golden lies an expected file, named
// like the golden with ExpectSuffix in place of .GOLD: what PNut-Fusion's
// compiler must produce. An artifact the corrected run does not produce at
// all is an empty file with AbsentSuffix in its place. The reference is still
// held to the goldens; PNut-Fusion's compiler is held to the expected file
// where one exists and to the golden elsewhere. A corrected run with no golden
// has nothing to fall back on, so its expected files say how it ends.
// An expected file is written from the ledger entry and its authority, never
// from PNut-Fusion's own output, and the area's EXPECT-PROVENANCE.md
// (ProvenanceName) records how each was derived.
//
// Manifest.VerifyExpected holds these files to the manifest, given the golden
// names the harness's naming rule gives each run: an expected file that
// stands for no golden of a corrected run fails, and so does a corrected run
// with no expected file.
//
// # Options
//
// The neutral terms name what a run asks for, never a compiler's letters, so
// one manifest serves every compiler the harness drives. Each term's comment
// names the OpenSpin option it stands for. A run's output location is never
// an option: the harness chooses it.
//
// # Example
//
//	case top_in_subdir
//		file sub/top.spin
//		file sub/child.spin
//		run sub/top.spin quiet
//		run dir=sub top.spin quiet tree
//
//	case overflow
//		file top.spin
//		gen big.bin 3f…(64 hex digits) fill-bytes 131073
//		run top.spin quiet include=../_shared/children
//		run no-golden=9 top.spin quiet unused
//		run corrects=16 top.spin quiet eeprom-size=140000
//		run raw: -q -o{out} top.spin
//
//	shared _shared/children
//		file child.spin
//
// # Quiet runs
//
// quiet is a term like any other, written where the run asks for it. A
// quiet run hides the banner and, in the reference, the removal report, the
// listing and the documentation, so the same options with and without quiet
// are different runs. The harness adds nothing a run does not name.
package p1corpus
