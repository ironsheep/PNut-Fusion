# PNut-Fusion - Coverage Testing

A native, cross-platform compiler for the Parallax Propeller (P1 and P2), written in Go.

![Project Maintenance][maintenance-shield]

[![License][license-shield]](LICENSE)

![GO][go-badge]

[![Release][Release-shield]](https://github.com/ironsheep/PNut-Fusion/releases)

[![GitHub issues][Issues-shield]](https://github.com/ironsheep/PNut-Fusion/issues)

This page covers two measures and their history from release to release: which lines of the compiler our tests execute, and which parts of the Spin and PASM languages our regression cases prove.

## Table of Contents

On this Page:

- [What stops a release](#what-stops-a-release) - a step backwards does, a gap does not
- [Running coverage](#running-coverage) - the commands, and the exit codes of the checks
- [The review of unexecuted blocks](#the-review-of-unexecuted-blocks) - the three classes
- [Language coverage](#language-coverage) - the names and forms of both languages that a regression case proves
- [The reports](#the-reports) - a one-page summary, and the detail behind it
- [Coverage history](#coverage-history) - one row per release
- [The next gap](#the-next-gap) - where the needs-test blocks are
- [OpenSpin's coverage](#openspins-coverage) - how much of the P1 reference the P1 corpus reaches, kept apart from the figure above

Additional pages:

- [README](README.md) - top level page
- [BUILD-RUN](BUILD-RUN.md) - how to build, run tests, etc.
- [Testing](Testing.md) - how outside testers compare PNut-Fusion against PNut, and the release gate
- [PACKAGING](PACKAGING.md) - where the gate sits in a release

## What stops a release

**A gap never stops a release.** Each release records the coverage it reached, and the gaps that are left are where the next tests come from.

**A step backwards does.** Coverage never gets worse from one release to the next. `make coverage-compare`, a step of `make release-gate`, holds the new figures to the last release's and fails when one is lower, or when a name or form that was covered then is not covered now. It names each one.

## Running coverage

Two commands measure the compiler's code and check what was missed:

```bash
# one go test run over the unit tests and every regression suite (needs pnut-ts)
make coverage

# compare every unexecuted block with the committed review
make coverage-check
```

`make coverage` runs the unit tests and every regression suite in one `go test` run with `-coverpkg` over the packages the release binary links, so the profile is merged by the go command and unfiltered. It needs the reference compiler `pnut-ts`, because the diagnostic comparison drives it. The figure is the `go tool cover -func` total to one decimal place. Those packages hold both compilers: the P2 compiler under `internal/p2`, the P1 compiler under `internal/p1`, and what they share (`internal/cli`, `internal/cache`, `internal/listing`, `internal/mapfile`, `internal/docgen`, `internal/archive` and the others the binary links). The packages left out of the measure are the ones that are not shipped and exist to measure the compiler: the regression harness, the test support and the developer tools. They still run their tests.

`make coverage-check` reads the profile and the review with `tools/covercheck`, which reports one of these on the `exit status N` line. `make` itself exits 2 for every failure:

| Exit status | Meaning |
| --- | --- |
| 0 | Clean. Every unexecuted block is in the review. |
| 1 | At least one unexecuted block is not in the review. |
| 2 | Not evaluable. The run was filtered with `-run`, `-skip` or `-short`, or there is no profile. |
| 3 | A reviewed entry has no real reason. |

There is no percentage threshold: the check asks whether we have looked at every block, and not how many we executed. It is for upkeep, keeping the reasons current, and it is not a step of the release gate.

Two more commands hold a release to the one before it. `make coverage-compare` reads the figures of both, so run `make coverage` and `make p1-refcover` first:

```bash
# how much of OpenSpin the P1 corpus reaches
make p1-refcover

# hold this run to the last release before 0.4.1
make coverage-compare VERSION=0.4.1
```

It compares the share of our code, of OpenSpin, and of each chip's names and forms, and reports in the same way:

| Exit status | Meaning |
| --- | --- |
| 0 | Nothing is worse. |
| 1 | A figure is lower, or a name or form that was covered is not. Each is named. |
| 2 | Not evaluable. No version was given, a run is missing or was filtered, or the last release's tag is not in the clone. |

A figure the last release did not record is printed and not compared. Release 0.4.0 recorded only the share of our code.

## The review of unexecuted blocks

`coverage/reviewed.json` records every unexecuted block, keyed by file, enclosing function and normalized text, with a one-line reason. Each is one of three classes:

| Class | Meaning |
| --- | --- |
| `needs-test` | A test that does not exist yet could reach it. These are the gap. |
| `defensive` | A guard that no valid or invalid source can fire. |
| `host-failure` | Reached only by an operating-system or I/O failure. |

To change the review, `go run ./tools/covercheck -emit-unlisted` writes the unreviewed blocks as entries to classify, `-merge-reviewed FILE` merges the classified entries, and `-list-stale` names the entries whose block now runs, which are then removed.

## Language coverage

Code coverage says which lines of the compiler ran. It does not say which instructions, operators, methods or constants a regression case compiles, or whether what they compile to is right. Language coverage does.

**Name.** A word or symbol of the language: `ADD`, `IF_C`, `WAITMS`, `P_OE`, `<<`, `REPEAT`.

**Form.** One way to write a name that gives different code. `ADD` with a register source, with `#` and with `##` are three forms, and so are `REPEAT` with a constant count and `REPEAT` with a run-time one.

**Covered.** A name or form is covered when a regression case that uses it compiles to output equal to an expected file. Those files come from the reference compilers, `pnut-ts` for P2 and OpenSpin for P1, or are the [reviewed corrections](Testing.md#expected-files) of OpenSpin's. These do not count: a name in a source that does not compile, in a comment, in a string or in text that an `#ifdef` leaves out, and a constant that is declared and never used.

The list of names and forms is computed from the compiler's own tables, so a name added to the compiler is on the list, uncovered, until a case uses it. It also holds the texts of the compilers' errors and, for P2, the language versions. An error text is covered when a case expects that error and the compiler reports it. Errors of the preprocessor and of the command line's files are not in the list.

```bash
# which names and forms the regression cases prove (about 30 seconds)
make language-coverage
```

It compiles the regression cases in the test process, needs no reference compiler, and writes its pages to `dist/language/`. `summary.html` ends with the largest holes, when there are any. When you add a regression case, this shows what the case covers.

**What it cannot say:**

- *Nothing about combinations.* A covered operator and a covered variable form may never have been used together.
- *Nothing about running the program.* The output equals the reference compiler's. The figures do not say that it does the right thing on the chip.
- *A use can have no effect on the output.* An `ORGX` with no label after it is a use, and the case would pass if the compiler read it as `ORG`. The same goes for a `FIT` where the code fits and an `ALIGNL` where the address is already aligned. The report counts these uses, and such a case would not notice them going wrong.
- *What no reference compiler can judge is in no figure.* The report lists these apart, each with its reason, from `coverage/language-notes.json`.

## The reports

`make coverage-report VERSION=x.y.z` writes the HTML pages to `docs/coverage/`, from the latest `make coverage` and `make p1-refcover` runs:

| Page | What it shows |
| --- | --- |
| `index.html` | the history, one line for each release, OpenSpin's lines included |
| `<version>/summary.html` | one page: the names and forms of each chip by kind, the largest holes, the code of the P1 compiler, of the P2 compiler and of what they share, and what changed since the last release |
| `<version>/language-p1.html`, `language-p2.html` | every name and form, the uncovered first, with the number of cases that prove it and one of them. An uncovered condition says when a covered one gives the same code, as `IF_LT` and `IF_C` do |
| `<version>/coverage.html` | the compiler's source, each block marked as covered or not covered |
| `<version>/gaps.html` | the unexecuted blocks by compiler region, each with its reason |

The summary counts every statement, and the `go tool cover -func` total counts only those inside a declared function, so the two percentages can differ by 0.1. `Coverage`, in the history and in the table below, is the Go tool's.

The annotated source shows no execution counts: some change from one run to the next, and leaving them out means two runs that cover the same code write the same report.

## Coverage history

One row for each release, newest first. A row is written from the runs on the tree that is tagged, and `make release-gate` refuses to pass until the row's coverage, needs-test, names and forms match them.

| Release | Coverage | needs-test | defensive | host-failure | Names | Forms | Detail |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 0.4.1 | 95.8% (was 95.4%) | 336 (was 352) | 168 | 25 | 1129 of 1341 | 2635 of 3410 | [summary](docs/coverage/0.4.1/summary.html), [gap report](docs/coverage/0.4.1/gaps.html) |
| 0.4.0 | 95.4% (was 95.0%) | 352 (was 339) | 158 | 25 | – | – | [at the v0.4.0 tag](https://github.com/ironsheep/PNut-Fusion/tree/v0.4.0/docs/coverage/0.4.0) |
| 0.3.0 | 95.0% (was 94.9%) | 339 (was 329) | 158 | 25 | – | – | [at the v0.3.0 tag](https://github.com/ironsheep/PNut-Fusion/tree/v0.3.0/docs/coverage/0.3.0) |
| 0.2.0 | 94.9% (was 92.6%) | 329 (was 330) | 106 | 24 | – | – | [at the v0.2.0 tag](https://github.com/ironsheep/PNut-Fusion/tree/v0.2.0/docs/coverage/0.2.0) |
| 0.1.0 | 92.6% (no previous release) | 330 (no previous release) | 34 | 16 | – | – | [at the v0.1.0 tag](https://github.com/ironsheep/PNut-Fusion/tree/v0.1.0/docs/coverage/0.1.0) |

`Names` and `Forms` count the elements of both chips' languages that a regression case proves. They are recorded from 0.4.1 on, so the earlier releases show a dash.

The tree keeps the detail of the current release only; an older release's detail is at its tag.

## The next gap

In the languages there is none: since 0.4.2 a regression case proves every name and form of both chips. What no reference compiler can judge is still listed apart ([above](#language-coverage)), and a name or form we add later starts out uncovered.

In the compiler's code the needs-test blocks are not spread evenly. In 0.4.2, `internal/p2/compile` holds 227 of the 335. The packages with the next most are `internal/jsstr` (16), `internal/cli` (15), `internal/cli/cmdline` (14) and `internal/preproc` (12). The gap report lists each block with its reason.

## OpenSpin's coverage

The figures above are PNut-Fusion's own Go code, which since 0.2.0 includes the P1 compiler under `internal/p1`: the release binary links it, so `make coverage` measures it with the rest, and the P1 corpus is one of the suites that exercises it. The Go figure says nothing about OpenSpin. What we can also measure is how much of **OpenSpin**, the compiler the P1 goldens come from, the P1 corpus reaches, which tells us which of its behaviour the goldens pin and which they do not. This measure is kept apart: it is never a row of the history table and never part of the Go percentage.

Two commands measure and check, the same shape as the Go pair:

```bash
# run every P1 corpus run through the coverage build of OpenSpin (builds the tools first)
make p1-refcover

# compare every OpenSpin line not run with the committed review
make p1-coverage-check
```

`make p1-refcover` runs every run the corpus's manifests name, the focused cases and the programs, the runs with no golden and the raw runs included, and the eeprom compile derived from each default compile. The counters of all the runs are added into one set, `gcov` reports each object of the coverage build, and the reports are merged by source line into `dist/p1-refcover/lines.tsv`, with the totals by file in `summary.txt`. It measures the lines of OpenSpin's `PropellerCompiler/` and `SpinSource/` that hold code. On the corpus as it stands, 5,742 of 5,893 lines are executed (97.4%) across 25 files, 151 are unexecuted and 16 are partial. Measured one job at a time on 2026-12-19, the run takes 3 minutes 9 seconds. [Testing](Testing.md#the-p1-corpus) has the other P1 timings.

**The partial-line rule.** A line is *partial* when a run executed it but every object that counted it reports a block on it that never ran. A partial line is held to the review exactly as an unexecuted one is, so a branch hidden inside an executed line cannot go unlooked-at.

`coverage/openspin-reviewed.json` records every unexecuted or partial line, keyed by file, enclosing function and normalized text (the source at the pinned commit, with comments dropped and white space made single spaces; a text the function holds more than once is followed by its place among them), with a one-line reason. The classes are the Go review's:

| Class | Meaning |
| --- | --- |
| `needs-test` | A case that does not exist yet could reach it. These are the gap. |
| `defensive` | A guard that no source can fire. |
| `host-failure` | Reached only by an operating-system or I/O failure. |

The review holds 167 entries, the 151 unexecuted and the 16 partial lines: none is `needs-test`, 153 are `defensive` and 14 are `host-failure`. `make p1-coverage-check` reports as `make coverage-check` does:

| Exit status | Meaning |
| --- | --- |
| 0 | Clean. Every unexecuted or partial line is in the review. |
| 1 | At least one such line is not in the review. |
| 2 | Not evaluable. The report is of a selection of the corpus (for example one area or one case), not the whole of it. |
| 3 | A reviewed entry has no real reason. |

There is no percentage threshold here either. `make release-gate` runs `make p1-refcover`, and `make coverage-compare` holds its figure to the last release's. `make p1-coverage-check`, like `make coverage-check`, is for upkeep and stops no release.

## How to Contribute

This is a project supporting our P2 Development Community. Please feel free to contribute to this project. You can contribute in the following ways:

- File **Feature Requests** or **Issues** (describing things you are seeing while using our code) at the [Project Issue Tracking Page](https://github.com/ironsheep/PNut-Fusion/issues)
- Fork this repo and then add your code to it. Finally, create a Pull Request to contribute your code back to this repository for inclusion with the projects code. See [Preparing a pull request](BUILD-RUN.md#preparing-a-pull-request)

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

[go-badge]: https://img.shields.io/badge/Go-v1.27-blue
