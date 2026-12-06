# Changelog

## [0.1.0] - 2026-12-05

A native Go compiler for the Parallax Propeller 2 (Spin2 and PASM2), built to produce the same output as PNut-TS.

It reads the same options as `pnut-ts` and writes the same `.bin`, `.obj`, `.lst`, `.flash` and `.map` files and the same diagnostics, for Spin2 versions v41 to v55, on Windows, macOS and Linux (x64 and arm64). It is checked against the PNut-TS 1.55.13 regression corpus, and its runtime images are PNut v55's.
The differences from `pnut-ts` are listed in [CommandLine.md](CommandLine.md#where-pnut-fusion-differs-from-pnut-ts): they are the program name, a few verbose lines, and the places where `pnut-ts` 1.55.13 has a defect that PNut-Fusion does not repeat.
Two errors carried over from PNut v55 are described, with workarounds, in [ERRATA.md](ERRATA.md).
Propeller 1 (Spin1/PASM1) support is planned and is not part of this release.

[0.1.0]: https://github.com/ironsheep/PNut-Fusion/releases/tag/v0.1.0
