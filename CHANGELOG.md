# Changelog

## [Unreleased]

### Improvements

- **`-o` sends every output to its folder.** When `-o` names the binary in another folder, the `.lst`, `.map`, `.obj`, `.flash` (P1 `.eeprom`), `--doc` document and `--archive` zip go there too, each with the name it takes from the source; before, only the binary went there and the rest stayed beside the source. A name with no folder, such as `-o x.bin`, changes nothing. `pnut-ts` 1.55.13 still writes the rest beside the source ([CommandLine](CommandLine.md#where-the-outputs-go)). The help line for `-o` now says so, and no longer calls the name a basename: it is the binary's whole file name.
- **`-q` silences `Compiling with DEBUG`**, as the help says it does. `pnut-ts` 1.55.13 still prints it under `-q` ([CommandLine](CommandLine.md#where-pnut-ts-15513-has-a-defect)).

## [v0.5.0] (2026-12-20)

P1 error messages in correct English, at the line and column of the mistake.

The programs the compiler writes are those of 0.4.2, for both chips. Every P2 message is still pnut-ts's, word for word, and `--openspin` still prints OpenSpin's.

### Improvements

- **P1 errors point at the mistake.** A comment or string that is never closed is reported at the brace or quote that opens it, not at the end of the file. A line that ends too soon, such as `A = 5 +`, is reported at its own end, not at the next line. A missing object or data file is reported at the `OBJ` or `FILE` line that names it, and a clock or stack setting that cannot be used at the constant to change. An error at the end of a line now gives the column there and `Offending Item: end of line`, where it gave column 1 and nothing. [P1](P1.md#error-messages) has the whole list.
- **P1 messages are corrected**: spelling, articles, commas, and verbs that were left out. A missing file is named (`Cannot find sensor.spin`), and a file that is empty, cannot be read or is in another encoding is said to be so, where the message was `Can not find/open file.` for all of them. If a script of yours matches the text of a P1 message, check it against [P1](P1.md#error-messages).
- Two `.spin` files on one command line are refused with a message about `.spin` files. It spoke of `.spin2`.
- **Install pages** for [Windows](INSTALL-Windows.md), [macOS](INSTALL-macOS.md) and [Linux and Raspberry Pi](INSTALL-Linux.md) go step by step from the download to your first compiled program, and [Using VS Code](VSCODE.md) sets up the editor. PNut-Fusion installs beside PNut-TS, and you can keep both.
- **[Comparison](Comparison.md)** is a page for users of PNut-TS and of OpenSpin: what stays the same, what you gain, what is different, and how long a compile takes.
- **The name.** The pages now introduce the project as PNut-Fusion (PNuts) and then call it PNuts, after the program you type, `pnuts`. Nothing about the program changes. Where a page compares us with PNut, it now names PNut-TS too.

### For contributors

- The P1 unified leg and the P1 multi-error area hold each error to the line of the mistake and the corrected text. The corrections are two hand-written tables beside OpenSpin's goldens, which are unchanged ([Testing](Testing.md#how-the-golden-suites-run)).
- Parallax's own compiler makes the cog address of a DAT label after `ORGX` 0, as OpenSpin and PNut-Fusion do. It had not been asked when 0.4.2 was released.
- [BUILD-RUN](BUILD-RUN.md#the-dev-container) says what the dev container needs: the two files you supply, where they go, and how to give git your own name.

## [v0.4.2] (2026-12-19)

A regression case for every name and form of Spin and PASM on both chips, and readable names in the P1 listing.

The programs the compiler writes are those of 0.4.1, for both chips, except under `--no-preprocess` on P2, and it takes the same options. A P1 program with a preprocessor error, such as a missing `#include`, is now refused. Both are below. The P2 output matches PNut-TS 1.55.13, and the runtime images are still PNut v55's. The two errors carried over from PNut v55 are described, with workarounds, in [ERRATA.md](ERRATA.md).

### Improvements

- **P1 listing** (`-l` and `--list-verbose`): a child object's method or constant is listed as `START,01`, and a DAT local label as `LOOP'0001`, as in a P2 listing. Unreadable bytes stood there before, and two local labels of one name could look the same. `--openspin -v` still prints OpenSpin's text. [Reports](Reports.md#the-listing) says what the numbers mean.
- **Keep-marker errors** (`-u`) name the marker as you write it and say how to fix it: `Spin2_Keep_Begin has no Spin2_Keep_End; add one below what it keeps`. On P1 they now have the same `file:line:error:` form as on P2, so an editor can jump to the line. [DeadCodeRemoval](DeadCodeRemoval.md#keeping-what-no-compiler-can-see) shows them.
- **Licence notices**: [THIRD-PARTY-NOTICES](THIRD-PARTY-NOTICES.md) now gives the notices of PNut-TS, OpenSpin and its preprocessor, Commander and Go, beside that of the Spin2 VS Code extension. The [README](README.md#what-this-repository-distributes) says that the test programs in the repository are not for distribution, and that some are copies we have modified.

### Fixes

- **A missing `#include` fails a P1 build**, as it does on P2: no file is written and the exit code is 1. Before, the error was printed, and a program without the missing text was written as if all was well. The same holds for an `#include` without quotes, an `#else`, `#elseifdef` or `#endif` with no `#if` before it, and an `#ifdef` that is never closed. If a P1 program of yours stops building, correct the line the error names; `--openspin` still goes on as OpenSpin does. [Preprocessor](Preprocessor.md#spin-p1-source)
- A P1 file that includes itself is reported at the line of the `#include`, with how to avoid it. The error named line 1 of the object before.
- `--no-preprocess` on P2 now compiles the objects of a program as written too. Before, only the source file was, and its objects were still preprocessed.
- The memory map (`-m`) of a P2 program whose file name holds letters outside ASCII lines up its columns, as `pnut-ts` writes them.
- `-v` on a P1 build prints the folders in the order P1 searches them: the folder you run in, the `-I` folders, then the source's own. It printed P2's order.
- The user pages were read against the compiler, statement by statement, and corrected where they differed. The largest corrections: the limits a P1 program can meet ([P1](P1.md#the-limits-you-can-meet)), what a P1 listing's `OBJ bytes` counts ([Reports](Reports.md#the-listing)), and what `-u` keeps at an `ORGX` or an `ORGH` ([DeadCodeRemoval](DeadCodeRemoval.md)).

### For contributors

- **A theory of operations** for both compilers: [how a source file becomes an image](docs/theory-of-operations.md), followed through one small program on each chip with the bytes every step leaves.
- **Language coverage is complete**: 271 of 271 names and 677 of 677 forms for P1, and 1070 of 1070 names and 2733 of 2733 forms for P2. The 987 that had no case at 0.4.1 have one now. [Coverage](Coverage.md#language-coverage) says what the figures cannot show.
- **Coverage reports you can read on GitHub**: [Test coverage by release](docs/coverage/README.md) shows every release side by side for each chip. From this release on, each has a folder that stays, with every name and form linked to a case that proves it, and every piece of code no test runs linked to its source line. The pages were HTML, which GitHub shows as source.
- 71 P2 cases of our own, with goldens from `pnut-ts`: 57 programs in `testdata/p2/LANG-tests`, and 14 that must be refused in `testdata/p2/LANG-EXCEPT-tests`. The P2 corpus is now 964 cases. [Testing](Testing.md#how-the-golden-suites-run) describes the two suites.
- Five P1 cases: `OBJ-tests/lang_mixed_forms`, and four refusals in `EXCEPT-tests`. One of them, four nested `CASE`s, is a program OpenSpin compiles and Parallax's compiler refuses ([ledger](testdata/p1/OPENSPIN-DEFECTS.md), entry 17).
- For a DAT label after `ORGX`, OpenSpin and PNut-Fusion make the cog address 0, and Spin Tools' `spinc` counts on from the code above. Parallax's own compiler has not been asked yet.

## [v0.4.1] (2026-12-18)

Coverage of the Spin and PASM languages, beside coverage of the compiler's code.

The compiler writes what 0.4.0 writes, for both chips, and takes the same options. The P2 output matches PNut-TS 1.55.13, and the runtime images are still PNut v55's. The two errors carried over from PNut v55 are described, with workarounds, in [ERRATA.md](ERRATA.md).

### For contributors

- **Language coverage**: the coverage report shows which instructions, operators, constants, methods, keywords and DEBUG commands of each chip a regression case compiles to the expected output, and which forms of each. It lists the uncovered ones first and names the largest holes. The figures to start from are 271 of 271 names and 628 of 677 forms for P1, and 858 of 1070 names and 2007 of 2733 forms for P2. [Coverage](Coverage.md#language-coverage) says what they mean and what they cannot say.
- `make language-coverage`: those pages alone, in about 30 seconds and with no reference compiler, for work on a regression case.
- `make coverage-report` adds a one-page summary of both languages and the compiler's code, and a page for each chip with every name and form.
- `make coverage-compare`, a new step of the release gate, fails when a coverage figure is lower than the last release's, or when a name or form covered then is not covered now. A gap that was there before stops no release. `make coverage-check` and `make p1-coverage-check` are for upkeep and are not steps of the gate.
- `make doc-audit` is removed. The user pages are read against the code before each release ([Testing](Testing.md#before-a-release-is-tagged)): a script could check a count or a link and never whether a statement is true.

## [v0.4.0] (2026-12-17)

Several errors from one compile, with `--max-errors`, on both chips.

Without `--max-errors` a compile reports its first error and stops, as before, and the P2 output is unchanged. It matches PNut-TS 1.55.13, and the runtime images are still PNut v55's. The two errors carried over from PNut v55 are described, with workarounds, in [ERRATA.md](ERRATA.md).

### New Features

- `--max-errors <n>`: one compile reports up to `n` errors, in the order the compiler meets them, and `0` reports every one. The default is 1. A build with any error writes no file and exits 1, as for one error. Under `--openspin` the option is an unknown word, as OpenSpin has none. [CommandLine](CommandLine.md#several-errors-in-one-compile) shows the list in each `--diagnostics` form.
- **Limit line**: when a compile finds more errors than `--max-errors` allows, `pnuts: Stopped after N errors; use --max-errors 0 to report them all` follows the last diagnostic, on standard error, with or without `-q`.
- `-u` with `--max-errors` reports the errors the same command reports without `-u`, an error in a method nothing calls included. The keep-marker errors then follow them: a begin with no end, an end with no begin, and a begin inside a pair. A marker with nothing to keep, and a pair with nothing between, are reported only for a program with no compile error. [DeadCodeRemoval](DeadCodeRemoval.md#keeping-what-no-compiler-can-see) shows an example.

### Improvements

- **One report for each cause**, under `--max-errors`: a name or an object that is missing is reported once, at its first use, and the uses of a definition that failed are not reported. Lexical errors come first, in source order. A hub, object-size or other limit is not reported after an earlier error. A statement, an `IF`, `REPEAT` or `CASE` construct or a `DAT` line that fails is passed over, and the compile goes on at the next. An unclosed comment, a preprocessor error or a failed `#include` ends the list.

### For contributors

- The multi-error areas, `testdata/p2/MULTI-ERROR-tests` with 25 P2 cases and `testdata/p1/MULTI-ERROR-tests` with 25 P1 cases, hold each `--max-errors` list to the errors a reference compiler reports when each is repaired in turn: `pnut-ts` for P2, OpenSpin for P1. `make regress` runs them against our binary, with and without `-u`, and `make regress-ref` and `make regress-p1-ref` run the chains on the references. The release gate has no new step. One P1 case, with errors in an `#include`d file, carries ledger entry 39: OpenSpin numbers an included file's lines, and the includer's after them, as one text under the includer's name, so the case's gold keeps OpenSpin's places and an `.errlist.EXPECT` holds each error's own. [Testing](Testing.md#the-multi-error-areas) describes them.
- `make doc-audit` reads the case counts of the multi-error areas, and checks a count claim on a line that names them.
- `make coverage-check` reviews the blocks the recovery paths leave unexecuted.
- [Architecture](docs/architecture.md#the-error-list-internalerrlist) describes the collector, `internal/errlist`, and the contract every recovery site follows.

## [v0.3.0] (2026-12-16)

Dead-code removal for both chips with one option, `-u`, and an executable that is now `pnuts`.

Without `-u` the P2 output is unchanged. It matches PNut-TS 1.55.13, and the runtime images are still PNut v55's. The two errors carried over from PNut v55 are described, with workarounds, in [ERRATA.md](ERRATA.md).

### New Features

- `-u` leaves out the methods, objects, variables and DAT regions a program never reaches, on P2 and on P1, and never makes the image larger. Without `-u` removal does not run, and no byte or message comes from it. [DeadCodeRemoval](DeadCodeRemoval.md) says what is kept and why.
- **`-u` report**: what was removed by kind, the hub bytes freed, and a line for each thing kept out of caution. `-v` adds each removal, and `-m` ends the map with a `REMOVED` section. [CommandLine](CommandLine.md#removing-unused-code-with--u) shows each form.
- `{Spin2_Keep}`, `{Spin2_Keep_Begin}` and `{Spin2_Keep_End}` comments keep a method, variables, a DAT region or a whole object that something outside the source uses. Without `-u` they are comments.
- `-i` on P1 writes the preprocessed source as `name__pre.spin`, beside the source and beside each object it names, as P2 writes `name__pre.spin2`.
- **Executable name**: the program is `pnuts`. Every package also holds `pnut-fusion`, which behaves the same and names itself by the name it was started as.

### Improvements

- On P1 an object that declares children prints each preprocessor message of its file once, and each of its files counts once toward the limit of 2048 open files. `--openspin` loads the object twice, as OpenSpin does.
- [P1](P1.md#where-pnut-fusion-differs-from-openspin) lists the file name written as constants and the constant `a >< n` with `n` above 32, two places the P1 compiler gives Parallax's answer and not OpenSpin's.

### Breaking Changes

- **BREAKING**: on P1, and under `--openspin`, `-u` runs PNut-Fusion's removal and not OpenSpin's unused method elimination. Its image differs from OpenSpin's, and the new report replaces the `Unused Method Elimination:` block, so a script that reads the block needs the new lines.

### For contributors

- The source tree checks out on Windows: the three Go files named `con.go`, a Windows device name, are `conblock.go`, and a test holds every tracked path portable.
- `make regress-dcr-ref` has `pnut-ts` and OpenSpin judge the removal and holds the run-time exposure sites to `testdata/dcr/CENSUS`. `make regress` runs the pruned-program leg and the cases of `testdata/dcr`. [Testing](Testing.md#how-the-golden-suites-run) describes them.
- `make release-gate` runs fourteen steps, `make regress-dcr-ref` among them.
- The prune tool, `internal/tools/dcrprune`, writes a program with everything `-u` removes deleted, to reproduce a case a user sends. It is not in a release package.
- The regression harness stops a compiler process that runs past 3 minutes and fails its case.

## [v0.2.0] (2026-12-14)

A native Propeller 1 (Spin and PASM) compiler beside the Propeller 2 one, on one command line, with reports for both chips.

The P2 output is unchanged. It matches PNut-TS 1.55.13, and the runtime images are still PNut v55's. The two errors carried over from PNut v55 are described, with workarounds, in [ERRATA.md](ERRATA.md).

### New Features

- **P1 compiler**: `.spin` files compile to a `.binary`, with `-F` for the `.eeprom` image and `--dat-only` for a `.dat`. For a program OpenSpin compiles correctly the image is OpenSpin's, byte for byte. [P1](P1.md) describes what it compiles.
- `-p1`, `-p2` and `--openspin`: a `.spin` file is compiled for the P1 and a `.spin2` file for the P2, and these choose the chip for a file with another name. `--openspin` reads the rest of the command line as OpenSpin does. [CommandLine](CommandLine.md#choosing-the-chip) has the rules, and the [table of what each option does on each chip](CommandLine.md#options-on-each-chip).
- `-u` on the P1 removes the unused methods and objects OpenSpin's `-u` removes
- `-l` and `--list-verbose`: the listing, on both chips; `--list-verbose` adds each source line's address and bytes
- `-m` and `-t`: the memory map and the object tree, on both chips. [MAP-File-Format](docs/internals/MAP-File-Format.md) describes the P1 map.
- `--doc`: the interface document of the top object, on both chips
- `--archive`: a zip of the project, on both chips
- `--diagnostics gcc`: writes the first line of each error and warning as gcc and clang do, with the column when the compiler knows it, on both chips. The default, `--diagnostics pnut`, keeps the `file:line:error:message` form. [CommandLine](CommandLine.md#error-and-warning-format) has an example.
- `--no-preprocess`: skips the preprocessor, on both chips. On the P1 the preprocessor is OpenSpin's dialect: [Preprocessor](Preprocessor.md#spin-p1-source).
- `-D` on the P1 defines the value 1, and `-U` on the P1 is refused with a message that says so. `#error` stops the compile on both chips.
- The P1 object cache: a warm cached build equals a cold one, as it does for the P2. The cache format changes, so the first build after upgrading recompiles each object once.

[Reports](Reports.md) shows each report with an example for each chip.

### Improvements

- **P1 corrections to OpenSpin**: where OpenSpin writes a truncated image, crashes, reads past a buffer, or gives a message that names the wrong thing, PNut-Fusion refuses the program or compiles it correctly. [P1](P1.md#where-pnut-fusion-differs-from-openspin) lists each, under the headings for the command line, `-u`, sizes and limits, constants, and source text and the preprocessor.
- **Limits**: the P1 compiler stops at the sizes Parallax's compiler stops at, and says which limit it hit. [P1](P1.md#the-limits-you-can-meet) has the table.
- **Float constants**: the P1 compiler reads float literals and folds float expressions as Parallax's compiler does, so a constant can differ from OpenSpin's in the last place, and a float too large is "Floating-point overflow". [P1](P1.md#constants-and-numbers) lists each case.
- **Folder and file names**: a name in `OBJ`, `#include` or `DAT ... FILE`, and the folders of a path, are found whatever their letter case, on every host. Two files that differ only in case, where the name does not say which, are refused with a message that names both.
- **Cache folder errors on Windows**: a cache folder that cannot be created, cleared or written is reported with the error name Node.js gives for the Windows error (EPERM for access denied, ENOENT for a missing path), where the message ended in Windows' own text.

### For contributors

- `make regress` compiles with the built `dist/pnut-fusion` for both chips and checks that it reports the stamped version
- A regression corpus for the P1 in `testdata/p1`, with goldens captured from OpenSpin 1.00.81, and the harness that runs it. [Testing](Testing.md#the-p1-corpus) describes the corpus.
- `make regress-p1-ref` judges the corpus against OpenSpin, and `make regress-p1-spinc` compares Spin Tools' `spinc` with the goldens and requires its disagreements to match `testdata/p1/spinc-classes.txt`
- `make p1-refcover` and `make p1-coverage-check` measure OpenSpin's line coverage over the corpus and require every line not run to be reviewed
- `make p1-tools` builds OpenSpin, its coverage and sanitizer builds, and `spinc` into `dist/ref/` from the sources [BUILD-RUN](BUILD-RUN.md#the-p1-reference-tools) lists
- `make regress-inproc` runs the same suites in the test process, for speed; it certifies nothing
- `make release-gate` runs thirteen steps, including the P1 targets above. The coverage report is the same for two runs that cover the same code.
- `make release-gate` regresses the two Linux binaries a release ships, and the release workflow publishes only binaries whose hashes match the tag's; the packages are smoke-tested as shipped
- The CI workflow starts by hand only

## [v0.1.0] (2026-12-06)

A native Go compiler for the Parallax Propeller 2 (Spin2 and PASM2), built to produce the same output as PNut-TS.

It reads the same options as `pnut-ts` and writes the same `.bin`, `.obj`, `.lst`, `.flash` and `.map` files and the same diagnostics, for Spin2 versions v41 to v55, on Windows, macOS and Linux (x64 and arm64). It matches PNut-TS 1.55.13, and its runtime images are PNut v55's.
Where it differs from `pnut-ts`, the full list is in [CommandLine.md](CommandLine.md#where-pnut-fusion-differs-from-pnut-ts).
Two errors carried over from PNut v55 are described, with workarounds, in [ERRATA.md](ERRATA.md).
Propeller 1 (Spin1/PASM1) support is planned and is not part of this release.

[v0.5.0]: https://github.com/ironsheep/PNut-Fusion/releases/tag/v0.5.0
[v0.4.2]: https://github.com/ironsheep/PNut-Fusion/releases/tag/v0.4.2
[v0.4.1]: https://github.com/ironsheep/PNut-Fusion/releases/tag/v0.4.1
[v0.4.0]: https://github.com/ironsheep/PNut-Fusion/releases/tag/v0.4.0
[v0.3.0]: https://github.com/ironsheep/PNut-Fusion/releases/tag/v0.3.0
[v0.2.0]: https://github.com/ironsheep/PNut-Fusion/releases/tag/v0.2.0
[v0.1.0]: https://github.com/ironsheep/PNut-Fusion/releases/tag/v0.1.0
