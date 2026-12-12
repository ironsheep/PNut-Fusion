# The expected files of PROGRAMS

Each `*.EXPECT` file in this area holds what PNut-Fusion's compiler must produce for a run whose OpenSpin output is
wrong, beside the golden that keeps OpenSpin's output, or for a run that has no golden, because OpenSpin's output rests
on undefined behaviour (`no-golden=<entry>` in `MANIFEST`), in its place. The run carries `corrects=<entry>`, and the
entry of `../OPENSPIN-DEFECTS.md` says what is wrong and what is right. No expected file is copied from PNut-Fusion's
output. `make regress` holds PNut-Fusion's compiler to each expected file, and to the run's goldens where it has no
expected file; `make regress-p1-ref` holds OpenSpin to the goldens, never reads an expected file, and never runs the
legs with no golden. The run lines are written by `internal/tools/p1import`: from its list of marked tops
(`markedTops` in `layout.go`) for the entries of a whole top or of its unused runs, by rule for the `tree` and
`symbols` runs of entry 2 (`markExitRuns`), and from `doc_corrections.txt` beside it for the documentation runs of
entries 15 and 46.

A file is derived by one of the methods of `../CON-tests/EXPECT-PROVENANCE.md`, named by its letter.

## The files

| Expected files | Entry | Class | Authority |
| --- | --- | --- | --- |
| `NOSIC/antbot_nosic_networking.*.EXPECT` (11 files, 7 runs) | 27 | C | the entry: the pinned binary takes counts mod 32 |
| `NOSIC/antbot_sebels.*.EXPECT` (15 files, 7 runs) | 27 | C | the same |
| `NOSIC/propcamera_module_preproc_antbotlayout_pcb.*.EXPECT` (15 files, 7 runs) | 27 | C | the same |
| `c3088_cmucam_ASCII_camera_driver/propcamera_module_preproc_antbotlayout_pcb.*.EXPECT` (15 files, 7 runs) | 27 | C | the same |
| `*.loud.d.v*.stdout.EXPECT` of 707 documentation runs | 15, 46 | R | the entries: each result's name, as spelled; each object's documentation its own text alone |
| `*.loud.{t,s}*.exit.EXPECT` of 3,746 `tree` and `symbols` runs | 2 | R | the entry: a report mode exits 0 when the program compiles |
| the `quiet unused` and `unused listing` files of six tops (30 files, 12 runs) | 3 | V | the pinned binary with the OBJ lines written without `.spin` |

Each of the four tops folds a `|<` by 32 or more in a constant, the undefined shift of entry 27, in every mode, so all
seven of its runs carry `no-golden=27 corrects=27`. The files are what the corpus capture writes for those runs from
the pinned OpenSpin (`dist/ref/openspin`), renamed from `.GOLD` to `.EXPECT`; entry 27 shows the pinned build already
takes counts mod 32, which is the defined result. `antbot_nosic_networking.spin` does not compile (line 715,
"Expected an instruction or variable"), so its runs keep that error, which comes after the shift is folded.

The `tree` and `symbols` runs (`*.loud.t.*`, `*.loud.s.*`) of the three tops that compile also correct entry 2
(`corrects=2,27`): their exit files hold `0`, below, where the capture writes the pinned exit 1. The two of
`antbot_nosic_networking.spin` keep exit 1.

To derive the files again: make a scratch corpus holding a copy of `../REFERENCE`, and a `PROGRAMS` area whose
`MANIFEST` holds the cases `NOSIC` and `c3088_cmucam_ASCII_camera_driver` with their `file` lines and only these 28
runs, without their markers, and the `shared lib` block, with the case folders' sources and the `lib` folder copied in.
Capture it with
`go run ./internal/tools/p1gold -corpus <scratch corpus> -out <folder> -work <case-sensitive folder> -area PROGRAMS
-sanitizer dist/ref/openspin`: the plain build in the sanitizer's place reports nothing, so the shift the sanitizer
build flags does not stop the capture. Rename each `.GOLD` it writes to `.EXPECT`; the results equal the committed
files byte for byte, but for the six `tree` and `symbols` exit files of the three tops that compile, which entry 2
makes `0`. The documentation runs of the two `propcamera_module_preproc_antbotlayout_pcb` tops then take
entry 15 as well, below.

## The documentation runs: entries 15 and 46

