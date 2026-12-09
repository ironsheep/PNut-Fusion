# Changelog

## [Unreleased]

A regression corpus for Propeller 1 (Spin1/PASM1) and the harness that runs it, for contributors; the compiler and its output are unchanged.

Propeller 1 compilation is still planned and is not part of this release. Nothing changes for anyone who only uses `pnut-fusion`. It matches PNut-TS 1.55.13, as before, and its runtime images are still PNut v55's; the two errors carried over from PNut v55 are described, with workarounds, in [ERRATA.md](ERRATA.md).

### New Features

- `make regress-p1-ref`: judges the P1 corpus in `testdata/p1` against OpenSpin 1.00.81, which the goldens were captured from
- `make regress-p1-spinc`: compares Spin Tools' `spinc` with those goldens, and requires its disagreements to match `testdata/p1/spinc-classes.txt`
- `make p1-refcover` and `make p1-coverage-check`: measure OpenSpin's line coverage over the corpus and require every line not run to be reviewed
- `make p1-tools`: builds OpenSpin, its coverage and sanitizer builds, and `spinc` into `dist/ref/` from the reference sources listed in BUILD-RUN.md
- `make release-gate` runs thirteen steps, the P1 targets above among them

[Testing](Testing.md#the-p1-corpus) describes the corpus, and [BUILD-RUN](BUILD-RUN.md#the-p1-reference-tools) says where to get the tools.

## [v0.1.0] (2026-12-06)

A native Go compiler for the Parallax Propeller 2 (Spin2 and PASM2), built to produce the same output as PNut-TS.

It reads the same options as `pnut-ts` and writes the same `.bin`, `.obj`, `.lst`, `.flash` and `.map` files and the same diagnostics, for Spin2 versions v41 to v55, on Windows, macOS and Linux (x64 and arm64). It matches PNut-TS 1.55.13, and its runtime images are PNut v55's.
Where it differs from `pnut-ts`, the full list is in [CommandLine.md](CommandLine.md#where-pnut-fusion-differs-from-pnut-ts).
Two errors carried over from PNut v55 are described, with workarounds, in [ERRATA.md](ERRATA.md).
Propeller 1 (Spin1/PASM1) support is planned and is not part of this release.

[Unreleased]: https://github.com/ironsheep/PNut-Fusion/compare/v0.1.0...HEAD
[v0.1.0]: https://github.com/ironsheep/PNut-Fusion/releases/tag/v0.1.0
