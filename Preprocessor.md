# PNut-Fusion (PNuts) - Preprocessor

A native, cross-platform compiler for the Parallax Propeller (P1 and P2), written in Go.

![Project Maintenance][maintenance-shield]

[![License][license-shield]](LICENSE)

![GO][go-badge]

[![Release][Release-shield]](https://github.com/ironsheep/PNut-Fusion/releases)

[![GitHub issues][Issues-shield]](https://github.com/ironsheep/PNut-Fusion/issues)

On this page you'll learn what the PNut-Fusion (PNuts) preprocessor does to your source before the compiler proper reads it: the options that reach it, each directive, how a `#define` value is substituted into your text, how includes and redefinitions behave, and the symbols it predefines. Spin2 source (`.spin2`) goes through the preprocessor described up to [Predefined Symbols](#predefined-symbols). It follows PNut-TS 1.55.13 rule for rule; every message and example in those sections was run on both `pnuts` and `pnut-ts` 1.55.13, and where they differ, the page says so. Spin source (`.spin`) goes through the P1 preprocessor, a different dialect (the one OpenSpin users know), which the last section describes.

## Table of Contents

On this Page:

- [Command Line Options](#command-line-options) - `-D`, `-U`, `-I` and `-i`
- [Preprocessor Directives](#preprocessor-directives) - what each directive does
- [How Substitution Works](#how-substitution-works) - what a `#define` value replaces, and what it leaves alone
- [Redefining a Symbol](#redefining-a-symbol) - the warning, and which value wins
- [Including Files](#including-files) - textual includes, shared defines, inactive includes, cycles
- [Diagnostics](#diagnostics) - messages for the conditions we ran
- [Predefined Symbols](#predefined-symbols) - presence-only and substituting, and `__PNUT_FUSION__`
- [Spin (P1) Source](#spin-p1-source) - OpenSpin's dialect, what `-D`, `-U` and `--no-preprocess` do there, and `#error`

Additional pages:

- [README](README.md) - what PNuts is and how to install it
- [CommandLine](CommandLine.md) - every option the compiler takes
- [P1](P1.md) - what the P1 compiler does, and where it differs from OpenSpin
- [Porting](Porting.md) - what PNuts and PNut-TS accept that PNut does not
- [ChangeLog](CHANGELOG.md) - history of releases

## Command Line Options

| Option | Effect |
| --- | --- |
| `-D <symbol>` | Defines a symbol for every file in the compile, to be tested with `#ifdef`. It has no value, so the name is not replaced in your text. **`-D` is presence-only:** `-D SYMBOL=value` is rejected, with `-D SYMBOL=value is not supported; -D takes a presence-only symbol name (use -D SYMBOL)`. A `#define SYMBOL value` in your source gives a `-D` symbol a value. On a `.spin` file the symbol is defined with the value `1` ([below](#spin-p1-source)). |
| `-U <symbol>` | Blocks a `#pragma exportdef` of the named symbol, so the symbol stays private to the file that defined it. **NOTE:** *`-U` does not remove a symbol defined with `-D` or `#define`.* It is presence-only too. On a `.spin` file it is refused: P1 has no `#pragma exportdef`. |
| `-I <dir>` | A folder to search for files named by `#include`, and by the OBJ and DAT sections. A relative folder is taken from the current directory. |
| `-i, --intermediate` | Writes `<name>__pre.spin2`, the text after preprocessing, for the source, each file it includes and each object, beside each. Each directive and each changed line is kept as a `'` comment above the text that replaced it, so you can see what the compiler read. On a `.spin` file it writes `<name>__pre.spin` for the source and each object, the text the P1 preprocessor made of the file and its `#include`s, with each directive line left empty. |
| `--no-preprocess` | Compiles the source and its objects as written, on both chips: a line that starts with `#` is a line of source, not a directive. |

A name that is not a legal symbol name (a leading digit, anything but letters, digits and underscores, or nothing) is rejected with `-D 1X is not a valid preprocessor symbol name` and exit status 1.

## Preprocessor Directives

PNuts understands `#define`, `#undef`, `#ifdef`, `#ifndef`, `#else`, `#endif`, `#elseifdef`, `#elseifndef`, `#error`, `#warn`, `#include` and `#pragma`. The set is the one FlexSpin has, so source moves between the compilers with fewer surprises. C-style `#if` and `#elseif` are **not** supported: there is no expression evaluator. Writing `#if` is an error that names `#ifdef` and `#ifndef` instead.

- **`#define SYMBOL value`** gives `SYMBOL` the value, which is everything after the symbol on the line (a trailing `'` or `{` comment is not part of it). `#define SYMBOL` alone gives it the value `1`. A function-like `#define F(x) x` is an error, `Expected end of line`.
- **`#undef SYMBOL`** removes a definition. Removing a symbol that was never defined is a warning, `#undef symbol [FOO] not found`, and the build goes on.
- **`#ifdef`, `#ifndef`, `#elseifdef`, `#elseifndef`, `#else`, `#endif`** select lines by whether a symbol is defined. An `#ifdef` that is never closed is `Expected #ENDIF`, reported at the end of the file.
- **`#error message`** stops the compile with your message. **`#warn message`** reports it and goes on. Both obey the branch they sit in: one in a branch that is not taken does nothing.
- **`#include "name"`** is described [below](#including-files).
- **`#pragma exportdef SYMBOL`** makes the *presence* of `SYMBOL` visible to every later file, objects included, as if `-D SYMBOL` had been given. The value is not exported.

## How Substitution Works

A symbol that has a value is replaced by it wherever its name appears as a **whole word**, in **any letter case**, in code and **inside strings** alike. With `#define ONE 5` in your source:

| You wrote | The compiler reads | Why |
| --- | --- | --- |
| `"Press one key"` | `"Press 5 key"` | a whole word in any case is replaced, in a string too |
| `"NONE and ONEX and xONE"` | unchanged | `ONE` is only part of a longer name each time |
| `Total = ONE + 1` | `Total = 5 + 1` | |

A bare `#define BAR` has the value `1`, so the word `BAR` in your text becomes `1`. A defined word in a message changes the message. Choose names such as `FEATURE_READY` that will not turn up in your text.

## Redefining a Symbol

A second `#define` of an existing symbol with a different value replaces it from that line on, and warns:

```text
pp.spin2:6:warning:#define [LEVEL] redefined: [1] replaced by [2]
```

With `#define LEVEL 1` at the top, `First = LEVEL` reads 1, and after `#define LEVEL 2`, `Second = LEVEL` reads 2. The same value again is silent. A built-in symbol (one of the [predefined symbols](#predefined-symbols)) is never redefined: the build goes on with the built-in value and a warning, `#define [__P2__] redefines a built-in symbol; built-in kept`. `#undef` of a built-in warns too, `cannot undefine built-in symbol [__P2__]`.

Warnings do not stop the build, and the output files are written.

## Including Files

An `#include` is textual: the line is replaced by the text of the file, and the lines of an included file are reported under that file's name and line numbers.

- **Defines are shared.** A `#define` in the included file is visible after the `#include` in the includer, and one made before it is visible to the included file.
- **An inactive include is not read.** An `#include` in a branch that is not taken is not opened and does not have to exist. The same line in an active branch stops with `File [nothere.spin2] not found in #include (m630)`.
- **A file that includes itself, directly or through others, is an error that names the whole chain.** With **a.spin2** holding `#include "b"` and **b.spin2** holding `#include "a"`:

```text
b.spin2:1:error:#include cycle: a.spin2 -> b.spin2 (a.spin2:1) -> a.spin2 (b.spin2:1)
```

Included files are searched in the `-I` folders first, then in the folder of the file that wrote the `#include`. A name with no extension gets `.spin2`; any other extension is an error, `Filetype [.inc] NOT supported, must be .spin2`.

## Diagnostics

Preprocessor errors and warnings go to standard error, one per line, in source order, as `<file>:<line>:error:<message>` or `<file>:<line>:warning:<message>`. An error stops the compile and the output files are removed; a warning does not.

| Situation | Result |
| --- | --- |
| `#ifdef` never closed | error `Expected #ENDIF` |
| `#error stop here` in an active branch | error `stop here`, and the pass stops |
| `#warn careful` | warning `careful` |
| `#if` or `#elseif` | error naming the directives to use instead (`#ifdef` and `#ifndef`, or `#elseifdef` and `#elseifndef`), and, when no `#ifdef` is open, a second error `Must be preceeded by #IFDEF or #IFNDEF` on the `#endif` that follows |
| `#include` of a file that is not there | error `File [nothere.spin2] not found in #include (m630)` |
| `#include` that closes a cycle | error `#include cycle: ...` naming the chain |
| `#define F(x) x` | error `Expected end of line` |
| `-D FOO=1` | error, exit status 1 |

(The misspelling in `Must be preceeded by` is PNut's and PNut-TS's, reproduced on purpose.)

## Predefined Symbols

A presence-only symbol exists to be tested with `#ifdef`. A substituting symbol carries a text value that replaces the name by the one rule above.

| Symbol | Kind | Meaning |
| --- | --- | --- |
| `__propeller__`, `__P2__`, `__propeller2__` | presence-only | compiling for a Propeller 2 |
| `__PNUT_FUSION__` | presence-only | the PNuts compiler is in use |
| `__PNUT_TS__` | presence-only | also defined, so source written to test for PNut-TS selects the same branch here. `pnut-ts` defines `__PNUT_TS__` only |
| `__DEBUG__` | presence-only | defined when `-d` is given |
| `__DATE__` | substituting | the date compilation of the file began, as `YYYY-MM-DD` |
| `__TIME__` | substituting | the time compilation of the file began, as `HH:MM` |
| `__FILE__` | substituting | the name of the file being preprocessed |
| `__VERSION__` | substituting | the PNuts version, with no `v` (for example `0.2.0` in a release), where `pnut-ts` gives its own, `1.55.13` |

Because `__VERSION__` is the PNuts version, source that tests it against a PNut-TS version number selects a different branch here. Test for `__PNUT_FUSION__` or `__PNUT_TS__` instead.

A symbol of the table above, when defined, is protected from `#undef` and redefinition. A `__NAME__` of your own is a symbol like any other.

**NOTE:** *`__VERSION__` is bare text, not a legal Spin2 expression, so `CON V = __VERSION__` fails. Use it inside a quoted string.*

## Spin (P1) Source

A `.spin` file is preprocessed by the P1 preprocessor, whose dialect is the one OpenSpin has. It is a smaller language than the one above, and it shares nothing with it but the files it reads. [P1](P1.md#source-text-and-the-preprocessor) lists the places where it corrects OpenSpin's mistakes.

- **Directives.** `#define`, `#undef`, `#ifdef`, `#ifndef`, `#else`, `#elseifdef`, `#elseifndef`, `#endif`, `#include`, `#error`, `#warn` (or `#warning`) and `#info`. A directive is a line whose first character is `#`, so an indented `#ifdef` is source. A line that starts with `#` and names none of these is source too. There is no `#pragma`. Write the full file name in an `#include`: no extension is added.
- **Names.** Names are case-sensitive: `-D Feature` does not define `FEATURE`. A name is replaced by its text in one pass, and only a name that starts with a letter or an underscore is replaced. A name inside a string is left alone.
- **Predefined symbols.** `__SPIN__`, with the value `1`, and `__TARGET__`, with the value `P1`. None of the symbols of the [table above](#predefined-symbols) is defined on a `.spin` file.
- **`-D`.** `-D NAME` defines `NAME` with the value `1`, as OpenSpin defines it. `-D NAME=value` is refused, as on P2.
- **`-U`.** Refused on a `.spin` file, with a message that says why:

  ```text
  $ pnuts -q top.spin -U FEATURE
  pnuts: error: option '-U, --Undefine <symbol...>' is for P2 only: P1 has no #pragma exportdef for it to block

    (See --help for available options)
  ```

- **`--no-preprocess`.** The source is compiled as written. On a `.spin` file it is OpenSpin's `-p`, and a `#` line is then a line of source. Under `--openspin` the option is OpenSpin's own `-p`, and `-a` is OpenSpin's alternate rules.
- **Errors.** An `#include` whose file is missing or has no quotes, an `#else` or `#endif` with no `#if` before it, and an `#ifdef` that is never closed stop the compile, as on P2: the preprocessor reports every error it finds in the file, no file is written, and the exit code is 1. With an `#include "pins.spin"` on line 1 and no such file:

  ```text
  $ pnuts -q top.spin
  top.spin:1: error: Unable to open file pins.spin
  ```

  Under `--openspin` these are messages only, as in OpenSpin: the compile goes on without the missing text, and writes a program if it can.
- **`#error`.** On both chips an `#error` in a branch that is taken stops the compile, with exit code 1; one in a branch that is not taken does nothing. With this source in `top.spin` (and the same lines in `top.spin2`):

  ```text
  #ifdef FEATURE
  #error feature not supported here
  #endif
  ```

  the P1 compile prints the message the way OpenSpin prints a preprocessor message, as `file:line: level: text`, and the P2 compile as it prints any error:

  ```text
  $ pnuts -q -D FEATURE top.spin
  top.spin:2: error: #error:  feature not supported here
  $ pnuts -q -D FEATURE top.spin2
  top.spin2:2:error:feature not supported here
  ```

  Under `--openspin` an `#error` follows OpenSpin: without `-a` it prints its message and the compile goes on, and with `-a` it stops, even in a branch that is not taken, where it stops without a message.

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