Each top's `doc listing` run (`openspin -d -v`) whose documentation OpenSpin prints wrongly carries `corrects=15`,
`corrects=46` or `corrects=15,46`, and its stdout expected file, `<top>.loud.d.v[.I=<include>].stdout.EXPECT`, is its
stdout golden with the rules of those entries applied to the documentation part, the lines from
`Object "<title>" Interface:` on, and nothing else changed. The two camera tops have no golden; their expected stdout of
entry 27 above stands in for it, so their documentation runs carry `no-golden=27 corrects=15,27` and the file holds both
corrections. 707 runs have such a file: 695 take entry 15 alone, 9 entry 46 alone, 3 both. The tops are listed, with
their entries, in `internal/tools/p1import/doc_corrections.txt`.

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
`*.loud.d.*.stdout.GOLD` of the corpus (and to the camera tops' `.stdout.EXPECT`), reading only those files and the
tops' sources, never PNut-Fusion's output; it wrote a file wherever the result differs from its input. It is not
committed: either rule is a few lines of text editing, and any one file can be checked by hand against its golden,
which differs from it only in the result names after `PUB  ... : ` and the underlines above them, and in the tail of
the last line. Before the runs were declared, the whole P1 corpus was run on the corrected compiler: the documentation
runs it changed in PROGRAMS were exactly the 707 the generator wrote files for (the documentation part ends the
stdout of each, so the stdout's last line is the documentation's). Examples, each checked by hand:
`DCC_Driver__DCC/DCC_Driver.loud.d.v.stdout.EXPECT` (`Pub Start(Buff_Addr, DCC_Pin, Strobe_Pin): Success` gives
`PUB  Start(Buff_Addr, DCC_Pin, Strobe_Pin) : Success`, its underline 45 underscores made 52), `TPA81Object` (15 and
46), `Simple_Serial`, `Tele-op_Bot/Ultra` (46: the last line keeps the comment's own blank at its end and loses
the rest) and `Spin_object_to_drive_TMS9918A_or_compatible_Video_Display_Processor__TMS9918_spin/TMS9918` (15, and 46
in the middle of a line: ` interfacing with VDP chip  various helpers _______________` keeps
` interfacing with VDP chip  various helpers `).

## The report runs' exits: entry 2

Each top's `tree` run (`openspin -t`) and `symbols` run (`openspin -s`) whose program compiles carries `corrects=2`,
and its exit file, `<top>.loud.t[.I=<include>].exit.EXPECT` or `<top>.loud.s[.I=<include>].exit.EXPECT`, holds `0`,
where its golden holds OpenSpin's `1`. 3,746 runs have such a file, the `tree` and `symbols` runs of 1,873 tops (a top
with its include folders); the `tree` and `symbols` runs of the other 28 tops keep exit 1 and carry no marker.

**The rule.** A report run's program compiles exactly when the plain compile of the same top with the same include
folders, its `quiet` run, writes an image: `-t` and `-s` run that compile, the runtime memory check included
(`CompileSpin.cpp:366-375`), and skip only the composing of the image, which fails only under `-e`. So a run takes
the file when the image of its top's `quiet` run is held by a file, its binary golden `<top>[.I=<include>].binary.GOLD`
or the binary expected file in its place, and by no `.EXPECT-ABSENT` file. Of the six runs whose exit already had an
expected file, entry 27's camera tops, the three tops that compile take `0` in it (`corrects=2,27`).

**How the files were made, and how to make one again.** One scratch generator, not committed, read `MANIFEST` and,
for each `tree` and `symbols` run, the binary and error files of the top's `quiet` run, never PNut-Fusion's output. It
checked, for every run, that exactly one of the two exists, that the run's exit golden (or expected file) holds `1`,
that the run's stdout holds an error exactly when the plain compile fails, and then wrote `0` and added `2` to the run's
`corrects=`. Any one file can be checked by hand: the top's `<top>[.I=<include>].binary.GOLD` exists, and the run's
`.exit.GOLD` holds `1`. `internal/tools/p1import` marks the same runs by the same rule from the default compile it runs
in the source tree (`markExitRuns`), and its test `TestExitCorrectedRuns` holds the committed `MANIFEST` to the rule.
Checked by hand: `1-wire_Routines/OW-Demo1.loud.s.I=..%2Flib.exit.EXPECT`,
`DS1302_timekeeping_chip_driver/Simple_Numbers.loud.s.exit.EXPECT`, `Joy_To_The_World/StereoSpatializer.loud.t.exit.EXPECT`,
`PWM_triangle_ctrxbeat/PWM_triangle_ctrxbeat.loud.t.exit.EXPECT`,
`xTach_-_Tachometer_-_Frequency_Counter_-_Pure_spin/xTachTest.loud.t.I=..%2Flib.exit.EXPECT`, and
`Parallax Serial Terminal.loud.s.exit.EXPECT` in the Spinneret case (each top's binary golden present, its exit golden
`1`); `ADC0808driver.spin/ADCdebugger`, whose plain compile fails (`Expected a constant name`, `Debug#CLS`), has none.

