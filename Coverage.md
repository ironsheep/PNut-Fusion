# PNut-Fusion - Coverage Testing

A native, cross-platform compiler for the Parallax Propeller (P1 and P2), written in Go.

![Project Maintenance][maintenance-shield]

[![License][license-shield]](LICENSE)

![GO][go-badge]

[![Release][Release-shield]](https://github.com/ironsheep/PNut-Fusion/releases)

[![GitHub issues][Issues-shield]](https://github.com/ironsheep/PNut-Fusion/issues)

This page covers how we measure which compiler lines the unit tests and the regression suite execute, how every line they miss is reviewed, and the history of those figures from release to release.

## Table of Contents

On this Page:

- [Running coverage](#running-coverage) - the commands, and the exit codes of the check
- [The review of unexecuted blocks](#the-review-of-unexecuted-blocks) - the three classes
- [Coverage history](#coverage-history) - one row per release
- [The next gap](#the-next-gap) - where the needs-test blocks are
- [OpenSpin's coverage](#openspins-coverage) - how much of the P1 reference the P1 corpus reaches, kept apart from the figure above

Additional pages:

- [README](README.md) - top level page
- [BUILD-RUN](BUILD-RUN.md) - how to build, run tests, etc.
- [Testing](Testing.md) - how outside testers compare PNut-Fusion against PNut, and the release gate
- [PACKAGING](PACKAGING.md) - where the gate sits in a release

## Running coverage

Two commands measure and check:

```bash
# one go test run over the unit tests and every regression suite (needs pnut-ts)
make coverage

# compare every unexecuted block with the committed review
make coverage-check
```

`make coverage` runs the unit tests and every regression suite in one `go test` run with `-coverpkg` over the packages the release binary links, so the profile is merged by the go command and unfiltered. It needs the reference compiler `pnut-ts`, because the diagnostic comparison drives it. The figure is the `go tool cover -func` total to one decimal place. Those packages hold both compilers: the P2 compiler under `internal/p2`, the P1 compiler under `internal/p1`, and what they share (`internal/cli`, `internal/cache`, `internal/listing`, `internal/mapfile`, `internal/docgen`, `internal/archive` and the others the binary links). The packages left out of the measure are the ones that are not shipped and exist to measure the compiler: the regression harness, the test support and the developer tools. They still run their tests.

`make coverage-check` reads the profile and the review, and exits:

| Exit code | Meaning |
| --- | --- |
| 0 | Clean. Every unexecuted block is in the review. |
| 1 | At least one unexecuted block is not in the review. |
| 2 | Not evaluable. The run was filtered with `-run`, `-skip` or `-short`, or there is no profile. |
| 3 | A reviewed entry has no real reason. |

There is no percentage threshold: the check asks whether we have looked at every block, and not how many we executed.

`make coverage-report VERSION=x.y.z` writes the HTML report to `docs/coverage/`: a history index, the `go tool cover -html` view and a gap report that groups the unexecuted blocks by compiler region. The annotated source marks each block as covered or not covered and shows no execution counts: some counts change from one run to the next, and leaving them out means two runs that cover the same code write the same report. Only the current release's detail is kept in the tree; the detail of an older release is at its tag.

## The review of unexecuted blocks

`coverage/reviewed.json` records every unexecuted block, keyed by file, enclosing function and normalized text, with a one-line reason. Each is one of three classes:

| Class | Meaning |
| --- | --- |
| `needs-test` | A test that does not exist yet could reach it. These are the gap. |
| `defensive` | A guard that no valid or invalid source can fire. |
| `host-failure` | Reached only by an operating-system or I/O failure. |

To change the review, `go run ./tools/covercheck -emit-unlisted` writes the unreviewed blocks as entries to classify, `-merge-reviewed FILE` merges the classified entries, and `-list-stale` names the entries whose block now runs, which are then removed.

## Coverage history

One row for each release, newest first. A row is written from the `make coverage` and `make coverage-check` run on the tree that is tagged, and `make release-gate` refuses to pass until the row matches that run.

| Release | Coverage | needs-test | defensive | host-failure | Names | Forms | Detail |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 0.4.0 | 95.4% (was 95.0%) | 352 (was 339) | 158 | 25 | – | – | [gap report](docs/coverage/0.4.0/gaps.html) |
| 0.3.0 | 95.0% (was 94.9%) | 339 (was 329) | 158 | 25 | – | – | [at the v0.3.0 tag](https://github.com/ironsheep/PNut-Fusion/tree/v0.3.0/docs/coverage/0.3.0) |
| 0.2.0 | 94.9% (was 92.6%) | 329 (was 330) | 106 | 24 | – | – | [at the v0.2.0 tag](https://github.com/ironsheep/PNut-Fusion/tree/v0.2.0/docs/coverage/0.2.0) |
| 0.1.0 | 92.6% (no previous release) | 330 (no previous release) | 34 | 16 | – | – | [at the v0.1.0 tag](https://github.com/ironsheep/PNut-Fusion/tree/v0.1.0/docs/coverage/0.1.0) |

`Names` and `Forms` count the elements of both chips' languages that a regression case proves. They are recorded from 0.4.1 on, so the earlier releases show a dash.

The tree keeps the detail of the current release only; an older release's detail is at its tag.

## The next gap

The needs-test blocks are not spread evenly. In 0.4.0, `internal/p2/compile` holds 243 of the 352, which is where the next tests are written. The packages with the next most are `internal/jsstr` (16), `internal/cli` (15), `internal/cli/cmdline` (14) and `internal/preproc` (12). The gap report lists each block with its reason.

## OpenSpin's coverage

The figures above are PNut-Fusion's own Go code, which since 0.2.0 includes the P1 compiler under `internal/p1`: the release binary links it, so `make coverage` measures it with the rest, and the P1 corpus is one of the suites that exercises it. The Go figure says nothing about OpenSpin. What we can also measure is how much of **OpenSpin**, the compiler the P1 goldens come from, the P1 corpus reaches, which tells us which of its behaviour the goldens pin and which they do not. This measure is kept apart: it is never a row of the history table and never part of the Go percentage.

Two commands measure and check, the same shape as the Go pair:

```bash
# run every P1 corpus run through the coverage build of OpenSpin (builds the tools first)
make p1-refcover

# compare every OpenSpin line not run with the committed review
make p1-coverage-check
```

`make p1-refcover` runs every run the corpus's manifests name, the focused cases and the programs, the runs with no golden and the raw runs included, and the eeprom compile derived from each default compile. The counters of all the runs are added into one set, `gcov` reports each object of the coverage build, and the reports are merged by source line into `dist/p1-refcover/lines.tsv`, with the totals by file in `summary.txt`. It measures the lines of OpenSpin's `PropellerCompiler/` and `SpinSource/` that hold code. On the corpus as it stands, 5,742 of 5,893 lines are executed (97.4%) across 25 files, 151 are unexecuted and 16 are partial. Measured one job at a time on 2026-12-14, the run takes 3 minutes 10 seconds. [Testing](Testing.md#the-p1-corpus) has the other P1 timings.

**The partial-line rule.** A line is *partial* when a run executed it but every object that counted it reports a block on it that never ran. A partial line is held to the review exactly as an unexecuted one is, so a branch hidden inside an executed line cannot go unlooked-at.

`coverage/openspin-reviewed.json` records every unexecuted or partial line, keyed by file, enclosing function and normalized text (the source at the pinned commit, with comments dropped and white space made single spaces; a text the function holds more than once is followed by its place among them), with a one-line reason. The classes are the Go review's:

| Class | Meaning |
| --- | --- |
| `needs-test` | A case that does not exist yet could reach it. These are the gap. |
| `defensive` | A guard that no source can fire. |
| `host-failure` | Reached only by an operating-system or I/O failure. |

The review holds 167 entries, the 151 unexecuted and the 16 partial lines: none is `needs-test`, 153 are `defensive` and 14 are `host-failure`. `make p1-coverage-check` exits as `make coverage-check` does:

| Exit code | Meaning |
| --- | --- |
| 0 | Clean. Every unexecuted or partial line is in the review. |
| 1 | At least one such line is not in the review. |
| 2 | Not evaluable. The report is of a selection of the corpus (for example one area or one case), not the whole of it. |
| 3 | A reviewed entry has no real reason. |

There is no percentage threshold here either. `make release-gate` runs both commands as one step.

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
