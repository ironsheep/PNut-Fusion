# The expected files of PROGRAMS

Each `*.EXPECT` file in this area holds what PNut-Fusion's compiler must produce for a run whose OpenSpin output is
wrong, in place of OpenSpin's output, which its golden keeps. The run carries `corrects=<entry>`, and the entry of
`../OPENSPIN-DEFECTS.md` says what is wrong and what is right. No expected file is copied from PNut-Fusion's output.
`make regress` holds PNut-Fusion's compiler to each expected file, and to the run's goldens where it has no expected
file; `make regress-p1-ref` holds OpenSpin to the goldens and never reads an expected file. The run lines are written
by `internal/tools/p1import`: from its list of marked tops (`markedTops` in `layout.go`) for the entries of a whole top
or of its unused runs, by rule for the `tree` and `symbols` runs of entry 2 (`markExitRuns`), and from
`doc_corrections.txt` beside it for the documentation runs of entries 15 and 46. That list holds the tops of the whole
import; the corpus keeps the case folders `keep.txt` lists, so it holds the expected files of those alone.

A file is derived by one of the methods of `../CON-tests/EXPECT-PROVENANCE.md`, named by its letter.

## The files

| Expected files | Entry | Class | Authority |
| --- | --- | --- | --- |
| `*.loud.d.v*.stdout.EXPECT` of 42 documentation runs | 15, 46 | R | the entries: each result's name, as spelled; each object's documentation its own text alone |
| `*.loud.{t,s}*.exit.EXPECT` of 150 `tree` and `symbols` runs | 2 | R | the entry: a report mode exits 0 when the program compiles |
| the `quiet unused` and `unused listing` files of two tops (10 files, 4 runs) | 3 | V | the pinned binary with the OBJ lines written without `.spin` |
| the binary and listing files of four tops' compile runs (28 files, 20 runs) | 49, 50 | P, G | Parallax, batch 7: the four tops' images and a probe of their unused float constants |

## The documentation runs: entries 15 and 46

Each top's `doc listing` run (`openspin -d -v`) whose documentation OpenSpin prints wrongly carries `corrects=15`, or
`corrects=15,46` where it also prints another object's leftover text, and its stdout expected file,
`<top>.loud.d.v[.I=<include>].stdout.EXPECT`, is its stdout golden with the rules of those entries applied to the
documentation part, the lines from `Object "<title>" Interface:` on, and nothing else changed. 42 runs have such a file:
41 take entry 15 alone and 1 both. The tops are in `internal/tools/p1import/doc_corrections.txt`, with their entries.

**Entry 15, result names.** For each line of the documentation part that is `PUB  <name>` or `PUB  <name>(<params>)`
followed by ` : ` and nothing more, find the declarations `PUB <name>` in the top's source (case-insensitive, the name
whole, the source read as the compiler reads it: a UTF-16 file decoded, a UTF-8 byte order mark dropped). After the
name, skip blanks and tabs and the parameter list from `(` to `)`, then blanks and tabs, the colon, and blanks and tabs:
the result's name is the run of letters, digits and `_` that follows. Append it to the line. Where the line just above
is a line of underscores exactly as long as the `PUB` line was, the second section's underline, lengthen it by the
name's length. Every top's declarations of one name agreed on its result, and every such line found its declaration.

**Entry 46, the object's own text alone.** OpenSpin writes each object's documentation over the last one's in one
array and prints up to the first line end, so where the top's documentation ends without a line end, its last line
runs on into a longer earlier object's text. That happens where the source's last doc comment, read as the compiler
reads comments and strings, ends without a line end: a `{{ }}` comment, or a `''` comment at the end of a file with no
line end after it, printed last. Take the last line of that comment's text; when the stdout's last line does not end
with it but holds it, cut the stdout's last line just after its last occurrence. A comment whose text ends with its
own line end changes nothing.