## The `-u` runs of a child named with `.spin`: entry 3

Six tops read a constant of a child whose OBJ line names it with `.spin`, and that child's last live method goes under
`-u`, so OpenSpin's `-u` fails with `Expected a constant name`. Their `quiet unused` and `unused listing` runs carry
`corrects=3`:

| Case | Top | The OBJ lines written without `.spin` |
| --- | --- | --- |
| `JET_Engine_Tile_Sprite_driver__JETENGN1` | `JET_v01.spin` | `JET_v01.spin`: `"JET_v01_composite"`, `"JET_v01_rendering"` |
| `JET_Engine_Tile_Sprite_driver__JETENGN2` | `JET_v02.spin` | `JET_v02.spin`: `"JET_v02_composite"`, `"JET_v02_rendering"` |
| `Continuous_Rotation_Servo_Position_Reader_v1.0` | `Continuous Rotation Servo Position Reader v1.0.spin` | `Servo32v9.spin`: `"Servo32_Ramp_v2"` |
| `LR3DriverDemo_1` | `LR3DriverDemo_1.spin`, `include=../lib` | `lib/Servo32v7.spin`: `"Servo32_Ramp_v2"` |
| `LR3_DriverDemo_1` | `LR3DriverDemo_1_1.spin`, `include=../lib` | `lib/Servo32v7.spin`: `"Servo32_Ramp_v2"` |
| `WALTR_-_S2_-_Logo_-_Bluetooth_-_Pen_Lifter` | `WALTR_r01.spin`, `include=../lib` | `Servo32v7.spin` (the case's own): `"Servo32_Ramp_v2"` |

Each variant is the case's files with the OBJ lines of the table written without `.spin`, each file in its own
encoding (the two `Servo32v7.spin` are UTF-16, the others 8-bit text), and no other byte changed. The pinned binary
writes, for each variant, the plain image its case's binary golden holds, byte for byte, so an OBJ line's spelling
reaches no byte of an image. The files of each top are the variant's captured goldens, renamed to `.EXPECT`:
`<top>.u[.I=<include>].binary`, `<top>.loud.u.v[.I=<include>].binary`, `<top>.loud.u.v[.I=<include>].exit` (`0`) and
`<top>.u.removed`, with one edit: the removal block names a removed object as its OBJ line spells it, so
`JET_v01_rendering` and `JET_v02_rendering`, the two removed objects whose case spells them with `.spin`, are written
back as `JET_v01_rendering.spin` and `JET_v02_rendering.spin`, as other removal blocks of the corpus name a removed
child its OBJ line spells with `.spin` (`Servo32_Ramp_v2.spin`, `DS1307_RTCEngine.spin`). The other four blocks name no
removed object. Each top's `<top>.u[.I=<include>].errout.EXPECT-ABSENT` says the corrected run prints no error.

To derive the files again: make a scratch corpus holding a copy of `../REFERENCE` and a `PROGRAMS` area whose
`MANIFEST` holds the six cases, with their `file` lines and only each top's `quiet`, `quiet unused` and
`unused listing` runs, and the `shared lib` block; copy in the case folders and the `lib` folder, and write the OBJ
lines of the table without `.spin`. Capture it with
`go run ./internal/tools/p1gold -corpus <scratch corpus> -out <folder> -work <case-sensitive folder> -area PROGRAMS`
(every run passes the sanitizer scan), and make the edit above.

The two `PROGRAMS` tops of entry 4 (`RFID.Reader.Writer/RFID.Reader.Tester.spin` and
`USB_and_Bluetooth_Host_Stack/test-ft232-loopback.spin`) keep `no-golden=4` with no expected file: no variant whose
strings read as no call has been made for them yet.
