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
- [Choosing the chip](#choosing-the-chip) - `.spin` is P1, `.spin2` is P2, and `-p1`, `-p2`, `--openspin`
- [Options on each chip](#options-on-each-chip) - what each option does on P1 and on P2, and which are refused
  - [Error and warning format](#error-and-warning-format) - `--diagnostics`, and the line an editor reads
  - [The interface document](#the-interface-document) - what `--doc` writes, and where
  - [The project archive](#the-project-archive) - what `--archive` writes, and when it refuses
- [OpenSpin's command line](#openspins-command-line) - `--openspin`, and where it differs from OpenSpin
- [Version](#version) - what `-V` prints
- [Where PNut-Fusion differs from pnut-ts](#where-pnut-fusion-differs-from-pnut-ts) - every deliberate difference, measured on both compilers
  - [How it presents itself](#how-it-presents-itself) - the program name, help, cache folder, verbose lines
  - [Options pnut-ts does not have](#options-pnut-ts-does-not-have) - the P1 options, the reports and the target words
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

PNut-Fusion reads one command line for both chips. It takes 31 options: the 22 that PNut-TS 1.55.13 takes, read the same way apart from the differences listed [below](#where-pnut-fusion-differs-from-pnut-ts), eight more for the P1 images and the new reports, and `--diagnostics`, which chooses how errors are written. `-h` or `--help` shows them all (this is the help of v0.2.0):

```text

pnut-fusion: Usage: pnut-fusion [options] filename

Propeller Spin/PASM and Spin2/PASM2 compiler - v0.2.0

Options:
  -V, --version               Output the version number
  -d, --debug                 Compile with DEBUG (P2 only)
  -l, --list                  Generate listing files (.lst) from compilation
  --list-verbose              Generate annotated listing files (.lst) from
                              compilation (implies --list)
  -m, --map                   Generate memory map file (.map) from compilation
  -t, --tree                  Output the object tree of the compilation
  -v, --verbose               Output verbose messages
  -a, --altbin                Use alternate .binary name vs. .bin (P1 always
                              writes .binary)
  -o, --output <name>         Specify output file basename
  -i, --intermediate          Generate *__pre.spin2 (P1: *__pre.spin) after
                              preprocessing
  -q, --quiet                 Quiet mode (suppress banner and non-error text)
  --diagnostics <format>      Error and warning format; gcc puts the column in
                              the first line (default: pnut) (choices: "pnut",
                              "gcc")
  -F, --flashfile             Generate FLASH image file (.flash) suitable for
                              writing to flash chip (P1: EEPROM image file
                              (.eeprom))
  -M, --eeprom-size <bytes>   EEPROM image size for --flashfile (P1 only;
                              default 32768, up to 16777216)
  --dat-only                  Generate the DAT sections only (.dat) in place of
                              the binary (P1 only)
  -O, --obj                   Generate object files (.obj) from compilation (P2
                              only)
  --doc                       Generate the documentation of the top object
  --archive                   Generate a zip archive (.zip) of every file the
                              compilation read
  -D, --Define <symbol...>    Define (add) preprocessor symbol(s)
  -U, --Undefine <symbol...>  Undefine (remove) preprocessor symbol(s) (P2
                              only)
  -I, --Include <dir...>      Add preprocessor include directories
  --no-preprocess             Compile the source as written, without
                              preprocessing
  -u, --unused                Remove unused methods (P1 only)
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

Target (a .spin file is compiled for P1, a .spin2 file for P2; these words,
anywhere in the command line, choose instead):
  -p1                         Compile for P1 (Spin/PASM), whatever the file's
                              extension
  -p2                         Compile for P2 (Spin2/PASM2), whatever the file's
                              extension
  --openspin                  Compile for P1, reading every other argument as
                              OpenSpin does (--openspin -h lists them)

      Example:
         $ pnut-fusion my-top-level.spin2         # compile leaving .bin file
         $ pnut-fusion -l my-top-level.spin2      # compile file leaving .bin and .lst files
         $ pnut-fusion my-top-level.spin          # compile for P1 leaving .binary file
         
```

The help is always laid out for 80 columns, whatever the width of your terminal, so it reads the same on screen, in a pipe and in a log.

**NOTE:** *This build compiles P1 and writes the `.binary`, the `.eeprom` (`-F`) and the `.dat` (`--dat-only`). It removes unused methods and objects with `-u`, as OpenSpin does (see below). With `-l` it writes the P1 listing, in the shape of the P2 listing, and with `-u` the lists of what was removed are printed as with `-v`; with `--dat-only` no listing is written and a warning says so. With `-m` it writes the P1 memory map, and with `-t` it prints the object tree, which is the map's OBJECT TREE section, on both chips; with `--dat-only` neither can be made and a warning says so. It does not yet write the P1 preprocessed source: `-i` on a P1 compile stops with* `ERROR- P1 (Spin/PASM) preprocessed source is not in this build yet` *and exit code 1. With `--list-verbose` it writes the annotated listing on both chips: each source line beside the hub address, the cog address and the bytes it produced, image by image in the map's order; with `--dat-only` no listing is written and a warning says so. With `--doc` it writes the top object's interface document on both chips ([below](#the-interface-document)). With `--archive` it writes the project zip on both chips ([below](#the-project-archive)).*

## Choosing the chip

A file ending in `.spin` is compiled for the P1 and a file ending in `.spin2` for the P2, whatever the case of the extension. Three words choose instead:

| Word | What it does |
| --- | --- |
| `-p1` | compile for P1, whatever the file's extension |
| `-p2` | compile for P2, whatever the file's extension: `-p2 x.spin` compiles **x.spin** as Spin2 |
| `--openspin` | compile for P1, and read every other word as OpenSpin does ([below](#openspins-command-line)) |

The three words are taken out of the command line before any option is read, wherever they stand, so none of them is ever taken as an option's value: `-D X -p1 top.spin2` defines `X` and compiles **top.spin2** for P1. `-p1` with `-p2`, and `--openspin` with `-p2`, are refused.

A name with no extension is looked for as `name.spin` and as `name.spin2`. When only one of them exists, that file is compiled, for its chip. When both exist, the command is refused and the message names both files and the word that picks each:

```text
pnut-fusion: error: [top] could be [top.spin] or [top.spin2]; give -p1 to compile [top.spin] or -p2 to compile [top.spin2]
```

With `-p1` or `-p2` the name takes that chip's extension. When no file decides, because none is named or its extension is another one (`top.txt`), the target is P2, exactly as in v0.1.0.

## Options on each chip

Each option means the same thing on both chips. An option that one chip cannot honour is refused on that chip, before anything is printed, with a message that names the chip the option belongs to, and exit code 1:

```text
pnut-fusion: error: option '-d, --debug' is for P2 only: P1 has no DEBUG
```

| Option | P2 | P1 |
| --- | --- | --- |
| `-h`, `-V`, `-q`, `-v`, `-o`, `-I`, `-C` and the other cache options | as in pnut-ts | the same; `-u` and `--dat-only` neither read the cache nor write it, and say so in the cache line |
| `-D` | a presence-only symbol; `NAME=value` is refused | the same; the symbol is defined with the value 1, as OpenSpin defines it, and keeps the case you give, since OpenSpin's preprocessor tells names apart by case |
| `-U` | blocks a `#pragma exportdef` | refused: P1 has no `#pragma exportdef` |
| `-i` | writes the preprocessed source as `name__pre.spin2` | writes it as `name__pre.spin` |
| `-l`, `-m` | the listing and the memory map | the same files, for the P1 program |
| `--list-verbose`, `-t, --tree`, `--doc`, `--archive` | the annotated listing, the object tree, the documentation, the project zip | the same |
| `-F` | the `.flash` file beside the `.bin` | the `.eeprom` file beside the `.binary`, `-M` bytes long |
| `-M, --eeprom-size` | refused | the size of the EEPROM image: 32768 bytes unless you give it, at most 16777216 |
| `--dat-only` | refused | writes `name.dat`, holding only the DAT sections, in place of the `.binary` |
| `--no-preprocess` | compiles the source as written: a `#` line is a line of source | the preprocessor is off, as with OpenSpin's `-p` |
| `-u, --unused` | refused: on P2 it arrives with dead-code removal | removes unused methods and objects, as OpenSpin's `-u` does: it compiles twice, the second time without what the first shows no call reaches, and prints `Unused Method Elimination:` with what it removed (the names too, with `-v` or `-l`) before the lines that announce the files written; `-q` leaves them out. OpenSpin's own mistakes in it are kept for now, and it removes no more than OpenSpin's does |
| `-d` | compiles with DEBUG | refused |
| `-a` | names the binary `.binary` | accepted, with no effect: the P1 image is always `.binary` |
| `-O` | writes the `.obj` files | refused: no P1 object file format is defined |
| `--log`, `--pass`, `--regression` | [as described below](#options-that-differ) | refused: they look inside the P2 compiler |
| `--diagnostics` | the form of each error's first line, [below](#error-and-warning-format) | the same |

A P1 compile prints what a P2 compile prints: the same banner, the same `Wrote` and verbose lines, the same exit codes, on the same streams. Its output files are named by the same rules (`-o` is described [below](#how-it-presents-itself)). A P1 error is reported in the form of a P2 error, on standard error, followed by what OpenSpin tells about it, so a tool that reads P2 errors reads P1 errors too:

```text
top.spin:12:error:Expected "," or ")"
    Column: 13
    Line: x := foo(1 2
    Offending Item: 2
```

An error at the end of the file shows `Line: End Of File` and no offending item. An error that has no place in the file is its first line alone, at line 1.

### Error and warning format

The first line of every error and warning, on both chips, is `file:line:error:message` (or `warning`), with no spaces around the colons. That is the line an editor reads, with a pattern such as `^(.*):(\d+):\s*(warning|error):\s*(.*)$`. `--diagnostics gcc` writes the first line the way gcc and clang do instead, with the column when the compiler knows it, so an editor that reads that form can jump to the place in the line:

```text
$ pnut-fusion -q --diagnostics gcc top.spin
top.spin:2:14: error: Expected ","
    Line:   x := foo(1 2)
    Offending Item: 2
```

The column moves into the first line, so there is no `Column:` line; the other indented lines are unchanged. A P2 error carries no column, so it is `top.spin2:2: error: Expected an expression term (m172)`. `--diagnostics pnut` is the default. Under `--openspin` errors keep OpenSpin's own form, `top.spin(2:14) : error : ...`, and `--diagnostics` is not one of OpenSpin's options.

**NOTE:** *Keep the default when a tool reads the line with a pattern like the one above. A `file:line:column:` line still matches it, but the file is read as `top.spin:2` and the line as `14`.*

### The interface document

`--doc` writes the top object's interface document as `name.txt` beside the source, wherever `-o` puts the binary. It is the last file written but for the [project archive](#the-project-archive), and its `Wrote` line is the last but for the archive's:

```text
$ pnut-fusion -q --doc docgen_sensors.spin2
pnut-fusion: Wrote docgen_sensors.bin (6328 bytes)
pnut-fusion: Wrote docgen_sensors.txt
```

It holds the `''` and `{{ }}` comments above the first `PUB`, the object's name, the Spin2 version the file asks for, the `#ifdef` features in force, the constants, enumerations and structures of each CON block marked `{Spin2_Doc_CON}`, and each `PUB` method's signature and doc comments. Every value, size and version it states is the compiler's, from the compile that wrote the binary. The marker is a documentation convention, not part of the language: the compiler reads it as a comment, and a parent object can use every constant of its child, `child.NAME` in Spin2 and `child#NAME` in Spin1, whether or not its block is marked. The document's "Public Constants" are the ones the author chose to publish. The conditionals are the compile's, on both chips: the document reads the lines the compiler's preprocessor passed on to the compile, and no others. So `--doc -D MOTOR_DEBUG` documents the methods under `#ifdef MOTOR_DEBUG`, a P2 document has the methods under `#ifdef __P2__`, one of the compiler's [predefined symbols](Preprocessor.md#predefined-symbols), and a P1 document follows OpenSpin's `__SPIN__` and `__TARGET__`. As in the compile, `-U` removes none of the predefined symbols. With `--no-preprocess` every line is source, as it is to the compile.

What the document states:

- Enumerations are listed with the constants, each name as written with the value the compiler gave it, in signed decimal. Every form the compiler reads is listed: names before any start, a start at a number, at a constant's name or at an expression, and a new start in the middle of a line, as in `#0, F_A, F_B, #20, F_C`.
- A `NAME = value` constant's value is the expression the compiler reads, with its comments cut by the compiler's own rules: a quote inside a string is not a comment, and a `{ }` comment inside the value is not part of it. So `QUOTE_CHAR = "'"   ' the quote` shows `"'"`, and `WIDTH = 4 { pixels }` shows `4`.
- A structure's size is the one the compiler gave it.
- The "Requires Spin2 Language" line names the version the compiler reads from the file's `{Spin2_vNN}` tag, and is left out for v41, the language without a tag.
- The lines the document reads are the ones the compile reads. A line that starts with `#` is a directive where the compiler's preprocessor takes it as one, and otherwise source: so a `#` line that starts an enumeration is source, and on P1, whose directives start in column 1, so is an indented `#ifdef`. A file's first line is read like any other, so a directive there is one, on P1 as on P2; OpenSpin reads a P1 first line as source on some hosts. A line inside a block comment is comment, as it is to the compiler: `{ }` comments nest, and a brace inside a `{{ }}` comment, a string or a `'` comment opens nothing. On the line where a block comment closes, the text after the closing brace is read like any other line, so a constant there is documented.
- The "Active features" line names the symbols the compile's `#ifdef`, `#ifndef`, `#elseifdef` and `#elseifndef` lines tested and found defined, in sorted order, or says that no optional feature is active when they found none. A test the compile did not make, inside a part it left out or after an earlier side was taken, is not counted. With no test, the line is left out.

How it is written:

- Every line ends with LF, on every system, whatever the source's line endings.
- A `PUB` method's doc comments end at the next `PUB` or `PRI`.
- A CON block whose names and values are so wide that a constant's comment would start past column 100 is written with each constant whole on its line.
- A source named with an upper-case extension, such as `Top.SPIN2`, gets `Top.txt`.

A build that fails writes no document, and removes the `name.txt` an earlier `--doc` build left. Without `--doc` a build never touches `name.txt`.

### The project archive

`--archive` writes a zip of the project beside the source, after the build's other files, on both chips. Its name is the source's name without its extension, the day and the minute, by the clock of the machine the compiler runs on:

```text
$ pnut-fusion -q --archive top.spin2
pnut-fusion: Wrote top.bin (6372 bytes)
pnut-fusion: Wrote top-Archive-Date-2026.03.04-Time-05.06.zip
```

The zip holds `_README_.txt`, and then every file the compile read, each once, at the path where a build from the unpacked folder looks for it, spelt as its folder spells it (the [rule is below](#where-the-files-are-stored)): the source, the files it brought in with `#include`, the object file of each `OBJ` line, and the data file of each `FILE` statement. A file the compile did not read is not in it, such as an `#include` on a side of an `#ifdef` that was left out. The files come in the order the compile reached them: the source and what it included, then the objects as the tree reaches them, and the data files last. Each entry has its file's own time, to the second in UTC, and the same permission bits on every system; the README's time is the time of the archive.

The README is text with CRLF line ends, whatever system the compiler runs on. It names the project, the day and time it was archived, and the tool that made the archive, and draws the object tree of the program that was compiled, one line for each `OBJ` declaration (an array of objects is one), a file shared by two parents once under each:

```text
───────────────────────────────────────
Parallax Propeller Chip Project Archive
───────────────────────────────────────

 Project :  "top"

Archived :  Wednesday, March 4, 2026 at 5:06:07 AM

    Tool :  pnut-fusion v0.2.0


            top.spin2
              │
              ├──a.spin2
              │    │
              │    └──shared.spin2
              │
              └──b.spin2
                   │
                   └──shared.spin2


────────────────────
Iron Sheep Productions, LLC
```

#### Where the files are stored

Each file is stored where a build of the unpacked archive looks for it. That build runs in the root of the unpacked folder, on the source, with the same options and no `-I`, so the place follows from how the compile found the file, not from where the file lies on disk. The compile notes, for every file it reads, the name it found it by below the folder it searched, and the file it was searching beside. Entry names have `/` between the elements and are spelt as the folder spells them:

- **P2.** A file named by an `#include` is stored in the folder of the file that includes it, at the name it was found by; any other file, an object or a `FILE` data file, in the folder of the source. This holds whether the compile found the file beside its includer, in an `-I` folder or in the library folder **lib**: a build of the archive has neither, and looks beside the includer. With `#include "inc/l"` in the source, and `#include "common"` in **inc/l.spin2**, which finds **inc/common.spin2** in the folder of the file that includes it, the entries are `inc/l.spin2` and `inc/common.spin2`. With `-I inc` and `#include "inc/x"`, the include folder holds no **inc/x.spin2** and the compile finds the name from the folder of the source, so the entry is `inc/x.spin2`. A file found in an include folder under the name `deep/d` is stored at `deep/d.spin2`; found by the base name from an include folder, it is at the root of the archive.
- **P1.** A name is searched as it was given, from the working folder, then in each `-I` folder, then in the folder of the source. A file is stored at that name, relative to the root of the archive, whichever of these found it: with the source run as `sub/top.spin` and `#include "sub/defs.spin"` found from the working folder, the entries are `top.spin` and `sub/defs.spin`.
- A file whose place is not below the root of the archive cannot be stored where a rebuild would look for it, such as one a P1 `#include "../shared/x.spin"` reaches. `--archive` refuses it: no archive is written, the message names the file, the build's own outputs stay as they were written, and the exit code is 1.

```text
pnut-fusion: ERROR- --archive refused, no archive written: /work/shared/x.spin is not under the source's folder or an include folder, so the archive could not keep it where a rebuild would find it
```

An entry never has `..` in its path, begins with `/`, or carries a drive. Two files stored at one path, compared without regard to letter case over the whole path, folders included, would collide when the archive is unpacked on a system that ignores case, or into one folder. If their contents are the same they are stored once. If they differ, `--archive` refuses in the same way, and the message names both files. A file and a folder of one name collide the same way.

```text
pnut-fusion: ERROR- --archive refused, no archive written: two files would be stored as "x.spin2" with different contents: /work/x.spin2 and /work/inc/x.spin2
```

A program whose files are all in the folder of the source, or directly in include folders, has a flat archive.

#### The archive is rebuilt before it is written

Before the zip is written, `--archive` unpacks it into a new temporary folder and compiles the source there, in the compiler's own process, with the options of the build less `-I` and every report and output but the image. The image of that build is compared with the image the real build wrote, byte for byte; the `.flash` or `.eeprom` file too when the build wrote one. The folder is removed afterwards, whatever the outcome, and nothing of the rebuild is shown or kept: no output of it reaches the folders of the project, the object cache or the two streams. A rebuild that fails, or that makes another image, refuses the archive as the refusals above do (no archive is written, the build's own outputs stay, the exit code is 1), and the message gives the reason, the first error of the rebuild or that it builds a different image:

```text
pnut-fusion: ERROR- --archive refused, no archive written: a build from the files archived fails: top.spin2:2:error:File [inc/x.spin2] not found in #include (m630)
pnut-fusion: ERROR- --archive refused, no archive written: a build from the files archived builds a different image (top.binary)
```

So an archive that is written is one that rebuilds the image it was made from. The check always runs with `--archive`, and it takes about as long again as the compile.

A build that fails writes no archive.

With `--cache`, `--archive` is served from the object cache as any build is. An entry lists the files its object and the objects below it read, each found as the build that stored it found it, so the archive of a warm build holds the files of a cold one. With `--cache-verify` the uncached reference build writes no archive.

## OpenSpin's command line

`--openspin` compiles for P1 and reads every other word exactly as OpenSpin 1.00.81 reads its command line: an option is named by its first letter, `-I`, `-L`, `-M`, `-o` and `-D` take their value attached or as the next word, `-t`, `-f` and `-s` imply `-q`, a `-D` after `-p` is refused, and any mistake prints the usage text and exits with 1. The messages, the files written and the exit codes are OpenSpin's. `pnut-fusion --openspin -h` prints the usage text.

Its reports are OpenSpin's, text for text. `-v` without `-q` or `-c` prints the top object's listing after the program's size: a line for every symbol it defines, the count of longs distilled, and the object's bytes. `-d` with it adds the object's documentation. `-s` prints the top object's constants and PUB methods. `-t` prints the object tree and `-f` lists no files. Like `-s`, they write no image and exit with 1. The listing, and with `-d` the documentation, each have a buffer of 2,000,000 bytes, and an object whose text does not fit its buffer fails with `List is too large`, with or without `-v`.

It differs from OpenSpin in these ways:

- The program is named pnut-fusion, in the banner and in the usage text:

  ```text
  Propeller Spin/PASM Compiler 'pnut-fusion' (c) 2026 Iron Sheep Productions, LLC, Parallax Inc.
  Version 0.2.0 Compiled on 2026-12-09
  ```

- `-p1` and `-p2` are taken out first, so they are not OpenSpin's `-p`. A bare `-p`, and every other word that starts with `-p`, is still OpenSpin's `-p`, which turns the preprocessor off.
- The object cache options `-C`, `--cache`, `--cache-dir`, `--cache-clear` and `--cache-verify` are accepted, as whole words, and work as on the unified command line. `-t` and `-f` are served from the cache. `-v`, `-s` and `-d` ask for the compile itself, so they compile every object and keep each in the cache. `-u` and `-c` neither read the cache nor write it. With `-v`, and without `-q`, a line before `Done.` says how the build used the cache. `--cache-verify` compiles the program with no cache first, and fails if the printed output, the image or the exit code differ.
- A name with no extension that does not exist is its `.spin` file when there is one, so `pnut-fusion --openspin top` compiles **top.spin**.
- An `-M` value beyond 32 bits, such as `-M 4294967296`, prints the usage text and exits with 1, as any value above 16777216 does. OpenSpin keeps the value's low 32 bits, or whatever its C library makes of it.
- The defines are read once, by the same rules as every other option, so the word an option takes as its value is never a define: `top.spin -o -D` writes the image to a file named `-D`. OpenSpin reads that `-D` again as a define with no value, and prints the usage text.
- An image that cannot be written to its file, as when `-o` names a folder that does not exist, is an error, on standard output after what the compile printed, with exit code 1:

  ```text
  top.spin : error : Unable to write output file nonexistent_dir/x.binary
  ```

  OpenSpin says nothing and exits with 0.

## Version

`-V` or `--version` prints the compiler's version and the range of Spin2 language versions it compiles, then stops:

```text
pnut-fusion v0.1.0 (Spin2 v41–v55)
```

A local build reports what `git describe` says instead of a release number. A release build carries the number of its tag.

If your source names a Spin2 version with `{Spin2_vNN}`, the compiler accepts the versions in that range. The line names no Spin range: Spin, the P1 language, has no version numbers to select.

**NOTE:** *A variadic option (`-D`, `-U`, `-I`, `--log`, `--regression` and `--pass`) takes every word after it as a value, your source file's name included. Write the source file first, or put `--` before it. Both compilers read it this way. `-p1`, `-p2` and `--openspin` are the exception: they are never taken as a value.*

## Where PNut-Fusion differs from pnut-ts

PNut-Fusion is built to give the same output as `pnut-ts`. These are the places where it deliberately does not. Each was measured on both compilers, `pnut-ts` at 1.55.13 (the level `testdata/p2/REFERENCE` states) and `pnut-fusion` at this release. Paths in the quoted output are shortened.

### How it presents itself

| What | pnut-ts 1.55.13 | PNut-Fusion |
| --- | --- | --- |
| Program name | `PNut-TS` and `pnut-ts` | `pnut-fusion`, on every line the command writes about itself |
| Help layout | the usage line is `PNut-TS: Usage: pnut-ts [options] filename` | the usage line is `pnut-fusion: Usage: pnut-fusion [options] filename`, after a blank line, and the text is always laid out for 80 columns, whatever your terminal's width |
| Help text | `Propeller Spin2 compiler`, the pnut-ts options, two examples | `Propeller Spin/PASM and Spin2/PASM2 compiler`, the 31 options, the chip that `-d`, `-a`, `-i`, `-F`, `-O` and `-U` belong to or what they do on P1, the target words, and a P1 example |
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

### Options pnut-ts does not have

`pnut-ts` compiles only Spin2, so it has none of what P1 needs, and none of the new reports. PNut-Fusion adds nine options (`--list-verbose`, `-t, --tree`, `--doc`, `--archive`, `-M, --eeprom-size`, `--dat-only`, `--no-preprocess`, `-u, --unused` and `--diagnostics`) and the three target words (`-p1`, `-p2` and `--openspin`), all described [above](#options-on-each-chip). Without `--diagnostics gcc`, an error is written exactly as `pnut-ts` writes it. Given any of them, `pnut-ts` stops with `error: unknown option`.

`-M`, `--dat-only` and `-u` are refused on P2, and `--no-preprocess` on P2 compiles the source as written, which `pnut-ts` cannot do. A command line `pnut-ts` accepts compiles the same way in both, except where a P1 file is in reach:

- a file ending in `.spin`, which `pnut-ts` refuses as not a `.spin2` file, is compiled for P1;
- a name with no extension is compiled for P1 when only `name.spin` exists, which `pnut-ts` reports as a file that does not exist, and is refused when `name.spin` and `name.spin2` both exist, where `pnut-ts` compiles `name.spin2`.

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

**The cache keeps P1 objects too.** The cache format is 2: every entry names its chip, and a cache a v0.1.0 compiler filled (format 1) is not read but filled again. A P1 entry is keyed by everything that changes the object's bytes: its preprocessed text, the defines in force where it begins, the search folders, the preprocessor's rules, `--no-preprocess` and the memory size. `-l`, `-m` and `-t` come out of a warm build as out of a cold one. `--list-verbose` needs each object's line table, which no entry holds, so it reads nothing from the cache, keeps what it compiles, and says so:

```text
pnut-fusion: Object cache: not read under [--list-verbose], since an entry holds no line table; 3 object(s) written (/proj/.pnut-fusion-cache)
```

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
