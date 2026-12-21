# PNut-Fusion (PNuts) - Reports

A native, cross-platform compiler for the Parallax Propeller (P1 and P2), written in Go.

![Project Maintenance][maintenance-shield]

[![License][license-shield]](LICENSE)

![GO][go-badge]

[![Release][Release-shield]](https://github.com/ironsheep/PNut-Fusion/releases)

[![GitHub issues][Issues-shield]](https://github.com/ironsheep/PNut-Fusion/issues)

## Table of Contents

On this Page:

- [The reports](#the-reports) - which option writes which file, on which chip
- [The example programs](#the-example-programs) - the two small programs every example below comes from
- [The listing](#the-listing) - `-l`
- [The annotated listing](#the-annotated-listing) - `--list-verbose`
- [The map and the object tree](#the-map-and-the-object-tree) - `-m` and `-t`
- [The interface document](#the-interface-document) - `--doc`
- [The project archive](#the-project-archive) - `--archive`

Additional pages:

- [README](README.md) - what PNuts is and how to install it
- [CommandLine](CommandLine.md) - every option, and how the chip is chosen
- [P1](P1.md) - what the P1 compiler does, and where it differs from OpenSpin
- [MAP-File-Format](docs/internals/MAP-File-Format.md) - every section and column of the `.map` file, for both chips
- [ChangeLog](CHANGELOG.md) - history of releases

## The reports

A report is a file, or a printout, that explains a build. The compile does not need any of them. Each works on both chips, and each is written from what the compile itself found, not read back from the source a second time.

| Option | You get | What it shows |
| --- | --- | --- |
| `-l`, `--list` | `name.lst` | the symbols the compile defined, the clock settings, the sizes and a hex dump of the program |
| `--list-verbose` | `name.lst`, in place of the plain one | each source line beside the bytes it made, and the address they sit at |
| `-m`, `--map` | `name.map` | where every object, method, variable and label sits in memory |
| `-t`, `--tree` | the object tree, on standard output | the map's `OBJECT TREE` section, with nothing else written |
| `--doc` | `name.txt` | the interface of the top object: its public methods and their doc comments |
| `--archive` | `name-Archive-Date-<date>-Time-<time>.zip` | every file the compile read, and a README that names the project and its object tree |

Where they are written:

- Each is written beside the source, or in the folder of the binary when `-o` names one in another folder ([CommandLine](CommandLine.md#where-the-outputs-go)).
- `--doc` and `--archive` are the last files written, and the archive is the very last.
- A build that fails writes none of them.
- `--archive` is checked by building from it. When the archive cannot hold the project or does not rebuild it, the archive is refused with the reason and the exit code is 1; the files already written stay.
- With `--dat-only` (P1) there is no program to lay out, so `-l`, `--list-verbose`, `-m` and `-t` give a warning in place of the report.
- `-t` writes no file: it prints the tree after the files are written.
- With `-u` each report describes the program that is left, so the tree lists the objects `-u` kept, and `-m` adds a `REMOVED` section at the end of the map ([DeadCodeRemoval](DeadCodeRemoval.md#the-report)).

`--openspin` has reports of its own, and they are OpenSpin's text for text: [CommandLine](CommandLine.md#openspins-command-line) says what they are.

## The example programs

Each example below was captured from the program that stands beside it. The P1 program is **blink.spin**, which uses **led.spin**:

```spin
{{ blink: toggles a pin through a child object }}
CON
  _clkmode = xtal1 + pll16x
  _xinfreq = 5_000_000
  PIN      = 16

OBJ
  led : "led"

PUB main
  '' Blink the LED once a second.
  led.start(PIN)
  repeat
    led.toggle
    waitcnt(clkfreq + cnt)
```

```spin
{{ led: drives one output pin }}
VAR
  byte  pin

PUB start(p)
  '' Make pin p an output.
  pin := p
  dira[pin] := 1

PUB toggle
  '' Flip the pin.
  !outa[pin]
```

and the P2 program is **blink.spin2**, which uses **led.spin2**:

```spin2
{Spin2_v55}
CON
  PIN = 56

OBJ
  led : "led"

PUB main()
  '' Blink the LED once a second.
  led.start(PIN)
  repeat
    led.toggle()
    waitms(1000)
```

```spin2
VAR
  long  pin

PUB start(p)
  '' Make pin p an output.
  pin := p
  pinlow(pin)

PUB toggle()
  '' Flip the pin.
  pintoggle(pin)
```

## The listing

`-l` writes the listing. It opens with one line for each symbol, in the order the compile defined them (`TYPE`, `VALUE` and `NAME`), then the language, the clock settings, the size of the program and of its variables, and a hex dump of the program with its characters. On the P2 these are the size and the bytes of the program, and the offsets in the dump are the addresses of the [map](#the-map-and-the-object-tree). On the P1 they are those of the top object's object file: four bytes of sizes, the program, a checksum byte, and the list of its `PUB` methods and constants. So the P1 figure is larger than the map's `Code/DAT bytes`, and an offset in the dump is 4 more than the map's address. `VAR bytes` is the variables of every object in the program, as in the map.

Two P2 programs have a few lines of their own. One that is only PASM has `Hub bytes` in place of `OBJ bytes` and `VAR bytes`. One compiled with `-d` has `DEBUG records` and `DEBUG data` too, and a second dump, of the DEBUG data, after the program's.

Two kinds of name carry a number, so that names spelled the same stay apart:

- `START,01` is a method or constant of a child object. The number, in hex, says which child, and the first is `01`. The P1 counts each child file once, and the P2 counts each object in `OBJ`, so a file used twice has two numbers there. On the P2 an object past the 32nd has the character of that code in place of `,XX`.
- `LOOP'0001` is a local label in DAT, written `:loop` on the P1 and `.loop` on the P2. The number, in decimal, counts the ordinary labels above it, so each `LOOP` has its own.

On a P1 program:

```text
$ pnuts -q -l blink.spin
pnuts: Wrote blink.lst
pnuts: Wrote blink.binary (76 bytes)
```

and **blink.lst** holds:

```text
TYPE: CON_INT           VALUE: 00000408          NAME: _CLKMODE
TYPE: CON_INT           VALUE: 004C4B40          NAME: _XINFREQ
TYPE: CON_INT           VALUE: 00000010          NAME: PIN
TYPE: METHOD            VALUE: 00000001          NAME: MAIN
TYPE: OBJ               VALUE: 00000002          NAME: LED
TYPE: OBJ_PUB           VALUE: 00000101          NAME: START,01
TYPE: OBJ_PUB           VALUE: 00000002          NAME: TOGGLE,01

Spin1

CLKMODE:   $0000006F
CLKFREQ:  80_000_000
XINFREQ:   5_000_000


OBJ bytes:         104
VAR bytes:           4

00000- 04 00 3C 00 20 00 02 01 0C 00 00 00 20 00 00 00   '..<. ....... ...'
00010- 01 37 03 06 02 01 01 06 02 02 35 C0 3F 91 EC 23   '.7........5.?..#'
00020- 04 74 32 00 1C 00 03 00 0C 00 00 00 15 00 00 00   '.t2.............'
00030- 64 89 00 36 88 00 3D B6 32 88 00 3D D4 47 32 00   'd..6..=.2..=.G2.'
00040- A9 5F 43 4C 4B 4D 4F 44 45 10 08 04 00 00 5F 58   '._CLKMODE....._X'
00050- 49 4E 46 52 45 51 10 40 4B 4C 00 50 49 4E 10 10   'INFREQ.@KL.PIN..'
00060- 00 00 00 4D 41 49 4E 00                           '...MAIN.'
```

On a P2 program the second line of the header names the Spin2 language version the program asked for:

```text
$ pnuts -q -l blink.spin2
pnuts: Wrote blink.lst
pnuts: Wrote blink.bin (6344 bytes)
```

and **blink.lst** holds:

```text
TYPE: CON_INT           VALUE: 00000038          NAME: PIN
TYPE: OBJ               VALUE: 00000000          NAME: LED
TYPE: OBJ_PUB           VALUE: 01000000          NAME: START,01
TYPE: OBJ_PUB           VALUE: 00000001          NAME: TOGGLE,01
TYPE: CON_INT           VALUE: 00000000          NAME: CLKMODE_
TYPE: CON_INT           VALUE: 01312D00          NAME: CLKFREQ_
TYPE: METHOD            VALUE: 00000002          NAME: MAIN

Spin2_v55

CLKMODE:   $00000000
CLKFREQ:  20_000_000
XINFREQ:           0


OBJ bytes:          64
VAR bytes:          12

00000- 24 00 00 00 04 00 00 00 10 00 00 80 23 00 00 00   '$...........#...'
00010- 00 00 42 38 08 00 00 00 08 00 01 44 E8 03 19 8C   '..B8.......D....'
00020- 12 76 04 00 0C 00 00 81 14 00 00 80 19 00 00 00   '.v..............'
00030- 00 E0 C1 1D C1 1C 35 04 00 C1 1C 37 04 00 00 00   '......5....7....'
```

A listing may also say how many bytes the compiler removed because two objects were the same, as `Redundant OBJ bytes removed:          28`, between the clock fields and `OBJ bytes`.

## The annotated listing

`--list-verbose` writes the same `.lst` file with each source line beside the bytes it made. It implies `-l`, so there is one `.lst`, and it is this one. A block for each object comes first, headed by the file name, its image number and the hub addresses it covers, and the symbols follow at the end. In a block:

- `line` is the source line, and is blank for a byte the compiler adds itself: the first long, the end of the method table, a method's return and the padding that fills the image to a long.
- `hub` is the address of the first byte of the row.
- `cog` is the cog address of a line of DAT PASM that runs in a cog (`000`, `001` and on), and is blank otherwise.
- `bytes` are the bytes the line made, a row at a time, and `source` is the line.

The rows are in the order of the image, not of the source: the code of a method follows the DAT that the source has below it.

On the P1 program:

```text
$ pnuts -q --list-verbose blink.spin
pnuts: Wrote blink.lst
pnuts: Wrote blink.binary (76 bytes)
```

```text
Spin1   CLKMODE $0000006F   CLKFREQ 80_000_000   XINFREQ 5_000_000   OBJ bytes 104   VAR bytes 4

==== blink.spin  (image #1, hub $00010-$0002F) ====
 line  hub    cog   bytes                     source
       00010        20 00 02 01               (first long)
   10  00014        0C 00 00 00               PUB main
    8  00018        20 00 00 00                 led : "led"
   12  0001C        01 37 03 06 02 01           led.start(PIN)
   14  00022        01 06 02 02                   led.toggle
   15  00026        35 C0 3F 91 EC 23             waitcnt(clkfreq + cnt)
   13  0002C        04 74                       repeat
       0002E        32                        (method return)
       0002F        00                        (fill)

==== led.spin  (image #2, hub $00030-$0004B) ====
 line  hub    cog   bytes                     source
       00030        1C 00 03 00               (first long)
    5  00034        0C 00 00 00               PUB start(p)
   10  00038        15 00 00 00               PUB toggle
    7  0003C        64 89 00                    pin := p
    8  0003F        36 88 00 3D B6              dira[pin] := 1
       00044        32                        (method return)
   12  00045        88 00 3D D4 47              !outa[pin]
       0004A        32                        (method return)
       0004B        00                        (fill)

---- symbols ----
TYPE: CON_INT           VALUE: 00000408          NAME: _CLKMODE
TYPE: CON_INT           VALUE: 004C4B40          NAME: _XINFREQ
TYPE: CON_INT           VALUE: 00000010          NAME: PIN
TYPE: METHOD            VALUE: 00000001          NAME: MAIN
TYPE: OBJ               VALUE: 00000002          NAME: LED
TYPE: OBJ_PUB           VALUE: 00000101          NAME: START,01
TYPE: OBJ_PUB           VALUE: 00000002          NAME: TOGGLE,01
```

On the P2 program:

```text
$ pnuts -q --list-verbose blink.spin2
pnuts: Wrote blink.lst
pnuts: Wrote blink.bin (6344 bytes)
```

```text
Spin2_v55   CLKMODE $00000000   CLKFREQ 20_000_000   XINFREQ 0   OBJ bytes 64   VAR bytes 12

==== blink.spin2  (image #1, hub $01888-$018AA) ====
 line  hub    cog   bytes                     source
    6  01888        24 00 00 00 04 00 00 00     led : "led"
    8  01890        10 00 00 80               PUB main()
       01894        23 00 00 00               (method table end)
    8  01898        00                        PUB main()
   10  01899        00 42 38 08 00 00           led.start(PIN)
   12  0189F        00 08 00 01                   led.toggle()
   13  018A3        44 E8 03 19 8C                waitms(1000)
   11  018A8        12 76                       repeat
       018AA        04                        (method return)
       018AB        00                        (fill)

==== led.spin2  (image #2, hub $018AC-$018C4) ====
 line  hub    cog   bytes                     source
    4  018AC        0C 00 00 81               PUB start(p)
    9  018B0        14 00 00 80               PUB toggle()
       018B4        19 00 00 00               (method table end)
    4  018B8        00                        PUB start(p)
    6  018B9        E0 C1 1D                    pin := p
    7  018BC        C1 1C 35                    pinlow(pin)
       018BF        04                        (method return)
    9  018C0        00                        PUB toggle()
   11  018C1        C1 1C 37                    pintoggle(pin)
       018C4        04                        (method return)
       018C5        00 00 00                  (fill)

---- symbols ----
TYPE: CON_INT           VALUE: 00000038          NAME: PIN
TYPE: OBJ               VALUE: 00000000          NAME: LED
TYPE: OBJ_PUB           VALUE: 01000000          NAME: START,01
TYPE: OBJ_PUB           VALUE: 00000001          NAME: TOGGLE,01
TYPE: CON_INT           VALUE: 00000000          NAME: CLKMODE_
TYPE: CON_INT           VALUE: 01312D00          NAME: CLKFREQ_
TYPE: METHOD            VALUE: 00000002          NAME: MAIN
```

The P2 hub addresses start at `$01888` because the interpreter comes first in the `.bin`, and the P1 ones at `$00010` because the 16-byte header does. A cache does not hold the line each byte came from, so `--list-verbose` compiles every object again and says so ([CommandLine](CommandLine.md#the-object-cache)).

## The map and the object tree

`-m` writes the map: a header, a summary, the object tree, the memory layout of the images and the variables, the details of each image, and an index by address and one by symbol. [MAP-File-Format](docs/internals/MAP-File-Format.md) is the specification of every section and column, with a worked example for each chip. Here is the start of the map of the P1 program, which has a stack table that the P2 map does not:

```text
$ pnuts -q -m blink.spin
pnuts: Wrote blink.map
pnuts: Wrote blink.binary (76 bytes)
```

```text
=== SUMMARY ===

  The top object and 1 OBJ declaration became 2 instances, built from 2 images; no image is shared.

  Code/DAT bytes  60
  VAR bytes        4
  Total bytes     64
  Hub base        $00010
  Stack base      $00048

=== OBJECT TREE ===

  Instance  Image  Source
  --------  -----  ----------
  (top)     #1     blink.spin
    LED     #2     led.spin

=== MEMORY LAYOUT ===

  Images
  Range          Size  Image  Source      Instances
  -------------  ----  -----  ----------  ---------
  $00000-$0001F    32  #1     blink.spin  (top)
  $00020-$0003B    28  #2     led.spin    LED

  VAR blocks
  Range          Size  Image  Instance
  -------------  ----  -----  --------
  -                 0  #1     (top)
  $0003C-$0003F     4  #2     LED

  Stack
  Range          Size  Name
  -------------  ----  -----
  $00048-$00087    64  STACK
```

and of the P2 program:

```text
$ pnuts -q -m blink.spin2
pnuts: Wrote blink.map
pnuts: Wrote blink.bin (6344 bytes)
```

```text
=== SUMMARY ===

  The top object and 1 OBJ declaration became 2 instances, built from 2 images; no image is shared.

  Code/DAT bytes  64
  VAR bytes       12
  Total bytes     76
  Hub base        $01888

=== OBJECT TREE ===

  Instance  Image  Source       Overrides
  --------  -----  -----------  ---------
  (top)     #1     blink.spin2  -
    LED     #2     led.spin2    -

=== MEMORY LAYOUT ===

  Images
  Range          Size  Image  Source       Instances
  -------------  ----  -----  -----------  ---------
  $00000-$00022    35  #1     blink.spin2  (top)
  $00024-$0003C    25  #2     led.spin2    LED

  VAR blocks
  Range          Size  Image  Instance
  -------------  ----  -----  --------
  $00040-$00043     4  #1     (top)
  $00044-$0004B     8  #2     LED
```

Both are the start of the file, less its header (which carries the time it was made) and its legend. `-t` prints the `OBJECT TREE` section to standard output, on both chips, leaving the build as it is:

```text
$ pnuts -q -t blink.spin
pnuts: Wrote blink.binary (76 bytes)
=== OBJECT TREE ===

  Instance  Image  Source
  --------  -----  ----------
  (top)     #1     blink.spin
    LED     #2     led.spin
```

```text
$ pnuts -q -t blink.spin2
pnuts: Wrote blink.bin (6344 bytes)
=== OBJECT TREE ===

  Instance  Image  Source       Overrides
  --------  -----  -----------  ---------
  (top)     #1     blink.spin2  -
    LED     #2     led.spin2    -
```

The image numbers mean what they mean in the map: two instances with the same number share one image. A P1 map has no `Overrides` column, since an `OBJ` line has none.

## The interface document

`--doc` writes the interface of the top object as text, the page a programmer reads to use the object without reading its source: the comments at the top of the file, the object's name, the language version the file asks for (on P2), and a summary and the details of each public method with the doc comments written under its `PUB` line (the lines that start with `''`). Constants, enumerations and structures appear only from a `CON` block marked `{Spin2_Doc_CON}`. The facts in it are the compiler's own: the values an enumeration takes, the size of a structure and the version the program requires come from the compile.

On the P1 program, `blink.txt` holds:

```text
$ pnuts -q --doc blink.spin
pnuts: Wrote blink.binary (76 bytes)
pnuts: Wrote blink.txt
```

```text

Object "blink" Interface:

── Public Methods ──────────────────────────────────────────────

PUB main



── Method Details ──────────────────────────────────────────────

________
PUB main

 Blink the LED once a second.
```

and on the P2 program:

```text
$ pnuts -q --doc blink.spin2
pnuts: Wrote blink.bin (6344 bytes)
pnuts: Wrote blink.txt
```

```text

Object "blink" Interface:
  (Requires Spin2 Language v55)

── Public Methods ──────────────────────────────────────────────

PUB main()



── Method Details ──────────────────────────────────────────────

__________
PUB main()

 Blink the LED once a second.
```

### Line endings and where doc comments stop

- **Line endings.** Every line of the document ends with LF, on every system, so the same source gives the same document everywhere.
- **Where a method's doc comments stop.** A method's doc comments end at the next `PUB` or `PRI`, so a private method's comments never appear in the interface. With this **pair.spin2**, in which the private method has a comment of its own:

  ```spin2
  PUB start()
    '' Start it.

  PRI helper()
    '' Private note, not part of the interface.
  ```

  the document holds only `Start it.`, under `start`:

  ```text
  $ pnuts -q --doc pair.spin2
  pnuts: Wrote pair.bin (6296 bytes)
  pnuts: Wrote pair.txt
  ```

  ```text

  Object "pair" Interface:

  ── Public Methods ──────────────────────────────────────────────

  PUB start()



  ── Method Details ──────────────────────────────────────────────

  ___________
  PUB start()

   Start it.
  ```

## The project archive

`--archive` writes a zip of every file the compile read, each at the place a build from the unpacked archive looks for it, so you can send the project to someone, or keep it, and compile it from the archive. Its name says when it was made: `blink-Archive-Date-2026.12.14-Time-18.34.zip`. The first entry is **_README_.txt**, which names the project, the day, the tool and the object tree. The other entries are the files, the top source first.

On the P1 program:

```text
$ pnuts -q --archive blink.spin
pnuts: Wrote blink.binary (76 bytes)
pnuts: Wrote blink-Archive-Date-2026.12.14-Time-18.34.zip
```

```text
$ unzip -l blink-Archive-Date-2026.12.14-Time-18.34.zip
Archive:  blink-Archive-Date-2026.12.14-Time-18.34.zip
  Length      Date    Time    Name
---------  ---------- -----   ----
      568  2026-12-14 18:34   _README_.txt
      252  2026-12-14 18:30   blink.spin
      162  2026-12-14 18:30   led.spin
---------                     -------
      982                     3 files
```

and **_README_.txt** reads:

```text
───────────────────────────────────────
Parallax Propeller Chip Project Archive
───────────────────────────────────────

 Project :  "blink"

Archived :  Monday, December 14, 2026 at 6:34:17 PM

    Tool :  pnuts v0.2.0


            blink.spin
              │
              └──led.spin


────────────────────
Iron Sheep Productions, LLC
```

On the P2 program the archive holds **blink.spin2** and **led.spin2** in the same way:

```text
$ pnuts -q --archive blink.spin2
pnuts: Wrote blink.bin (6344 bytes)
pnuts: Wrote blink-Archive-Date-2026.12.14-Time-18.34.zip
```

```text
$ unzip -l blink-Archive-Date-2026.12.14-Time-18.34.zip
Archive:  blink-Archive-Date-2026.12.14-Time-18.34.zip
  Length      Date    Time    Name
---------  ---------- -----   ----
      570  2026-12-14 18:34   _README_.txt
      152  2026-12-14 18:30   blink.spin2
      132  2026-12-14 18:30   led.spin2
---------                     -------
      854                     3 files
```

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
