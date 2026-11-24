# PNut Fusion Two Propellers. One compiler.<br>A native, cross-platform compiler for the Parallax Propeller P1 and P2.



![Project Maintenance][maintenance-shield]

[![License][license-shield]](LICENSE)

![GO][go-badge]

[![Release][Release-shield]](https://github.com/ironsheep/PNut-Fusion/releases)

[![GitHub issues][Issues-shield]](https://github.com/ironsheep/PNut-Fusion/issues)

PNut Fusion builds on PNut-ts, reimplemented in Go and expanded to target both Propeller generations.

## Table of Contents

On this Page:

- [PNut-Fusion Features](#pnut-fusion-features)
- [Installing PNut-Fusion](#installing-pnut-fusion) installation notes for the supported platforms
- [Repository Configuration](#repository-configuration) - more about this Repo.

Additional pages:

- [PNut-Fusion Command-line](CommandLine.md) - command line reference
- [PNut-Fusion Preprocessor](Preprocessor.md) - conditional compilation support
- [PNut-Fusion Repository notes](https://github.com/ironsheep/PNut-Fusion/blob/main/BUILD-RUN.md) - how to build, run tests, etc.
- [PNut-Fusion Coverage notes](https://github.com/ironsheep/PNut-Fusion/blob/main/Coverage.md) - how to run coverage
- [PNut-Fusion ChangeLog](CHANGELOG.md) - history of releases (Including what's new in this release!)
- [P2\_PNut_Public](https://github.com/parallaxinc/P2_PNut_Public) - Pnut (for Windows) source is currently found in the Parallax Repo
- [Open Spin](https://github.com/parallaxinc/OpenSpin) - P1 Compiler for all platforms

## PNut-Fusion Features

The features of this new implementation are:

- A full P2 Compiler (equivalent to PNut on Windows) for all platforms
- A full P1 Compiler (equivalent to PNut on Windows) for all platforms
- Written in a language which is relatively easy to maintain
- A command line tool with standard option processing
- Has a full featured light-weight [preprocessor](Preprocessor.md)
- Listing, object, and binary compatible with PNut of same version.<BR>(PNut v43, initially (at testing release), now at PNut v55 with this release.)
- A persistent object cache that skips recompiling child objects whose inputs have not changed - including inputs further down the tree, such as an object your object uses, or a file embedded with `DAT ... FILE` (as of v1.55.4)
- `--cache-verify` proves a cached build is honest: it compiles the project a second time without the cache, in a separate process, and fails the build if the two results differ (as of v1.55.4)
- A warning when one build reaches byte-identical source through two different paths, naming both files - the build still succeeds, but duplicated source is a structural smell only the compiler can see (as of v1.55.4)
- The cache is checked for correctness, not just for speed: as of v1.55.5 a cached object also carries its nested objects' `debug()` information, so a cached build with `-d` produces the same binary as an uncached one whichever program filled the cache first (upgrading discards any existing cache, so the first build after it recompiles)
- Memory map files (`-m`) naming each compiled *image* and each *instance* that runs it, with the address range, size and VAR block of every instance (the `.map` format changed again in v1.55.4 and v1.55.8 - see the CHANGELOG if you parse these files)
- Internal table-size-limits are now easy to adjust if we find a need.

---

> If you like my work and/or this has helped you in some way then feel free to help me out for a couple of :coffee:'s or :pizza: slices or support my work by contributing at Patreon!
>
> [![coffee](https://www.buymeacoffee.com/assets/img/custom_images/black_img.png)](https://www.buymeacoffee.com/ironsheep) &nbsp;&nbsp; -OR- &nbsp;&nbsp; [![Patreon](https://raw.githubusercontent.com/ironsheep/PNut-Fusion/main/DOCs/images/patreon.png)](https://www.patreon.com/IronSheep?fan_landing=true)[Patreon.com/IronSheep](https://www.patreon.com/IronSheep?fan_landing=true)

---

## License

Licensed under the MIT License.

Follow these links for more information:

### [Copyright](copyright) | [License](LICENSE)

[maintenance-shield]: https://img.shields.io/badge/maintainer-stephen%40ironsheep%2ebiz-blue.svg?style=for-the-badge

[license-shield]: https://img.shields.io/badge/License-MIT-yellow.svg

[Release-shield]: https://img.shields.io/github/release/ironsheep/PNut-Fusion/all.svg

[Issues-shield]: https://img.shields.io/github/issues/ironsheep/PNut-Fusion.svg

[go-badge]: https://img.shields.io/badge/Go-v1.23.0-blue
