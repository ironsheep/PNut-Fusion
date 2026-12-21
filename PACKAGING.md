# PNut-Fusion (PNuts) - Packaging

A native, cross-platform compiler for the Parallax Propeller (P1 and P2), written in Go.

![Project Maintenance][maintenance-shield]

[![License][license-shield]](LICENSE)

![GO][go-badge]

[![Release][Release-shield]](https://github.com/ironsheep/PNut-Fusion/releases)

[![GitHub issues][Issues-shield]](https://github.com/ironsheep/PNut-Fusion/issues)

On this page you'll learn how a PNut-Fusion (PNuts) release is built, what each package holds, which packages are signed, and what has to be true before a tag is pushed. It describes `.github/workflows/release.yml` as it is.

## Table of Contents

On this Page:

- [Distribution shape](#distribution-shape) - the six packages, and which are signed
- [What release.yml does](#what-releaseyml-does) - the jobs, step by step
- [Before you tag](#before-you-tag) - the document audit and the local gate that come first
- [Version numbering](#version-numbering) - the tag, the CHANGELOG heading and the binary agree

Additional pages:

- [README](README.md) - what PNuts is and how to install it
- [BUILD-RUN](BUILD-RUN.md) - how to build, run tests, etc.
- [Testing](Testing.md) - the release gate in detail
- [ChangeLog](CHANGELOG.md) - history of releases

## Distribution shape

A release is six archives, one for each platform and architecture:

| Archive | Contents | Signed |
| --- | --- | --- |
| `pnut-fusion-win-x64-{MMmmpp}.zip`, `pnut-fusion-win-arm64-{MMmmpp}.zip` | `pnut_fusion/` folder with `pnuts.exe`, its copy `pnut-fusion.exe`, and the documents | no |
| `pnut-fusion-linux-x64-{MMmmpp}.zip`, `pnut-fusion-linux-arm64-{MMmmpp}.zip` | `pnut_fusion/` folder with `pnuts`, the link `pnut-fusion` to it, and the documents | no |
| `pnut-fusion-macos-x64-{MMmmpp}.zip`, `pnut-fusion-macos-arm64-{MMmmpp}.zip` | a DMG holding the `pnut_fusion/` folder, with `pnuts` and the link `pnut-fusion` to it | **yes**: signed and notarized |

`{MMmmpp}` is the packed version: 0.1.0 is 000100. The macOS binary and DMG are signed with a Developer ID certificate and the DMG is notarized and stapled, so Gatekeeper accepts it. **The Windows and Linux archives are unsigned.** Each folder holds the executable and README.md, CHANGELOG.md, AUTHORS, CommandLine.md, P1.md, DeadCodeRemoval.md, Reports.md, Preprocessor.md, Porting.md, KnownIssues.md, OpenSpinIssues.md, THIRD-PARTY-NOTICES.md, copyright and LICENSE.txt. The workflow copies THIRD-PARTY-NOTICES.md into every package, the DMGs included, and fails if a package lacks it: it carries the licence notice of the work the `--doc` document is derived from. A `checksums.txt` of SHA-256 sums goes beside the archives in the release.

The executables are pure Go (CGO off), so all six cross-compile from one Linux runner. There is no runtime to bundle.

The program is **pnuts**, and every package also holds **pnut-fusion**, a second name for it. The program calls itself by the name it was started as, so the second name is the same file and not another build: a copy on Windows, where links are not reliable, and a relative link in the same folder on Linux and macOS. The release hashes cover pnuts alone. The macOS link is made after the binary is signed, since an artifact does not carry one, and the DMG is signed and notarized with it inside.

## What release.yml does

The workflow runs on a push of a tag matching `v*`. A manual run from the Actions page does the same work, and its `dry_run` option stops it before it creates a release. Its `break_smoke` option makes the smoke tests expect a version no binary reports, to show that a failure stops the release.

### Job 1: build (ubuntu-latest)

1. Takes the version from the tag. A `-test`, `-rc`, `-beta`, `-alpha` or `-dev` suffix marks a pre-release; the base version, which must be `MAJOR.MINOR.PATCH`, gives the packed version in the file names. A run that is not from a tag builds as `0.0.0-dev`.
1. Runs `go test -race ./...`.
1. On a tag, runs `tools/coverage-row.sh` for the version, which fails unless the [coverage report](docs/coverage/README.md) has the version's figures and its folder, and `tools/changelog-section.sh`, which fails unless [CHANGELOG.md](CHANGELOG.md) has a section for the version.
1. Fails if the checkout has any change, since the binaries would be stamped as built from a modified tree.
1. Builds the six executables with `-ldflags="-s -w -X main.version=<tag version>"`.
1. Runs the linux-x64 executable with `-V` and fails unless its output contains `v<tag version>`.
1. On a tag, runs `tools/release-hashes.sh check`, which fails unless the sha256 of each of the two Linux executables (`linux-x64/pnuts` and `linux-arm64/pnuts` of the build folder) equals the one in the message of the annotated tag. Those are the hashes the release gate recorded for the binaries it regressed, so a binary that was not regressed cannot be published. A run that is not from a tag only lists what it built.
1. Copies the executable and the required documents into each package folder, and makes the second name of the executable: a copy on Windows, a link on Linux. A missing document fails the job, so a release never publishes without its documentation.
1. Zips the Windows and Linux folders (keeping the Linux link as a link), fails unless each holds `LICENSE.txt`, `THIRD-PARTY-NOTICES.md`, the executable and its second name, and uploads them. It uploads the two macOS folders for the next job.

### Job 2: macos-sign (macos-latest)

1. Downloads the two macOS folders and restores their executable bits.
1. Imports the signing certificate from the repository's secrets. **With no certificate configured, the DMGs are built unsigned** and the signing and notarizing steps are skipped.
1. Signs each executable with the hardened runtime, builds a DMG for each (the folder, an Applications link and a background), signs it, submits it to Apple's notary service, checks the verdict itself (a rejected submission can still exit 0), and staples the ticket.
1. Links `pnut-fusion` to the signed `pnuts` in each folder before the DMGs are built, and checks in the DMG that it is still a link.
1. Zips each DMG.
1. Opens each zip, mounts the DMG in it, checks that the notices and the link are there, and runs `tools/release-smoke.sh` on the binary, which checks that each of the two names reports its own name and the version, and that the binary compiles a P2 program, a P1 program, an `#include` spelt in another letter case, an error and a cached build to their golden results.
1. Uploads the zips.

### Job: smoke-windows

It runs `tools/release-smoke.sh` on the Windows x64 binary as the package ships it, after the same check for the notices. The Windows arm64 binary is the same Go code and is not run. The release job waits for it.

### Job 3: release (ubuntu-latest, after the jobs above)

It is skipped for a dry run and for a run that is not from a tag. It downloads all six archives, writes `checksums.txt`, and marks the release a pre-release when the tag carries a suffix. The release body is the CHANGELOG.md section for the base version, which `tools/changelog-section.sh` prints and fails without, headed by the section's theme line. Then it creates the GitHub release with the archives attached.

## Before you tag

First read the documents against the code: what changed since the last tag, every user page, and every example the pages show ([Testing](Testing.md#before-a-release-is-tagged) describes the audit). No script does this for you. Commit the fixes before you go on.

The workflow checks a few things, and it cannot check what only the reference compiler can. That is what `make release-gate` is for. Run it locally on the tree to be tagged:

```bash
# runs every check, stops at the first failure, never tags or pushes
make release-gate VERSION=0.2.0
```

It runs lint, the unit tests, the golden corpora of both chips against the two Linux binaries it builds from the committed tree for the release (their hashes go in the tag message, as the workflow's check above reads), the corpus against `pnut-ts`, the P1 corpus against OpenSpin and against `spinc`, the dead-code-removal legs and census against both references, the coverage run, OpenSpin's coverage, the comparison of every coverage figure with the last release's (a figure that got worse fails the gate, a gap does not), the report, the check that it holds the version, and the CHANGELOG.md section; [Testing](Testing.md#before-a-release-is-tagged) lists the thirteen steps. The P1 steps need OpenSpin and `spinc`, which `make p1-tools` builds from sources you fetch first; [BUILD-RUN](BUILD-RUN.md#the-p1-reference-tools) says where to get each. A release is a tag on a tree where it passed, and the tag is annotated with the message the gate prints. The gate refuses a tree with changes, since a binary built from anything but a commit has no hash the workflow could check. Any edit after a run means running it again.

## Version numbering

One number, four places: the git tag `v<version>`, the `## [v<version>] (<date>)` heading of CHANGELOG.md, the version's folder in `docs/coverage/`, and what `pnuts -V` prints. The release gate and the workflow each check the parts they can reach, so a tag that disagrees with the changelog, or a binary that does not report its tag, fails before anything is published. A local build reports the output of `git describe` instead, and is never compared with the changelog.

## How to Contribute

This is a project supporting our P2 Development Community. Please feel free to contribute to this project. You can contribute in the following ways:

- File **Feature Requests** or **Issues** (describing things you are seeing while using our code) at the [Project Issue Tracking Page](https://github.com/ironsheep/PNut-Fusion/issues)
- Fork this repo and then add your code to it. Finally, create a Pull Request to contribute your code back to this repository for inclusion with the projects code. See [BUILD-RUN](BUILD-RUN.md#preparing-a-pull-request)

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
