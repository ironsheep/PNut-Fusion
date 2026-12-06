# PNut-Fusion - Command Line

A native, cross-platform compiler for the Parallax Propeller 2, written in Go.

![Project Maintenance][maintenance-shield]

[![License][license-shield]](LICENSE)

![GO][go-badge]

[![Release][Release-shield]](https://github.com/ironsheep/PNut-Fusion/releases)

[![GitHub issues][Issues-shield]](https://github.com/ironsheep/PNut-Fusion/issues)

## Table of Contents

On this Page:

- [Usage](#usage) - every option, as `--help` shows it
- [Version](#version) - what `-V` prints
- [Where PNut-Fusion differs from pnut-ts](#where-pnut-fusion-differs-from-pnut-ts) - every deliberate difference, measured on both compilers
  - [How it presents itself](#how-it-presents-itself) - the program name, help, cache folder, verbose lines
  - [Options that differ](#options-that-differ) - `--regression` and `--log`
  - [Failed builds](#failed-builds) - what a build that fails prints, and leaves
  - [Where pnut-ts 1.55.13 has a defect](#where-pnut-ts-15513-has-a-defect) - four places we behave correctly instead

Additional pages:

- [README](README.md) - what PNut-Fusion is and how to install it
- [Preprocessor](Preprocessor.md) - `-D`, `-U`, `-I` and the directives they feed
- [Porting](Porting.md) - what PNut-Fusion accepts that PNut does not
- [ERRATA](ERRATA.md) - errors carried from PNut v55, with workarounds
- [ChangeLog](CHANGELOG.md) - history of releases

## Usage

PNut-Fusion takes the same 22 options as PNut-TS 1.55.13, and reads them the same way, apart from the differences listed [below](#where-pnut-fusion-differs-from-pnut-ts). `-h` or `--help` shows them all (this is the help of v0.1.0):

```text

pnut-fusion: Usage: pnut-fusion [options] filename

Propeller Spin2 compiler - v0.1.0

Options:
  -V, --version               Output the version number
  -d, --debug                 Compile with DEBUG
  -l, --list                  Generate listing files (.lst) from compilation
  -m, --map                   Generate memory map file (.map) from compilation
  -v, --verbose               Output verbose messages
  -a, --altbin                Use alternate .binary name vs. .bin
  -o, --output <name>         Specify output file basename
  -i, --intermediate          Generate *__pre.spin2 after preprocessing
  -q, --quiet                 Quiet mode (suppress banner and non-error text)
  -F, --flashfile             Generate FLASH image file (.flash) suitable for
                              writing to flash chip
  -O, --obj                   Generate object files (.obj) from compilation
  -D, --Define <symbol...>    Define (add) preprocessor symbol(s)
  -U, --Undefine <symbol...>  Undefine (remove) preprocessor symbol(s)
  -I, --Include <dir...>      Add preprocessor include directories
  -C, --cache                 Enable object compilation cache
  --cache-dir <dir>           Set object cache directory (default:
                              .pnut-fusion-cache in current directory)
  --cache-clear               Clear object cache before compiling
  --cache-verify              Prove the cache is honest: also compile without
                              it and fail if the results differ (implies
                              --cache)
  --log <objectName...>       objectName (choices: "all", "outline",
                              "compiler", "elementizer", "parser", "distiller",
                              "preproc", "resolver")
  --regression <testName...>  testName (choices: "resolver", "preproc")
  --pass <passName...>        Stop after passName (choices: "preprocess",
                              "elementize", "con-block")
  -h, --help                  display help for command

      Example:
         $ pnut-fusion my-top-level.spin2         # compile leaving .bin file
         $ pnut-fusion -l my-top-level.spin2      # compile file leaving .bin and .lst files
         
```

The help is always laid out for 80 columns, whatever the width of your terminal, so it reads the same on screen, in a pipe and in a log.

## Version

`-V` or `--version` prints the compiler's version and the range of Spin2 language versions it compiles, then stops:

```text
pnut-fusion v0.1.0 (Spin2 v41–v55)
```

A local build reports what `git describe` says instead of a release number. A release build carries the number of its tag.

If your source names a Spin2 version with `{Spin2_vNN}`, the compiler accepts the versions in that range.

**NOTE:** *A variadic option (`-D`, `-U`, `-I`, `--log`, `--regression` and `--pass`) takes every word after it as a value, your source file's name included. Write the source file first, or put `--` before it. Both compilers read it this way.*

## Where PNut-Fusion differs from pnut-ts

PNut-Fusion is built to give the same output as `pnut-ts`. These are the places where it deliberately does not. Each was measured on both compilers, `pnut-ts` at 1.55.13 (the level `testdata/p2/REFERENCE` states) and `pnut-fusion` at this release. Paths in the quoted output are shortened.

### How it presents itself

| What | pnut-ts 1.55.13 | PNut-Fusion |
| --- | --- | --- |
| Program name | `PNut-TS` and `pnut-ts` | `pnut-fusion`, on every line the command writes about itself |
| Help layout | the usage line is `PNut-TS: Usage: pnut-ts [options] filename` | the usage line is `pnut-fusion: Usage: pnut-fusion [options] filename`, after a blank line, and the text is always laid out for 80 columns, whatever your terminal's width |
| `-o, --output` help text | `Specify output filename` | `Specify output file basename` (the option itself behaves the same) |
| Cache folder | `.pnut-cache` in the current directory | `.pnut-fusion-cache` in the current directory, so the two compilers do not share a cache |
| Banner | `(c) 2024-2026 Iron Sheep Productions, LLC., Parallax Inc.` | `(c) 2026 Iron Sheep Productions, LLC, Parallax Inc.` |
| Predefined `__VERSION__` | the PNut-TS version | the PNut-Fusion version (see [Preprocessor](Preprocessor.md#predefined-symbols)) |

With `-v`, both print the banner, the command line, the working folder and what they are about to write. These lines differ. `pnut-ts` prints:

```text
pnut-ts: Verbose- ext dir [/snapshot/PNut-TS/out/ext]
pnut-ts: Verbose- lib dir [/snapshot/PNut-TS/out/lib]
pnut-ts: Verbose- wkg dir [/proj]
pnut-ts: Verbose- Node version: v22.23.2
```

and `pnut-fusion` prints:

```text
pnut-fusion: Verbose- wkg dir [/proj] (searched 1st for OBJ and FILE)
pnut-fusion: Verbose- lib dir [/workspaces/PNut-Fusion/lib] (searched 2nd for OBJ and FILE)
pnut-fusion: Verbose- inc dir [] (searched 3rd for OBJ and FILE, 1st for #include)
pnut-fusion: Verbose- cache dir [/workspaces/PNut-Fusion/.pnut-fusion-cache] (object cache off)
pnut-fusion: Verbose- runtime embedded: interpreter v55, debugger v51, flash loader, clock setter
pnut-fusion: Verbose- Go version: go1.27.2
```

There is no `ext dir` line because the four runtime images (interpreter, debugger, flash loader and clock setter) are part of the executable. The `inc dir` and `cache dir` lines say where each folder is searched, and `Go version` takes the place of `Node version`.

The `-o` option names the binary outright: the name is a full file name and nothing is added to it. A relative name is placed beside the source file. Only the binary takes the name; the `.lst`, `.map`, `.flash` and `.obj` files still take theirs from the source. If the name, or any output name, is the source file itself, whether by its path or through a link, the build is refused and nothing is written:

```text
pnut-fusion: ERROR- Output file [Ok.SPIN2] would overwrite the source
```

`pnut-ts` refuses the same builds with the same message, behind its own program name.

### Options that differ

**`--regression`** takes `resolver` and `preproc`. PNut-TS also takes `element`, which PNut-Fusion rejects, because it writes no element report. Given `element`, `pnut-ts` carries on (it took the next word, the source file, as the one it rejected), and `pnut-fusion` stops at `element`:

```text
$ pnut-fusion -q --regression element a.spin2
pnut-fusion: error: option '--regression <testName...>' argument 'element' is invalid. Allowed choices are resolver, preproc.

  (See --help for available options)
```

**`--log`** takes the areas the help lists. The channel and the framing match `pnut-ts`: the lines go to standard output, each ends with CRLF and carries no program-name prefix, and `-q` does not silence them. The text of each line is our own, since it traces PNut-Fusion's stages and not PNut-TS's. The choice `all` switches on every area except `preproc`, which you name yourself (`--log all preproc` for both). For example, `--log preproc` on a six-line source prints:

```text
preproc: a.spin2: 6 lines read, 6 lines out, 0 included files
```

and `--log all` prints lines tagged `elementizer:`, `resolver:`, `outline:`, `parser:`, `distiller:` and `compile:`.

### Failed builds

A build that fails after its outputs would be written prints only the diagnostic. `pnut-ts` writes the files, says `Wrote` for each, finds the fault, and removes them again, so its output tells you about files that are gone. PNut-Fusion decides first. For the program `gen_err_f_hub_ram.spin2` (it needs more than 512KB of hub RAM), `pnut-ts -l -O -m` prints `Wrote` lines for the `.obj`, `.lst` and `.map` and then the error, and removes all three. `pnut-fusion` prints:

```text
gen_err_f_hub_ram.spin2:6:error:Program requirement exceeds 512KB hub RAM by 7320 bytes
```

The diagnostic, its text and the exit code (1) are the same in both. A build that succeeds prints a `Wrote` line for every file it writes, in both.

### Where pnut-ts 1.55.13 has a defect

In four places `pnut-ts` 1.55.13 does the wrong thing, and PNut-Fusion does the right one. Each was measured on both.

**A CON redefinition by a built-in with bit 31 set compiles.** `TRUE`, `-1` and `$FFFF_FFFF` are one 32-bit value. With this source (`A = B`, then `A = TRUE`, then `B = $FFFF_FFFF`) `pnut-ts` stops:

```text
t1.spin2:2:error:Symbol is already defined (m541)
```

`pnut-fusion` compiles it. A real conflict, such as `A = 5` against `C = 6`, still fails in both.

**An output path that is a folder gives one diagnostic.** With a folder named `r.bin` beside `r.spin2`, both compilers print the first line:

```text
r.spin2:3:error:EISDIR: illegal operation on a directory, open '/proj/r.bin'
```

`pnut-ts` then tries to delete the folder and ends with a Node stack trace and the Node version. `pnut-fusion` stops after the first line, leaves the folder alone, and exits with 1.

**A warm `--cache` build always equals a cold one.** `pnut-ts` can serve a wrong binary from the cache in two cases, and PNut-Fusion does not:

- With `-d`, when an object stored in the cache above a cache hit was stored with the wrong debug numbers. Building `sibrec_target`, then `top2`, then `top3` with `-d --cache`, the warm `top3.bin` from `pnut-ts` is 9649 bytes and differs from its own uncached build (9617 bytes) at byte 229. The warm `top3.bin` from `pnut-fusion` is 9617 bytes, equal to its uncached build.
- With a `$` outside DAT after a cached child object that has DAT data. The warm `.bin` from `pnut-ts` differs from its uncached build at byte 57. The warm one from `pnut-fusion` is identical to its uncached build.

If you want proof on your own project, `--cache-verify` compiles it both ways and fails if the results differ.

---

> If you like my work and/or this has helped you in some way then feel free to help me out for a couple of :coffee:'s or :pizza: slices or support my work by contributing at Patreon!
>
> [![coffee](https://www.buymeacoffee.com/assets/img/custom_images/black_img.png)](https://www.buymeacoffee.com/ironsheep) &nbsp;&nbsp; -OR- &nbsp;&nbsp; [![Patreon](https://raw.githubusercontent.com/ironsheep/PNut-Fusion/main/docs/images/patreon.png)](https://www.patreon.com/IronSheep?fan_landing=true)[Patreon.com/IronSheep](https://www.patreon.com/IronSheep?fan_landing=true)

---

## How to Contribute

This is a project supporting our P2 Development Community. Please feel free to contribute to this project. You can contribute in the following ways:

- File **Feature Requests** or **Issues** (describing things you are seeing while using our code) at the [Project Issue Tracking Page](https://github.com/ironsheep/PNut-Fusion/issues)
- Fork this repo and then add your code to it. Finally, create a Pull Request to contribute your code back to this repository for inclusion with the projects code. See [BUILD-RUN](BUILD-RUN.md#preparing-a-pull-request)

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

[go-badge]: https://img.shields.io/badge/Go-v1.27-blue
