# PNut-Fusion (PNuts) - Coming from PNut-TS or OpenSpin

A native, cross-platform compiler for the Parallax Propeller (P1 and P2), written in Go.

![Project Maintenance][maintenance-shield]

[![License][license-shield]](LICENSE)

![GO][go-badge]

[![Release][Release-shield]](https://github.com/ironsheep/PNut-Fusion/releases)

[![GitHub issues][Issues-shield]](https://github.com/ironsheep/PNut-Fusion/issues)

PNut-Fusion (PNuts) compiles for both Propeller chips with one program, `pnuts`. If you use PNut-TS for the P2 or OpenSpin for the P1 today, this page tells you what stays the same, what you gain, what is different, and how long a compile takes.

**The name.** PNut-Fusion is the project and PNuts is the compiler it makes, so we call it PNuts from here on. You type it in lower case: `pnuts`.

**PNut and PNut-TS are kept in step.** PNut-TS is the port of Chip Gracey's PNut, the Windows compiler, to every system. So what this page says about the P2 programs PNut-TS writes is true of PNut's too. [Porting](Porting.md) lists the few kinds of source that PNut-TS and PNuts accept and PNut does not.

## Table of Contents

On this Page:

- [At a glance](#at-a-glance) - the three compilers side by side
- [If you use PNut-TS](#if-you-use-pnut-ts) - for the P2
- [If you use OpenSpin](#if-you-use-openspin) - for the P1
- [How long a compile takes](#how-long-a-compile-takes) - measured on real projects

Additional pages:

- [README](README.md) - what PNut-Fusion is
- Installing on [Windows](INSTALL-Windows.md), [macOS](INSTALL-macOS.md), or [Linux and Raspberry Pi](INSTALL-Linux.md)
- [CommandLine](CommandLine.md) - every option
- [P1](P1.md) - the P1 compiler in full
- [DeadCodeRemoval](DeadCodeRemoval.md) - what `-u` removes and keeps
- [Reports](Reports.md) - the listing, the map, the interface document and the project archive
- [Porting](Porting.md) - what PNut does not accept

## At a glance

| | PNuts | PNut-TS | OpenSpin 1.00.81 |
| --- | --- | --- | --- |
| P1 (Spin, PASM) | yes | no | yes |
| P2 (Spin2, PASM2) | yes | yes | no |
| Ready-made downloads | six: Windows, macOS and Linux, each for Intel and ARM (Raspberry Pi is Linux ARM) | the same six | its source, which you build; its README links to builds made by others |
| What you install | one program of about 7 MB | one program of about 70 MB | one program of about 1 MB |
| Leaves out unused code | methods, objects, variables and `DAT`, on both chips | no | methods and objects |
| Keeps compiled objects for the next build | both chips | P2 | no |
| Errors in one compile | the first, or as many as you ask for | the first | the first |
| Listing | both chips, with your source beside the code if you want it | P2 | as text on the screen |
| Memory map | both chips | P2 | no |
| Interface document of an object | both chips, as a file | no | as text on the screen |
| Object tree | both chips | no | yes |
| Zip of the whole project | both chips | no | a list of the files |
| Finds a file whose name differs in letter case | on every system | where the system does | where the system does |

## If you use PNut-TS

### What stays the same

- **The program it writes.** The `.bin`, `.obj`, `.lst`, `.flash` and `.map` files are the same, byte for byte. We check this on 964 test programs before every release, with PNut-TS itself as the judge.
- **The options.** Every option of `pnut-ts` is here under the same name.
- **The messages.** Errors have the same words, in the same order, at the same line, so an editor or a script that reads them goes on working.

### What you gain

- **The P1 too.** A `.spin` file is compiled for the P1, and a `.spin2` file for the P2.
- **Smaller programs.** `-u` leaves out the methods, objects, variables and `DAT` that your program never uses, and tells you what it left out. A demo for a light panel went from 30,704 bytes to 20,800, of which about 6 KB is the Spin2 interpreter every program carries.
- **All your errors at once.** `--max-errors 0` reports every one it finds, so you can fix them in one round.
- **More reports:** the object tree, the interface document of an object, a zip of the whole project, and a listing with your source lines in it.
- **Less waiting.** The real projects we timed compile 4.5 to 8.6 times faster ([below](#how-long-a-compile-takes)).

### What is different

- The program is called `pnuts`. `pnut-fusion` is a second name for it.
- The object cache is in `.pnut-fusion-cache`, so the two compilers do not mix theirs.
- `--log` prints our own lines, and `--regression element` is not there.
- `-o` sends every output to the folder it names, `-q` silences `Compiling with DEBUG` too, and a build that fails writes no file.

[CommandLine](CommandLine.md#where-pnut-fusion-differs-from-pnut-ts) has every difference in full. You can keep both compilers on one machine and compare them on your own project.

## If you use OpenSpin

### What stays the same

- **The program it writes.** A program that OpenSpin compiles correctly gives the same `.binary` and `.eeprom`, byte for byte.
- **Your scripts.** Put `--openspin` in the command and the rest of the line is read as OpenSpin reads it, with its options, its messages and its reports:

  ```text
  pnuts --openspin -q -e top.spin
  ```

### What we corrected

OpenSpin gets some things wrong: programs it refuses that are right, values it works out wrongly, and errors it reports at the wrong line. PNuts does the right thing in each. Where Parallax's own compiler, the Propeller Tool, gives an answer, PNuts gives that answer. [P1](P1.md#where-pnut-fusion-differs-from-openspin) lists every correction, with what each compiler does, and [OpenSpin Issues](OpenSpinIssues.md) lists every issue we found in OpenSpin, corrected or not.

### What you gain

- **The P2 too**, from the same program.
- **Errors that help.** Each is reported at the mistake, and a missing file is named ([P1](P1.md#error-messages)). `--max-errors 0` reports all of them in one compile.
- **A stronger `-u`.** It removes unused variables and `DAT` as well as methods and objects. A servo calibration program of 17,204 bytes becomes 11,744 under OpenSpin's `-u` and 11,584 under ours. Many programs come out the same size under both.
- **Reports as files:** a listing, a memory map, an interface document and a zip of the project.
- **An object cache**, which compiles again only what changed.

### What is different

- Without `--openspin`, the options are those PNut-TS has, and some letters mean another thing. The EEPROM image is `-F` and not `-e`, and the `DAT` alone is `--dat-only` and not `-c`. [CommandLine](CommandLine.md#options-on-each-chip) has the table.
- `-u` runs our removal under `--openspin` as well. The program works the same, but it is not always the same bytes as OpenSpin's.

## How long a compile takes

These are real projects from our test suite. "Lines" counts the top file and every object it uses.

**P2, beside PNut-TS:**

| Project | Files | Lines | PNuts | PNut-TS | |
| --- | --- | --- | --- | --- | --- |
| HUB75 display, 7-segment demo | 15 | 11,765 | 152 ms | 891 ms | 5.9 times faster |
| Panel light measurement | 14 | 9,475 | 84 ms | 542 ms | 6.4 times faster |
| Dual motor with HDMI display | 12 | 9,471 | 88 ms | 605 ms | 6.9 times faster |
| Distance sensor, 180 degree view | 9 | 8,970 | 81 ms | 703 ms | 8.6 times faster |
| eInk display demo | 7 | 5,625 | 145 ms | 653 ms | 4.5 times faster |
| Servo and encoder demo | 9 | 5,146 | 54 ms | 435 ms | 8.1 times faster |

PNut-TS takes about 35 ms to start, before it reads your file, and PNuts takes about 1 ms. So the difference is larger still for a very small program, 2 ms against 60 ms, though both of those feel instant.

**P1, beside OpenSpin 1.00.81:**

| Project | Files | Lines | PNuts | OpenSpin, as its makefile builds it | OpenSpin, built with `-O2` |
| --- | --- | --- | --- | --- | --- |
| Servo and encoder calibration | 9 | 8,071 | 61 ms | 130 ms | 52 ms |
| MPU-9150 motion sensor | 5 | 7,087 | 22 ms | 47 ms | 19 ms |
| FemtoBasic | 6 | 4,965 | 184 ms | 422 ms | 137 ms |
| SIDcog music player | 4 | 3,370 | 23 ms | 53 ms | 20 ms |

On the P1, speed is not a reason to change. PNuts takes half the time of OpenSpin as its own makefile builds it, and a little longer than an OpenSpin built for speed.

**How we measured.** Each time is the middle one of 11 runs, made one after another with `-q` and no object cache, on an ARM64 Linux container. The two compilers took turns. Every program came out the same from both, except the MPU-9150 one, where OpenSpin rounds some floating-point constants wrongly and PNuts gives the values Parallax's compiler gives. Your times will differ with your machine. To measure your own project, put `time` before the command on macOS or Linux, or use `Measure-Command` in PowerShell:

```text
time pnuts -q top.spin2
Measure-Command { pnuts -q top.spin2 }
```

## License

Licensed under the MIT License.

Follow these links for more information:

### [Copyright](copyright) | [License](LICENSE)

[maintenance-shield]: https://img.shields.io/badge/maintainer-stephen%40ironsheep%2ebiz-blue.svg?style=for-the-badge

[license-shield]: https://img.shields.io/badge/License-MIT-yellow.svg

[Release-shield]: https://img.shields.io/github/release/ironsheep/PNut-Fusion/all.svg

[Issues-shield]: https://img.shields.io/github/issues/ironsheep/PNut-Fusion.svg

[go-badge]: https://img.shields.io/github/go-mod/go-version/ironsheep/PNut-Fusion
