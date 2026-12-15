# Changelog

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

[v0.2.0]: https://github.com/ironsheep/PNut-Fusion/releases/tag/v0.2.0
[v0.1.0]: https://github.com/ironsheep/PNut-Fusion/releases/tag/v0.1.0