**How the files were made, and how to make one again.** One scratch generator applied the two rules to every
`*.loud.d.*.stdout.GOLD` of the import (the whole OBEX, 707 files; the corpus keeps 42), reading only those files and
the tops' sources, never PNut-Fusion's output; it wrote a file wherever the result differs from its input. It is not
committed: either rule is a few lines of text editing, and any one file can be checked by hand against its golden,
which differs from it only in the result names after `PUB  ... : ` and the underlines above them, and in the tail of
the last line. Before the runs were declared, the whole import was run on the corrected compiler: the documentation
runs it changed were exactly those the generator wrote files for (the documentation part ends the stdout of each, so
the stdout's last line is the documentation's). Examples, each checked by hand:
`MyPong/TV_Half_Height.loud.d.v.stdout.EXPECT` (`PUB  start(tvptr) : ` gives `PUB  start(tvptr) : okay`, its underline
20 underscores made 24) and `TPA81Object/TPA81Object.loud.d.v.stdout.EXPECT` (15 and 46: `PUB  Init(_i2cSDAPin,
_i2cSCLPin) : ` gives `... : OK`, and the last line is cut to ` TPA81 i2c Address`, losing the tail of the child's text).

## The report runs' exits: entry 2

Each top's `tree` run (`openspin -t`) and `symbols` run (`openspin -s`) whose program compiles carries `corrects=2`,
and its exit file, `<top>.loud.t[.I=<include>].exit.EXPECT` or `<top>.loud.s[.I=<include>].exit.EXPECT`, holds `0`,
where its golden holds OpenSpin's `1`. 150 runs have such a file, the `tree` and `symbols` runs of 75 tops (a top with
its include folders); the `tree` and `symbols` runs of the other 2 tops keep exit 1 and carry no marker.

**The rule.** A report run's program compiles exactly when the plain compile of the same top with the same include
folders, its `quiet` run, writes an image: `-t` and `-s` run that compile, the runtime memory check included
(`CompileSpin.cpp:366-375`), and skip only the composing of the image, which fails only under `-e`. So a run takes
the file when the image of its top's `quiet` run is held by a file, its binary golden `<top>[.I=<include>].binary.GOLD`
or the binary expected file in its place, and by no `.EXPECT-ABSENT` file.

**How the files were made, and how to make one again.** One scratch generator, not committed, read `MANIFEST` and,
for each `tree` and `symbols` run, the binary and error files of the top's `quiet` run, never PNut-Fusion's output. It
checked, for every run, that exactly one of the two exists, that the run's exit golden (or expected file) holds `1`,
that the run's stdout holds an error exactly when the plain compile fails, and then wrote `0` and added `2` to the run's
`corrects=`. Any one file can be checked by hand: the top's `<top>[.I=<include>].binary.GOLD` exists, and the run's
`.exit.GOLD` holds `1`. `internal/tools/p1import` marks the same runs by the same rule from the default compile it runs
in the source tree (`markExitRuns`), and its test `TestExitCorrectedRuns` holds the committed `MANIFEST` to the rule.
Checked by hand: `Pause/Pause.loud.t.exit.EXPECT`,
`GPS_SD_Card_TV_Demo.spin/GPS_SD_Card_TV_Demo.loud.t.I=..%2Flib.exit.EXPECT` and
`Servos_and_Encoders_Calibration/Parallax Serial Terminal Plus.loud.s.exit.EXPECT` (each top's binary golden present,
its exit golden `1`); `ADC0808driver.spin/ADCdebugger`, whose plain compile fails (`Expected a constant name`,
`Debug#CLS`), has none.

## The `-u` runs of a child named with `.spin`: entry 3

Two tops read a constant of a child whose OBJ line names it with `.spin`, and that child's last live method goes under
`-u`, so OpenSpin's `-u` fails with `Expected a constant name`. Their `quiet unused` and `unused listing` runs carry
`corrects=3`:

| Case | Top | The OBJ lines written without `.spin` |
| --- | --- | --- |
| `JET_Engine_Tile_Sprite_driver__JETENGN2` | `JET_v02.spin` | `JET_v02.spin`: `"JET_v02_composite"`, `"JET_v02_rendering"` |
| `LR3_DriverDemo_1` | `LR3DriverDemo_1_1.spin`, `include=../lib` | `lib/Servo32v7.spin`: `"Servo32_Ramp_v2"` |

Each variant is the case's files with the OBJ lines of the table written without `.spin`, each file in its own
encoding (`lib/Servo32v7.spin` is UTF-16, the JET files 8-bit text), and no other byte changed. The pinned binary
writes, for each variant, the plain image its case's binary golden holds, byte for byte, so an OBJ line's spelling
reaches no byte of an image. The files of each top are the variant's captured goldens, renamed to `.EXPECT`:
`<top>.u[.I=<include>].binary`, `<top>.loud.u.v[.I=<include>].binary`, `<top>.loud.u.v[.I=<include>].exit` (`0`) and
`<top>.u.removed`, with one edit: the removal block names a removed object as its OBJ line spells it, so
`JET_v02_rendering`, the removed object whose case spells it with `.spin`, is written back as
`JET_v02_rendering.spin`. The block of `LR3DriverDemo_1_1` names no removed object. Each top's
`<top>.u[.I=<include>].errout.EXPECT-ABSENT` says the corrected run prints no error.

