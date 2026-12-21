# PNut-Fusion (PNuts) - Command Line

A native, cross-platform compiler for the Parallax Propeller (P1 and P2), written in Go.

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
  - [Options that differ only by case](#options-that-differ-only-by-case) - `-m` and `-M`, `-u` and `-U`
  - [Removing unused code with -u](#removing-unused-code-with--u) - what `-u` removes on either chip, and the report it prints
  - [Error and warning format](#error-and-warning-format) - `--diagnostics`, and the line an editor reads
  - [Several errors in one compile](#several-errors-in-one-compile) - `--max-errors`, the order of the list, and the line that ends it
  - [The reports](#the-reports) - `-l`, `--list-verbose`, `-m`, `-t`, `--doc` and `--archive`
- [OpenSpin's command line](#openspins-command-line) - `--openspin`, its usage text, and where it differs from OpenSpin
- [Version](#version) - what `-V` prints
- [Where PNut-Fusion differs from pnut-ts](#where-pnut-fusion-differs-from-pnut-ts) - every deliberate difference, measured on both compilers
  - [How it presents itself](#how-it-presents-itself) - the program name, help, cache folder, verbose lines
  - [Options pnut-ts does not have](#options-pnut-ts-does-not-have) - the P1 options, the reports and the target words
  - [File names and letter case](#file-names-and-letter-case) - OBJ, `#include` and `FILE` match without regard to case, on both chips
  - [The object cache](#the-object-cache) - which builds read it and which write it
  - [Options that differ](#options-that-differ) - `--regression` and `--log`
  - [Failed builds](#failed-builds) - what a build that fails prints, and leaves
  - [Where pnut-ts 1.55.13 has a defect](#where-pnut-ts-15513-has-a-defect) - four places we behave correctly instead

Additional pages:

- [README](README.md) - what PNuts is and how to install it
- [Comparison](Comparison.md) - the short version, if you use PNut-TS or OpenSpin today
- [P1](P1.md) - what the P1 compiler does, and where it differs from OpenSpin
- [DeadCodeRemoval](DeadCodeRemoval.md) - what `-u` removes and keeps, the keep marker, and how to send us a case
- [Reports](Reports.md) - the listing, the map, the interface document and the project archive
- [Preprocessor](Preprocessor.md) - `-D`, `-U`, `-I` and the directives they feed
- [Porting](Porting.md) - what PNuts and PNut-TS accept that PNut does not
- [Known Issues](KnownIssues.md) - known issues in P2 output, how to recognise each, and the way around it
- [ChangeLog](CHANGELOG.md) - history of releases

## Usage

PNuts reads one command line for both chips. It takes 32 options: the 22 that PNut-TS 1.55.13 takes, read the same way apart from the differences listed [below](#where-pnut-fusion-differs-from-pnut-ts), eight more for the P1 images and the new reports, `--diagnostics`, which chooses how errors are written, and `--max-errors`, which chooses how many are reported. `-h` or `--help` shows them all (this is the help of v0.5.0):

```text

pnuts: Usage: pnuts [options] filename

Propeller Spin/PASM and Spin2/PASM2 compiler - v0.5.0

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
  -o, --output <name>         Specify output filename (every output goes in its
                              folder)
  -i, --intermediate          Generate *__pre.spin2 (P1: *__pre.spin) after
                              preprocessing
  -q, --quiet                 Quiet mode (suppress banner and non-error text)
  --diagnostics <format>      Error and warning format; gcc puts the column in
                              the first line (default: pnut) (choices: "pnut",
                              "gcc")
  --max-errors <n>            Report at most n errors before stopping; 0
                              reports them all (default: 1)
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
  -u, --unused                Remove unused code: methods, objects, variables
                              and DAT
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
         $ pnuts my-top-level.spin2         # compile leaving .bin file
         $ pnuts -l my-top-level.spin2      # compile file leaving .bin and .lst files
         $ pnuts my-top-level.spin          # compile for P1 leaving .binary file
         
```

The help is always laid out for 80 columns, whatever the width of your terminal, so it reads the same on screen, in a pipe and in a log.

The program is **pnuts**. Every package also holds **pnut-fusion**, a second name for the same program (a link on Linux and macOS, a copy on Windows) that behaves identically and names itself `pnut-fusion` instead, in `-V`, in the help, in the banner and at the start of every line it writes about itself. This page shows `pnuts`.

**NOTE:** *This build compiles P1 and writes the `.binary`, the `.eeprom` (`-F`) and the `.dat` (`--dat-only`), and `-u` removes unused code on either chip, by the same removal and with the same report ([below](#removing-unused-code-with--u)); on P1 it is not OpenSpin's unused method elimination ([P1](P1.md#removing-unused-code-with--u)). The reports (`-l`, `--list-verbose`, `-m`, `-t`, `--doc` and `--archive`) work on both chips ([Reports](Reports.md)). `-i` writes the P1 preprocessed source ([below](#options-on-each-chip)).*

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
$ pnuts -q top
pnuts: error: [top] could be [top.spin] or [top.spin2]; give -p1 to compile [top.spin] or -p2 to compile [top.spin2]

  (See --help for available options)
```

With `-p1` or `-p2` the name takes that chip's extension. When no file decides, because none is named or its extension is another one (`top.txt`), the target is P2, exactly as in v0.1.0.

## Options on each chip

Each option means the same thing on both chips. An option that one chip cannot honour is refused on that chip, before anything is printed, with a message that names the chip the option belongs to, and exit code 1:

```text
$ pnuts -q -d top.spin
pnuts: error: option '-d, --debug' is for P2 only: P1 has no DEBUG

  (See --help for available options)
```

| Option | P2 | P1 |
| --- | --- | --- |
| `-h`, `-V`, `-q`, `-v`, `-I`, `-C` and the other cache options | as in pnut-ts | the same; which builds read the cache and which write it is [below](#the-object-cache) |
| `-o` | names the binary, and its folder takes every output ([below](#where-the-outputs-go)) | the same |
| `-D` | a presence-only symbol; `NAME=value` is refused | the same; the symbol is defined with the value 1, as OpenSpin defines it, and keeps the case you give, since OpenSpin's preprocessor tells names apart by case |
| `-U` | blocks a `#pragma exportdef` | refused: P1 has no `#pragma exportdef` |
| `-i` | writes the preprocessed source as `name__pre.spin2`, for the source, each file it includes and each object, beside each | writes the preprocessed source as `name__pre.spin`, beside the source and beside each object it names; the text of an `#include` is in the file that includes it, which has no `#include` or other directive left in it |
| `-l`, `-m` | the listing and the memory map | the same files, for the P1 program |
| `--list-verbose`, `-t, --tree`, `--doc`, `--archive` | the annotated listing, the object tree, the documentation, the project zip | the same: [Reports](Reports.md) shows each, with an example on each chip |
| `-F` | the `.flash` file beside the `.bin` | the `.eeprom` file beside the `.binary`, `-M` bytes long |
| `-M, --eeprom-size` | refused | the size of the EEPROM image: 32768 bytes unless you give it, at most 16777216. It is also the memory the program, its variables and its stack must fit in, with or without `-F` |
| `--dat-only` | refused | writes `name.dat`, holding only the DAT sections, in place of the `.binary` |
| `--no-preprocess` | compiles the source and its objects as written: a `#` line is a line of source | the preprocessor is off, as with OpenSpin's `-p` |
| `-u, --unused` | removes the methods, objects, variables and DAT regions the program never reaches, and reports what it removed ([below](#removing-unused-code-with--u)) | the same removal and the same report as on P2 ([below](#removing-unused-code-with--u)). It is not OpenSpin's unused method elimination, and it prints no `Unused Method Elimination:` block ([P1](P1.md#removing-unused-code-with--u)) |
| `-d` | compiles with DEBUG | refused |
| `-a` | names the binary `.binary` | accepted, with no effect: the P1 image is always `.binary` |
| `-O` | writes the `.obj` files | refused: no P1 object file format is defined |
| `--log`, `--pass`, `--regression` | [as described below](#options-that-differ) | refused: they look inside the P2 compiler |
| `--diagnostics` | the form of each error's first line, [below](#error-and-warning-format) | the same |
| `--max-errors` | how many errors one compile reports, [below](#several-errors-in-one-compile) | the same |

A P1 compile prints what a P2 compile prints: the same banner, the same `Wrote` and verbose lines, the same exit codes, on the same streams. Its output files are named by the same rules (`-o` is described [below](#how-it-presents-itself)). A P1 error is reported in the form of a P2 error, on standard error, followed by the column, the source line and the item at fault, so a tool that reads P2 errors reads P1 errors too:

```text
$ pnuts -q top.spin
top.spin:2:error:Expected an expression term
    Column: 8
    Line:   x := foo(1 2
    Offending Item: foo
```

Where something is missing at the end of a line, the column is the one after the line's last word and the last line reads `Offending Item: end of line`. An error at the end of the file shows `Line: End Of File` and no offending item. An error about the whole program, such as one too big for the chip, is its first line alone, at line 1. [P1](P1.md#error-messages) lists the messages that differ from OpenSpin's.

### Options that differ only by case

Two pairs of options differ by nothing but the case of the letter, and each pair means two things:

| Pair | Meaning |
| --- | --- |
| `-m`, `-M` | `-m` (`--map`) writes the memory map; `-M` (`--eeprom-size`) sizes the P1 EEPROM image, and is refused on P2 |
| `-u`, `-U` | `-u` (`--unused`) removes unused code; `-U` (`--Undefine`) blocks a `#pragma exportdef`, and is refused on P1 |

Type the letter as the table gives it. Under `--openspin` the letters are OpenSpin's, where `-M` sets the size of the EEPROM and `-u` removes unused code, and there is no `-m` or `-U`: [its usage text](#openspins-command-line) lists every letter.

### Removing unused code with -u

On either chip, `-u` (`--unused`) leaves out of the program what no code reaches: methods, objects (an `OBJ` line whose object nothing calls, with everything below it), variables and DAT regions. The compiler compiles the whole program once to learn what it uses, then compiles what it uses, and every output (the `.bin`, `.flash`, `.obj`, listing, map, `-t` and `--doc`) describes that second program. Without `-u` removal does not run, and not one byte or message comes from it.

[DeadCodeRemoval](DeadCodeRemoval.md) says what is kept and why, how to write a `VAR` statement for each cog stack so it can go, and how to send us a program that `-u` breaks. This section is the option and its report.

What was removed is reported on the lines before the files written. `-q` leaves the report out, so `-u -q` prints only the `Wrote` lines. Each line begins with the program name, as every message does:

| Line | Meaning |
| --- | --- |
| `Removed unused code: <counts>` | what was left out, counted by kind in the order methods, objects, variables, DAT regions; a kind with none is not listed |
| `Hub bytes freed: <n> program, <n> variables` | the bytes the program and its variables took before and no longer take |
| `Nothing removed.` | nothing was unused, or the program has no `PUB` (a PASM-only program), which has nothing to start from |
| `Kept <kind> <name> at <file>:<line> out of caution: <reason> at <file>:<line>` | one line for each pin or marker that kept something nothing calls: the thing it kept and where it is, then the reason and where the pin is (the reasons are `address taken`, `run-time index`, `constant index past the variable`, `size override past the variable`, `hub address`, `unclassed address use`, `code runs on`, `constant length crosses`, `keep marker` and, on P2, `removing it would misalign a later long`, for a variable whose removal would move a long, at the place the line gives, off a multiple of four, where its accesses take a byte more) |
| `Kept whole, reached at run time: <n> places (listed with -v and in the map)` | the program has [run-time exposure sites](DeadCodeRemoval.md#exposure-sites): a `VAR` statement or DAT region kept whole beside something removed, reached by an index or length known only at run time. Not printed when there are none |
| `Removal not applied: $ is read outside DAT at <file>:<line>[, <file>:<line>...]; removal would move what it reads, so the output is the default build` | the program reads `$` in a `VAR` block or a method, where its value depends on the DAT before it; nothing is removed and every output is the default build's (P2 only: P1 reads `$` only in a PASM operand) |

With `-v` the itemised list follows: one `Removed <kind> <name> at <file>:<line>` line for each method, object, variable and DAT region (a DAT region has no name, so its line has none), in the order of the files and lines, and then one `Reached at run time: <unit> at <file>:<line>, <reason> at <file>:<line>` line for each run-time site, naming the `VAR` statement or DAT region and each access to it. The listing (`-l`) describes the program that is left and has no list of its own. The map written under `-u` ends with a `REMOVED` section that lists the same items, and a `REACHED` row for each run-time access ([the map's format](docs/internals/MAP-File-Format.md)).

The sources:

`top.spin2`:

```spin2
OBJ
  led   : "led"
  spare : "spare"

VAR
  long ticks, unused

PUB main()
  led.blink(ticks++)

PRI helper()
  unused := 1

DAT
table long 1, 2, 3
```

`led.spin2`:

```spin2
PUB blink(n)
  pinlow(n)
```

`spare.spin2`:

```spin2
PUB nothing()
  pinlow(0)
```

and the report, after the banner and the verbose lines about the folders:

```text
$ pnuts -u -v top.spin2
pnuts: Removed unused code: 1 method, 1 object, 1 variable, 1 DAT region
pnuts: Hub bytes freed: 44 program, 8 variables
pnuts: Verbose- Removed object SPARE at top.spin2:3
pnuts: Verbose- Removed variable UNUSED at top.spin2:6
pnuts: Verbose- Removed method HELPER at top.spin2:11
pnuts: Verbose- Removed DAT region at top.spin2:14
pnuts: Wrote top.bin (6316 bytes)
pnuts: Done
```

Taking the address of a variable keeps the variables beside it, since the address reaches past one variable as easily as to it. The report says so, once for each address use that kept something:

`top.spin2`:

```spin2
VAR
  long a, b

PUB main()
  pinlow(@a)
```

```text
$ pnuts -u top.spin2
pnuts: Nothing removed.
pnuts: Kept variable B at top.spin2:2 out of caution: address taken at top.spin2:5
pnuts: Wrote top.bin (6296 bytes)
pnuts: Done
```

`$` outside DAT:

`top.spin2`:

```spin2
PUB main() | long buf[$ + 1]
  pinlow(1)

PRI spare()
  pinlow(2)
```

```text
$ pnuts -u top.spin2
pnuts: Removal not applied: $ is read outside DAT at top.spin2:1; removal would move what it reads, so the output is the default build
pnuts: Wrote top.bin (6304 bytes)
pnuts: Done
```

On P1 the report is the same. With a `top.spin` that names two objects, one of which nothing calls, and a `PRI` that nothing calls:

`top.spin`:

```spin
OBJ
  kid   : "kid"
  spare : "spare"

PUB main
  kid.go
  repeat

PRI unused
  return 1
```

`kid.spin`:

```spin
PUB go
  return 1

PUB second
  return 2
```

`spare.spin`:

```spin
VAR
  long x

PUB hello
  x := 1
```

the report, from the line after the banner, is:

```text
$ pnuts -u top.spin
pnuts: Removed unused code: 2 methods, 1 object
pnuts: Hub bytes freed: 32 program, 4 variables
pnuts: Wrote top.binary (48 bytes)
pnuts: Done
```

Under `--openspin`, `-u` is still read as OpenSpin reads it, but it runs this removal and not OpenSpin's: the lines are the ones above, without the program name, after `Done.` and before `Program size is`, and OpenSpin's `Unused Method Elimination:` block is not printed. `-q` leaves them out and `-v` adds the itemised list, as here. A program that OpenSpin's `-u` rejects or crashes on compiles ([P1](P1.md#removing-unused-code-with--u)).

**Keeping what no compiler can see.** Something outside the source may use code the source never reaches, as a debugger or another program calls a method by its address. A marker comment keeps it. A marker is a comment on one line whose whole text is `Spin2_Keep`, `Spin2_Keep_Begin` or `Spin2_Keep_End`, in any letter case, written in braces (`{Spin2_Keep}`) or alone after two apostrophes (`'' Spin2_Keep`). What it keeps depends on where it stands, with only blank and comment lines between it and what it keeps:

- on a `PUB` or `PRI` line, or below it: the method;
- above a line of a `VAR` block that declares variables (below the `VAR` keyword when that has a line of its own): the variables that line declares;
- above a DAT label's line: the DAT region that line is in;
- above an `OBJ` line: the object that line names, whole, with every method, variable and DAT region of it (the objects it declares are decided as usual);
- `Spin2_Keep_Begin` and `Spin2_Keep_End` around lines: the variables they declare and the DAT regions they hold.

What a marker keeps keeps what it calls, and a marker only adds: it never removes anything. The report names each marker that kept something nothing calls, as in the `Kept` lines above; this program keeps the variable and `spare` and removes `unused`; written for P1, without the parentheses, it has the same `Kept` and `Removed` lines:

`top.spin2`:

```spin2
VAR
  {Spin2_Keep}
  long handle

PUB main()
  pinlow(1)

PUB spare()   '' Spin2_Keep
  pinlow(2)

PUB unused()
  pinlow(3)
```

```text
$ pnuts -u -v top.spin2
pnuts: Removed unused code: 1 method
pnuts: Hub bytes freed: 8 program, 0 variables
pnuts: Kept VAR statement at top.spin2:1 out of caution: keep marker at top.spin2:2
pnuts: Kept variable HANDLE at top.spin2:3 out of caution: keep marker at top.spin2:2
pnuts: Kept method SPARE at top.spin2:8 out of caution: keep marker at top.spin2:8
pnuts: Verbose- Removed method UNUSED at top.spin2:11
pnuts: Wrote top.bin (6300 bytes)
pnuts: Done
```

A marker that keeps nothing is an error under `-u`: a `Spin2_Keep_Begin` with no `Spin2_Keep_End`, an end with no begin, a begin inside a pair, a pair with nothing between, or a marker with nothing after it to keep. The error names the file and line of the marker, exits 1 and writes nothing. With `--max-errors`, the first three are listed after the program's compile errors, one for each file of each object; the last two are reported only for a program with no compile error, and the first of them ends the list ([DeadCodeRemoval](DeadCodeRemoval.md#keeping-what-no-compiler-can-see) shows an example). Without `-u` every marker is a comment, and nothing changes. A marker on a line that a preprocessor conditional leaves out marks nothing. `--doc` leaves a `''` marker out of the document ([P1](P1.md#removing-unused-code-with--u) lists this as a difference from OpenSpin's document).

`-u` uses no object cache: with `-C` it says so, and the cache folder is left as it was ([the object cache](#the-object-cache)). An error in the program is reported as without `-u`, at every `--max-errors` limit, and the list is the same, except for a limit that removal cures, the hub size and the DEBUG capacity: a program too big by default that fits under `-u` is built ([DeadCodeRemoval](DeadCodeRemoval.md#errors-in-code-nothing-calls)); an error of the removal itself is reported as `internal error: dead-code removal: ...` and exits 1.

### Error and warning format

The first line of every error and warning, on both chips, is `file:line:error:message` (or `warning`), with no spaces around the colons. The P1 preprocessor's messages are the exception: they keep OpenSpin's form, `file:line: error: text` ([Preprocessor](Preprocessor.md#spin-p1-source)), which the pattern below matches too. The first line is the one an editor reads, with a pattern such as `^(.*):(\d+):\s*(warning|error):\s*(.*)$`. `--diagnostics gcc` writes the first line the way gcc and clang do instead, with the column when the compiler knows it, so an editor that reads that form can jump to the place in the line:

```text
$ pnuts -q --diagnostics gcc top.spin
top.spin:2:8: error: Expected an expression term
    Line:   x := foo(1 2
    Offending Item: foo
```

The column moves into the first line, so there is no `Column:` line; the other indented lines are unchanged. A P2 error carries no column, so it is `top.spin2:2: error: Expected an expression term (m172)`. `--diagnostics pnut` is the default. Under `--openspin` errors keep OpenSpin's own form, `top.spin(2:8) : error : ...`, and `--diagnostics` is not one of OpenSpin's options.

**NOTE:** *Keep the default when a tool reads the line with a pattern like the one above. A `file:line:column:` line still matches it, but the file is read as `top.spin:2` and the line as `8`.*

### Several errors in one compile

A compile reports its first error and stops, as `pnut-ts` and OpenSpin do. `--max-errors <n>` reports up to `n` errors, and `--max-errors 0` reports every one it finds. The default is 1, and with it, or with no option, the output is what it was before the option existed. The limit does not count preprocessor errors: on both chips a file prints every one the preprocessor finds, such as each `#include` whose file is missing, and the compile ends there. A value that is not a whole number, or is negative, is refused as the other numeric options are, and under `--openspin` the option is an unknown word, as OpenSpin has none. Both chips take it.

Each error is written in the form above, in the order the compiler meets them, and the exit code is 1, as for one error. A build with any error writes no file, however many it reports. This `top.spin` has three:

```spin
PUB main | x
  x := foo(1 2
  x := missing + 1
  y := 3
```

```text
$ pnuts -q --max-errors 0 top.spin
top.spin:2:error:Expected an expression term
    Column: 8
    Line:   x := foo(1 2
    Offending Item: foo
top.spin:3:error:Expected an expression term
    Column: 8
    Line:   x := missing + 1
    Offending Item: missing
top.spin:4:error:Expected an instruction or variable
    Column: 3
    Line:   y := 3
    Offending Item: y
```

`--diagnostics gcc` writes each of them in the gcc form:

```text
$ pnuts -q --max-errors 0 --diagnostics gcc top.spin
top.spin:2:8: error: Expected an expression term
    Line:   x := foo(1 2
    Offending Item: foo
top.spin:3:8: error: Expected an expression term
    Line:   x := missing + 1
    Offending Item: missing
top.spin:4:3: error: Expected an instruction or variable
    Line:   y := 3
    Offending Item: y
```

When the compile finds one more error than the limit allows, it stops there, and one line follows the last diagnostic: the program's name, and what to do. It is written on standard error, with or without `-q`, so whatever captures the errors gets the whole account. It has no file and line, so an editor's pattern skips it. It is not printed when the errors found are exactly as many as the limit. The same program for P2, `top.spin2`, with the limit 2:

```spin2
PUB main() | x
  x := foo(1 2
  x := missing + 1
  y := 3
```

```text
$ pnuts -q --max-errors 2 top.spin2
top.spin2:2:error:Expected an expression term (m172)
top.spin2:3:error:Expected an expression term (m172)
pnuts: Stopped after 2 errors; use --max-errors 0 to report them all
```

```text
$ pnuts -q --max-errors 2 --diagnostics gcc top.spin2
top.spin2:2: error: Expected an expression term (m172)
top.spin2:3: error: Expected an expression term (m172)
pnuts: Stopped after 2 errors; use --max-errors 0 to report them all
```

What is an error of its own, and what is not:

- A statement that fails is passed over as if its line were blank, and the compile goes on at the next one. A failed `IF`, `REPEAT` or `CASE` header passes over the whole construct, so nothing inside it is reported. A DAT line that fails is passed over, and assembly goes on at the next.
- A name that is not defined, and an object that is not there, is reported once, at its first use. Every later use of it is silent, and so is every use of a name whose own definition failed.
- Lexical errors, such as a bad number or a character the language does not use, come first, in source order, before any other error. The element that failed is not reported again by the statement that holds it.
- An error that leaves nothing sound to read after it ends the list: an unclosed `{` comment or string, a preprocessor error or `#error`, and an `#include` that fails, is ambiguous or includes itself. It is the last entry.
- A limit, such as the hub size on P2 or the object size on P1, is reported only when no error came before it. A program that fails only for its size is still told so.
- Warnings are as they are without the option, at every limit.

The list is what you would meet by repairing each error in turn and compiling again, and it holds no error that those repairs would not leave. It can leave out an error that a repair would show, such as one after the fault inside a failed construct. [Testing](Testing.md#the-multi-error-areas) says how the lists are checked against `pnut-ts` and OpenSpin. With `-u` the list is the same, but for a limit that removal cures, and the keep-marker errors follow it ([above](#removing-unused-code-with--u)).

### The reports

`-l`, `--list-verbose`, `-m`, `-t`, `--doc` and `--archive` write the files that explain a build, on both chips. [Reports](Reports.md) says what each holds, where each is written, and shows each on a P1 program and on a P2 program.

## OpenSpin's command line

`--openspin` compiles for P1 and reads every other word exactly as OpenSpin reads its command line: an option is named by its first letter, `-I`, `-L`, `-M`, `-o` and `-D` take their value attached or as the next word, `-t`, `-f` and `-s` imply `-q`, a `-D` after `-p` is refused, and any mistake prints the usage text and exits with 1. The messages, the files written and the exit codes are OpenSpin's. `pnuts --openspin -h` prints the usage text, with the banner above it. The banner goes to standard output and the usage text to standard error, and the exit code is 1:

```text
$ pnuts --openspin -h
Propeller Spin/PASM Compiler 'pnuts' (c) 2026 Iron Sheep Productions, LLC, Parallax Inc.
Version 0.5.0 Compiled on 2026-12-20
usage: pnuts --openspin
         [ -h ]                 display this help
         [ -L or -I <path> ]    add a directory to the include path
         [ -o <path> ]          output filename
         [ -b ]                 output binary file format
         [ -e ]                 output eeprom file format
         [ -c ]                 output only DAT sections
         [ -d ]                 dump out doc mode
         [ -t ]                 output just the object file tree
         [ -f ]                 output a list of filenames for use in archiving
         [ -q ]                 quiet mode (suppress banner and non-error text)
         [ -v ]                 verbose output
         [ -p ]                 disable the preprocessor
         [ -a ]                 use alternative preprocessor rules
         [ -D <define> ]        add a define
         [ -M <size> ]          size of eeprom (up to 16777216 bytes)
         [ -s ]                 dump PUB & CON symbol information for top object
         [ -u ]                 enable unused method elimination
         <name.spin>            spin file to compile
```

The date on the second line is the day, in UTC, of the commit the compiler was built from. The `-u` line is OpenSpin's own wording: the option is read as OpenSpin reads it, and it runs [the removal both chips share](#removing-unused-code-with--u).

Its reports are OpenSpin's, text for text, and they are not the reports of the [unified command line](Reports.md). `-v` without `-q` or `-c` prints the top object's listing after the program's size: a line for every symbol it defines, the count of longs distilled, and the object's bytes. `-d` with it adds the object's documentation. `-s` prints the top object's constants and PUB methods. `-t` prints the object tree and `-f` lists the files the compile opened. These three write no image, and exit with 0 when the program compiles, where OpenSpin exits with 1 ([P1](P1.md#command-line-and-reports)). The listing, and with `-d` the documentation, each have a buffer of 2,000,000 bytes, and an object whose text does not fit its buffer fails with `List is too large`, with or without `-v`.

It differs from OpenSpin in these ways:

- The program is named by the name it was started as, `pnuts` or its alias `pnut-fusion`, in the banner and in the usage text, as the transcript above shows.
- The corrections to OpenSpin's mistakes are listed on the [P1](P1.md#where-pnut-fusion-differs-from-openspin) page.
- `-p1` and `-p2` are taken out first, so they are not OpenSpin's `-p`. A bare `-p`, and every other word that starts with `-p`, is still OpenSpin's `-p`, which turns the preprocessor off.
- The object cache options `-C`, `--cache`, `--cache-dir`, `--cache-clear` and `--cache-verify` are accepted, as whole words, and work as on the unified command line. `-t` and `-f` are served from the cache. `-v`, `-s` and `-d` ask for the compile itself, so they compile every object and keep each in the cache. `-u` and `-c` neither read the cache nor write it. With `-v`, and without `-q`, a line before `Done.` says how the build used the cache. `--cache-verify` compiles the program with no cache first, and fails if the printed output, the image or the exit code differ.
- A name with no extension that does not exist is its `.spin` file when there is one, so `pnuts --openspin top` compiles **top.spin**.
- An `-M` value beyond 32 bits, such as `-M 4294967296`, prints the usage text and exits with 1, as any value above 16777216 does. OpenSpin keeps the value's low 32 bits, or whatever its C library makes of it.
- The defines are read once, by the same rules as every other option, so the word an option takes as its value is never a define: `top.spin -o -D` writes the image to a file named `-D`. OpenSpin reads that `-D` again as a define with no value, and prints the usage text.
- An image that cannot be written to its file, as when `-o` names a folder that does not exist, is an error, on standard output after what the compile printed, with exit code 1:

  ```text
  $ pnuts --openspin -q -o nonexistent_dir/x top.spin
  top.spin : error : Unable to write output file nonexistent_dir/x
  ```

  OpenSpin says nothing and exits with 0.

## Version

`-V` or `--version` prints the compiler's version and the range of Spin2 language versions it compiles, then stops (`pnuts -V`):

```text
pnuts v0.5.0 (Spin2 v41–v55)
```

A local build reports what `git describe` says instead of a release number. A release build carries the number of its tag.

If your source names a Spin2 version with `{Spin2_vNN}`, the compiler accepts the versions in that range. The line names no Spin range: Spin, the P1 language, has no version numbers to select.

**NOTE:** *A variadic option (`-D`, `-U`, `-I`, `--log`, `--regression` and `--pass`) takes every word after it, up to the next one that starts with `-`, as a value. After `-D`, `-U` or `-I` a name ending in `.spin` or `.spin2` is still found as the source. After `--log`, `--regression` or `--pass`, or for a name with no extension, write the source file first, or put `--` before it. Both compilers read it this way. `-p1`, `-p2` and `--openspin` are the exception: they are never taken as a value.*

## Where PNut-Fusion differs from pnut-ts

PNuts is built to give the same output as `pnut-ts`. These are the places where it deliberately does not. Each was measured on both compilers, `pnut-ts` at 1.55.13 (the level `testdata/p2/REFERENCE` states) and `pnuts` at this release. Paths in the quoted output are shortened.

### How it presents itself

| What | pnut-ts 1.55.13 | PNuts |
| --- | --- | --- |
| Program name | `PNut-TS` and `pnut-ts` | `pnuts`, on every line the command writes about itself; started as its alias `pnut-fusion` it writes `pnut-fusion` there instead |
| Help layout | the usage line is `PNut-TS: Usage: pnut-ts [options] filename` | the usage line is `pnuts: Usage: pnuts [options] filename`, after a blank line, and the text is always laid out for 80 columns, whatever your terminal's width |
| Help text | `Propeller Spin2 compiler`, the pnut-ts options, two examples | `Propeller Spin/PASM and Spin2/PASM2 compiler`, the 32 options, the chip that `-d`, `-a`, `-i`, `-F`, `-O` and `-U` belong to or what they do on P1, the target words, and a P1 example |
| `-o, --output` help text | `Specify output filename` | `Specify output filename (every output goes in its folder)`, because the option sends every output there ([below](#where-the-outputs-go)) |
| Cache folder | `.pnut-cache` in the current directory | `.pnut-fusion-cache` in the current directory, so the two compilers do not share a cache |
| Banner | `(c) 2024-2026 Iron Sheep Productions, LLC., Parallax Inc.` | `(c) 2026 Iron Sheep Productions, LLC, Parallax Inc.` |
| Predefined `__VERSION__` | the PNut-TS version | the PNuts version (see [Preprocessor](Preprocessor.md#predefined-symbols)) |

With `-v`, both print the banner, the command line, the working folder and what they are about to write. These lines differ. `pnut-ts` prints:

```text
pnut-ts: Verbose- ext dir [/snapshot/PNut-TS/out/ext]
pnut-ts: Verbose- lib dir [/snapshot/PNut-TS/out/lib]
pnut-ts: Verbose- wkg dir [/proj]
pnut-ts: Verbose- Node version: v22.23.2
```

and `pnuts` prints:

```text
pnuts: Verbose- wkg dir [/proj] (searched 1st for OBJ and FILE)
pnuts: Verbose- lib dir [/proj/lib] (searched 2nd for OBJ and FILE)
pnuts: Verbose- inc dir [] (searched 3rd for OBJ and FILE, 1st for #include)
pnuts: Verbose- cache dir [/proj/.pnut-fusion-cache] (object cache off)

pnuts: Verbose- runtime embedded: interpreter v55, debugger v51, flash loader, clock setter
pnuts: Verbose- Go version: go1.27.2
```

There is no `ext dir` line because the four runtime images (interpreter, debugger, flash loader and clock setter) are part of the executable. The folder lines say in what order each folder is searched. A P1 build searches in another order, and its lines say so: `wkg dir` is the folder you run in, searched first, `inc dir` the `-I` folders, searched second, and `src dir` the folder of the source, searched third; it has no library folder. `cache dir` says where the object cache is and whether it is on, and `Go version` takes the place of `Node version`.

### Where the outputs go

The `-o` option names the binary outright: the name is a full file name and nothing is added to it. A relative name is counted from the source file's folder, not from the folder you run in; an absolute name is used as written.

The folder of that name takes every file the build writes: the `.lst`, `.map`, `.obj` and `.flash` (on P1 the `.eeprom`), the `--doc` document and the `--archive` zip. Each keeps the name it takes from the source; only the binary takes the name `-o` gives. A name with no folder, such as `-o x.bin`, leaves everything beside the source, as before. The `-i` files are not build output, and stay beside each source they come from. `pnut-ts` 1.55.13 sends only the binary to that folder and writes the rest beside the source.

For `src/top.spin2`, built from the folder above `src`:

```text
$ pnuts -q -l -m -O -F -o ../out/top.bin src/top.spin2
pnuts: Wrote out/top.obj (51 bytes)
pnuts: Wrote out/top.lst
pnuts: Wrote out/top.map
pnuts: Wrote out/top.bin (6304 bytes)
pnuts: Wrote out/top.flash (6448 bytes)
```

The folder must exist: the compiler does not make it. When it is missing, the first file the build writes fails, the error names it, nothing is written and the exit code is 1:

```text
$ pnuts -q -O -o ../nope/top.bin src/top.spin2
src/top.spin2:8:error:ENOENT: no such file or directory, open 'nope/top.obj'
```

If the name, or any output name, is the source file itself, whether by its path or through a link, the build is refused and nothing is written:

```text
$ pnuts -q -o top.spin2 top.spin2
pnuts: ERROR- Output file [top.spin2] would overwrite the source
```

`pnut-ts` refuses the same builds with the same message, behind its own program name.

`--openspin` keeps OpenSpin's `-o`, which names the image and nothing else ([below](#openspins-command-line)).

### Options pnut-ts does not have

`pnut-ts` compiles only Spin2, so it has none of what P1 needs, and none of the new reports. PNuts adds ten options (`--list-verbose`, `-t, --tree`, `--doc`, `--archive`, `-M, --eeprom-size`, `--dat-only`, `--no-preprocess`, `-u, --unused`, `--diagnostics` and `--max-errors`) and the three target words (`-p1`, `-p2` and `--openspin`), all described [above](#options-on-each-chip). Without `--diagnostics gcc`, an error is written exactly as `pnut-ts` writes it, and without `--max-errors` a compile stops at its first error, as `pnut-ts` does. Given any of them, `pnut-ts` stops with `error: unknown option`.

`-M` and `--dat-only` are refused on P2, and `--no-preprocess` on P2 compiles the source and its objects as written, which `pnut-ts` cannot do. A command line `pnut-ts` accepts compiles the same way in both, except where a P1 file is in reach:

- a file ending in `.spin`, which `pnut-ts` refuses as not a `.spin2` file, is compiled for P1;
- a name with no extension is compiled for P1 when only `name.spin` exists, which `pnut-ts` reports as a file that does not exist, and is refused when `name.spin` and `name.spin2` both exist, where `pnut-ts` compiles `name.spin2`.

Four more differences come with the target words, the reports and the removal:

- `-p1` and `-p2` are target words. OpenSpin reads any word that starts with `-p` as its `-p`, which turns its preprocessor off, so it would read `-p1` that way. PNuts takes `-p1`, `-p2` and `--openspin` out of the command line first, wherever they stand, and `--openspin` then reads every other word as OpenSpin does, a bare `-p` included ([above](#openspins-command-line)).
- `-m` and `-M`, and `-u` and `-U`, are different options on both chips ([the note](#options-that-differ-only-by-case)).
- `--doc` writes the top object's interface document, which `pnut-ts` does not have; its lines end with LF on every system, and a method's doc comments end at the next `PUB` or `PRI` ([Reports](Reports.md#line-endings-and-where-doc-comments-stop)).
- `-u` removes the methods, objects, variables and DAT regions a P2 program never reaches, which `pnut-ts` cannot. Without `-u` the output is the same as `pnut-ts`'s, byte for byte, and a `{Spin2_Keep}` comment is a comment ([DeadCodeRemoval](DeadCodeRemoval.md)).

### File names and letter case

On both chips, a file named in an `OBJ` line, in an `#include` or in a `DAT ... FILE` statement is matched against the files of the folder without regard to letter case, on every system. `pnut-ts` and OpenSpin need the exact spelling on a case-sensitive file system, and find the file only by the luck of the file system on one that is not. In each folder searched, an entry spelt exactly as the name is taken first, and failing that the one entry that differs from it only in case. When two or more entries differ only in case and none is exact, the build stops, the message names them all, and no other folder is tried:

```text
$ pnuts -q top.spin2
top.spin2:2:error:File [CHILD.spin2] is ambiguous: Child.spin2 and child.spin2 differ from it only in letter case
```

The same message is given on P1.

The same holds for every folder on the way to the file: a folder written in another letter case (in an `#include` path, an OBJ or DAT FILE name, or an `-I`/`-L` folder) is found on every host, and the file keeps the name it was written with, while two spellings of one folder that differ only in case are an ambiguity error.

### The object cache

`-C` (`--cache`) keeps each compiled child object in `.pnut-fusion-cache` and serves it to a later build whose inputs have not changed. Which builds read the cache, and which write it:

| Build | Reads the cache | Writes it |
| --- | --- | --- |
| P2 or P1, with `-C` | yes | yes |
| P2 or P1, with `--list-verbose` | no | yes |
| P2 or P1, with `-u` | no | no |
| P1, with `--dat-only` | no | no |
| `--openspin`, with `-t` or `-f` | yes | yes |
| `--openspin`, with `-v`, `-s` or `-d` | no | yes |
| `--openspin`, with `-u` or `-c` | no | no |

A build that does not use the cache as a plain one does says so, in a line that `-q` does not silence. Under `--openspin` the line needs `-v` and no `-q` ([above](#openspins-command-line)). `--list-verbose` needs each object's line table, which no entry holds, so it reads nothing, keeps what it compiles, and says so:

```text
$ pnuts -q --list-verbose -C blink.spin2
pnuts: Object cache: not read under [--list-verbose], since an entry holds no line table; 1 object(s) written (/proj/.pnut-fusion-cache)
pnuts: Wrote blink.lst
pnuts: Wrote blink.bin (6344 bytes)
```

`-u` compiles the program twice, and `--dat-only` makes no object that a program links, so neither reads or writes the cache (`--dat-only` is P1's). Under `-u` the cache never serves an object compiled for the whole program in place of one compiled for what is kept, or the reverse; a build without `-u` that follows one with it reads the cache as it would have without it:

```text
$ pnuts -q -C -u top.spin
pnuts: Object cache: not used under [-u], which compiles the program twice
pnuts: Wrote top.binary (36 bytes)
```

The cache format is 2: every entry names its chip, and a cache a v0.1.0 compiler filled (format 1) is not read but filled again. A P1 entry is keyed by everything that changes the object's bytes: its preprocessed text, the defines in force where it begins, the search folders, the preprocessor's rules, `--no-preprocess` and the memory size. `-l`, `-m` and `-t` come out of a warm build as out of a cold one. `--cache-verify` compiles the project a second time, in a compile of its own that never opens the cache, and fails if the two results differ.

### Options that differ

**`--regression`** takes `resolver` and `preproc`. PNut-TS also takes `element`, which PNuts rejects, because it writes no element report. Given `element`, `pnut-ts` carries on (it took the next word, the source file, as the one it rejected), and `pnuts` stops at `element`:

```text
$ pnuts -q --regression element top.spin2
pnuts: error: option '--regression <testName...>' argument 'element' is invalid. Allowed choices are resolver, preproc.

  (See --help for available options)
```

**`--log`** takes the areas the help lists. The channel and the framing match `pnut-ts`: the lines go to standard output, each ends with CRLF and carries no program-name prefix, and `-q` does not silence them. The text of each line is our own, since it traces PNuts' stages and not PNut-TS's. The choice `all` switches on every area except `preproc`, which you name yourself (`--log all preproc` for both). For example, `--log preproc` on a source of six lines, each ended by a line feed, prints the line below (the empty text after the last line feed counts as a line):

```text
$ pnuts -q a.spin2 --log preproc
preproc: a.spin2: 7 lines read, 7 lines out, 0 included files
pnuts: Wrote a.bin (6296 bytes)
```

and `--log all` prints lines tagged `elementizer:`, `resolver:`, `outline:`, `parser:`, `distiller:` and `compile:`.

### Failed builds

A build that fails after its outputs would be written prints only the diagnostic. `pnut-ts` writes the files, says `Wrote` for each, finds the fault, and removes them again, so its output tells you about files that are gone. PNuts decides first. For the program `gen_err_f_hub_ram.spin2` (it needs more than 512KB of hub RAM), `pnut-ts -l -O -m` prints `Wrote` lines for the `.obj`, `.lst` and `.map` and then the error, and removes all three. `pnuts` prints:

```text
$ pnuts -q -l -O -m gen_err_f_hub_ram.spin2
gen_err_f_hub_ram.spin2:6:error:Program requirement exceeds 512KB hub RAM by 7320 bytes
```

The diagnostic, its text and the exit code (1) are the same in both. A build that fails with several errors under `--max-errors` writes no file either, and prints the errors it reports and nothing else, the line that ends a cut-off list included ([above](#several-errors-in-one-compile)). A build that succeeds prints a `Wrote` line for every file it writes, in both.

### Where pnut-ts 1.55.13 has a defect

In five places `pnut-ts` 1.55.13 does the wrong thing, and PNuts does the right one. Each was measured on both.

**`-q` silences `Compiling with DEBUG`.** The help says `-q` suppresses the banner and non-error text, but `pnut-ts -q -d` still prints that line. `pnuts` prints it only without `-q`:

```text
$ pnuts -q -d top.spin2
pnuts: Wrote top.bin (9238 bytes)
```

**A CON redefinition by a built-in with bit 31 set compiles.** `TRUE`, `-1` and `$FFFF_FFFF` are one 32-bit value. With this source (`A = B`, then `A = TRUE`, then `B = $FFFF_FFFF`) `pnut-ts` stops:

```text
t1.spin2:2:error:Symbol is already defined (m541)
```

`pnuts` compiles it. A real conflict, such as `A = 5` against `C = 6`, still fails in both.

**An output path that is a folder gives one diagnostic.** With a folder named `r.bin` beside `r.spin2`, both compilers print a first line like this one:

```text
$ pnuts -q r.spin2
r.spin2:3:error:EISDIR: illegal operation on a directory, open 'r.bin'
```

`pnut-ts` then tries to delete the folder and ends with a Node stack trace and the Node version. `pnuts` stops after the first line, leaves the folder alone, and exits with 1.

**A warm `--cache` build always equals a cold one.** `pnut-ts` can serve a wrong binary from the cache in two cases, and PNuts does not:

- With `-d`, when an object stored in the cache above a cache hit was stored with the wrong debug numbers. Building `sibrec_target`, then `top2`, then `top3` with `-d --cache`, the warm `top3.bin` from `pnut-ts` is 9649 bytes and differs from its own uncached build (9617 bytes) at byte 229. The warm `top3.bin` from `pnuts` is 9617 bytes, equal to its uncached build.
- With a `$` outside DAT after a cached child object that has DAT data. The warm `.bin` from `pnut-ts` differs from its uncached build at byte 57. The warm one from `pnuts` is identical to its uncached build.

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
