# PNut-Fusion (PNuts) - Testing a Release

*Thank you for considering helping us do further testing of our new PNut-Fusion (PNuts) compiler!*

A native, cross-platform compiler for the Parallax Propeller 1 and Propeller 2, written in Go.

![Project Maintenance][maintenance-shield]

[![License][license-shield]](LICENSE)

![GO][go-badge]

[![Release][Release-shield]](https://github.com/ironsheep/PNut-Fusion/releases)

[![GitHub issues][Issues-shield]](https://github.com/ironsheep/PNut-Fusion/issues)

Testing consists of locating projects that compile with PNut on Windows, or with PNut-TS on any system, and then compiling the same code with PNuts. We then compare the two sets of output. PNut and PNut-TS are kept in step, so either one will do. This page covers that outside testing first, then the P1 regression corpus and its harness, then the check the maintainers run before a release is tagged.

## Table of Contents

On this Page:

- [How testing works](#how-testing-works) - the overview, and what the .GOLD suffix means
- [Testing Steps](#testing-steps) - the recap, one numbered list
- [Verifying that files are the same](#verifying-that-files-are-the-same) - how to compare .bin, .obj and .lst files, and the lines that may differ
- [If you use the object cache](#if-you-use-the-object-cache) - one more check for `--cache` builds
- [Send us your project](#send-us-your-project) - what to send us when you find a difference, and how we reproduce a `-u` case
- [How the golden suites run](#how-the-golden-suites-run) - what `make regress` certifies, how our binary is told from a reference, and the suites that stay in process
- [The multi-error areas](#the-multi-error-areas) - the cases that check `--max-errors`, the chain that makes their goldens, and what each target does with them
- [The P1 corpus](#the-p1-corpus) - what it holds, where its goldens come from, the expected files of corrected runs, and the four targets that run it
- [The --doc expected files](#the---doc-expected-files) - the documents the `--doc` tests compare with
- [Before a release is tagged](#before-a-release-is-tagged) - `make release-gate`
- [Thank You!](#thank-you)

Additional pages:

- [README](README.md) - what PNuts is and how to install it
- [CommandLine](CommandLine.md) - every option, and where we differ from pnut-ts
- [BUILD-RUN](BUILD-RUN.md) - how to build, run tests, etc.
- [Coverage](Coverage.md) - what the regression suite exercises
- [ERRATA](ERRATA.md) - errors carried from PNut v55 and PNut-TS, which show up as differences from what the chip does, not from PNut or PNut-TS

## How testing works

With each compile you generate `.obj`, `.bin` and `.lst` files. You rename the files PNut or PNut-TS generated to `.obj.GOLD`, `.bin.GOLD` and `.lst.GOLD`. (*The .GOLD suffix marks these as the expected output that PNuts must also generate to be working correctly.*)

Next you compile the same code with PNuts, then compare each file type to its `.GOLD` counterpart. We expect them to match. The compiler's own regression corpus is built the same way, from the golden files in `testdata/p2`.

## Testing Steps

1. Locate project source to be tested.
2. Compile the project source on Windows with the headless PNut shell, **PNut_shell.bat**, which lives in your PNut install folder (v55 is the version PNuts matches):<br>non-debug: `PNut_shell.bat -c {filename}.spin2`<br>-OR-<br>with-debug: `PNut_shell.bat -cd {filename}.spin2`<br>Or compile it with PNut-TS, on any system:<br>non-debug: `pnut-ts -l -O {filename}.spin2`<br>-OR-<br>with-debug: `pnut-ts -l -O -d {filename}.spin2`
3. Either one writes the `.obj`, `.bin` and `.lst` files next to the source.
4. Rename these output files to their `.GOLD` counterparts (`.lst` to `.lst.GOLD`, and so on).
5. Compile the same source with PNuts:<br>non-debug: `pnuts -l -O {filename}.spin2`<br>-OR-<br>with-debug: `pnuts -l -O -d {filename}.spin2`
6. Compare each of the file pairs (`.lst` with `.lst.GOLD`, `.obj` with `.obj.GOLD`, and `.bin` with `.bin.GOLD`).
7. If any files differ, decide whether the difference is an allowed one (below) or a code-generation issue.
8. If you think you've found a code-generation issue then send it to us. See [Send us your project](#send-us-your-project).

## Verifying that files are the same

### Binary files: .bin vs. .bin.GOLD, and .obj vs. .obj.GOLD

Generate a checksum for each file with `md5sum` on Linux, `shasum -a 256` on macOS or `Get-FileHash` in PowerShell on Windows, and compare the sums. There are no allowed differences in the binary files: a binary that differs is a finding. When the files differ, use a hex diff tool to see where.

### Text files: .lst vs. .lst.GOLD

We expect the `.lst` and `.lst.GOLD` files to compare exactly except for the lines below. Our own regression tests trim each line and drop blank lines before comparing, so line-end differences (Windows CRLF against Linux LF) and indentation are not findings. Use your diff tool's ignore-whitespace and ignore-blank-lines options.

**Allowed differences.** Ignore any difference in a line that starts with one of these, and ignore the line missing from one listing:

- `Redundant OBJ bytes removed`
- `Early deduplication bytes saved`
- `Distiller optimization bytes saved`
- `Total redundant OBJ bytes removed`
- `DEBUG records:` and `DEBUG data:`

**NOTE:** *Two errors in PNut v55 are reproduced on purpose, as PNut-TS reproduces them, so PNuts matches both where both are wrong. See [ERRATA](ERRATA.md) before you report a difference in far `CALLD` code or in the folded value of `EXP2`, `EXP10` or `EXP` of a tiny constant.*

## If you use the object cache

The object cache (`-C` / `--cache`) skips recompiling child objects whose inputs have not changed. It is also the one part of a compiler that can hand you a **wrong binary while reporting success**. So if you build with `--cache`, add one more step:

```bash
# compile twice, once with the cache and once without, and compare the results
pnuts --cache-verify -d -m my-top-level.spin2
```

`--cache-verify` compiles your project twice. The uncached build runs first, as a compile of its own that never opens the cache, and its output is kept in memory for the comparison. If the two results differ the build fails and names the artifact that disagreed. A plain `--cache` build has no such check, so this is a cheap thing to run in CI on a project layout our tests do not cover. A mismatch is worth reporting, always: include the command line, the output, and the sources if you can.

After upgrading the compiler, expect the first cached build to be slow: every entry is keyed by the compiler's version, so everything recompiles. The old entries stay in the folder until `--cache-clear`.

## Send us your project

You've compiled your project and found differences that are more than the allowed ones. We would like your project (a .zip of all files needed to compile it) and a narrative describing what you found to be different. Screen captures are good too. Send it to **stephen "at" ironsheep.biz**, or file an issue at the [Project Issue Tracking Page](https://github.com/ironsheep/PNut-Fusion/issues).

We perform the same steps you did and inspect everything ourselves. If you found a compiler issue, we make a smaller version of your code that causes the same failure, add it to the regression corpus, fix the problem, and record the fix and the release that carries it.

**A program that breaks under `-u`.** Send the project as above, with the command line you used. We write the program as source with everything `-u` removed deleted, using the prune tool, `internal/tools/dcrprune`, and compile that source without `-u`: it makes the bytes your `-u` build made, so it is the program the removal thought you meant, and a reference compiler (`pnut-ts` for P2, OpenSpin for P1) can judge it. The tool is a development tool and is not in the release packages. To run it yourself, clone the repository and run `go run ./internal/tools/dcrprune [-I dir]... [-D symbol]... [-p1 | -p2] top.spin2 outdir` from its top. [DeadCodeRemoval](DeadCodeRemoval.md#sending-us-a-case) says what to include.

## How the golden suites run

`make regress` is the run that certifies a build. It builds `dist/pnuts` with the release flags, then runs the P2 suites (964 cases), the three include cases, the P1 suite, the pruned-program leg and the DCR cases against that binary as it stands, as a user would run it.
It runs the multi-error cases of both chips the same way ([below](#the-multi-error-areas)).

The P2 cases come from two places, and `pnut-ts` made the goldens of both. 893 are the regression corpus of PNut-TS 1.55.13. The other 71 are ours, written for the names and forms of the language that corpus does not show: the 57 programs of [LANG-tests](testdata/p2/LANG-tests/README.md) compile, and the 14 of [LANG-EXCEPT-tests](testdata/p2/LANG-EXCEPT-tests/README.md) must be refused. Each folder's README says how to add a case.

`make regress-inproc` runs the same suites with the compiler called from the test process instead of the binary, which is faster and builds nothing, so it certifies nothing. `REGRESS_RUN` narrows either one, as `go test -run` does. The release gate does not use either: its third step builds the release's two Linux binaries from the committed tree and runs these suites against each (`make regress-release`).

The harness tells our binary from a reference compiler by asking it for `-V`, never by how it is run:

- **A binary that reports `pnuts` or `pnut-fusion` is ours.** It must report the version the build stamped into it. `make` hands that version to the harness (`PNUT_FUSION_STAMPED_VERSION`) in the same invocation that built the binary: a local build is held to the version `git describe` gave it, and `make release-gate VERSION=x.y.z` to `x.y.z`. The list of declared differences applies to our binary, whether the suites call it or the test process does.
- **Any other binary is a reference.** It must report the level the corpus `REFERENCE` names, and no declared difference applies to it. `make regress-ref` runs the P2 suites against `pnut-ts` this way, and `make regress-p1-ref` runs the P1 corpus against OpenSpin. Each also runs its chip's multi-error cases, which the reference answers in a chain ([below](#the-multi-error-areas)).

A binary that fails its check stops the run before any case, and the message names the binary and both strings.

The P1 runs that reach our binary are chosen by two committed lists in `internal/regress/p1enabled.go`: the areas, and the run classes (plain compile, report modes, and error runs). A run goes to our binary only when its area and its class are both listed, and it goes with `--openspin` first, since the manifests are written in OpenSpin's letters. A reference is sent every run and never gets `--openspin`: OpenSpin is run on its own command line, and so is our binary behind `--openspin`, so one set of goldens judges both, with one exception: the `-u` runs. Their goldens are OpenSpin's unused method elimination, and our `-u` is the dead-code removal both chips share, not that algorithm. They form a class of their own, **reference-only**, whatever else they ask for (an error golden included): only a reference is sent them, `make regress-p1-ref` still judges OpenSpin on them, and `make regress` reports the class as what it is, with its count and its reason, not as held back. No list can send it to our binary, and a test holds every run with `-u` in it and no run without. Every P1 area and every other class is listed, so `make regress` sends every P1 run that has a golden and is not reference-only to the binary. A class taken off the list is reported with the number of runs it held back.

### The legs of a run

Besides comparing each run with its goldens, a run of our binary has legs, extra checks made on the same runs. Each prints a summary line when its suite is done. The P2 suite has a line-table leg, an object-tree leg and an archive leg. The P1 suite has those three too, a unified-command-line leg that sends every run again on the `pnuts` command line, and the object cache leg. A pruned-program leg, described below, runs over both corpora. None runs against a reference compiler: they check what only our binary does. The goldens of the P1 corpus's `-u` runs are OpenSpin's, so none of those runs reaches these legs; each of the five P1 legs has a `-u` class of its own instead, made of the P1 cases of the DCR corpus (below) built with `-u`, and its summary line counts them. A leg whose `-u` class holds no build fails the run.

- **The line-table leg** holds the table of which source line put which bytes in the image to the image itself. A compile's table must reproduce the program's code exactly when its records are read back from the downloaded image at their hub addresses, each record must name a line of the compile's files, and the bytes that no line owns must be where the code's own tables put them. The annotated listing (`--list-verbose`) is held to the same rule from its text alone: its rows are read back from the listing, and they must account for the code, row by row, and show each source line with its text. Both checks are themselves tested by leaving one record or row out, and moving one a byte, which each must catch. On P1 the `-u` class holds the table and the listing of each P1 DCR case's `-u` build to its image the same way.
- **The object-tree leg** holds the tree `-t` prints to the map. It compiles each case again with `-m` and `--tree`, and the `OBJECT TREE` section of the map must equal the tree on standard output, byte for byte. On P1 each file name of OpenSpin's `-t` golden must also be a file of a row of that tree. The `-u` class builds each P1 DCR case with `-u -m --tree` and holds its tree to its map the same way.
- **The same-information check** (P1) holds the unified listing to OpenSpin's. The unified `-l` listing is not OpenSpin's text. What it must hold is what OpenSpin's `-v` goldens hold: every symbol with its type, value and name, the clock mode and frequency, the bytes distilling removed, the size of the object and each byte of its dump. Our listing writes `START,01` and `LOOP'0001` where OpenSpin prints the name and then unreadable bytes, so the check turns each number back into those bytes before it compares, and a name in any other form fails. OpenSpin's `-u` report has no counterpart to hold: our `-u` report is our own.
- **The archive leg** unpacks the zip `--archive` writes into an empty folder and compiles it there. The two programs must be equal. The README must be the first entry, no entry may appear twice, each line must end with CRLF, and each file name in its tree must be an entry. Each chip rebuilds at least five real programs of the corpus, including one with a `FILE` data file, one with an include folder and one with a file two objects share. The P1 `-u` class rebuilds each P1 DCR case from the archive of its `-u` build, which must make the `-u` image of the original.
- **The unified leg** (P1) sends each run again on the unified command line. A run is compared by what both command lines must agree on: the image, the `.eeprom` under `-F`, the `.dat` under `--dat-only`, and for a failing run the exit code and the error. The `pnuts` command line reports a P1 error at the mistake and in corrected English ([P1](P1.md#error-messages)), so the leg expects the golden's error with two tables applied: `internal/regress/p1own.go` lists each corrected text, and each error OpenSpin reports away from the mistake with the line and the item it belongs to. They are written by hand from the sources of the cases, and a test holds every entry to its case. A run whose preprocessor reports an error, which OpenSpin goes on past to an image, must be refused: exit 1, no image, and those errors and no other. A run with no unified form, and a `-u` run, is skipped by name, with its reason. The leg's `-u` class builds each P1 DCR case with `-u` on the `--openspin` command line and on the unified one, and the two images must be equal and the case's own (its image gold, or its expected file).

**The pruned-program leg** holds dead-code removal to the source a person would write. For every program of either corpus that makes an image (524 for P2, 171 for P1), our binary compiles the original with `-u`, and `internal/tools/dcrprune/prunetree` writes the pruned tree: the program with every removal deleted, with the constants and structures a removed object supplied written into the object that used them. Our binary then compiles the pruned tree without `-u`, and the two images must be equal, byte for byte. The removals the `-u` compile itemises under `-v` must be the ones the tree deleted. Three invariants hold for every program: a program nothing is removed from makes the default image; the `-u` image is never larger than the default one; and a program that compiles by default compiles with `-u` and gives no diagnostic the default compile lacks. A program whose pruned tree cannot be written is reported by name with the construct, counted in the summary, and fails the leg unless a committed list pins it. Three such lists live in `internal/regress/prune_leg_test.go`, each entry with its reason: trees that cannot be written (empty), programs whose `-u` image is larger than the default one (empty: removal keeps a variable whose removal would move a later long off its alignment, so no image grows), and programs the unified command line refuses by default (six of P1, each for a preprocessor error). A program on a list that no longer behaves as listed fails too. The summary line per chip gives the programs checked, how many removed something, how many removed nothing and equal the default image, the trees that could not be written, how many programs keep a variable for the alignment of a later one, and the time; a second line counts the exposure sites the analysis found, by class (inside, constant crossing, run-time). Each rule is shown able to fail by a test on a program of a few lines, with a tool or compiler made to err (`go -C internal/regress test -run '^TestLegA'`). The leg runs only for a binary that reports `pnuts` or `pnut-fusion`.

**The reference legs** (`make regress-dcr-ref`) ask the reference compilers to judge the removal, since neither has one of its own. The target needs `pnut-ts` and, for OpenSpin, `make p1-tools`; each is held to the level its corpus `REFERENCE` names, and one that is missing or at another level fails the target, which never skips. A reference is never sent `-u`: it compiles the pruned source by default. The target is not part of `make regress`. It sends each program's pruned tree to the reference (Leg B): `pnut-ts` must accept every P2 tree and make the bytes our compiler makes of it; OpenSpin must accept every P1 tree and make our bytes, except for a program whose run carries `corrects=` entries of the [defect ledger](testdata/p1/OPENSPIN-DEFECTS.md), where it may refuse the tree or make other bytes and the summary names the program, the entries and the first byte that differs. Leg C then holds the trees to being minimal: for each program of the P1 `PROGRAMS` area and each case of the DCR corpus (below), each item the tree keeps (a method but the root, an object, a variable, a DAT region) is deleted in turn by the tool's own deletion, and the reference must refuse what is left; an item it compiles the program without is removal keeping what the program does not need, and fails the leg naming the program and the item. Items that a pin, a join or a keep marker alone keeps are not deleted. An item that a pin keeps whole beside another is deleted with the pins of its object left out, and the reference must still refuse. The census takes the exposure sites from the same prunings, and the run-time sites are listed one to a line in `testdata/dcr/CENSUS`: the program, the place of the unit, and the pins that keep it, by reason. The target fails, naming the sites, when the sites it finds are not the file's. `make regress-dcr-ref DCR_FLAGS=-update-census` writes the file from a complete run, and nothing else writes it; the change to the file is then reviewed as a change to what removal leaves exposed. `DCR_PARALLEL=<n>` raises the number of programs checked at once, which follows `P1_PARALLEL` and so is one by default. On the dev container (one job, 2026-12-19) the target takes 341 seconds (5.7 minutes): Leg B over the 524 P2 programs 47 seconds, and over 170 of the 171 P1 programs, with Leg C, which compiles 2,194 deleted trees with OpenSpin, 176 seconds. The P2 DCR cases take 14 seconds, 75 trees for Leg B and 121 deletions for Leg C, and the P1 DCR cases 103 seconds, 89 trees for Leg B and 1,169 deletions for Leg C. At eight jobs (`DCR_PARALLEL=8`) the whole target took about 150 seconds on 2026-12-16. Each rule is shown able to fail by a test on a program of a few lines, with the reference stood in for by our own compiler and made to err (`go -C internal/regress test -run '^TestDCR'`).

**The DCR corpus** (`testdata/dcr/p2/` and `testdata/dcr/p1/`) holds the dead-code removal cases of each chip: small programs, each written to show one rule of removal (a cycle, a diamond, an address taken in a dead method, one access path to a VAR or DAT, a pin, each placement of a `{Spin2_Keep}` marker and each misplaced one, a program over the hub limit that fits under `-u`, and so on). A case is a folder with its sources, `pruned/`, and two golds, and the area's one `MANIFEST` is in the corpus format of the P1 manifest, so its allow-list check holds: every file of the folder is named, apart from the golds. A case has one run, `unused` with `debug` and `define=NAME` where it needs them. Its name says what is expected of it: `pin_` and `keep_` cases must give, in the report, the reason that keeps something only out of caution; `err_` cases are the ones whose `-u` build fails (a misplaced marker), and have no image and no `pruned/`.

- `pruned/` is the tree the prune tool writes of the case: the program with every removal deleted. It is committed as provenance, and a change to removal that changes it shows as a change to these files.
- `<top>.bin.GOLD` is the image the reference compiler (`pnut-ts`, or OpenSpin for P1) makes of `pruned/`. It is the only golden of the corpus the reference writes, and the reference's bytes are what our `-u` image must equal. Nothing else writes it, and nothing edits it.
- `<top>.report.GOLD` is our own report of the `-u -v` build: the exit code, the lines that tell what removal did (counts, bytes freed, what is kept and why, what is removed with its place) and what the build said on standard error. No reference reports removal, so this one is ours; the folder it was built in is left out of every place it names.

The P1 cases are the same in shape, with the reference `OpenSpin` in the place of `pnut-ts`, and what P1 has no form for left out: no `@m`, `SEND` or `RECV`, structs, `ORGH` or `DEBUG`. They also hold the cases re-cast from the P1 corpus: each case of `UNUSED-tests` under its own name, and each `PROGRAMS` case that has a `-u` run under its name with `prog_` before it, run on the first top of the case that makes an image (`ClockDemo` for the Clock case). A re-cast case holds the sources its top reaches, copied from the corpus, which stays as it is; a program that asks for objects in an include folder holds them in a folder of its own, `lib/`, spelled as the program asks for them, and its run says `include=lib`. A run that carries `corrects=` (`MPU-9150_Spin`, entries 49 and 50 of the [defect ledger](testdata/p1/OPENSPIN-DEFECTS.md)) is one OpenSpin compiles other bytes of than we do: its image gold stays OpenSpin's, and `<top>.bin.EXPECT` beside it holds ours, which the `-u` build must make. Each ledger entry about OpenSpin's `-u` ends with the DCR case that covers the same program, and the ledger test fails when it names one the corpus lacks. The cases the OpenSpin `-u` fails on (`cognew_order_fail`, `u_const_suffix_fail`, `u_string_callbytes_ctl_6`, `um_short_offset`) are cases of the corpus like the others. A program too large for the Propeller by default is analysed as the compile saw it, so that `over_hub_limit` and `um_short_offset` fit under `-u`.

Two targets judge a case, each for what it can. `make regress` (test `TestDCRCases`) sends the case to our binary: the `-u` image must equal the image gold and the report the report gold, the committed `pruned/` must be what the tool writes now, our default build of `pruned/` must equal the `-u` image, a case with nothing to remove must make its default image, and the `-u` image is never larger than the default one. `make regress-dcr-ref` sends the same cases to the reference: Leg B and Leg C run over each pruned tree, the reference must make the image gold again from the committed `pruned/`, and the run-time exposure sites of the cases are held to `testdata/dcr/CENSUS` with the rest.

A gold is written by one flag and no other way: `make regress-dcr-ref DCR_FLAGS=-update-golds`. For each case it prunes, has `pnut-ts` compile the tree (a tree the reference refuses is reported and writes nothing), writes `pruned/` and the image gold from that compile and the report gold from our compiler, then rewrites the `MANIFEST` so that it names the files of every `pruned/`. A new case is its sources and a `case`/`file`/`run` entry in the `MANIFEST`, in byte order; the flag does the rest, and its diff is reviewed. `DCR_RUN` narrows a run as `go test -run` does (`'^TestDCRReferenceLegs$$/^legs$$/^DCR-P2$$'`, or `DCR-P1`, runs only the cases of one chip, and does not compare the census); `-update-census` is the census file's own flag, and the two may be given together.

**The object cache leg** (P1 only) covers the whole P1 corpus. Each run our binary is sent is compiled twice more, with `-C` and a `--cache-dir` of its own that starts empty, and each compile is judged against the run's goldens as the run itself was, with the line that says how the build used the cache cut from stdout. The first compile fills the cache and the second reads it, and both must equal the goldens. What each compile does to the cache folder is held to how the run uses the cache. A run that reads the cache, whose first compile filled it, must leave the folder exactly as the first compile left it (same files, sizes and write times), which shows the second compile was served. A run under `-v`, `-s` or `-d` asks for a report of the compile itself, so it compiles its objects and writes them, even ones the cache holds: its second compile must rewrite the folder and lose nothing from it. A run under `-c` (`--dat-only`) neither reads the cache nor writes it, and its folder must stay empty; so does a run under `-u`. The corpus no longer sends its own `-u` runs to our binary (the class above), so this class is held by the P1 DCR cases: each is built twice with `-u` and `-C` into a folder that starts empty, each build must make the case's image, and the folder must stay empty. The harness takes each run's class from the compiler's own rule, applied to the run's command line, so the two cannot classify a run differently. The summary line counts each class: the runs that read the cache, how many filled it and how many of those the second compile left unchanged; the runs that write only, how many filled it and how many the second compile changed; and the runs that use no cache, how many left it empty. A reference compiler never gets this leg: it has no cache, and the leg runs only for a binary that reports `pnuts` or `pnut-fusion`.

#### How long a run takes

Every summary line ends with, or contains, its elapsed time in seconds. A suite's time is the wall time from its first case to its last. A leg that runs inside the cases (line tables, object trees, the cache leg) reports the time its runs took added together, which can exceed the wall time of the suite because the runs go in parallel. The harness measures these times and no test depends on their values.

These are the normal times of `make regress` on the dev container: `aarch64`, 24 CPUs (`nproc`), nothing else running, one heavy job at a time. They are from one run on 2026-12-19. The excessive bound is twice the normal time.

| Summary line | Normal | Excessive |
| --- | --- | --- |
| P2: cases compiled | 4.8 s | 9.6 s |
| P2 line tables, summed over the runs | 21.9 s | 43.8 s |
| P2 object trees, summed over the runs | 24.8 s | 49.6 s |
| P2 archives | 0.1 s | 0.2 s |
| P2 INCLUDE | under 0.1 s | 0.2 s |
| P1 unified leg | 5.6 s | 11.2 s |
| P1 object trees, summed over the runs | 25.4 s | 50.8 s |
| P1: runs executed on the binary (the whole parallel phase, legs inside it) | 32.0 s | 64 s |
| P1 line tables, summed over the runs | 31.9 s | 63.8 s |
| P1 object cache, summed over the runs | 93.0 s | 186 s |
| P1 archives | 0.2 s | 0.4 s |
| P2 pruned programs | 5.0 s | 10 s |
| P1 pruned programs | 2.5 s | 5 s |
| P2 DCR cases | 0.3 s | 0.6 s |
| P1 DCR cases | 1.6 s | 3.2 s |
| The whole `go test` run, as its `ok` line reports it | 60.2 s | 120.4 s |

A run past the excessive bound is a finding to explain, such as a hang, or two heavy jobs on the machine at once. It is never a reason to shorten the suite.

`make language-coverage` compiles both corpora in the test process. Its normal time is 27 s, measured on the same machine on 2026-12-19, and its excessive bound is 54 s.

Each compile the harness starts as a process, by our binary or a reference compiler, has a limit of 3 minutes. The slowest compile in any corpus takes about 17 s: `pnut-ts` on `EXCEPT/gen_err_f_image_m491`, measured 2026-12-16. A compile still running at the limit is stuck, for example in a host I/O stall. It is killed, its case fails with `killed: still running after the 3m0s limit` on stderr, and the suite goes on. Without the limit, the suite would wait for `go test`'s own 60-minute timeout.

### Suites that call cli.Run directly

These suites do not use the built binary. Most call `cli.Run` in process through `internal/testkit`, which captures stdout and stderr and injects the working folder, the version (`test`) and a fixed clock (2026-03-04 05:06:07 UTC). `make test` runs them.

| Suite | Where | How it runs |
| --- | --- | --- |
| CLI | the rest of `internal/cli/*_test.go`: options, help, diagnostics, output names, symbols | in process, through `testkit` |
| MAP | `internal/cli/memory_map_internal_test.go`, `internal/mapfile` | in process, calling the packages |
| CACHE | `internal/cli/cache_*_test.go` | in process, through `testkit`; `cache_internal_test.go` calls its own package |
| CACHE (store) | `internal/cache/cache_test.go` | calls the cache package, not `cli.Run` |
| CLEANUP | `internal/cli/cleanup_test.go`, `internal/cli/failed_build_output_test.go` | in process, through `testkit` |
| logging | `internal/cli/log_identity_test.go` | in process, through `testkit` |
| Choosing the chip, and OpenSpin's options | `internal/cli/target_test.go`, `internal/cli/openspinargs/` | in process, through `testkit`; `openspinargs` calls its own package |
| P1 object cache | `internal/cli/p1cache_test.go`, and the P1 cache tests of `internal/p1/program` | in process, through `testkit`, and the package's own |
| Reports | `internal/cli/list_verbose_test.go`, `doc_test.go`, `archive_test.go`; `internal/listing`, `internal/mapfile`, `internal/docgen`, `internal/archive` | in process, through `testkit`, and each package's own |
| File names and letter case | `internal/cli/casefold_test.go`, `folder_case_test.go` | in process, through `testkit` |
| Output names | `internal/cli/output_names_test.go`, `output_abs_test.go` | in process, through `testkit` |

`internal/cli/preprocess_test.go` reads the injected clock for `__DATE__` and `__TIME__`, and `internal/cli/outputs_internal_test.go` builds the `cli.Env` itself. A suite that needs an injected `Env` stays in process, because the binary reads the real clock and takes its folder and version from the host.

## The multi-error areas

`--max-errors` has two areas of its own: `testdata/p2/MULTI-ERROR-tests` with 25 P2 cases, and `testdata/p1/MULTI-ERROR-tests` with 25 P1 cases. They are not part of the golden corpora, and the counts of those do not include them. Each area has its own `MANIFEST`.

Each case is a program with several independent errors, and no reference compiler reports a list of them. The reference list is made by a chain. The reference (`pnut-ts` for P2, OpenSpin for P1), never given `--max-errors`, reports the program's first error. The case's manifest holds a `step` for it, which rewrites the source the way PNuts recovers from that error: a line blanked, a whole construct blanked, a value replaced, or a stub file written. The reference compiles the rewritten source, and the chain goes on until the reference compiles clean or reaches the case's `stop`. The harness checks that each reference error is at the place its step names and not on a line an earlier step rewrote, and it refuses a rewrite that would delete a definition (a `CON`, `VAR` or `OBJ` line, a method header, a DAT label something uses), so a cascade can never be certified as an error. The errors the reference reported, in order, are `<top>.errlist.GOLD`. Only the chain writes it (`MULTI_ERROR_REFERENCE=1`, with `-update-errlists` in `MULTI_ERROR_FLAGS`), and nothing else edits it.

One P1 case, `include_file`, has errors in an `#include`d file, and its run carries `corrects=39`, the one ledger mark a multi-error run may carry. OpenSpin numbers an included file's lines, and the includer's lines after it, as one text under the includer's name (ledger entry 39, D9), so the chain reads each place OpenSpin prints back to its line in the source, judges the step there, and keeps OpenSpin's place in the gold. Beside the gold, `top.errlist.EXPECT` holds the list our binary must report, and the harness holds it to the gold: the same errors, order and texts, each at its step's place in the source. `MULTI-ERROR-tests/EXPECT-PROVENANCE.md` records how it was made.

- **`make regress`** runs our binary on each case with `--max-errors` and with `-u`, and the list must equal the gold, or the `.errlist.EXPECT` where there is one. A P1 list is held to it with the corrections of `internal/regress/p1own.go` applied, as the unified leg's errors are. When the limit cuts the list, the gold ends with the limit line. Under `-u` no image is written.
- **`make regress-ref`** and **`make regress-p1-ref`** run each chip's chains on the reference, and the errors it reports must equal the gold. They never pass `--max-errors` to it.
- **`TestMultiErrorEditedListFails`** edits a gold and requires both runs above to fail, then edits each `.errlist.EXPECT` and requires its check, and our run, to fail.

`TestMultiError` and `TestMultiErrorEditedListFails` are in the run list of all three targets, so the release gate has no step of its own for them. On the dev container the areas took about 7 seconds of `make regress-ref` and about 10 of `make regress-p1-ref` on 2026-12-17, one job at a time. On 2026-12-19 those targets took 30 and 83 seconds.

No reference compiler checks keep markers, so the marker errors that `-u` lists after the compile errors are held by the tests of `internal/dce` and `internal/prune`, and by the DCR suite, and not by these areas.

## The P1 corpus

PNuts compiles Propeller 1 (Spin1/PASM1) as OpenSpin does. The P1 regression corpus in `testdata/p1` and the harness that runs it judge the P1 compiler against a fixed reference, the same way the P2 compiler is judged. Nothing here changes what the compiler produces; it is for contributors and maintainers.

### What the corpus holds

The corpus has 684 P1 golden cases. A case counts when at least one of its runs has a golden; a case whose runs all have none (see "Runs with no golden" under [The manifest](#the-manifest)) is not counted.

| Folder | What it holds |
| --- | --- |
| `CON-tests`, `VAR-tests`, `SPIN-tests`, `DAT-PASM-tests` | focused cases for each part of the language, one folder per case |
| `OBJ-tests`, `PREPROC-tests`, `UNUSED-tests` | object trees, the preprocessor, and OpenSpin's unused method elimination (reference-only runs) |
| `EXCEPT-tests`, `CLI-tests` | the error paths, and OpenSpin's own option parsing |
| `PROGRAMS` | a sample of whole programs from the Parallax Object Exchange, one folder per program, run through the default compile, OpenSpin's unused method elimination and its removal report (reference-only runs: [above](#how-the-golden-suites-run)) and the four report modes |

There are 693 focused cases and 25 program folders, and the programs come from 77 top-level files. `internal/tools/p1import/keep.txt` lists the programs kept, with the reason for each. The programs are other authors' work, each under its own licence, and [testdata/p1/SOURCES.md](testdata/p1/SOURCES.md) is the notice that names the source, the licence decisions, the exclusions and the programs not kept.

### Where the goldens come from

Every golden is the output of OpenSpin 1.00.81, the P1 compiler we follow. `testdata/p1/REFERENCE` names that level, and the harness refuses a compiler that does not report it.

- **Captured once.** `internal/tools/p1gold` runs every run of the corpus through OpenSpin and writes what it made beside the case's top, as `<top>.<mode>.<artifact>.GOLD`. It never overwrites a golden, and a golden is never edited or regenerated to make a test pass.
- **Checked while capturing.** Each capture also runs through a sanitizer build of OpenSpin (address and undefined-behaviour checks). A run whose behaviour varies from one host to another gets no golden. Signed wraparound that comes out the same on every host is accepted.
- **No eeprom golden.** An eeprom image is the program image padded to the eeprom size, so the harness derives it from the binary golden and compares that.

### The manifest

Each area folder has a `MANIFEST` that is the one place its cases and runs are written down. The harness, the capture tool, the generator and the coverage run all read it, and none keeps a list of its own. The manifest is an allow-list: every file in the folder must be named by it, apart from the goldens and expected files beside a case's files and the area's `EXPECT-PROVENANCE.md`.

```text
case top_in_subdir
	file sub/top.spin
	file sub/child.spin
	run sub/top.spin quiet
	run dir=sub top.spin quiet tree
```

- **Runs and their options.** A `run` names a top and its options in neutral terms (`quiet`, `listing`, `unused`, `include=<folder>` and so on), never OpenSpin's letters. The options are passed to the compiler in the order written, and the order matters: `eeprom` before `binary` is a different run from `binary` before `eeprom`. Several `include=` options are an ordered include list, handed to OpenSpin as `-I` options in the order written.
- **Generated inputs.** A large input the repository can make is not committed. A `gen` line names the file, the sha256 it must have, and the generator (`internal/tools/p1gen`), and the harness makes it in its staging folder before the case's first compile.
- **Raw runs.** A run written as `raw:` passes its arguments to OpenSpin as they are, for a case that tests OpenSpin's own option parsing. OpenSpin gets the arguments as written, and PNuts' binary gets them behind `--openspin`.
- **Runs with no golden.** A run marked `no-golden=<n>` has a result that rests on undefined behaviour in OpenSpin, and `<n>` is its entry in the committed ledger of OpenSpin's defects, [testdata/p1/OPENSPIN-DEFECTS.md](testdata/p1/OPENSPIN-DEFECTS.md). The manifest check requires that entry to exist and its "Legs with no golden" column to name a case. The run never gets a golden and is never compared with OpenSpin. The harness reports each such run by name, unless it also carries `corrects=` (below), when our binary is held to its expected files.
- **Corrected runs.** A run marked `corrects=<n>[,<n>...]` is one where PNuts deliberately does not reproduce OpenSpin, because OpenSpin's output there is a defect recorded in the ledger. Each `<n>` must be an entry of class DEFECT, UB, NEW or implementation-defined. The option is not part of the run's identity, so a correction never renames a golden.

### Expected files

A corrected run keeps its goldens, OpenSpin's output, and gets expected files beside them. `<golden>.EXPECT` holds what PNuts must produce in place of `<golden>.GOLD`, and an empty `<golden>.EXPECT-ABSENT` says PNuts must not produce that artifact at all. An artifact with no expected file is held to its golden as usual, so a correction that changes only the listing has one expected file and keeps the binary and exit goldens.

- **Who reads them.** Only `make regress` and `make regress-inproc`, when they judge PNuts' own compiler. A reference compiler (`make regress-p1-ref`) is always judged on the goldens and never reads an expected file, so the goldens stay proof of what OpenSpin does. When an expected file differs, the failure names the `.EXPECT` file, not the golden.
- **Where they come from.** An expected file is never copied from PNuts' output. It is derived from the ledger entry and its authority, for example by running the pinned OpenSpin on a variant of the source that avoids the defect. Each area that has expected files has an `EXPECT-PROVENANCE.md` that records, for each file, its ledger entry, the method, the authority and how to derive it again.
- **What fails the corpus check.** A run marked `corrects=` with no expected file; an expected file whose golden name belongs to no run of its case, or to a run that carries no `corrects=`; both an `.EXPECT` and an `.EXPECT-ABSENT` for one golden; an `.EXPECT-ABSENT` that is not empty; and a corrected run with no golden that has no `.EXPECT` saying how it ends.

Every run is staged in a folder of its own, so one run never sees another's output. A test also keeps every committed path usable on case-insensitive and Windows file systems.

### Running it

| Target | What it does | Measured |
| --- | --- | --- |
| `make regress-p1-ref` | judges the whole corpus against the pinned OpenSpin, and the P1 multi-error chains | 83 seconds (1.4 minutes) |
| `make regress-p1-spinc` | compiles the default and `-u` run of every case with Spin Tools' `spinc` and compares it with the goldens, OpenSpin's for the `-u` runs | 165 seconds (2.8 minutes) |
| `make p1-refcover` | runs every P1 corpus run through a coverage build of OpenSpin, and reports which of OpenSpin's lines ran | 189 seconds (3.2 minutes) |
| `make regress-dcr-ref` | the dead-code-removal reference legs and the exposure census, over both corpora and the DCR cases, with `pnut-ts` and OpenSpin as judges | 341 seconds (5.7 minutes) |

These were measured on 2026-12-19, one after the other, one job at a time, on the dev container (`aarch64`, 24 CPUs) with no other heavy job running. The release gate runs each at that one job. One job is the default, so a run leaves the rest of the machine its share, and `P1_PARALLEL=<n>` raises it for `regress-p1-ref` and `regress-p1-spinc`, `DCR_PARALLEL=<n>` for `regress-dcr-ref`; `p1-refcover` always runs one job. `make regress-dcr-ref` takes the longest of the four. Each first builds the one tool it uses, when `dist/ref` does not hold it; `make p1-tools` builds them all, as [BUILD-RUN](BUILD-RUN.md#the-p1-reference-tools) describes.

**`regress-p1-ref`** is the harness proper. It fails if OpenSpin does not report the level in `REFERENCE`, or if any judged run differs from its goldens in output image, text, exit code or stderr, or if the chain of a P1 multi-error case reports other errors than its `.errlist.GOLD` holds ([the multi-error areas](#the-multi-error-areas)).

**`regress-p1-spinc`** uses a second, independent compiler as a disagreement detector. It does not decide what is right: the goldens do. Where `spinc` and OpenSpin disagree, the leg has to be listed in the committed baseline `testdata/p1/spinc-classes.txt`, under a named class of disagreement that admits the kind of difference the leg shows (one compiler rejects what the other compiles, or both compile and the images differ). The run writes its own list to `dist/p1-spinc/p1-spinc-disagreements.txt` and requires it to equal the baseline. A new disagreement, a leg that moved to another class, or a `spinc` that does not behave as a compiler fails the run.

**`p1-refcover`** and its check, `make p1-coverage-check`, measure how much of OpenSpin the corpus reaches and keep a reviewed reason for every line it does not. The release gate runs the first and not the second. They belong with the Go coverage, so [Coverage.md](Coverage.md#openspins-coverage) describes them, kept apart from PNuts' own figure.

## The --doc expected files

The `--doc` tests are not part of the golden corpora. `testdata/docgen` holds one `*.txt.expected` file for each source they use, for both chips. Each is the document `pnuts --doc` wrote, copied unchanged and never edited by hand. Every fact a document states from the compile, such as an enumerated value, a structure size, a constant's value or the language version, was checked against the reference compiler that compiled the same source: `pnut-ts` for Spin2 and OpenSpin for Spin. The tests in `internal/docgen` and `internal/cli` compare the command's output with these files, and [testdata/docgen/README.md](testdata/docgen/README.md) says what each case holds and which facts were checked.

## Before a release is tagged

Two things come before a tag: the documents are read against the code, and then the release gate passes on the tree to be tagged.

**The document audit is done by reading, not by a script.** The maintainers list what changed in the code since the last tag, read every user page against the code as it now is, and run every example the pages show. They agree the findings, fix them and record the audit with the release. No test or tool judges what a document says. The audit comes first, because any edit after the gate means running the gate again.

The gate is one command:

```bash
# stops at the first failure; nothing is tagged or pushed
make release-gate VERSION=0.2.0
```

It runs thirteen steps, in order:

1. `make lint`
1. `make test`
1. `make regress-release`, the golden corpora of both chips against each of the release's two Linux binaries, built from the committed tree (the amd64 one runs under emulation on an arm64 host). It writes their hashes into the message for the tag, and the release workflow checks the binaries it builds against them
1. `make regress-ref` and `make regress-diff`, which need `pnut-ts`: the same harness against the reference compiler, and the diagnostic cases through both, line for line
1. `make regress-p1-ref`, the P1 corpus against OpenSpin
1. `make regress-p1-spinc`, the P1 corpus's disagreements with `spinc`, which must equal the committed baseline
1. `make regress-dcr-ref`, the dead-code-removal legs and the exposure census with `pnut-ts` and OpenSpin as judges, which must equal `testdata/dcr/CENSUS`
1. `make coverage`, one merged coverage profile and the record of the language names and forms the regression cases prove
1. `make p1-refcover`, how much of OpenSpin the P1 corpus reaches
1. `make coverage-compare`, which fails when any of those figures is worse than at the last release, or when a name or form covered then is not covered now. A gap that was there before stops nothing: [Coverage.md](Coverage.md#what-stops-a-release) has the rule
1. `make coverage-report`, then a check that the report files are not ignored by git
1. `tools/coverage-row.sh`, which requires the [coverage report](docs/coverage/README.md) to hold the version, with the figures just measured
1. `tools/changelog-section.sh`, which requires [CHANGELOG.md](CHANGELOG.md) to carry a section for the version

A missing reference compiler, OpenSpin, `spinc` or OpenSpin coverage build fails the gate; none is ever skipped. Any edit after a run means running it again.

## Thank You!

This compiler gets better with every finding you report. Thank you for your time in helping us make it as good as we can.

\- *Stephen*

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
