# PNut-Fusion - Command Line

Two Propellers. One compiler. A native, cross-platform compiler for the Parallax Propeller P1 and P2.

![Project Maintenance][maintenance-shield]

[![License][license-shield]](LICENSE)

![GO][go-badge]

[![Release][Release-shield]](https://github.com/ironsheep/PNut-Fusion/releases)

[![GitHub issues][Issues-shield]](https://github.com/ironsheep/PNut-Fusion/issues)

## Table of Contents

On this Page:

- [Usage](#usage) - every option, as `--help` shows it
- [Version](#version) - what `-V` prints

Additional pages:

- [README](README.md) - what PNut-Fusion is and how to install it

## Usage

PNut-Fusion takes the same options as PNut-TS, and reads them the same way. `-h` or `--help` shows them all (this is the help of v0.1.0):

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

---

> If you like my work and/or this has helped you in some way then feel free to help me out for a couple of :coffee:'s or :pizza: slices or support my work by contributing at Patreon!
>
> [![coffee](https://www.buymeacoffee.com/assets/img/custom_images/black_img.png)](https://www.buymeacoffee.com/ironsheep) &nbsp;&nbsp; -OR- &nbsp;&nbsp; [![Patreon](https://raw.githubusercontent.com/ironsheep/PNut-Fusion/main/DOCs/images/patreon.png)](https://www.patreon.com/IronSheep?fan_landing=true)[Patreon.com/IronSheep](https://www.patreon.com/IronSheep?fan_landing=true)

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

### [Copyright](copyright) | [License](LICENSE)

[maintenance-shield]: https://img.shields.io/badge/maintainer-stephen%40ironsheep%2ebiz-blue.svg?style=for-the-badge

[license-shield]: https://img.shields.io/badge/License-MIT-yellow.svg

[Release-shield]: https://img.shields.io/github/release/ironsheep/PNut-Fusion/all.svg

[Issues-shield]: https://img.shields.io/github/issues/ironsheep/PNut-Fusion.svg

[go-badge]: https://img.shields.io/badge/Go-v1.27-blue
