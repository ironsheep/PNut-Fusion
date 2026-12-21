# PNut-Fusion (PNuts) - Repository Build and Test Notes

A native, cross-platform compiler for the Parallax Propeller (P1 and P2), written in Go.

![Project Maintenance][maintenance-shield]

[![License][license-shield]](LICENSE)

![GO][go-badge]

[![Release][Release-shield]](https://github.com/ironsheep/PNut-Fusion/releases)

[![GitHub issues][Issues-shield]](https://github.com/ironsheep/PNut-Fusion/issues)

On this page you'll learn how to get the PNut-Fusion (PNuts) source, build the compiler, run its tests and the golden regression corpus, and prepare a pull request. Everything here is a `make` target, and you run each from the top of the repository.

## Table of Contents

On this Page:

- [Starting with this Repository](#starting-with-this-repository) - clone, build, run
- [Reference: make targets](#reference-make-targets) - every target, and what it needs
- [The dev container](#the-dev-container) - the two files you supply, and where they go
- [The P1 reference tools](#the-p1-reference-tools) - what `make p1-tools` builds, and where to get its inputs
- [Reminder: getting latest from repository](#reminder-getting-latest-from-repository) - before you resume work
- [Preparing a pull request](#preparing-a-pull-request) - how to get your changes back to us

Additional pages:

- [README](README.md) - what PNuts is and how to install it
- [Theory of Operations](docs/theory-of-operations.md) - how the two compilers work, from source file to image
- [Architecture](docs/architecture.md) - the packages, and the seams between them
- [Testing](Testing.md) - how outside testers compare PNuts with PNut or PNut-TS
- [DeadCodeRemoval](DeadCodeRemoval.md) - what `-u` removes, and how to send us a case
- [Coverage](Coverage.md) - what the regression suite exercises
- [PACKAGING](PACKAGING.md) - how a release is built and published

## Starting with this Repository

You need Go, at the version `go.mod` names, and `make`. That is enough to build the compiler and to run `make regress`. `make test` uses Go's race detector, which on Linux and Windows also needs a C compiler such as `gcc`, and `make lint` needs `golangci-lint`, at the version `.devcontainer/Dockerfile` installs. You only need a reference compiler for the targets marked below; the compiler itself is Go from end to end.

You can also work in our dev container, which has all of these and the reference compiler `pnut-ts`. Two of the files it is built from are not in this repository, and you supply them: see [The dev container](#the-dev-container).

### Step 1

Clone the repository and build the compiler:

```bash
# get the source into a folder of its own
git clone https://github.com/ironsheep/PNut-Fusion.git
cd PNut-Fusion

# builds dist/pnuts for this machine
make build
```

### Step 2

Check what you built, then compile a program with it:

```bash
# a local build reports what git describe says; a release reports its tag
dist/pnuts -V

# compile leaving .bin and .lst files beside the source
dist/pnuts -l my-top-level.spin2
```

### Step 3

Run the tests:

```bash
# unit tests, with the race detector
make test

# the golden corpus against the built binary, dist/pnuts
make regress
```

`make regress` builds the binary and runs every case of both corpora with it, P2 and P1, as a user would run it, and `make regress-ref` runs the P2 cases against `pnut-ts`, which takes longer. Both also run the multi-error cases, which check `--max-errors`. `make regress-inproc` calls the compiler from the test process instead of running the binary, which is faster while you work and builds nothing. It certifies nothing: only `make regress` does. To run a single case that way, set `PNUT_FUSION_REGRESS=1` and name it:

```bash
# one case of the golden corpus
PNUT_FUSION_REGRESS=1 go test ./internal/regress -run 'TestP2/OBJ/spin_test10$'
```

If you change the compiler, `make regress` is the one that matters: the golden files are the reference compilers' output and are never edited to make a test pass. When a case differs, the Go compiler is wrong until shown otherwise. `make regress-ref` runs the same harness against `pnut-ts`, so if `pnut-ts` also fails the case, the harness is at fault.

## Reference: make targets

| Target | What it does | Needs a reference compiler |
| --- | --- | --- |
| `make build` | builds `dist/pnuts` | no |
| `make test` | unit tests, race detector on | no |
| `make lint` | `golangci-lint run ./...`, the same version CI uses | no |
| `make regress` | builds `dist/pnuts` and runs the P2 golden corpus, the P1 cases, the pruned-program leg over both corpora, the dead-code-removal cases (`testdata/dcr`) and the multi-error cases of both chips (`MULTI-ERROR-tests`, [Testing](Testing.md#the-multi-error-areas)) against that binary | no |
| `make regress-inproc` | the same suites with the compiler called from the test process, for development speed; it certifies nothing | no |
| `make regress-ref` | the same harness against `pnut-ts`, which must report the level `testdata/p2/REFERENCE` names; it proves the harness. It also runs each P2 multi-error case's chain on `pnut-ts` and requires the errors it reports to equal the case's `.errlist.GOLD` | yes, `pnut-ts` |
| `make regress-diff` | the EXCEPT, EXCEPT-debug, LANG-EXCEPT and PREPROC-warning cases through both compilers, comparing stderr line for line, `(mNNN)` codes included | yes, `pnut-ts` |
| `make coverage` | one merged coverage profile over `make test` and every regression suite, into `dist/coverage/` | yes, `pnut-ts` |
| `make coverage-check` | every unexecuted block must be reviewed in `coverage/reviewed.json`. Its `exit status` line says 1 for a new block, 2 for not evaluable, 3 for an entry with no reason ([Coverage](Coverage.md)). For upkeep; it stops no release | no, but `make coverage` does |
| `make language-coverage` | which names and forms of both languages the regression cases prove, as pages in `dist/language/` ([Coverage](Coverage.md#language-coverage)); about 30 seconds | no |
| `make coverage-compare VERSION=x.y.z` | holds the latest `make coverage` and `make p1-refcover` runs to the last release before `VERSION`. Its `exit status` line says 1 when something is worse, 2 for not evaluable | no, but `make coverage` and `make p1-refcover` do |
| `make coverage-report VERSION=x.y.z` | the report of a release into `docs/coverage/x.y.z/`, from the same two runs: the summary, every name and form of each chip, and the gap report. It also writes the [progress over all releases](docs/coverage/README.md) | no, but `make coverage` and `make p1-refcover` do |
| `make p1-tools` | builds the P1 reference tools into `dist/ref/` from the sources listed in [The P1 reference tools](#the-p1-reference-tools); a second run rebuilds nothing | no, it builds them |
| `make p1-openspin`, `make p1-spinc`, `make p1-openspin-gcov` | build only OpenSpin, only `spinc`, or only OpenSpin's coverage build; each P1 target below builds the one it uses | no, each builds its tool |
| `make regress-p1-ref` | the P1 golden corpus (`testdata/p1`) against the pinned OpenSpin, which must report the level `testdata/p1/REFERENCE` names, and each P1 multi-error case's chain on OpenSpin against its `.errlist.GOLD`. `P1_PARALLEL=<n>` sets how many OpenSpin processes run at once, one by default | yes, OpenSpin |
| `make regress-p1-spinc` | the P1 corpus's default and `-u` compiles with `spinc`, set against the goldens; its list of disagreements must equal `testdata/p1/spinc-classes.txt` | yes, `spinc` |
| `make regress-dcr-ref` | `pnut-ts` and OpenSpin judge dead-code removal: each is given the pruned source of every corpus program and DCR case (Leg B), and that of each P1 `PROGRAMS` program and each DCR case with one more kept item deleted (Leg C), and the run-time exposure sites must equal `testdata/dcr/CENSUS`. `DCR_PARALLEL=<n>` sets how many reference processes run at once, one by default; `DCR_FLAGS=-update-census` and `-update-golds` write the census and the DCR golds | yes, `pnut-ts` and OpenSpin |
| `make p1-refcover` | OpenSpin's line coverage over every run of the P1 corpus, into `dist/p1-refcover/` | yes, OpenSpin's coverage build |
| `make p1-coverage-check` | every OpenSpin line the corpus does not run must be reviewed in `coverage/openspin-reviewed.json`. Its `exit status` line reads as `make coverage-check`'s, and like it for upkeep | no, it reads the `make p1-refcover` report |
| `make openspin-handoff` | the OpenSpin regression package, `dist/openspin-handoff-<version>.zip`: the P1 corpus with its goldens, expected files and [defect ledger](testdata/p1/OPENSPIN-DEFECTS.md), and a checker for six platforms that holds any OpenSpin build to them, by ledger entry. Its README, [tools/openspin-handoff/README.md](tools/openspin-handoff/README.md), says how to use it | no |
| `make release-linux VERSION=x.y.z` | builds the release's two Linux binaries from a clone of the committed tree into `dist/release-linux/`, with the tag message that holds their hashes | no |
| `make regress-release VERSION=x.y.z` | `make release-linux`, then the suites of `make regress` against each of those two binaries | no |
| `make release-gate VERSION=x.y.z` | every check that must pass on the tree before it is tagged (see [PACKAGING](PACKAGING.md)) | yes, `pnut-ts`, OpenSpin and `spinc` |
| `make ref-extract` | regenerates the committed extract of PNut's `p2com.asm` that the `pfloat` audits read; set `REF_ASM` to a new PNut's file | no, but needs the PNut source |
| `make cross` | CGO-off builds for the six release platforms into `dist/` | no |
| `make clean` | removes `dist/` | no |

The version in the binary comes from `VERSION`, which defaults to `git describe`. A release build gets it from the tag. `make build VERSION=0.1.0` shows what a release binary prints.

The prune tool is not a make target and is not in a release package. From the top of a clone, `go run ./internal/tools/dcrprune [-I dir]... [-D symbol]... [-p1 | -p2] top.spin2 outdir` writes a program with everything `-u` removes deleted, which is how we reproduce a case that a user sends ([DeadCodeRemoval](DeadCodeRemoval.md#sending-us-a-case)).

## The dev container

The folder `.devcontainer/` describes a dev container for VS Code. You don't need it, but it saves you installing the tools: it has Go, `make`, `g++`, `golangci-lint`, the Go debugger, and the reference compiler `pnut-ts` at `/usr/local/bin/pnut-ts`.

To use it you need Docker, and VS Code with the **Dev Containers** extension. The commands that build it are written for a Mac or Linux shell, so on Windows open the repository from WSL.

### Step 1: get the two files

The image is built from two zip files that we do not provide. Put both in the `.devcontainer/` folder of your clone, under the names shown. Git ignores them there. If either one is missing, the image does not build.

| File | Where to get it | Where it goes |
| --- | --- | --- |
| **pnut-ts-linux-arm64-{MMmmpp}.zip** | the [PNut-TS releases](https://github.com/ironsheep/PNut-TS/releases), the version `testdata/p2/REFERENCE` names | `.devcontainer/`, with the name it has |
| **flexprop-linux-arm64-{version}.zip** | you make it: [FlexProp](https://github.com/totalspectrum/flexprop#building-from-source) has no Linux download | `.devcontainer/` |

**PNut-TS** is the compiler that `make regress-ref` and the other targets marked `pnut-ts` compare against. It has to be the version that `testdata/p2/REFERENCE` names. If there are several zips, the image takes the newest.

**FlexProp** gives you its `flexspin` compiler, to try a program on another compiler. No `make` target uses it. Build it on Linux as its page says, with `make install INSTALL=~/flexprop`, then zip the folder that makes:

```bash
# the zip must hold the folder flexprop/, with bin/ and include/ in it;
# put the FlexProp version you built in its name
cd ~
zip -r flexprop-linux-arm64-{version}.zip flexprop/bin flexprop/include
```

The image is the Debian release `.devcontainer/Dockerfile` names, and it runs `flexspin` once while it builds. A `flexspin` you built on a newer Linux may not start there, and then the build stops.

If you don't want FlexProp, delete its section from your copy of **.devcontainer/Dockerfile**, from the line `# --- FlexProp CLI` to the line that starts `ENV PATH=`. Please leave that change out of your pull request.

### Step 2: if your computer is not ARM64

The file names above are for an ARM64 computer, such as a Mac with Apple silicon. On an x64 computer, get or make the `linux-x64` zips, and change each `linux-arm64` in **.devcontainer/Dockerfile** to `linux-x64`.

### Step 3: give git your own name

The image sets git's name and email address to the maintainer's. Set your own in your clone before you commit, or your commits will carry the wrong name:

```bash
# from the top of your clone; this stays set when the container is rebuilt
git config user.name "Your Name"
git config user.email "you@example.com"
```

### Step 4: open it

Open the folder in VS Code, and choose **Dev Containers: Reopen in Container** from the command palette. The first build takes a while, and later ones are quick.

To add folders or settings of your own, such as your SSH keys, edit **.devcontainer/docker-compose.override.yml**. It is made for you the first time, git ignores it, and **docker-compose.override.yml.example** beside it shows what can go in it.

No Propeller board is reachable from inside the container. Compile there, and load your program from your own computer.

The P1 reference tools, OpenSpin and `spinc`, are not in the image: `make p1-tools` builds them when a P1 target needs them, as the next section says.

## The P1 reference tools

The P1 targets compare against two tools that are not part of PNuts and are not in the dev container: **OpenSpin**, the compiler the P1 goldens come from, and **spinc**, the command-line compiler of Spin Tools, which only detects disagreements. `make p1-tools` builds them, and the coverage and sanitizer builds of OpenSpin, into `dist/ref/` (ignored by git). It needs `g++` and `make`, and it fetches nothing: you put each input in `ref-inputs/` first, and that folder is never committed.

| Input | Where to get it | Where it goes |
| --- | --- | --- |
| OpenSpin source, at commit `d1991aa821179209cbd21396dfd1d88f226eb99d` | `https://github.com/parallaxinc/OpenSpin` | `ref-inputs/OpenSpin-master/` |
| Spin Tools for your machine, the release that `SPIN_TOOLS_TGZ` in the `Makefile` names: `spin-tools-{version}-linux-aarch64.tar.gz` or `spin-tools-{version}-linux-x86_64.tar.gz` | `https://github.com/maccasoft/spin-tools/releases` | `ref-inputs/`, with the archive's own name |

The OpenSpin folder is checked against the checksum list `tools/p1ref/openspin-d1991aa.sha256`, and `make p1-tools` stops at the first file that is missing, extra or changed, so use exactly that commit. It copies the source to `dist/ref/openspin-src` and builds there, so your folder is never written to. A tool that is already built and newer than its inputs is left alone.

```bash
# builds OpenSpin, its coverage and sanitizer builds, and spinc into dist/ref/
make p1-tools

# judge the P1 corpus against OpenSpin
make regress-p1-ref
```

[Testing](Testing.md#the-p1-corpus) says what the corpus holds and how long each P1 target takes.

## Reminder: getting latest from repository

Assuming you don't have any uncommitted changes in your workspace, these steps make sure you have the latest contents:

1. From the top of the local repository run `git pull`
1. Run `make build test` to check that the latest code builds and its tests pass
1. You are ready to resume work with the newest repository content

## Preparing a pull request

There are conventional procedures to follow when preparing and then contributing changes to an open source project.

Please refer to the GitHub document [Contributing to a project](https://docs.github.com/en/get-started/exploring-projects-on-github/contributing-to-a-project) - an easy to follow process for creating your own local copy of this code, making changes, then filing a "pull request" (PR) to tell us you have a working change-set to be merged into the compiler. Before you file it, run `make lint test regress` and make sure all three pass.

We're excited to see what changes you would like to contribute!

\- *Stephen*

## How to Contribute

This is a project supporting our P2 Development Community. Please feel free to contribute to this project. You can contribute in the following ways:

- File **Feature Requests** or **Issues** (describing things you are seeing while using our code) at the [Project Issue Tracking Page](https://github.com/ironsheep/PNut-Fusion/issues)
- Fork this repo and then add your code to it. Finally, create a Pull Request to contribute your code back to this repository for inclusion with the projects code. See [Preparing a pull request](#preparing-a-pull-request)

---

> If you like my work and/or this has helped you in some way then feel free to help me out for a couple of :coffee:'s or :pizza: slices or support my work by contributing at Patreon!
>
> [![coffee](https://www.buymeacoffee.com/assets/img/custom_images/black_img.png)](https://www.buymeacoffee.com/ironsheep) &nbsp;&nbsp; -OR- &nbsp;&nbsp; [![Patreon](https://raw.githubusercontent.com/ironsheep/PNut-Fusion/main/docs/images/patreon.png)](https://www.patreon.com/IronSheep?fan_landing=true)[Patreon.com/IronSheep](https://www.patreon.com/IronSheep?fan_landing=true)

---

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
