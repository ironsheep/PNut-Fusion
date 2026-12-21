# PNut-Fusion (PNuts) - Writing Compiler Messages

How a PNut-Fusion (PNuts) error or warning is shaped, and how a new one is worded.

![Project Maintenance][maintenance-shield]

[![License][license-shield]](../../LICENSE)

![GO][go-badge]

[![Release][Release-shield]](https://github.com/ironsheep/PNut-Fusion/releases)

[![GitHub issues][Issues-shield]](https://github.com/ironsheep/PNut-Fusion/issues)

## Table of Contents

On this Page:

- [Overview](#overview) - which messages this page governs
- [The shape of a message](#the-shape-of-a-message) - the lines the compiler prints, on both chips
- [Wording a new message](#wording-a-new-message) - the rules
- [Templates](#templates) - the sentence forms to choose from
- [Examples](#examples) - terse messages rewritten to the rules
- [Checklist](#checklist) - before a new message is committed

Additional pages:

- [Command Line](../../CommandLine.md) - the switches, and where each message goes
- [The `.map` File Format](MAP-File-Format.md) - the map file's exact text

## Overview

PNuts compiles for both Propeller chips, and it inherits two families of messages:

- **P2 messages** are pnut-ts's, word for word. PNuts' P2 output is byte-identical to pnut-ts, so these texts are kept exactly as they are, `(mNNN)` codes included.
- **P1 messages** are OpenSpin's. Under `--openspin` they are OpenSpin's word for word and at OpenSpin's place, but for three that state a limit OpenSpin does not enforce and say the real one instead. On the `pnuts` command line their spelling and grammar are put right, and each is reported where the mistake is. The corrected texts are in `internal/p1/errtext/wording.go` and `internal/p1/program/errors.go`, and [P1](../../P1.md#error-messages) tells users what differs. The golden suites hold both forms.

Both families come from the same lineage of Parallax messages (`Expected an expression term`, `Symbol is already defined`, `OTHER must be last case`), and they share a voice: short, sentence case, naming the thing that is wrong.

**This page governs every message PNuts adds**, on either chip: for example, a message for a P1 mistake that OpenSpin let through silently. A new message keeps the family's voice, and does two things the old ones rarely do: it names what it saw, and it tells you how to fix it.

## The shape of a message

The compiler prints an error or a warning in this form, on both chips:

```text
<file>:<line>:error:<message>
<file>:<line>:warning:<message>
```

The P1 preprocessor's messages are the exception: they keep OpenSpin's form, `<file>:<line>: error: <message>` (or `warning`, or `info`), under either `--diagnostics` format.

A message about the run, not about a source line, has no file and line. It names the program instead, as one of these:

```text
pnuts: ERROR- <message>
pnuts: WARNING: <message>
pnuts: error: <message>
```

The first is an error and goes to standard error, the second a warning and goes to standard output, and the third is a command line the program refuses, on standard error. The rest of this section is about messages at a source line.

- There are no spaces around the colons. This first line is what editors read, with a pattern such as `^(.*):(\d+):\s*(warning|error):\s*(.*)$`, which takes the file, line, severity and message from it.
- Where the compiler knows more about the place, it adds indented lines below the first line. A P1 compile adds the column, the source line and the offending item:

```text
top.spin:4:error:Expected an expression term
    Column: 8
    Line:   x := ,
    Offending Item: ,
```

- Matchers ignore the indented lines; people read them.
- **Never put a column or anything else between the line number and the severity in this form.** `top.spin:4:8:error:...` still matches the pattern above, but it reads the file as `top.spin:4` and the line as `8`, so every editor would jump to the wrong place.
- `--diagnostics gcc` writes the first line the way gcc and clang do, with a space after each colon that follows the place: `top.spin:4:8: error: <message>`, or `top.spin2:2: error: <message>` where no column is known. The column then leaves the indented lines. Tools that read gcc's form take the column from it. Both forms of every other message come from one formatter (`internal/diag`), so a new message is written once and appears correctly in either.
- Under `--openspin`, P1 errors keep OpenSpin's own form, `top.spin(4:8) : error : <message>` followed by `Line:` and `Offending Item:`, because that switch promises OpenSpin's output.

## Wording a new message

1. **Sentence case, no period, no program name.** Keywords and identifiers keep their source spelling (`_CLKFREQ`, `OBJ`), and hex keeps its `$` (`$1FF`).
1. **Pick one of the templates below.** Quote punctuation (`Expected ")"`), and join alternatives with "or" (`Expected "," or ")"`).
1. **Name what you saw, in brackets,** as pnut-ts's newer messages do: `[count]`, `[-4]`. Give the value the source has and the limit in force, with its real number; the limit in force is the one set by `-M` or the chip, not a remembered constant.
1. **Say what failed, then how to avoid it.** `<what failed>; <what to do>`. The fix is one clause in the imperative, and it is a sound technical recommendation, not a restatement of the failure.
1. **One message per cause.** If two causes share a text, the message cannot tell the reader which one they hit.
1. **Warnings follow the same rules.** They say what was ignored or assumed, and how to make the intent explicit.
1. **Point at the mistake**, not at the place the compiler noticed it: the brace that was never closed and not the end of the file, the `OBJ` line that names a missing file and not the file.
1. **Spell correctly, keep units consistent** (`KB` throughout), and never copy a typo from an older message.

## Templates

| Form | Use it for |
|---|---|
| `Expected <thing>` | something missing where the grammar needs it |
| `<thing> must be <rule>` | a value outside its allowed range or kind |
| `<thing> cannot exceed <limit>` | a single value over a fixed limit |
| `Limit of <N> <things> exceeded` | a count over a fixed limit |
| `<thing> is not allowed <where>` | a construct in the wrong place |
| `<thing> [<name>] is not defined` / `is already defined` | symbols |

Each form takes the bracketed value and the `; <what to do>` clause from the rules above.

## Examples

| A terse message | Written to these rules |
|---|---|
| `Limit of 15 parameters exceeded` | `Method [foo] has 16 parameters; the limit is 15, so pass the rest in a VAR array` |
| `Symbol is already defined` | `Symbol [count] is already defined at line 12; rename one of them` |
| `Expected an expression term` | `Expected a value or expression after [+]; add the right-hand operand` |

The left column stays as it is wherever it is a message of pnut-ts's or OpenSpin's with no mistake in it; these rewrites show the voice for messages PNuts adds.

## Checklist

- [ ] It uses one of the templates.
- [ ] It names what the source has, in brackets, and the limit in force.
- [ ] It ends with how to avoid the failure.
- [ ] Its line and column are those of the mistake.
- [ ] A message about a source line reaches stderr through `internal/diag`, so both `--diagnostics` forms carry it.
- [ ] A test reaches it, and checks the text.

---

> If you like my work and/or this has helped you in some way then feel free to help me out for a couple of :coffee:'s or :pizza: slices or support my work by contributing at Patreon!
>
> [![coffee](https://www.buymeacoffee.com/assets/img/custom_images/black_img.png)](https://www.buymeacoffee.com/ironsheep) &nbsp;&nbsp; -OR- &nbsp;&nbsp; [![Patreon](https://raw.githubusercontent.com/ironsheep/PNut-Fusion/main/docs/images/patreon.png)](https://www.patreon.com/IronSheep?fan_landing=true)[Patreon.com/IronSheep](https://www.patreon.com/IronSheep?fan_landing=true)

---

## How to Contribute

This is a project supporting our P2 Development Community. Please feel free to contribute to this project. You can contribute in the following ways:

- File **Feature Requests** or **Issues** (describing things you are seeing while using our code) at the [Project Issue Tracking Page](https://github.com/ironsheep/PNut-Fusion/issues)
- Fork this repo and then add your code to it. Finally, create a Pull Request to contribute your code back to this repository for inclusion with the projects code.

## Disclaimer and Legal

Parallax, Propeller Spin, and the Parallax and Propeller Hat logos are trademarks of Parallax Inc., dba Parallax Semiconductor

---

## License

Licensed under the MIT License.

Follow these links for more information:

### [Copyright](../../copyright) | [License](../../LICENSE)

[maintenance-shield]: https://img.shields.io/badge/maintainer-stephen%40ironsheep%2ebiz-blue.svg?style=for-the-badge

[license-shield]: https://img.shields.io/badge/License-MIT-yellow.svg

[Release-shield]: https://img.shields.io/github/release/ironsheep/PNut-Fusion/all.svg

[Issues-shield]: https://img.shields.io/github/issues/ironsheep/PNut-Fusion.svg

[go-badge]: https://img.shields.io/github/go-mod/go-version/ironsheep/PNut-Fusion
