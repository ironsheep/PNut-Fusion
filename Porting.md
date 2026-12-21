# PNut-Fusion (PNuts) - Porting Guide

A native, cross-platform compiler for the Parallax Propeller (P1 and P2), written in Go.

![Project Maintenance][maintenance-shield]

[![License][license-shield]](LICENSE)

![GO][go-badge]

[![Release][Release-shield]](https://github.com/ironsheep/PNut-Fusion/releases)

[![GitHub issues][Issues-shield]](https://github.com/ironsheep/PNut-Fusion/issues)

PNut-Fusion (PNuts) compiles everything PNut and PNut-TS compile and produces the same output. PNut and PNut-TS are kept in step, but PNut-TS accepts some source that PNut on Windows rejects, and PNut-Fusion accepts it too. On this page you'll learn the cases we have run, so you can keep your code buildable under PNut as well when you share it.

**A source that builds under PNut-Fusion or PNut-TS is not guaranteed to build under PNut.** If you share code with PNut users, check it against this page, or build it with PNut too. In the tables below, what is said of PNut-Fusion is true of PNut-TS as well.

## Table of Contents

On this Page:

- [Limits PNut has and PNut-Fusion does not](#limits-pnut-has-and-pnut-fusion-does-not) - source past these compiles here
- [Language differences](#language-differences) - what PNut-Fusion and PNut-TS accept that PNut does not
- [Source file encodings](#source-file-encodings) - byte-order marks and NUL bytes
- [Limits that are the same in all three](#limits-that-are-the-same-in-all-three) - no special care needed
- [Diagnostics](#diagnostics) - errors PNut reports without a message

Additional pages:

- [README](README.md) - what PNut-Fusion is and how to install it
- [CommandLine](CommandLine.md) - every option, and where we differ from pnut-ts
- [Preprocessor](Preprocessor.md) - the directives and substitution rules
- [Known Issues](KnownIssues.md) - known issues in P2 output, how to recognise each, and the way around it
- [ChangeLog](CHANGELOG.md) - history of releases

The behaviour on this page is PNut-TS's, and each case below was run on both `pnuts` and `pnut-ts` with the same result. The PNut side comes from the PNut-TS porting guide, which lists the full set of PNut's limits; we ran only what a Go compiler could be asked.

## Limits PNut has and PNut-Fusion does not

| What | PNut's limit | PNut-Fusion and PNut-TS |
| --- | --- | --- |
| Nested blocks (`IF`, `CASE`, `REPEAT` and the others) | 16 levels, then `Limit of 16 nested blocks exceeded` | 20 nested `REPEAT` blocks compile |
| Preprocessor conditional nesting | 8 levels, then `Limit of 8 nested #IFDEF/#IFNDEFs exceeded` | 9 nested `#ifndef` blocks compile |

PNut-Fusion and PNut-TS do not stop at either number; we did not look for where a very deep nest would stop them. If your source must also build under PNut, stay within PNut's limits.

## Language differences

| What | PNut | PNut-Fusion and PNut-TS |
| --- | --- | --- |
| A `.spin2` extension in an `OBJ` file name, such as `"child.spin2"` | Always adds `.spin2`, so it looks for `child.spin2.spin2` and fails | Accepts it |
| A value after the name in `#define`, such as `#define SPEED 5` | `#define` takes the symbol alone, so anything after it stops with `Expected end of line` | Takes the value and substitutes it into your text. See [How Substitution Works](Preprocessor.md#how-substitution-works) |
| Directives | `#define`, `#undef`, `#ifdef`, `#ifndef`, `#elseifdef`, `#elseifndef`, `#else`, `#endif` | Those, plus `#error`, `#warn`, `#include` and `#pragma`. See [Preprocessor](Preprocessor.md) |

To keep a source buildable under all three compilers, write `OBJ` names without the extension, and use only the directives PNut has, each with its symbol alone.

## Source file encodings

PNut reads your source as plain bytes. PNut-Fusion and PNut-TS drop a UTF-8 byte-order mark (`EF BB BF`) at the start of a file and read the rest, where PNut stops at line 1 with `Unrecognized character`. A NUL byte in a file stops the compile with `File contains NUL bytes at line N`, naming the line of the first one.

To keep a source buildable under all three compilers, save it as plain 8-bit text with no byte-order mark.

## Limits that are the same in all three

Object nesting stops at 16 levels, the top file counted, in all three compilers. A source that names itself as a child object gets:

```text
self.spin2:5:error:Object nesting exceeds 16 levels - illegal circular reference may exist
```

## Diagnostics

For a few errors raised outside its compile pass, PNut's command-line tool writes no message text: the build fails, but it doesn't say why. PNut-Fusion and PNut-TS report a message and a line for the same failures, including the circular reference above and `Cannot find <name>.spin2` for an `OBJ` file that is not there.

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

[go-badge]: https://img.shields.io/github/go-mod/go-version/ironsheep/PNut-Fusion