To derive the files again: make a scratch corpus holding a copy of `../REFERENCE` and a `PROGRAMS` area whose
`MANIFEST` holds the two cases, with their `file` lines and only each top's `quiet`, `quiet unused` and
`unused listing` runs, and the `shared lib` block; copy in the case folders and the `lib` folder, and write the OBJ
lines of the table without `.spin`. Capture it with
`go run ./internal/tools/p1gold -corpus <scratch corpus> -out <folder> -work <case-sensitive folder> -area PROGRAMS`
(every run passes the sanitizer scan), and make the edit above.

## The float constants of four tops: entries 49 and 50

Four tops hold float constants that Parallax's compiler reads (entry 50) or folds (entry 49) to a value one away from
OpenSpin's: `JET_Engine_Tile_Sprite_driver__JETENGN2/demo.spin` (`include=../lib`), and `MPU-9150_Spin.spin`,
`MPU-9150_Spin_Basic.spin` and `MPU-9150_Spin_Demo.spin` of `MPU-9150_Driver_Spin`. Their `quiet`, `quiet unused`,
`unused listing`, `listing` and `doc listing` runs carry `corrects=49,50` (the `doc listing` runs of three also 15);
their `tree` and `symbols` runs print no value and carry no mark for them.

Parallax's Propeller Tool v2.9.3 compiled each top, as the case holds it, and a probe of ten `CON` lines copied from
the tops' sources, each constant then stored in a `DAT` long: `mMAX = 0.315`, `mTYP = 0.3`, `Multiplier = 4.096`,
`Alpha = 0.3`, `FS1 = 131.0`, `FS2 = 32.8`, `FS3 = 16.4`, `AFS0 = 16384.0`, `AFS1 = 8192.0` and
`trig_vector_float = float(1<<29)`. These are the float constants the MPU tops define and no image holds.

**The binaries.** Each top's `<top>[.I=<include>].binary.EXPECT` is Parallax's image, whole (class P). Every other
binary of the four tops (`.u`, `.loud.v`, `.loud.u.v`, `.loud.d.v`) is its golden with the same bytes changed (class
G): each run of bytes in which Parallax's image differs from the top's binary golden is taken with the least context
on either side that changes the same way wherever it stands in that golden, and replaced wherever it stands in the
file; the checksum, byte 5, is then set so the image sums as before. In `demo` the changes lie in ten longs of a table of
float constants, `$56B0` to `$56D7`, each the one before times `nf = 0.9438743967` (`Retronitus.spin` lines 603
to 607); in the MPU tops they are the floats pushed in code (`$3B` and four bytes, high byte
first): `0.285` (`mMIN` and `cMagFS`) is `$3E91EB86` in all three, and in `MPU-9150_Spin` also
`log_base2_base10 = 0.301029995663981` is `$3E9A209A` and the literal `57.2957795` (line 806) is `$42652EE2`.

**The listings.** Each `.loud.v` and `.loud.d.v` stdout is its golden, or the documentation run's expected file
where it has one, with three changes, and nothing else (class G). The dump's object takes the binaries' byte rule. Each
symbol line of a float constant (`TYPE: 44` or `52`) takes the new value: Parallax's long at the place the golden image
holds the constant, or, for a constant in no image, the probe's long. The PUB/CON list at the end of the dump takes
the same values, each `$11` and its long, low byte first. The dump's checksum byte, four bytes past the object, is set
so the dump sums to `$30`, as every golden dump does. Every float constant found in Parallax's images where the golden
image holds it took one value in every place, and agreed with the probe where both hold it.

**How the files were made.** One scratch generator, not committed, read only the goldens, the documentation runs'
expected files and Parallax's five images, never PNut-Fusion's output, and wrote the 28 files. Any one can be checked
by hand: a full image against Parallax's binary with `cmp`, and every other file against its golden, which it differs
from only in the bytes and values above. PNut-Fusion's own images of the four tops and the probe equal Parallax's, byte
for byte.
