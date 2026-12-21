# PNut-Fusion (PNuts)

A Parallax Propeller Spin/PASM (P1) and Spin2/PASM2 (P2 or P2X8C4M64P) compiler written in Go. For the P2 it gives the same output as PNut-TS, and for the P1 it compiles as Parallax's Propeller Tool does.

![Project Maintenance][maintenance-shield]

[![License][license-shield]](LICENSE)

![GO][go-badge]

[![Release][Release-shield]](https://github.com/ironsheep/PNut-Fusion/releases)

[![GitHub issues][Issues-shield]](https://github.com/ironsheep/PNut-Fusion/issues)

PNut-Fusion (PNuts) compiles Spin and PASM for the P1, and Spin2 and PASM2 for the P2, as one native executable for Windows, macOS and Linux. For the P2 it reads the same options as PNut-TS (`pnut-ts`) and writes the same `.bin`, `.obj`, `.lst`, `.flash` and `.map` files and the same diagnostics. For the P1 it writes the `.binary`, `.eeprom` and `.dat` images, the same bytes OpenSpin writes for a program OpenSpin compiles correctly, when you do not ask for `-u`. There is nothing to install beside it: no Node, no runtime.

**Do you use PNut-TS or OpenSpin today?** [Comparison](Comparison.md) says what stays the same, what you gain and what is different.

**Release 0.4.0 reports several errors from one compile.** With `--max-errors <n>` a compile goes on past an error and lists up to `n` of them, `0` for every one, on either chip; without it the first error ends the compile, as before ([CommandLine](CommandLine.md#several-errors-in-one-compile)).

Release 0.3.0 added dead-code removal. The program is now `pnuts`, with `pnut-fusion` as a second name for it. A file ending in `.spin` is compiled for the P1 and a file ending in `.spin2` for the P2, and `-p1`, `-p2` and `--openspin` choose instead ([CommandLine](CommandLine.md#choosing-the-chip)). `-u` leaves out the methods, objects, variables and DAT your program never reaches, on either chip, and tells you what it left out ([DeadCodeRemoval](DeadCodeRemoval.md)). Where PNuts differs from `pnut-ts`, [CommandLine](CommandLine.md#where-pnut-fusion-differs-from-pnut-ts) lists each difference, and where it differs from OpenSpin, [P1](P1.md#where-pnut-fusion-differs-from-openspin) does.

## Table of Contents

On this Page:

- [What this Repository Distributes](#what-this-repository-distributes) - the compiler, and not the test programs beside it
- [PNut-Fusion Features](#pnut-fusion-features) - what this compiler does
- [Using PNut-Fusion](#using-pnut-fusion) - a first compile
- [Installing PNut-Fusion](#installing-pnut-fusion) - installation notes for the supported platforms
- [Repository Configuration](#repository-configuration) - more about this Repo
- [Credits](#credits) - who the behaviour and the runtime images come from

Additional pages:

- [Coming from PNut-TS or OpenSpin](Comparison.md) - the three compilers side by side, and how long a compile takes
- Installing on [Windows](INSTALL-Windows.md), [macOS](INSTALL-macOS.md), or [Linux and Raspberry Pi](INSTALL-Linux.md) - step by step, to your first compiled program
- [Using VS Code](VSCODE.md) - compile from the editor
- [PNuts Command-line](CommandLine.md) - command line reference, and where we differ from pnut-ts
- [PNuts P1](P1.md) - what the P1 compiler does, and where we differ from OpenSpin
- [OpenSpin Issues](OpenSpinIssues.md) - every issue we found in OpenSpin, and what PNuts does instead
- [PNuts Dead-Code Removal](DeadCodeRemoval.md) - what `-u` removes and keeps on either chip, the keep marker, and how to send us a case
- [PNuts Reports](Reports.md) - the listing, the memory map, the interface document and the project archive
- [PNuts Preprocessor](Preprocessor.md) - conditional compilation support
- [PNuts Porting Guide](Porting.md) - what PNuts and PNut-TS accept that PNut does not
- [Known Issues](KnownIssues.md) - known issues in P2 output, how to recognise each, and the way around it
- [PNuts Third-Party Notices](THIRD-PARTY-NOTICES.md) - the work of others the compiler contains, and its licences
- [PNuts Theory of Operations](docs/theory-of-operations.md) - how the two compilers work, from source file to image
- [PNuts Repository notes](BUILD-RUN.md) - how to build, run tests, etc.
- [PNuts Testing](Testing.md) - how to compare a release against PNut or PNut-TS
- [PNuts Test coverage by release](docs/coverage/README.md) - what the tests prove of each compiler, release by release
- [PNuts Coverage notes](Coverage.md) - how we measure what the regression suite exercises
- [PNuts Packaging](PACKAGING.md) - how a release is built and published
- [PNuts ChangeLog](CHANGELOG.md) - history of releases (including what's new in this release)
- [P2\_PNut_Public](https://github.com/parallaxinc/P2_PNut_Public) - PNut (for Windows) source is found in the Parallax Repo
- [PNut-TS](https://github.com/ironsheep/PNut-TS) - the TypeScript compiler whose behaviour we follow

## What this Repository Distributes

This repository distributes one thing: the PNuts compiler. The programs under `testdata/` are how we prove that it works correctly. **They are not for distribution**, and the packages you install contain none of them.

Some of those test programs are other authors' work, each under its author's own licence, which PNuts' licence does not cover. **Some are copies we have modified**: the `pruned/` folders under `testdata/dcr/` hold programs with code taken out, to test dead-code removal. Please don't use them in a project or pass them on. Get the author's original instead.

[testdata/dcr/README.md](testdata/dcr/README.md) says which copies are modified, and [testdata/p1/SOURCES.md](testdata/p1/SOURCES.md) says where each P1 program came from and under what terms.

## PNut-Fusion Features

The features of this implementation are:

- A full P2 compiler (equivalent to PNut on Windows, and to PNut-TS) for all platforms, as one executable written in Go
- A full P1 compiler, which writes the `.binary`, `.eeprom` and `.dat` images. [P1](P1.md) lists the places where it corrects OpenSpin's mistakes, and `-i` writes the P1 preprocessed source
- Dead-code removal on both chips with one option, `-u`: it leaves out the methods, objects, variables and DAT regions the program never reaches, reports what it left out and how many hub bytes that freed, and never makes the image larger. A `{Spin2_Keep}` comment keeps what only something outside your source uses. Without `-u` removal does not run. [DeadCodeRemoval](DeadCodeRemoval.md) has the rules
- Listing, object, binary, flash image and memory map output compatible with PNut, checked against PNut-TS on 964 golden cases: its own regression corpus of 893, and 71 of ours for the names and forms of Spin2 and PASM2 that corpus does not show
- A command line tool with every option of `pnut-ts`, on one command line for both chips: a `.spin` file is compiled for P1, a `.spin2` file for P2, and `-p1` or `-p2` chooses instead ([CommandLine](CommandLine.md#choosing-the-chip)). `--openspin` reads the rest of the command line as OpenSpin does
- A full featured light-weight [preprocessor](Preprocessor.md), and OpenSpin's own dialect on the P1
- A persistent object cache that skips recompiling child objects whose inputs have not changed, including inputs further down the tree, such as an object your object uses, a file kept with `#include`, or a file embedded with `DAT ... FILE`. A warm cached build always equals a cold one
- `--cache-verify` proves a cached build is honest: it compiles the project a second time, in a compile of its own that never opens the cache, and fails the build if the two results differ
- A warning when one build reaches byte-identical source through two different paths, naming both files
- Reports, on both chips: the listing (`-l` and `--list-verbose`), the memory map and the object tree (`-m` and `-t`), the interface document of the top object (`--doc`) and a zip of the project (`--archive`). [Reports](Reports.md) shows each, with an example for each chip
- A failed build prints its diagnostic and nothing else: no `Wrote` line for a file it then removes

## Using PNut-Fusion

Compile a P2 program, leaving a `.bin` file beside it, or add `-l` for a `.lst` listing too:

```bash
pnuts my-top-level.spin2
pnuts -l my-top-level.spin2
```

Compile a P1 program, leaving a `.binary` file beside it, or add `-F` for the `.eeprom` image too, and `-m` for the memory map:

```bash
pnuts my-top-level.spin
pnuts -F -m my-top-level.spin
```

`pnuts -h` shows every option, and `pnuts -V` shows the version and the Spin2 versions it compiles. Each package also holds `pnut-fusion`, a second name for the same program: it behaves identically and names itself `pnut-fusion` when you start it by that name. [CommandLine](CommandLine.md) has both, option by option, and [Reports](Reports.md) shows what the report options write.

## Installing PNut-Fusion

Follow the page for your machine. Each goes step by step from the download to your first compiled program, and says how to update:

- [Installing on Windows](INSTALL-Windows.md)
- [Installing on macOS](INSTALL-macOS.md)
- [Installing on Linux and Raspberry Pi](INSTALL-Linux.md)

Then, to compile from your editor, see [Using VS Code](VSCODE.md).

These .zip files are available for each release:

| Archive Name | Operating System | Architecture | Contents |
| --- | --- | --- | --- |
| pnut-fusion-linux-arm64-{MMmmpp}.zip | Linux, RPi | ARM 64 bit | pnut-fusion-linux-arm64-{MMmmpp}/ folder holding pnut_fusion/ |
| pnut-fusion-linux-x64-{MMmmpp}.zip | Linux | Intel x86-64 bit | pnut-fusion-linux-x64-{MMmmpp}/ folder holding pnut_fusion/ |
| pnut-fusion-macos-arm64-{MMmmpp}.zip | macOS | Apple Silicon | DMG installer |
| pnut-fusion-macos-x64-{MMmmpp}.zip | macOS | Intel x86-64 bit | DMG installer |
| pnut-fusion-win-arm64-{MMmmpp}.zip | Windows | ARM 64 bit | pnut-fusion-win-arm64-{MMmmpp}/ folder holding pnut_fusion/ |
| pnut-fusion-win-x64-{MMmmpp}.zip | Windows | Intel x86-64 bit | pnut-fusion-win-x64-{MMmmpp}/ folder holding pnut_fusion/ |

**NOTE:** *where {MMmmpp} is the packed release version. (E.g., 000100 means v0.1.0, 010003 means v1.0.3)*

The `pnut_fusion/` folder (on macOS, the folder inside the DMG) holds the compiler and this documentation: **README.md**, **CHANGELOG.md**, **CommandLine.md**, **P1.md**, **DeadCodeRemoval.md**, **Reports.md**, **Preprocessor.md**, **Porting.md**, **KnownIssues.md**, **OpenSpinIssues.md**, **THIRD-PARTY-NOTICES.md**, **AUTHORS**, **copyright** and **LICENSE.txt**.

The folder goes beside PNut-TS's on each system, and you can keep both compilers:

| System | PNuts | PNut-TS |
| --- | --- | --- |
| Windows | `C:\Programs\IronSheepProductions\pnut_fusion` | `C:\Programs\IronSheepProductions\pnut_ts` |
| macOS | `/Applications/pnut_fusion` | `/Applications/pnut_ts` |
| Linux, Raspberry Pi | `/opt/pnut_fusion` | `/opt/pnut_ts` |

**NOTE:** *The macOS installers are signed and notarized, so they should run without Gatekeeper warnings. The Windows and Linux zips are not signed. See [PACKAGING](PACKAGING.md) for how each is built.*

## Repository Configuration

This project builds with Go, at the version `go.mod` names, and `make`. To clone the repository, build the compiler and run the regression corpus, start with [BUILD-RUN](BUILD-RUN.md). There is also a dev container in `.devcontainer/`, with both and the tools the tests need. It is built from two files that we do not provide, and [BUILD-RUN](BUILD-RUN.md#the-dev-container) says where to get them and where to put them.

## How to Contribute

This is a project supporting our P2 Development Community. Please feel free to contribute to this project. You can contribute in the following ways:

- File **Feature Requests** or **Issues** (describing things you are seeing while using our code) at the [Project Issue Tracking Page](https://github.com/ironsheep/PNut-Fusion/issues)
- Fork this repo and then add your code to it. Finally, create a Pull Request to contribute your code back to this repository for inclusion with the projects code. See [BUILD-RUN](BUILD-RUN.md#preparing-a-pull-request)

---

> If you like my work and/or this has helped you in some way then feel free to help me out for a couple of :coffee:'s or :pizza: slices or support my work by contributing at Patreon!
>
> [![coffee](https://www.buymeacoffee.com/assets/img/custom_images/black_img.png)](https://www.buymeacoffee.com/ironsheep) &nbsp;&nbsp; -OR- &nbsp;&nbsp; [![Patreon](https://raw.githubusercontent.com/ironsheep/PNut-Fusion/main/docs/images/patreon.png)](https://www.patreon.com/IronSheep?fan_landing=true)[Patreon.com/IronSheep](https://www.patreon.com/IronSheep?fan_landing=true)

---

## Credits

PNuts is jointly owned by Iron Sheep Productions and Parallax Inc., as the [copyright](copyright) file says, and is licensed under the MIT License.

**The P2 compiler** takes its behaviour from two projects:

- **PNut-TS**, by Stephen M Moraco and Chip Gracey (MIT, Iron Sheep Productions and Parallax Inc.), the TypeScript port of PNut. Its regression corpus and `.GOLD` files are what PNuts is checked against.
- **PNut**, by Chip Gracey, the Windows compiler that PNut-TS ports. Thank you Chip!

**The P1 compiler** follows **OpenSpin**, by Roy Eltham, from Chip Gracey's x86 code (MIT, 2012-2016 Parallax Inc.). Its preprocessor is by Eric R. Smith (2012 Total Spectrum Software Inc., MIT).

**The `--doc` document** is written by code derived from the Spin2 VS Code extension (MIT, Iron Sheep Productions).

[THIRD-PARTY-NOTICES](THIRD-PARTY-NOTICES.md) carries the licence notice of each of these in full, with those of Go and of the Commander library, whose command-line rules we follow.

**Parallax material committed in this repository.** Two things in the source tree are Parallax's, not ours:

- the four runtime images every P2 program is built with (the Spin2 interpreter, the debugger, the flash loader and the clock setter), in `internal/p2/ext`
- the extract of PNut's `p2com.asm` that the floating-point audits read, `internal/p2/pfloat/testdata/p2com_extract.txt`

**Other authors' code committed in this repository.** The P1 programs under `testdata/p1/PROGRAMS/` are third-party code from the Parallax Object Exchange, kept only as inputs to the regression tests. Each file is under its author's own licence (MIT for most, and also CC BY, "unmodified only" terms and the `Basic_I2C_Driver` grant), and PNuts' licence does not cover them. [testdata/p1/SOURCES.md](testdata/p1/SOURCES.md) is the notice that names where each came from and under what terms. The dead-code removal tests, `testdata/dcr/p1/prog_*/`, hold copies of these programs, and the copies in their `pruned/` folders are modified by us and not for distribution ([testdata/dcr/README.md](testdata/dcr/README.md)).

## Disclaimer and Legal

Parallax, Propeller Spin, and the Parallax and Propeller Hat logos are trademarks of Parallax Inc., dba Parallax Semiconductor

---

## License

Licensed under the MIT License.

Follow these links for more information:

### [Copyright](copyright) | [License](LICENSE)

[maintenance-shield]: https://img.shields.io/badge/maintainer-stephen%40ironsheep%2ebiz-blue.svg?style=for-the-badge

[license-shield]: https://img.shields.io/badge/License-MIT-yellow.svg

[Release-shield]: https://img.shields.io/github/release/ironsheep/PNut-Fusion/all.svg

[Issues-shield]: https://img.shields.io/github/issues/ironsheep/PNut-Fusion.svg

[go-badge]: https://img.shields.io/github/go-mod/go-version/ironsheep/PNut-Fusion
