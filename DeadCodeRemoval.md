# PNut-Fusion (PNuts) - Dead-Code Removal

A native, cross-platform compiler for the Parallax Propeller (P1 and P2), written in Go: this page is about leaving the code your program never reaches out of it, with `-u`.

![Project Maintenance][maintenance-shield]

[![License][license-shield]](LICENSE)

![GO][go-badge]

[![Release][Release-shield]](https://github.com/ironsheep/PNut-Fusion/releases)

[![GitHub issues][Issues-shield]](https://github.com/ironsheep/PNut-Fusion/issues)

`-u` (`--unused`) leaves out of the program what no code reaches: methods, objects, variables and DAT. The one option does it for P1 and for P2, with the same rules and the same report. A library of fifty methods costs you the hub RAM of the ones you call, and the variables of an object you never use are not claimed at run time. Without `-u` removal does not run, and not one byte or message comes from it.

## Table of Contents

On this Page:

- [What -u removes](#what--u-removes) - methods, objects, variables and DAT, and what each frees
- [Where it starts](#where-it-starts) - the root, and why a second `PUB` of your top object can go
- [What is kept out of caution](#what-is-kept-out-of-caution) - the reasons, and what each asks of your source
- [Give each cog stack its own VAR statement](#give-each-cog-stack-its-own-var-statement) - the one habit that helps removal most
- [Keeping what no compiler can see](#keeping-what-no-compiler-can-see) - the `{Spin2_Keep}` marker
- [The report](#the-report) - what is printed, what `-v` adds, and the map's `REMOVED` section
- [Exposure sites](#exposure-sites) - the one case `-u` cannot see, and what a run-time site means
- [The $ guard](#the--guard) - the program that is built as without `-u`
- [Never larger](#never-larger) - the image `-u` writes is never bigger than the default one
- [Errors in code nothing calls](#errors-in-code-nothing-calls) - still errors, under `-u` too
- [The object cache](#the-object-cache) - `-u` uses none
- [Sending us a case](#sending-us-a-case) - how to hand us a program that `-u` breaks, and the tool we reproduce it with

Additional pages:

- [README](README.md) - what PNuts is and how to install it
- [CommandLine](CommandLine.md#removing-unused-code-with--u) - the option, its report lines in a table, and the other options it works with
- [P1](P1.md#removing-unused-code-with--u) - what `-u` is on P1 now that it is no longer OpenSpin's
- [Reports](Reports.md) - the listing, the map, the interface document and the project archive
- [MAP-File-Format](docs/internals/MAP-File-Format.md#-removed-) - the map's `REMOVED` section
- [Testing](Testing.md#send-us-your-project) - what to send us when you find a difference
- [ChangeLog](CHANGELOG.md) - history of releases

## What -u removes

| Removed | When | What it frees |
| --- | --- | --- |
| a method | no kept code calls it, takes its address, or starts it in another cog | program bytes |
| an object | no kept code calls a method of it or takes the address of one; this is decided for each `OBJ` line, an array of objects counting as one | program bytes, the object's variables and its instance slot |
| a variable | no kept code names it, and nothing keeps the `VAR` statement it is in | variable bytes |
| a DAT region | no kept code names a label in it, and no code can run on into it | program bytes |

A DAT region starts at each `DAT` statement, and at each `ORG` and `ORGX` on P1 (`ORG` and `ORGH` on P2) inside one, and ends at the next. `CON` takes no hub bytes, so constants and structures are never removed. An object nothing calls but whose constants you use, as `pins.LED` below, is dropped and still answers `pins.LED`.

What is freed comes in two figures, and the report gives both. *Program* bytes are in your `.bin` or `.binary`. *Variable* bytes are the hub RAM the program claims when it runs for its `VAR` blocks: they make the file no smaller, and they are RAM you have back for your application. Everything, the `.bin`, `.flash`, `.obj`, listing, map, `-t` tree and `--doc`, describes the program that is left.

The sources, three files:

`top.spin2`:

```spin2
OBJ
  util : "util"
  pins : "pins"

PUB main()
  repeat
    util.flash(pins.LED)
```

`util.spin2`:

```spin2
VAR
  long lastPin

PUB flash(pin)
  lastPin := pin
  pinhigh(pin)
  waitms(100)
  pinlow(pin)

PUB beep(pin)
  pinhigh(pin)
  waitms(10)
  pinlow(pin)

PRI settle()
  waitms(1)
```

`pins.spin2`:

```spin2
CON
  LED = 56

PUB unused()
  pinlow(LED)
```

`-u -v` leaves out `beep`, `settle` and the `pins` object, and gives back the 4 bytes the `pins` instance claimed in the variables. The transcripts on this page start after the banner and, with `-v`, after the lines that describe the build:

```text
$ pnuts -u -v top.spin2
pnuts: Removed unused code: 2 methods, 1 object
pnuts: Hub bytes freed: 44 program, 4 variables
pnuts: Verbose- Removed object PINS at top.spin2:3
pnuts: Verbose- Removed method BEEP at util.spin2:10
pnuts: Verbose- Removed method SETTLE at util.spin2:15
pnuts: Wrote top.bin (6332 bytes)
pnuts: Done
```

It works the same on P1. With a `top.spin` that starts a cog on `blink` and has a `twice` that nothing calls:

`top.spin`:

```spin
CON
  _clkmode = xtal1 + pll16x
  _xinfreq = 5_000_000

VAR
  long stack[20]

PUB main
  cognew(blink(16), @stack)
  repeat

PUB blink(pin)
  dira[pin] := 1
  repeat
    !outa[pin]
    waitcnt(cnt + clkfreq / 2)

PUB twice(n)
  return n * 2
```

```text
$ pnuts -u -v top.spin
pnuts: Removed unused code: 1 method
pnuts: Hub bytes freed: 12 program, 0 variables
pnuts: Verbose- Removed method TWICE at top.spin:18
pnuts: Wrote top.binary (60 bytes)
pnuts: Done
```

A kept method is kept with everything it names: the methods it calls, the variables it reads, the DAT labels it uses and the object it calls through. Removal is exact on a cycle of methods that only call each other, and it does not depend on the order you declared things in.

## Where it starts

Removal marks from one place, the root: the first `PUB` of the top object, on P1 and on P2 alike. Everything that root reaches stays. Every other `PUB` of the top object is only kept if something calls it or takes its address, as any other method:

`top.spin2`:

```spin2
PUB main()
  pinlow(1)

PUB second()
  pinlow(2)
```

```text
$ pnuts -u -v top.spin2
pnuts: Removed unused code: 1 method
pnuts: Hub bytes freed: 8 program, 0 variables
pnuts: Verbose- Removed method SECOND at top.spin2:4
pnuts: Wrote top.bin (6292 bytes)
pnuts: Done
```

**NOTE:** *If something outside your source starts a second `PUB` of the top object, a debugger, another program, a boot loader, put a [keep marker](#keeping-what-no-compiler-can-see) on it.*

A P2 top object with no `PUB` at all, a PASM-only program, has no root to start from, so nothing is removed and the report says `Nothing removed.`

## What is kept out of caution

Some code reaches a variable or a DAT label in a way the compiler cannot follow to one place: it takes an address, and the program can then walk from there. Removal keeps the whole unit the address was taken in, so the walk lands on what you wrote. A unit is one `VAR` statement (a `VAR` keyword and the declarations under it, up to the next block) or one DAT region. The report gives a line for each thing kept this way that nothing calls, beginning `Kept` and ending `out of caution`, with the reason and where it comes from:

| Reason | What it means | What helps |
| --- | --- | --- |
| `address taken` | code takes the address of a variable (`@a`, `^@a`) or of a DAT label that does not start a cog, so every variable of that `VAR` statement, or that region, stays | give the thing its own `VAR` statement ([next section](#give-each-cog-stack-its-own-var-statement)) |
| `run-time index` | an index worked out at run time, into a variable or a table | the same |
| `constant index past the variable` | a constant index beyond the variable's end | the same |
| `size override past the variable` | a size override (`byte[...]`) that reaches past the variable | the same |
| `hub address` | PASM uses the hub address of a DAT label | keep what shares the region apart: its own `DAT` statement |
| `unclassed address use` | the compiler met an address use it cannot class, so it keeps rather than guess | send us the program, it is one of ours to teach |
| `code runs on` | a DAT region that follows PASM code is kept with it, since the code can run from one into the next, and on P2 a region that begins with `ORGH` is kept with whatever region comes before it; a region that begins with `ORG` is not | begin the region with `ORG` |
| `constant length crosses` | a fill, move or compare with a constant count runs across two statements or regions, so both stay | none; the use stays inside what is kept |
| `keep marker` | you asked for it | [the marker](#keeping-what-no-compiler-can-see) |
| `removing it would misalign a later long` | P2 only: [never larger](#never-larger) | none |

A DAT label named in Spin by name, or the `@entry` of `cognew` and `coginit` on P1, and of `coginit`, `regload` and `regexec` on P2, is an ordinary use and not a caution: the region is kept while the launching code is kept, and removed when it is not.

The caution is a statement about address taking, not a verdict on your program. A program that takes `@buf` and indexes `buf` inside its length is fine under `-u`: what stays beside it is the price of not knowing.

## Give each cog stack its own VAR statement

A cog's stack is the commonest thing a program takes the address of: `cogspin(16, blinker(56), @stackA)`. With two stacks in one `VAR` statement, `@stackA` keeps `stackB` too, and the report says so when `stackB` is a stack nothing starts:

`top.spin2`:

```spin2
VAR
  long stackA[20], stackB[20]

PUB main()
  cogspin(16, blinker(56), @stackA)
  repeat

PRI blinker(pin)
  repeat
    pintoggle(pin)
    waitms(100)
```

```text
$ pnuts -u top.spin2
pnuts: Nothing removed.
pnuts: Kept variable STACKB at top.spin2:2 out of caution: address taken at top.spin2:5
pnuts: Wrote top.bin (6320 bytes)
pnuts: Done
```

**Yes, write one `VAR` statement for each stack.** With a `VAR` of its own, `stackB` is a unit of its own, and `@stackA` no longer reaches it:

`top.spin2`:

```spin2
VAR
  long stackA[20]

VAR
  long stackB[20]

PUB main()
  cogspin(16, blinker(56), @stackA)
  repeat

PRI blinker(pin)
  repeat
    pintoggle(pin)
    waitms(100)
```

```text
$ pnuts -u top.spin2
pnuts: Removed unused code: 1 variable
pnuts: Hub bytes freed: 0 program, 80 variables
pnuts: Kept whole, reached at run time: 1 place (listed with -v and in the map)
pnuts: Wrote top.bin (6320 bytes)
pnuts: Done
```

The `.bin` is the same size and the program has 80 bytes more RAM. The third line is the [exposure site](#exposure-sites) `@stackA` makes: the stack is kept whole, with something removed beside it, and the cog's use of it is known only at run time. This is the one change to your source that costs nothing and helps `-u` most: give each buffer, table or stack that you take the address of a `VAR` statement of its own. The same goes for a `DAT` table that you take the address of.

## Keeping what no compiler can see

Something outside your source may use code your source never reaches: a debugger calls a method by its address, or another program reads a variable at a hub address it knows. A marker keeps it. A marker is a comment on one line whose whole text is `Spin2_Keep`, `Spin2_Keep_Begin` or `Spin2_Keep_End`, in any letter case, written in braces (`{Spin2_Keep}`) or alone after two apostrophes (`'' Spin2_Keep`). It works on P1 and on P2, and it only ever adds: it never removes anything. What it keeps depends on where it stands, with only blank and comment lines between the marker and what it keeps:

| Where the marker stands | What it keeps |
| --- | --- |
| on a `PUB` or `PRI` line, or in the doc comments under it | the method |
| above a line of a `VAR` block that declares variables (below the `VAR` keyword when that has a line of its own) | the variables that line declares |
| above a DAT label's line | the DAT region that line is in |
| above an `OBJ` line | the object that line names, whole: every method, variable and DAT region of it, as built without `-u` (the objects it declares are decided as usual) |
| `Spin2_Keep_Begin` and `Spin2_Keep_End` around lines | the variables they declare and the DAT regions they hold; not a method or an object, which take a marker of their own |

What a marker keeps keeps what it calls. A marker in a library applies in every program that uses the library and keeps an instance of it; one in an object that is dropped keeps nothing, since there is nothing of that object to reach. A marker in code a preprocessor conditional leaves out marks nothing.

`top.spin2`:

```spin2
OBJ
  {Spin2_Keep}
  monitor : "monitor"

VAR
  {Spin2_Keep_Begin}
  long hubSlot, scratch
  {Spin2_Keep_End}
  long spare

PUB main()
  pinlow(1)
```

`monitor.spin2`:

```spin2
VAR
  long samples

PUB sample()
  samples++

PUB reset()
  samples := 0
```

```text
$ pnuts -u -v top.spin2
pnuts: Removed unused code: 1 variable
pnuts: Hub bytes freed: 0 program, 4 variables
pnuts: Kept VAR statement at monitor.spin2:1 out of caution: keep marker at top.spin2:2
pnuts: Kept variable SAMPLES at monitor.spin2:2 out of caution: keep marker at top.spin2:2
pnuts: Kept method SAMPLE at monitor.spin2:4 out of caution: keep marker at top.spin2:2
pnuts: Kept method RESET at monitor.spin2:7 out of caution: keep marker at top.spin2:2
pnuts: Kept object MONITOR at top.spin2:3 out of caution: keep marker at top.spin2:2
pnuts: Kept VAR statement at top.spin2:5 out of caution: keep marker at top.spin2:6
pnuts: Kept variable HUBSLOT at top.spin2:7 out of caution: keep marker at top.spin2:6
pnuts: Kept variable SCRATCH at top.spin2:7 out of caution: keep marker at top.spin2:6
pnuts: Verbose- Removed variable SPARE at top.spin2:9
pnuts: Wrote top.bin (6324 bytes)
pnuts: Done
```

Under `-u` a marker that keeps nothing is an error and the build writes nothing: a `Spin2_Keep_Begin` with no `Spin2_Keep_End`, an end with no begin, a begin inside a pair, a pair with nothing between, or a marker with nothing after it to keep. The error names the file and the line of the marker, and the exit code is 1:

`top.spin2`:

```spin2
VAR
  {Spin2_Keep_Begin}
  long hubSlot
  long scratch

PUB main()
  pinlow(1)
```

```text
$ pnuts -q -u top.spin2
top.spin2:2:error:Spin2_Keep_Begin has no Spin2_Keep_End; add one below what it keeps
```

With `--max-errors` ([CommandLine](CommandLine.md#several-errors-in-one-compile)) the markers are checked in groups, one for each file of each object, and the pairing errors are listed after the program's compile errors: a begin with no end (also when the file ends first), an end with no begin, and a begin inside a pair. Each group ends at its first, so one fault is not reported again as the markers after it. The other two, a marker with nothing after it to keep and a pair with nothing between, depend on what the compile found, so they are reported only for a program with no compile error, and the first of them ends the list. The marker check runs where removal would: the top object has a `PUB` and, on P2, no `$` is read outside DAT. This program has two compile errors and a begin with no end:

`top.spin2`:

```spin2
VAR
  {Spin2_Keep_Begin}
  long hubSlot
  long scratch

PUB main()
  pinlow(undefinedName)
  pinhigh(otherName)
```

```text
$ pnuts -q -u --max-errors 0 top.spin2
top.spin2:7:error:Expected an expression term (m172)
top.spin2:8:error:Expected an expression term (m172)
top.spin2:2:error:Spin2_Keep_Begin has no Spin2_Keep_End; add one below what it keeps
```

At the default limit the list is the first of these, as before, and the marker error is reported only for a program that compiles. With `--max-errors 2` the marker error would be a third error, so the list ends with the line `pnuts: Stopped after 2 errors; use --max-errors 0 to report them all`.

Without `-u` every marker is an ordinary comment, so a misplaced one costs nothing and the output is the default output. `--doc` leaves a `''` marker out of the document it writes.

## The report

On every command line, `-u` tells what it did on the lines before the files written, and `-q` leaves them out. [CommandLine](CommandLine.md#removing-unused-code-with--u) has the table of every line. In short:

- `Removed unused code: <counts>` and `Hub bytes freed: <n> program, <n> variables`, or `Nothing removed.`;
- a `Kept ... out of caution` line for each thing a caution or a marker kept that nothing calls, with the reason and where it comes from, as above;
- `Kept whole, reached at run time: <n> places (listed with -v and in the map)` when the program has [run-time exposure sites](#exposure-sites), and no such line when it has none;
- with `-v`, one `Removed <kind> <name> at <file>:<line>` line for each method, object, variable and DAT region, in the order of the files and lines, then one `Reached at run time: <unit> at <file>:<line>, <reason> at <file>:<line>` line for each run-time site.

With `-m` the map ends with a `REMOVED` section that lists the same items, written only when you build with `-u` ([the map's format](docs/internals/MAP-File-Format.md#-removed-)). The first program of this page gives:

```text
=== REMOVED ===

  Kind    Name    Source
  ------  ------  -------------
  OBJECT  PINS    top.spin2:3
  METHOD  BEEP    util.spin2:10
  METHOD  SETTLE  util.spin2:15
```

`-t` prints the tree of the program that is left, and `-l` its listing. Under `--openspin` the command line is OpenSpin's, but `-u` runs this removal and prints this report after `Done.`; OpenSpin's `Unused Method Elimination:` block is gone.

## Exposure sites

Removal moves what sits next to what. A program that stays inside its own variables and tables does not notice. A program that reads or writes past the end of its own buffer, or before its start, by a length it works out at run time, lands on whatever is next to the buffer, and removal changes what that is. This is the one case `-u` cannot see, because the compiler does not know the length. Such a program works by the layout it was written against, and `-u` is a new layout.

The compiler can see where it might matter, and counts each such place an **exposure site**: a unit kept whole because an address of it is taken, whose neighbour in the layout was removed. Each address use at a site is one of three kinds:

| Kind | What it is | Safe? |
| --- | --- | --- |
| inside | a constant length that ends within the unit | yes |
| constant crossing | a constant length that runs past the unit's end; the compiler joins the next statement or region to the unit, so the use stays inside it, and the report lists the neighbour it kept as `constant length crosses` | yes |
| run-time | a length or an index known only at run time | only if your program never walks off the end |

Only a run-time site is a risk, and only for a program that walks past the end. The report lists the run-time sites of your program. Without `-v` it gives a count after the caution lines, and no line at all when there are none; `-v` lists each site, and so does the `REMOVED` section of the map. A site line names the unit that was kept whole, a `VAR` statement or a DAT region and where it starts, and each access to it that is known only at run time, with its reason and place:

`top.spin2`:

```spin2
VAR
  long buf[8]

VAR
  long spare

PUB main() | i
  i := getct()
  buf[i] := 1
  repeat
```

```text
$ pnuts -u -v top.spin2
pnuts: Removed unused code: 1 variable
pnuts: Hub bytes freed: 0 program, 4 variables
pnuts: Kept whole, reached at run time: 1 place (listed with -v and in the map)
pnuts: Verbose- Removed variable SPARE at top.spin2:5
pnuts: Verbose- Reached at run time: VAR statement at top.spin2:1, run-time index at top.spin2:9
pnuts: Wrote top.bin (6300 bytes)
pnuts: Done
```

With `-m` the same site is a row of the `REMOVED` section, one for each access:

```text
=== REMOVED ===

  Kind     Name                                            Source
  -------  ----------------------------------------------  -----------
  VAR      SPARE                                           top.spin2:5
  REACHED  run-time index of VAR statement at top.spin2:1  top.spin2:9
```

What to check: does the access at the place named ever reach past the end of the unit, or before its start? If it does not, nothing is needed. If it does on purpose, put a [marker](#keeping-what-no-compiler-can-see) above the neighbour, so it stays. The maintainers also keep the list of the run-time sites over every program of our corpora, `testdata/dcr/CENSUS`, and the release gate fails when the list changes without the file.

## The $ guard

On P2 a `$` read outside a DAT block (in a `VAR` block, or in a method) reads the location counter that the last DAT left, and removal moves it. When the program reads one, nothing is removed, every output is the default build's, and the report names the places:

`top.spin2`:

```spin2
VAR
  long counter

PUB main() | long here[$ // 4 + 1]
  here[0] := counter

PRI spare()
  pinlow(2)
```

```text
$ pnuts -u top.spin2
pnuts: Removal not applied: $ is read outside DAT at top.spin2:4; removal would move what it reads, so the output is the default build
pnuts: Wrote top.bin (6304 bytes)
pnuts: Done
```

`$` inside a DAT block is unaffected. P1 accepts `$` only inside DAT, so it has no guard.

## Never larger

The image `-u` writes is never larger than the default one, without exception, and is the same when nothing is removed. On P2 variables are laid out in the order you declared them, packed, and a long-sized access has a short form only at an offset that is a multiple of 4 below 64. Removing a variable could move a later long off that offset and make every use of it a byte longer, so removal keeps the variable and says so. Variables are never reordered, since a program that takes an address relies on the order. A run of removed variables whose sizes add up to a multiple of 4 moves nothing, and is removed.

`top.spin2`:

```spin2
VAR
  byte flag
  byte pad[7]
  long total

PUB main()
  flag := 1
  total := flag + 1
  repeat
```

```text
$ pnuts -u top.spin2
pnuts: Nothing removed.
pnuts: Kept variable PAD at top.spin2:3 out of caution: removing it would misalign a later long at top.spin2:4
pnuts: Wrote top.bin (6304 bytes)
pnuts: Done
```

P1 groups its variables by size, longs then words then bytes, so removal there never misaligns. A `-u` image that comes out larger than the default one is a defect, and we want the program.

## Errors in code nothing calls

`-u` compiles the whole program first, every method included, to learn what it uses. An error in a method nothing calls is still an error, the same one as without `-u`, and nothing is written:

`top.spin2`:

```spin2
PUB main()
  pinlow(1)

PRI neverCalled()
  pinlow(undefinedName)
```

```text
$ pnuts -q -u top.spin2
top.spin2:5:error:Expected an expression term (m172)
```

With `--max-errors` ([CommandLine](CommandLine.md#several-errors-in-one-compile)) `-u` reports the same errors as the same command without `-u`, the error in the method nothing calls included, and the keep-marker errors listed after them ([above](#keeping-what-no-compiler-can-see)). No image is written.

The limits removal can cure, the hub size and the DEBUG capacity, are the exception, and only because removal cures them: a program that is too big by default and fits under `-u` is built. They are checked only for a program with no error, so an error in the program is reported and the limit is not, as without `-u`. One that is still too big after removal fails with the message the default build gives. A failure of the removal itself is reported as `internal error: dead-code removal: ...` and exits with 1. That one is ours: please send us the program.

## The object cache

`-u` neither reads the object cache nor writes it, on either chip, and with `-C` it says so. A build without `-u` after one with it reads the cache as it would have. [CommandLine](CommandLine.md#the-object-cache) shows the message.

## Sending us a case

If a program builds and runs without `-u` and breaks with it, or `-u` fails on it with an internal error, we want it. Send us:

1. the program: a `.zip` of all the files the build reads. `pnuts --archive` makes one, and `-u` is accepted beside it;
1. the command line you used, `-u` included, and the chip;
1. what you saw and what you expected, and if you know where it goes wrong, the line.

How to reach us is on [Testing](Testing.md#send-us-your-project). We reproduce the case with the prune tool, `internal/tools/dcrprune`, which writes your program as source with everything `-u` removes deleted, constants a dropped object supplied written into the object that used them. Compiled without `-u`, what it writes makes the bytes your `-u` build made. So the written source is the program `-u` thought you meant, and a difference in what it does shows what was removed.

The tool is a development tool and is not in the release packages. To run it yourself, clone the repository and, from its top:

```bash
# writes the program minus everything -u removes into outdir; -p1 or -p2 overrides the extension
go run ./internal/tools/dcrprune [-I dir]... [-D symbol]... [-p1 | -p2] top.spin2 outdir
```

It prints a `removed` line for each item and a `wrote` line for each file, and it leaves the rest of your folder, and each `-I` folder, copied beside them. A program that `-u` is not applied to, one with no `PUB` or one that reads `$` outside DAT, is copied as it is. A construct that removal makes and that cannot be written as source stops the tool with a message naming it, and writes nothing, and that message is worth sending us too.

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

[go-badge]: https://img.shields.io/github/go-mod/go-version/ironsheep/PNut-Fusion
