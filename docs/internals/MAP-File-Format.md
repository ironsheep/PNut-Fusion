# PNut-Fusion (PNuts) - The `.map` File Format

How PNut-Fusion (PNuts) lays out a program in memory, and the exact text of the map file that says so.

![Project Maintenance][maintenance-shield]

[![License][license-shield]](../../LICENSE)

![GO][go-badge]

[![Release][Release-shield]](https://github.com/ironsheep/PNut-Fusion/releases)

[![GitHub issues][Issues-shield]](https://github.com/ironsheep/PNut-Fusion/issues)

## Table of Contents

On this Page:

- [Overview](#overview) - the two ideas the map is built around
- [Requesting a map, and what it is called](#requesting-a-map-and-what-it-is-called) - `-m` and the file name
- [Printing the tree](#printing-the-tree) - `-t`, the map's `OBJECT TREE` section on standard output
- [Concepts](#concepts) - images, instances, paths and addresses
- [Lexical conventions](#lexical-conventions) - lines, tables and tokens
- [File skeleton](#file-skeleton) - the sections, in order
- [Arrays](#arrays) - how an `OBJ` array prints
- [Shared images and forks](#shared-images-and-forks) - when instances share bytes
- [PASM-only programs](#pasm-only-programs) - a program with no `PUB`
- [Cache parity](#cache-parity) - the map a cached build writes
- [Worked example](#worked-example) - four sources and the map they make
- [The P1 map](#the-p1-map) - what a `.spin` program's map says differently, and five sources and the map they make
- [Notes for parser authors](#notes-for-parser-authors) - reading a map back

Additional pages:

- [README](../../README.md) - what PNuts is and how to install it
- [PNuts Command-line](../../CommandLine.md) - every option, `-m` included
- [PNuts Reports](../../Reports.md) - the listing, the map, the interface document and the project archive, each with an example
- [PNuts P1](../../P1.md) - what the P1 compiler does, and where it differs from OpenSpin

**Status:** the format PNut-TS writes, written by PNuts byte for byte as PNut-TS writes it, apart from the program name in the header. Maps from earlier PNut-TS releases use different sections and columns. A P1 program gets the same map with the differences [listed below](#the-p1-map).

## Overview

A `.map` file describes how the compiler laid out a program in memory. It is
written to teach two ideas, and every section is organized around them:

- An **image** is compiled code plus DAT. When several instances compile to the
  same bytes, the compiler keeps one image and every one of those instances runs
  it, so they also share its DAT.
- An **instance** is the top object, or one `OBJ` declaration or array element
  beneath it. **Each instance has its own VAR**, even when it shares its image
  with other instances.

This document is the format specification: concepts, the exact section and
column grammar, and a complete worked example. It is detailed enough to write a
parser against, and a map produced for the worked example's source must match
the example text byte for byte, apart from the `Generated:` line.

**Authority.** The layout facts come from the compiled image itself: the
compiler walks the object header tables of the final image and builds one
layout model, and the map is written from that model and nothing else. The
header walk follows the Spin2 interpreter's object-call rule: a child's code
base is its parent's code base plus the slot's code offset, and its VAR base is
its parent's VAR base plus the slot's VAR offset, at every depth.

## Requesting a map, and what it is called

`-m` / `--map` writes the map. Without it no `.map` is written.

The name is the source filename with its extension replaced by `.map`, in the
source's directory: `map_demo.spin2` produces `map_demo.map`. `-o` does not
rename it; the output override applies only to the binary.

The file is assembled in memory and written in one piece, so a tool that reads
it after the compiler reports `Wrote <name>.map` sees the complete file.

The map explains a build and is not part of it. A build that fails writes no
`.map` and removes the one an earlier build left. If the build succeeds but the
map cannot be made, the compiler prints `WARNING: memory map not written:`
followed by the reason, removes any `.map` an earlier build left, and goes on to
write its other outputs, so a map beside a binary always describes that binary.

## Printing the tree

`-t` / `--tree` prints the map's `OBJECT TREE` section to standard output, on
both chips, and leaves the build as it is: the image is written, and so is the
`.map` when `-m` is given. What is printed is the text the map holds for the
section, from its heading to its closing blank line, so the tree and the map of
one build agree byte for byte. The image numbers in it mean what they mean in
the map: two instances with the same number share one image.

```text
$ pnuts -q -t map_demo.spin
pnuts: Wrote map_demo.binary (172 bytes)
=== OBJECT TREE ===

  Instance       Image  Source
  -------------  -----  ---------------
  (top)          #1     map_demo.spin
    LED[0]       #2     demo_led.spin
    LED[1]       #2     demo_led.spin
    LED[2]       #2     demo_led.spin
    LEFT         #3     demo_motor.spin
      LEFT.LOG   #4     demo_buf.spin
    RIGHT        #3     demo_motor.spin
      RIGHT.LOG  #4     demo_buf.spin
    TRACE        #4     demo_twin.spin
```

The tree comes after the files are written, so a build that fails prints no
tree. It is read from the same layout as the map, so a build that uses the
object cache prints the tree an uncached build prints. When the layout cannot be
read, the compiler prints `WARNING: object tree not printed:` followed by the
reason, and the build goes on. Under `--openspin`, `-t` is OpenSpin's: it prints
the files it reaches and writes no image.

---

## Concepts

### Images

Every distinct compiled object occupies one region of the image. Regions are
laid end to end from address `$00000`; each is padded with 0 to 3 bytes to a
long boundary before the next one starts. An image's **size** is its own bytes
(header, DAT and method code) without that padding and without its children,
which are separate images.

Images are numbered `#1`, `#2`, … in ascending address order. `#1` is always the
top object, at `$00000`.

Two instances use the same image exactly when they compiled to the same bytes.
That is decided by the bytes, not by the declaration:

| Situation | Result |
|---|---|
| The same object declared twice with no overrides, or with identical overrides | one image, two instances |
| Elements of one `OBJ` array | one image, one instance per element |
| An override that changes any byte (a DAT layout, a constant pushed by code, a method's size) | a **fork**: separate images, each with its own method entries and DAT offsets |
| An override that changes only the VAR size, when no byte of code depends on it | one image; the instances' VAR blocks differ in size |
| Two differently named source files that compile to the same bytes | one image; its `Source` cell lists both files (when the two source files are also byte-identical, the compiler warns `Duplicate source`) |

Because a shared image holds its DAT once, every instance of that image reads
and writes the same DAT bytes. That is the **shared DAT** the legend names.

### Instances

The top object is an instance. Below it, each `OBJ` declaration contributes one
instance per parent instance, and an array declaration `d[3]` contributes one
instance per element. A declaration inside an object that is itself used twice
therefore produces two instances.

Every instance of a Spin program has its own VAR block, its **own VAR**. The
first long of each block is reserved for the interpreter, so the block is at
least 4 bytes and the first VAR symbol sits at offset `+$00004`. VAR symbols
follow in declaration order, with no padding between them except where an
`ALIGNW` or `ALIGNL` line asks for it, and the block is then padded to a
multiple of 4. VAR blocks are laid end to end, starting at the first
long after the last image, in depth-first order: an instance's own block, then
each of its children's blocks in slot order.

### Instance paths

An instance is named by its access path, in upper case, as the compiler holds
the declared names:

| Path | Instance |
|---|---|
| `(top)` | the top object |
| `A` | declaration `a` in the top object |
| `A.LEAF` | declaration `leaf` inside instance `A` |
| `D[1]` | element 1 of array declaration `d[n]` in the top object |
| `A.D[1].LEAF` | declaration `leaf` inside element 1 of array `d` inside `A` |

A path never contains whitespace or a comma. `(top)` is a reserved literal and
never appears as a prefix of another path.

### Addresses

Every address in the map is an **offset from the first byte of the top object's
image**, the same numbering as the hex dump in the `.lst` listing and the image
bytes of the `.obj` file.

The `.bin` written by the same compile holds other bytes before the image, so
the image starts part-way into it. `SUMMARY` states where, as the **hub base**:
the image's offset in the `.bin`, which is also its hub address once the `.bin`
is loaded at hub `$00000`. For any address in the map:

```
hub address = map address + hub base
```

The hub base depends on how the program was built:

| Build | What precedes the image |
|---|---|
| Spin program | the Spin2 interpreter |
| Spin program with `-d` | the interpreter, the debugger and the program's debug data |
| PASM-only program, no clock setting | nothing: the hub base is `$00000` |
| PASM-only program with a clock setting (such as `_clkfreq`) | the clock-setting code |
| PASM-only program with `-d` | the debugger and the program's debug data |

A `-d` build and a plain build of the same source therefore print different hub
bases, and a `-d` hub base need not be a multiple of 4. The rest of the map is
the same for both unless the source contains `DEBUG` statements, which only a
`-d` build compiles into the image, or tests `__DEBUG__`, which only a `-d`
build defines.

### Where each fact lives

Each fact is stated once, in the section that owns it:

| Fact | Owning section |
|---|---|
| counts, byte totals and hub base | `SUMMARY` |
| an instance's image, source file and overrides | `OBJECT TREE` |
| an image's address range and size; which instances use it | `MEMORY LAYOUT`, Images |
| an instance's VAR block range and size | `MEMORY LAYOUT`, VAR blocks |
| methods, DAT, PASM labels, inline PASM, child slots | `OBJECT DETAILS`, in the image's block |
| an instance's VAR symbols | `OBJECT DETAILS`, in its image's block |

The source file name is printed beside an image number in `MEMORY LAYOUT` and
in each `OBJECT DETAILS` heading as a readable label for that number; it is
derived from the instances that use the image, not an independent fact. The two
index sections restate `OBJECT DETAILS` facts sorted for lookup and add nothing
new.

The two join keys between sections are the image number `#n` and the instance
path.

---

## Lexical conventions

### Lines

- Every line ends with a single `\n`. No `\r`.
- **No line ends in whitespace.**
- A section begins with a line `=== NAME ===`, followed by one blank line.
- Every section ends with one blank line, so the file ends with `\n\n`.

### Tables

Most content is in tables of this shape:

```
  <title>                  (only inside MEMORY LAYOUT and OBJECT DETAILS)
  Header1  Header2  Header3
  -------  -------  -------
  cell     cell     cell
```

- Every table line begins with two spaces.
- Cells are separated by exactly two spaces.
- A column's width is the longest of its header and every cell in it. The header
  length is the minimum; there is no other minimum and no maximum.
- The rule line under the header holds, for each column, as many `-` as the
  column is wide.
- Cells are left-aligned and padded with spaces to the column width, except
  `Size` columns, which are right-aligned (header included).
- The last cell of a line is never padded.
- **No cell contains whitespace**, except the `Name` cell of a `REACHED` row
  (see the `REMOVED` section), which is a phrase, and every row of a table has
  the same number of cells. A parser may split every other row on runs of whitespace,
  and a `REMOVED` row on runs of two or more spaces.
- A cell with nothing to say holds `-`.
- A table with no rows is not printed. Where a whole section would be empty,
  the section holds the single line `  (none)`.

### Tokens

| Token | Form | Example |
|---|---|---|
| address | `$` and 5 uppercase hex digits | `$0007C` |
| range | two addresses joined by `-`, both inclusive | `$00074-$00092` |
| offset | `+$` and 5 uppercase hex digits, relative to an image base or a VAR block base | `+$00008` |
| cog address | `$` and 3 uppercase hex digits | `$000` |
| size | decimal, no separators | `114` |
| image number | `#` and decimal | `#2` |
| path | see Instance paths | `LEFT.LOG` |
| list | items joined by `,` with no spaces | `LEFT,RIGHT` |
| array run | `NAME[first..last]` | `LED[0..2]` |
| empty | `-` | `-` |

An address wider than 5 hex digits is printed in full; P2 hub memory does not
require it.

### Lists and array runs

In a list cell, consecutive items that are elements of **one** array (identical
text up to the final `[index]`, with indices ascending by one) are
written as a run when there are three or more of them: `D[0],D[1],D[2],D[3]`
becomes `D[0..3]`. Two elements stay as `D[0],D[1]`. Runs are never formed
across different parents: `A[0].L[0],A[0].L[1],A[1].L[0],A[1].L[1]` has no run
of three and is printed as written. Array runs appear only in list cells; every
other path cell names exactly one instance.

### Source file names

A source file name is printed with its extension, `demo_led.spin2`, in the letter
case the `OBJ` line writes it, and the top file as it was typed on the command
line; how the disk spells it does not matter. Inside a table cell, each byte that
is a control character, a space, `%`, `,` or DEL (`$00`–`$20`, `$25`, `$2C`,
`$7F`) is written as `%` followed by two uppercase hex digits, so `my drv.spin2`
prints as `my%20drv.spin2`. A byte above `$7F` passes through unchanged, so the
file is UTF-8 when a name is. The header line prints the top file name unescaped.

### Overrides

An instance's constant overrides are printed as `NAME=VALUE` items in the order
they were written in the declaration, joined by `,` with no spaces:
`SIZE=32`, `RATE=2.5,OFFSET=-1`.

- An integer value is printed in signed decimal: `OFFSET = $FFFF_FFFF` prints as
  `OFFSET=-1`.
- A float value is printed as the shortest decimal (1 to 9 significant digits)
  that converts back to the same single-precision value, always with a decimal
  point: `RATE = 2.5` prints as `RATE=2.5`, `RATE = 3.0` as `RATE=3.0`.
- A float is never written with an exponent: `RATE = 1.0e10` prints as
  `RATE=10000000000.0`, and `TINY = 1.0e-7` as `TINY=0.0000001`.
- A negative zero prints as `0.0`.

### Ordering

Every row order is fixed:

- **Tree order** of instances: depth-first pre-order from `(top)`, children in
  slot order. This is also ascending VAR block address.
- Images: ascending image number, which is ascending address.
- Names compare by byte value (ordinal), never by locale.

Each table below states its sort keys.

---

## File skeleton

```
<header>
=== SUMMARY ===
=== OBJECT TREE ===
=== MEMORY LAYOUT ===
=== OBJECT DETAILS ===
=== ADDRESS INDEX ===
=== SYMBOL INDEX ===
```

The six sections always appear, in this order. A map written by a build with
`-u` has a seventh after them, `=== REMOVED ===`; a build without `-u`
never writes it, and its map is as it was.

## Header

```
================================================================================
PNut-Fusion Memory Map: <top source file name>
Spin2_v<language version>
Generated: <ISO 8601 UTC timestamp>
================================================================================

```

The rules are 80 `=`. The language version is the top file's `{Spin2_vNN}`
version. `Generated:` is the only line two compiles of the same source differ
on; **tools comparing maps, and the conformance test for the worked example,
skip it** (`--cache-verify` does the same).

## `=== SUMMARY ===`

```
=== SUMMARY ===

  <sentence>

  Code/DAT bytes  <n>
  VAR bytes       <n>
  Total bytes     <n>
  Hub base        <address>

  <legend: 7 fixed lines>

```

### The sentence

With `D` = number of `OBJ` declarations, `N` = instances, `I` = images and `S` =
images used by more than one instance. `D` counts declarations as written in
source: each name declared in an `OBJ` block, in each distinct source file of
the program, counts once, however many instances it produces.

For a Spin program with at least one `OBJ` declaration:

```
  The top object and <D> OBJ declaration[s] became <N> instance[s], built from <I> image[s]; <shared>.
```

For a Spin program with none:

```
  The top object became 1 instance, built from 1 image; no image is shared.
```

`[s]` is present when the preceding number is not 1. `<shared>` is:

| `S` | Text |
|---|---|
| 0 | `no image is shared` |
| 1 | `1 image is shared by more than one instance` |
| 2 or more | `<S> images are shared by more than one instance` |

For a PASM-only program (see PASM-only programs):

```
  This PASM-only program is 1 image with no objects, so it has no instances and no VAR.
```

### Totals

`Code/DAT bytes` is the image length: every image plus its padding. `VAR bytes`
is the sum of every instance's VAR block, `0` for a PASM-only program.
`Total bytes` is their sum. `Hub base` is the image's offset in the `.bin`
written by the same compile (see Addresses), as an address token. Labels are
padded to 16 characters; the three byte counts are right-aligned to the width of
the `Total bytes` number, and the hub base address starts in the same column as
the widest count.

### Legend

These seven lines are fixed text, printed exactly:

```
  image       compiled code and DAT, shared by every instance that uses it
  instance    the top object, or one OBJ declaration or array element below it
  shared DAT  an image holds its DAT once; all of its instances use the same bytes
  own VAR     each instance has its own VAR block; the first long of it is reserved
  #n          image number: #1 is the top object, the rest ascend in address order
  path        instance name: (top) A A.LEAF D[1] A.D[1].LEAF; D[0..4] means D[0] to D[4]
  address     offset from the first byte of the top object image; hub address = address + hub base
```

## `=== OBJECT TREE ===`

One row per instance, array elements included, in tree order.

```
  Instance       Image  Source            Overrides
  -------------  -----  ----------------  ---------
  (top)          #1     map_demo.spin2    -
    LED[0]       #2     demo_led.spin2    -
      LEFT.LOG   #4     demo_buf.spin2    SIZE=4
```

| Column | Content |
|---|---|
| `Instance` | two spaces per nesting depth (`(top)` is depth 0), then the full path |
| `Image` | the image this instance runs |
| `Source` | the instance's source file |
| `Overrides` | the declaration's overrides, or `-` |

The indentation is inside the `Instance` cell and counts toward its width; a
whitespace split still yields the path as one token.

For a PASM-only program the section holds `  (none)`.

## `=== MEMORY LAYOUT ===`

One walk through memory in ascending address: the images, then the VAR blocks
that follow them. Two titled tables.

```
  Images
  Range          Size  Image  Source            Instances
  -------------  ----  -----  ----------------  ------------------
  $00074-$00092    31  #2     demo_led.spin2    LED[0..2]

  VAR blocks
  Range          Size  Image  Instance
  -------------  ----  -----  ---------
  $00124-$0012B     8  #2     LED[0]

```

### Images

One row per image, ascending address.

| Column | Content |
|---|---|
| `Range` | first and last byte of the image, padding excluded |
| `Size` | image size in bytes |
| `Image` | image number |
| `Source` | source file of the instances using it; when more than one file compiled to these bytes, the distinct names as a list in ordinal order |
| `Instances` | every instance using the image, as a list in tree order with array runs; `-` for a PASM-only program |

The gap between one image's last byte and the next image's first byte is its
long-alignment padding, 0 to 3 bytes. The images and their padding cover
`$00000` up to `Code/DAT bytes` exactly.

### VAR blocks

One row per instance, in tree order (which is ascending address).

| Column | Content |
|---|---|
| `Range` | first and last byte of the instance's own VAR block, reserved long included |
| `Size` | block size in bytes, a multiple of 4, at least 4 |
| `Image` | the image this instance runs |
| `Instance` | the instance path |

The blocks are contiguous: the first starts at `Code/DAT bytes`, and together
they cover exactly `VAR bytes`. The table is omitted for a PASM-only program.

## `=== OBJECT DETAILS ===`

One block per image, ascending image number:

```
--- #<n> <source> ---

  <sub-table>

  <sub-table>

```

The heading's `<source>` is the same cell as the image's `Source` in `MEMORY
LAYOUT`. The heading is followed by a blank line; each sub-table is followed by
a blank line; the last one's blank line is also the section's closing blank line.
Sub-tables appear in this order, each only when it has rows:
`Methods`, `DAT`, `PASM labels`, `Inline PASM`, `Child slots`, `VAR`.

Everything but `VAR` belongs to the image and is printed once, whatever the
number of instances using it. `VAR` holds one group of rows per instance.

Instances sharing an image can know its bytes by different names (see Shared
images with different symbols). `Methods`, `DAT`, `PASM labels` and `Inline
PASM` therefore list every **distinct** row gathered from all instances using
the image: two rows are the same row only when every cell is the same.

### Methods

```
  Methods
  Name    Offset   Address
  ------  -------  -------
  TOGGLE  +$00008  $0007C
```

| Column | Content |
|---|---|
| `Name` | method name (`PUB` and `PRI`) |
| `Offset` | entry point relative to the image base, read from the image's method table |
| `Address` | image base + offset |

Sorted by address, then name. Every Spin image has at least one method, so this
table is always present for a Spin program.

### DAT

```
  DAT
  Type  Name    Offset   Address
  ----  ------  -------  -------
  BYTE  BUFFER  +$00008  $000BC
```

DAT labels assembled in hub mode: every DAT label not under an `ORG`.

| Column | Content |
|---|---|
| `Type` | the label's data type: `BYTE`, `WORD`, `LONG` or `STRUCT` |
| `Name` | label name |
| `Offset` | position of the labelled bytes relative to the image base |
| `Address` | image base + offset |

Sorted by offset, then name. The offsets are this image's own: forks whose DAT
layouts differ show different offsets in their own blocks.

### PASM labels

```
  PASM labels
  Name   Cog   Offset   Address
  -----  ----  -------  -------
  BLINK  $000  +$0003A  $0003A
```

Cog-mode DAT labels (after `ORG`).

| Column | Content |
|---|---|
| `Name` | label name |
| `Cog` | the cog address the label was assembled at |
| `Offset` | where the labelled bytes sit in the image, relative to the image base |
| `Address` | image base + offset |

Sorted by offset, then name.

A local label (`.name` or `:name`) is listed as its name, `'` and the four-digit
number of its scope: `.loc` prints as `LOC'0002`. Inline PASM labels print the
same way.

### Inline PASM

```
  Inline PASM
  Name  Cog   Offset   Address
  ----  ----  -------  -------
  FLIP  $000  +$00016  $0008A
```

Labels inside `ORG` … `END` blocks within methods. Columns and sort as `PASM
labels`; `Offset` locates the labelled instruction inside the method's bytes in
the image. The same name may appear on more than one row when different methods
use it; the offsets tell them apart.

A label inside an `ORGH` … `END` inline block runs in hub mode, not cog mode, so
it has no cog address: its `Cog` cell is `-` and `Offset` is relative to the
image base, the same as a `DAT` or `PASM labels` offset:

```
  Inline PASM
  Name   Cog  Offset   Address
  -----  ---  -------  -------
  WAIT1  -    +$00042  $000C6
```

### Child slots

```
  Child slots
  Slot  Name    Image  VAR
  ----  ------  -----  -------
  0     LED[0]  #2     +$00008
```

The image's object table: one row per slot, in slot order. An array declaration
takes one slot per element.

| Column | Content |
|---|---|
| `Slot` | slot index, decimal from 0 |
| `Name` | the declared name, with `[index]` for an array element; when instances using this image were compiled from differently named declarations, the distinct names as a list in ordinal order |
| `Image` | the image the slot's child runs |
| `VAR` | the child's VAR block offset from this instance's VAR base |

These values are bytes of the image, so every instance using the image has the
same slot table. For each instance `P` using this image, the child in slot `k`
has its VAR block at `P`'s VAR base plus slot `k`'s `VAR` offset.

### VAR

```
  VAR
  Instance  Type  Name   Size  Offset   Address
  --------  ----  -----  ----  -------  -------
  LEFT      LONG  SPEED     4  +$00004  $00140
  LEFT      WORD  LIMIT     2  +$00008  $00144
```

One row per VAR symbol of each instance using this image.

| Column | Content |
|---|---|
| `Instance` | the instance that owns this copy |
| `Type` | `BYTE`, `WORD`, `LONG`, `STRUCT`, `^BYTE`, `^WORD`, `^LONG` or `^STRUCT` |
| `Name` | symbol name |
| `Size` | bytes the symbol occupies: element size × element count |
| `Offset` | relative to that instance's VAR base; the first symbol is at `+$00004` |
| `Address` | the instance's VAR base + offset |

Sorted by instance in tree order, then offset, then name. Instances using one
image can have different VAR layouts when an override changes only VAR sizes,
so each instance's rows are that instance's own. Instances with no VAR symbols
contribute no rows; their VAR blocks still appear in `MEMORY LAYOUT`.

## `=== ADDRESS INDEX ===`

Reverse lookup: holding an address, find the row with the greatest address not
above it.

```
  Address  Type    Owner      Name
  -------  ------  ---------  -------
  $00074   IMAGE   #2         (start)
  $0007C   METHOD  #2         TOGGLE
  $00124   VAR     LED[0]     (start)
  $00128   VAR     LED[0]     STATE
```

| Column | Content |
|---|---|
| `Address` | absolute address |
| `Type` | `IMAGE`, `METHOD`, `DAT`, `PASM`, `INLINE` or `VAR` |
| `Owner` | image number for `IMAGE`, `METHOD`, `DAT`, `PASM` and `INLINE` rows; instance path for `VAR` rows |
| `Name` | symbol name, or `(start)` for the first byte of an image or a VAR block |

Rows: one `IMAGE (start)` row per image, one row per `Methods`, `DAT`, `PASM
labels` and `Inline PASM` row in `OBJECT DETAILS`, one `VAR (start)` row per VAR
block, and one row per `VAR` row in `OBJECT DETAILS`.

Sorted by address; then type in the order `IMAGE`, `METHOD`, `DAT`, `PASM`,
`INLINE`, `VAR`; then `(start)` before any name, names ordinal; then owner
(image number ascending, paths in tree order).

## `=== SYMBOL INDEX ===`

Forward lookup: holding a name, find every address it has.

```
  Symbol   Type    Owner      Address
  -------  ------  ---------  -------
  PUT      METHOD  #4         $000C4
  PUT      METHOD  #5         $00104
```

One row per `Methods`, `DAT`, `PASM labels`, `Inline PASM` and `VAR` row in
`OBJECT DETAILS`; columns as in `ADDRESS INDEX` (types `METHOD`, `DAT`, `PASM`,
`INLINE`, `VAR`). Sorted by symbol (ordinal), then address, then type in the
order above, then owner. A name held by several images or instances lands on
adjacent rows, in address order.

## `=== REMOVED ===`

Written only when the build was made with `-u`; it is the last section. The
other sections describe the program that was built, with what removal left out
already gone, and this one lists what was left out.

```
  Kind    Name    Source
  ------  ------  ------------
  OBJECT  SPARE   top.spin2:3
  VAR     UNUSED  top.spin2:6
  METHOD  HELPER  top.spin2:11
  DAT     -       top.spin2:14
```

| Column | Content |
|---|---|
| `Kind` | `METHOD`, `OBJECT` (an `OBJ` line whose object nothing calls, and everything below it), `VAR` or `DAT` (a DAT region); or `REACHED`, a run-time access to a `VAR` statement or DAT region that was kept whole beside something removed |
| `Name` | the method, `OBJ` or variable name; `-` for a DAT region, which has none; for `REACHED`, the reason of the access, `of`, and the unit with its first line (`run-time index of VAR statement at top.spin2:1`) |
| `Source` | the declaring file, written as in a `Source` cell, a colon, and the line where it begins; for `REACHED`, the place of the access |

The removed items come first, in the order of file, then line, and the `REACHED` rows follow them in the order of the units. A build with nothing removed and no
`REACHED` row, and a build to which removal was not applied (a program with no `PUB`, or one that
reads `$` outside DAT), holds the single line `  (none)`.

---

## Arrays

An array declaration `d[n]` is `n` slots in its parent's object table and `n`
instances, `D[0]` to `D[n-1]`. All elements share one source file and one set
of overrides, so they always run one image. Each element has its own VAR block,
and elements are laid out in index order.

What prints:

- `OBJECT TREE`: one row per element.
- `MEMORY LAYOUT`: the image's `Instances` cell holds the run, `D[0..n-1]`; the
  VAR blocks table has one row per element.
- `OBJECT DETAILS`: one `Child slots` row per element; one group of `VAR` rows
  per element.
- A declaration inside an array element's object produces one instance per
  element: `M[0].LEAF`, `M[1].LEAF`.

A 255-element array therefore prints 255 tree rows and 255 VAR block rows. Every
element's VAR address is a distinct fact, and the map states each one.

## Shared images and forks

- **Identical copies.** `left : "demo_motor"` and `right : "demo_motor"` produce
  one image used by `LEFT,RIGHT`: one `Methods` table, one method address,
  two VAR blocks, two groups of VAR rows.
- **Forks.** An override that changes the image's bytes produces separate
  images from one source file. Each image's block holds its own method offsets,
  DAT offsets and labels: in the worked example `#4` and `#5` are both
  `demo_buf.spin2`, and `TAIL` is at `+$0000C` in one and `+$00028` in the other.
- **VAR-only differences.** When an override changes only VAR sizes and no
  code depends on the difference, the instances share one image but their VAR
  blocks differ in size, and each instance's `VAR` rows show its own sizes.
- **Nested instances of a shared image.** Children of instances that share an
  image are separate instances too (`LEFT.LOG`, `RIGHT.LOG`), with separate VAR
  blocks, and usually share their own image.

### Shared images with different symbols

The compiler merges objects by their bytes, not by their names. Labels, method
names and VAR names are not stored in the image, so instances whose symbols
differ still share one image when the bytes match. The image's details then
list every distinct name and offset its instances use.

`lab.spin2` places `l2` after `K` bytes; `other.spin2` has the same bytes under
other names:

```spin2
' lab.spin2
CON K = 1
DAT
l1  BYTE  0[K]
l2  BYTE  0[4-K]
PUB get() : head
  head := l1
```

```spin2
' other.spin2
DAT
first   BYTE  0[1]
rest    BYTE  0[3]
PUB get() : head
  head := first
```

Declared as `a : "lab" | K = 1`, `b : "lab" | K = 3` and `c : "other"`, all three
compile to the same 18 bytes:

```
  Images
  Range          Size  Image  Source                 Instances
  -------------  ----  -----  ---------------------  ---------
  $00030-$00041    18  #2     lab.spin2,other.spin2  A,B,C
```

```
  DAT
  Type  Name   Offset   Address
  ----  -----  -------  -------
  BYTE  FIRST  +$00008  $00038
  BYTE  L1     +$00008  $00038
  BYTE  L2     +$00009  $00039
  BYTE  REST   +$00009  $00039
  BYTE  L2     +$0000B  $0003B
```

`L2` appears twice because `A` and `B` put it at different offsets; `FIRST` and
`L1` name the same byte. `GET` is one `Methods` row: every instance has it at the
same offset. Both indexes carry the same distinct rows.

## PASM-only programs

A top file with no `PUB` compiles in PASM mode: the image is its DAT bytes with
no object header, no methods, no child objects and no VAR.

- `SUMMARY` prints the PASM-only sentence, `VAR bytes 0`, and the hub base,
  `$00000` unless a clock setting or `-d` puts code before the image.
- `OBJECT TREE` holds `  (none)`.
- `MEMORY LAYOUT` has one Images row for `#1`, with `Instances` `-`, and no VAR
  blocks table.
- `OBJECT DETAILS` has the `#1` block with `DAT` and `PASM labels` as present.
- The indexes hold the `IMAGE (start)` row and the label rows.

A cog label's `Offset` keeps all of its 20 bits, so in a PASM image larger than
`$40000` bytes a cog label past that point prints its true offset, and the map
is written as it is for a small image.

## Cache parity

A build with the object cache (`-C`), cold or warm, writes the same map as a
build without it, byte for byte apart from `Generated:`. The layout is read from
the final image, which is identical either way. `--cache-verify` compiles both
ways and fails when the maps differ. This holds on both chips: a P1 entry keeps
what the map reads of each object (its methods, names, variables and clock), and
the warm map of a P1 program is compared with the cold one in
`internal/cli/p1cache_test.go` and `internal/p1/program/cache_test.go`.

---

## Worked example

Four source files in one directory. The same files are kept in the repository
under `testdata/p2/MAP-tests/spec-example/`, where a test compiles them and
compares the map with the `map_demo.map` kept beside them, which is the text
below. The program
has an `OBJ` array of three
elements, two identical copies of an object that declares a child of its own,
and a fork whose override changes a DAT layout; it has hub DAT, a cog-mode PASM
label and an inline PASM label.

`map_demo.spin2`:

```spin2
{Spin2_v55}
' map_demo: an OBJ array, two identical copies, and a DAT-layout fork

VAR long ticks

OBJ
  led[3] : "demo_led"
  left   : "demo_motor"
  right  : "demo_motor"
  trace  : "demo_buf" | SIZE = 32

PUB main() | i
  coginit(NEWCOG, @blink, 0)
  repeat
    repeat i from 0 to 2
      led[i].toggle()
    left.go(1)
    right.go(-1)
    trace.put(ticks++)

DAT
version BYTE    1, 0
        org     0
blink   drvnot  #56
        waitx   ##10_000_000
        jmp     #blink
```

`demo_led.spin2`:

```spin2
' demo_led: every element of an OBJ array shares this image
CON PIN = 56

VAR byte state

PUB toggle()
  state := !state
  org
flip    drvnot  #PIN
  end
```

`demo_motor.spin2`:

```spin2
' demo_motor: declared twice with no overrides, so both copies share one image
CON GAIN = 1

VAR long speed
    word limit

OBJ log : "demo_buf" | SIZE = 4

PUB go(delta)
  speed += delta * GAIN
  log.put(speed)
```

`demo_buf.spin2`:

```spin2
' demo_buf: SIZE sets the DAT layout, so a different SIZE forks the image
CON SIZE = 8

VAR long count

DAT
buffer  BYTE    0[SIZE]
tail    LONG    0

PUB put(value)
  tail := value
  buffer[count] := value
  count := (count + 1) // SIZE
```

Compiled with:

```
pnuts -m map_demo.spin2
```

`map_demo.map` (the `Generated:` value varies; the hub base is that of a build
without `-d`):

```
================================================================================
PNut-Fusion Memory Map: map_demo.spin2
Spin2_v55
Generated: 2026-09-16T20:00:00.000Z
================================================================================

=== SUMMARY ===

  The top object and 5 OBJ declarations became 9 instances, built from 5 images; 3 images are shared by more than one instance.

  Code/DAT bytes  284
  VAR bytes        80
  Total bytes     364
  Hub base        $01888

  image       compiled code and DAT, shared by every instance that uses it
  instance    the top object, or one OBJ declaration or array element below it
  shared DAT  an image holds its DAT once; all of its instances use the same bytes
  own VAR     each instance has its own VAR block; the first long of it is reserved
  #n          image number: #1 is the top object, the rest ascend in address order
  path        instance name: (top) A A.LEAF D[1] A.D[1].LEAF; D[0..4] means D[0] to D[4]
  address     offset from the first byte of the top object image; hub address = address + hub base

=== OBJECT TREE ===

  Instance       Image  Source            Overrides
  -------------  -----  ----------------  ---------
  (top)          #1     map_demo.spin2    -
    LED[0]       #2     demo_led.spin2    -
    LED[1]       #2     demo_led.spin2    -
    LED[2]       #2     demo_led.spin2    -
    LEFT         #3     demo_motor.spin2  -
      LEFT.LOG   #4     demo_buf.spin2    SIZE=4
    RIGHT        #3     demo_motor.spin2  -
      RIGHT.LOG  #4     demo_buf.spin2    SIZE=4
    TRACE        #5     demo_buf.spin2    SIZE=32

=== MEMORY LAYOUT ===

  Images
  Range          Size  Image  Source            Instances
  -------------  ----  -----  ----------------  ------------------
  $00000-$00071   114  #1     map_demo.spin2    (top)
  $00074-$00092    31  #2     demo_led.spin2    LED[0..2]
  $00094-$000B0    29  #3     demo_motor.spin2  LEFT,RIGHT
  $000B4-$000D7    36  #4     demo_buf.spin2    LEFT.LOG,RIGHT.LOG
  $000D8-$00118    65  #5     demo_buf.spin2    TRACE

  VAR blocks
  Range          Size  Image  Instance
  -------------  ----  -----  ---------
  $0011C-$00123     8  #1     (top)
  $00124-$0012B     8  #2     LED[0]
  $0012C-$00133     8  #2     LED[1]
  $00134-$0013B     8  #2     LED[2]
  $0013C-$00147    12  #3     LEFT
  $00148-$0014F     8  #4     LEFT.LOG
  $00150-$0015B    12  #3     RIGHT
  $0015C-$00163     8  #4     RIGHT.LOG
  $00164-$0016B     8  #5     TRACE

=== OBJECT DETAILS ===

--- #1 map_demo.spin2 ---

  Methods
  Name  Offset   Address
  ----  -------  -------
  MAIN  +$0004A  $0004A

  DAT
  Type  Name     Offset   Address
  ----  -------  -------  -------
  BYTE  VERSION  +$00038  $00038

  PASM labels
  Name   Cog   Offset   Address
  -----  ----  -------  -------
  BLINK  $000  +$0003A  $0003A

  Child slots
  Slot  Name    Image  VAR
  ----  ------  -----  -------
  0     LED[0]  #2     +$00008
  1     LED[1]  #2     +$00010
  2     LED[2]  #2     +$00018
  3     LEFT    #3     +$00020
  4     RIGHT   #3     +$00034
  5     TRACE   #5     +$00048

  VAR
  Instance  Type  Name   Size  Offset   Address
  --------  ----  -----  ----  -------  -------
  (top)     LONG  TICKS     4  +$00004  $00120

--- #2 demo_led.spin2 ---

  Methods
  Name    Offset   Address
  ------  -------  -------
  TOGGLE  +$00008  $0007C

  Inline PASM
  Name  Cog   Offset   Address
  ----  ----  -------  -------
  FLIP  $000  +$00016  $0008A

  VAR
  Instance  Type  Name   Size  Offset   Address
  --------  ----  -----  ----  -------  -------
  LED[0]    BYTE  STATE     1  +$00004  $00128
  LED[1]    BYTE  STATE     1  +$00004  $00130
  LED[2]    BYTE  STATE     1  +$00004  $00138

--- #3 demo_motor.spin2 ---

  Methods
  Name  Offset   Address
  ----  -------  -------
  GO    +$00010  $000A4

  Child slots
  Slot  Name  Image  VAR
  ----  ----  -----  -------
  0     LOG   #4     +$0000C

  VAR
  Instance  Type  Name   Size  Offset   Address
  --------  ----  -----  ----  -------  -------
  LEFT      LONG  SPEED     4  +$00004  $00140
  LEFT      WORD  LIMIT     2  +$00008  $00144
  RIGHT     LONG  SPEED     4  +$00004  $00154
  RIGHT     WORD  LIMIT     2  +$00008  $00158

--- #4 demo_buf.spin2 ---

  Methods
  Name  Offset   Address
  ----  -------  -------
  PUT   +$00010  $000C4

  DAT
  Type  Name    Offset   Address
  ----  ------  -------  -------
  BYTE  BUFFER  +$00008  $000BC
  LONG  TAIL    +$0000C  $000C0

  VAR
  Instance   Type  Name   Size  Offset   Address
  ---------  ----  -----  ----  -------  -------
  LEFT.LOG   LONG  COUNT     4  +$00004  $0014C
  RIGHT.LOG  LONG  COUNT     4  +$00004  $00160

--- #5 demo_buf.spin2 ---

  Methods
  Name  Offset   Address
  ----  -------  -------
  PUT   +$0002C  $00104

  DAT
  Type  Name    Offset   Address
  ----  ------  -------  -------
  BYTE  BUFFER  +$00008  $000E0
  LONG  TAIL    +$00028  $00100

  VAR
  Instance  Type  Name   Size  Offset   Address
  --------  ----  -----  ----  -------  -------
  TRACE     LONG  COUNT     4  +$00004  $00168

=== ADDRESS INDEX ===

  Address  Type    Owner      Name
  -------  ------  ---------  -------
  $00000   IMAGE   #1         (start)
  $00038   DAT     #1         VERSION
  $0003A   PASM    #1         BLINK
  $0004A   METHOD  #1         MAIN
  $00074   IMAGE   #2         (start)
  $0007C   METHOD  #2         TOGGLE
  $0008A   INLINE  #2         FLIP
  $00094   IMAGE   #3         (start)
  $000A4   METHOD  #3         GO
  $000B4   IMAGE   #4         (start)
  $000BC   DAT     #4         BUFFER
  $000C0   DAT     #4         TAIL
  $000C4   METHOD  #4         PUT
  $000D8   IMAGE   #5         (start)
  $000E0   DAT     #5         BUFFER
  $00100   DAT     #5         TAIL
  $00104   METHOD  #5         PUT
  $0011C   VAR     (top)      (start)
  $00120   VAR     (top)      TICKS
  $00124   VAR     LED[0]     (start)
  $00128   VAR     LED[0]     STATE
  $0012C   VAR     LED[1]     (start)
  $00130   VAR     LED[1]     STATE
  $00134   VAR     LED[2]     (start)
  $00138   VAR     LED[2]     STATE
  $0013C   VAR     LEFT       (start)
  $00140   VAR     LEFT       SPEED
  $00144   VAR     LEFT       LIMIT
  $00148   VAR     LEFT.LOG   (start)
  $0014C   VAR     LEFT.LOG   COUNT
  $00150   VAR     RIGHT      (start)
  $00154   VAR     RIGHT      SPEED
  $00158   VAR     RIGHT      LIMIT
  $0015C   VAR     RIGHT.LOG  (start)
  $00160   VAR     RIGHT.LOG  COUNT
  $00164   VAR     TRACE      (start)
  $00168   VAR     TRACE      COUNT

=== SYMBOL INDEX ===

  Symbol   Type    Owner      Address
  -------  ------  ---------  -------
  BLINK    PASM    #1         $0003A
  BUFFER   DAT     #4         $000BC
  BUFFER   DAT     #5         $000E0
  COUNT    VAR     LEFT.LOG   $0014C
  COUNT    VAR     RIGHT.LOG  $00160
  COUNT    VAR     TRACE      $00168
  FLIP     INLINE  #2         $0008A
  GO       METHOD  #3         $000A4
  LIMIT    VAR     LEFT       $00144
  LIMIT    VAR     RIGHT      $00158
  MAIN     METHOD  #1         $0004A
  PUT      METHOD  #4         $000C4
  PUT      METHOD  #5         $00104
  SPEED    VAR     LEFT       $00140
  SPEED    VAR     RIGHT      $00154
  STATE    VAR     LED[0]     $00128
  STATE    VAR     LED[1]     $00130
  STATE    VAR     LED[2]     $00138
  TAIL     DAT     #4         $000C0
  TAIL     DAT     #5         $00100
  TICKS    VAR     (top)      $00120
  TOGGLE   METHOD  #2         $0007C
  VERSION  DAT     #1         $00038

```

### Reading the example

- **Declarations to instances.** `map_demo.spin2` declares four objects and
  `demo_motor.spin2` one: 5 declarations. `led[3]` gives three instances, and
  `log` gives one under each of `LEFT` and `RIGHT`; with the top, 9 instances.
- **The array.** `LED[0..2]` run image `#2`, 31 bytes at `$00074`. Each element
  has its own 8-byte VAR block (the reserved long, then `STATE` at `+$00004`)
  at `$00124`, `$0012C` and `$00134`.
- **Identical copies.** `LEFT` and `RIGHT` share `#3`: `GO` has one address,
  `$000A4`. Their VAR blocks are 12 bytes: `SPEED` at `+$00004`, `LIMIT` at
  `+$00008`, 10 bytes padded to 12.
- **Nested VAR.** `#3`'s slot 0 holds `LOG` with VAR offset `+$0000C`, so
  `LEFT.LOG` starts at `$0013C` + `$C` = `$00148` and `RIGHT.LOG` at `$00150` +
  `$C` = `$0015C`. Both run `#4`.
- **The fork.** `TRACE` declares `SIZE = 32`; `LOG` declares `SIZE = 4`. The
  32-byte buffer moves `TAIL` and the method entry, so `demo_buf.spin2` is two
  images: `#4` (36 bytes, `TAIL` at `+$0000C`) and `#5` (65 bytes, `TAIL` at
  `+$00028`).
- **Shared DAT.** `BUFFER` and `TAIL` of `#4` exist once, at `$000BC` and
  `$000C0`: `LEFT.LOG` and `RIGHT.LOG` write the same buffer. `TRACE` has its
  own, in `#5`.
- **Labels.** `BLINK` was assembled at cog address `$000` and its bytes sit at
  `$0003A`, after the two `VERSION` bytes. `FLIP` is at cog `$000` in its inline
  block, and its instruction sits at `$0008A`, inside `TOGGLE`'s code.
- **Padding.** Image `#2` ends at `$00092` and `#3` starts at `$00094`: one
  byte of padding. The images and padding end at `$0011B`, so the first VAR
  block starts at `$0011C`, and `Code/DAT bytes` is 284.
- **Hub base.** The image starts `$01888` bytes into `map_demo.bin`, after the
  interpreter, so `MAIN` runs at hub `$0004A` + `$01888` = `$018D2`. A `-d`
  build of the same source prints a different hub base.

---

## The P1 map

A `.spin` program gets the same map: the same header, the same six sections in
the same order, the same tables with the same columns and sort orders, and the
same rules for lines, cells, tokens and paths. Everything above holds unless
this section says otherwise. A P1 map is written by `-m` and its tree printed by
`-t`, exactly as a P2 one is. The facts differ because the P1 image differs:

| | P2 map | P1 map |
|---|---|---|
| Second header line | `Spin2_v<NN>`, the top file's language version | `Spin1` |
| Hub base | where the interpreter, the debugger or the clock code ends | always `$00010`, the 16-byte header every P1 image starts with |
| Stack | none | a `Stack base` line in `SUMMARY` and a `Stack` table in `MEMORY LAYOUT` |
| First long of a VAR block | reserved: the first symbol is at `+$00004` | not reserved: the first symbol is at `+$00000` |
| Size of a VAR block | at least 4 bytes | a multiple of 4, and 0 for an object with no VAR |
| Order of VAR symbols in a block | the order declared | longs, then words, then bytes, each in the order declared |
| `OBJECT TREE` columns | `Instance`, `Image`, `Source`, `Overrides` | `Instance`, `Image`, `Source`: an `OBJ` line has no overrides |
| `Inline PASM` tables, `STRUCT` and `^` types | present | none: P1 has neither |
| `Type` of a `DAT` or `VAR` row | `BYTE`, `WORD`, `LONG`, `STRUCT`, with `^` for a pointer | `BYTE`, `WORD` or `LONG` |
| PASM-only program | a top file with no `PUB` | none: a P1 top file needs a `PUB` |

The `own VAR` line of the legend is one clause shorter, since no first long is
reserved: `each instance has its own VAR block`. The other six legend lines are
the same.

### Addresses and the stack

A P1 image is a header, the program, the variables and the stack. The map's
addresses are, as for P2, offsets from the first byte of the top object, which
starts at hub `$00010`:

| Hub address | Map address | What is there |
|---|---|---|
| `$00000` | | the 16-byte header: the clock frequency and mode, a checksum, and five words the interpreter starts from |
| `$00010` | `$00000` | the images, `Code/DAT bytes` in all |
| after the images | `Code/DAT bytes` | the VAR blocks, `VAR bytes` in all |
| the 8 bytes after them | | two stack frames: an `.eeprom` image holds `FF FF F9 FF` twice there, and a `.binary` image has no such bytes |
| after the frames | `Stack base` | the stack |

`Stack base` is `Code/DAT bytes` + `VAR bytes` + 8. It is where the stack
starts: the interpreter starts its stack at the end of the VAR blocks plus those
8 bytes. The room kept there is the stack requirement: 16 longs, or `_STACK` plus
`_FREE` when the program sets them, and at most `$2000` longs. The `Stack` table
shows it as a range of that many bytes, named `STACK`; a requirement of 0 or less
shows `-` for the range. The stack is not part of the image, so `Total bytes`
does not count it.

### Variables

Each instance has a VAR block of its own, as in P2, but the first symbol of a
block is at `+$00000`: there is no reserved long. The block holds the
object's own variables, longs first, then words, then bytes, padded to a multiple
of 4. The blocks of an instance's children follow its own, so the `VAR` offset of
a child slot is at least the size of its parent's own block.

An object with no VAR has a block of 0 bytes. Its row in `VAR blocks` shows `-`
for the range and `0` for the size, it has no `VAR` rows, and its `(start)` row is
not in `ADDRESS INDEX`, since a block of no bytes has no address of its own.

### Images and the distiller

The images are what the final image holds, as in P2: an image is one object whose
code the tables of the instances point at. The compiler's distiller has already
removed the duplicate objects from that image before the map is made, and it
compares bytes. Two files that compile to the same bytes are one image, shared
by their instances, and the image's `Source` cell lists both file names, in
ordinal order. The same file named by two parents is also one image.

The `Source` of an instance is the file name its `OBJ` line gives, with `.spin`
added when the name holds no `.spin`. `-t` prints the same names as the map's
`OBJECT TREE`, and `--openspin -t` prints the same names too.

### Labels

A DAT label has a place in the image and, when the DAT is assembled for a cog, an
address in the cog. The labels are listed as P2's are:

| Where the label is | Table | `Cog` |
|---|---|---|
| in DAT before any `ORG` or `ORGX` line, and not a `RES` | `DAT`, with the type of its line | |
| after an `ORG` line, or on a `RES` line | `PASM labels` | the label's long address in the cog |
| after an `ORGX` line | `PASM labels` | `-`: the code runs from the hub |

A local label, the kind written `:name`, has no name of its own once the compiler
has made it unique, and is not listed, unlike on P2.

### Worked example

Five source files in one directory. The same files are kept in the repository
under `testdata/p1/MAPS/spec-example/`, where a test compiles them and
compares the map with the `map_demo.map` kept beside them, which is the text
below. The program
has an `OBJ` array of three elements, two identical copies of an object that
declares a child of its own, and a second file that compiles to the same bytes as
that child, so that the two are one image. The top object has a hub DAT label and
a cog PASM label, and the child has no VAR at all.

`map_demo.spin`:

```spin
{ map_demo: an OBJ array, two identical copies, and two files that compile to one image }
CON
  _clkmode = xtal1 + pll16x
  _xinfreq = 5_000_000

VAR
  byte  flag
  long  ticks
  word  count

OBJ
  led[3] : "demo_led"
  left   : "demo_motor"
  right  : "demo_motor"
  trace  : "demo_twin"

PUB main | i
  cognew(@blink, 0)
  repeat
    repeat i from 0 to 2
      led[i].toggle
    left.go(1)
    right.go(-1)
    trace.put(ticks++)

DAT
version byte    1, 0
        org     0
blink   mov     dira, #1
        xor     outa, #1
        jmp     #blink
```

`demo_led.spin`:

```spin
{ demo_led: every element of an OBJ array shares this image }
VAR
  byte  state

PUB toggle
  state := !state
```

`demo_motor.spin`:

```spin
{ demo_motor: declared twice, so both copies share one image }
VAR
  long  speed
  word  limit

OBJ
  log : "demo_buf"

PUB go(delta)
  speed += delta
  log.put(speed)
```

`demo_buf.spin`:

```spin
{ demo_buf: no VAR at all, so each instance's VAR block is empty }
DAT
buffer  byte    0[8]
tail    long    0

PUB put(value)
  tail := value
  buffer[0] := value
```

`demo_twin.spin`:

```spin
{ demo_twin: the same bytes as demo_buf under other names, so the two make one image }
DAT
store   byte    0[8]
last    long    0

PUB put(value)
  last := value
  store[0] := value
```

Compiled with:

```
pnuts -m map_demo.spin
```

`map_demo.map` as the P1 compile writes it (the `Generated:` value varies; the
hub base is always `$00010`):

```
================================================================================
PNut-Fusion Memory Map: map_demo.spin
Spin1
Generated: 2026-12-09T20:00:00.000Z
================================================================================

=== SUMMARY ===

  The top object and 5 OBJ declarations became 9 instances, built from 4 images; 3 images are shared by more than one instance.

  Code/DAT bytes  156
  VAR bytes        36
  Total bytes     192
  Hub base        $00010
  Stack base      $000C8

  image       compiled code and DAT, shared by every instance that uses it
  instance    the top object, or one OBJ declaration or array element below it
  shared DAT  an image holds its DAT once; all of its instances use the same bytes
  own VAR     each instance has its own VAR block
  #n          image number: #1 is the top object, the rest ascend in address order
  path        instance name: (top) A A.LEAF D[1] A.D[1].LEAF; D[0..4] means D[0] to D[4]
  address     offset from the first byte of the top object image; hub address = address + hub base

=== OBJECT TREE ===

  Instance       Image  Source
  -------------  -----  ---------------
  (top)          #1     map_demo.spin
    LED[0]       #2     demo_led.spin
    LED[1]       #2     demo_led.spin
    LED[2]       #2     demo_led.spin
    LEFT         #3     demo_motor.spin
      LEFT.LOG   #4     demo_buf.spin
    RIGHT        #3     demo_motor.spin
      RIGHT.LOG  #4     demo_buf.spin
    TRACE        #4     demo_twin.spin

=== MEMORY LAYOUT ===

  Images
  Range          Size  Image  Source                        Instances
  -------------  ----  -----  ----------------------------  ------------------------
  $00000-$00057    88  #1     map_demo.spin                 (top)
  $00058-$00067    16  #2     demo_led.spin                 LED[0..2]
  $00068-$0007F    24  #3     demo_motor.spin               LEFT,RIGHT
  $00080-$0009B    28  #4     demo_buf.spin,demo_twin.spin  LEFT.LOG,RIGHT.LOG,TRACE

  VAR blocks
  Range          Size  Image  Instance
  -------------  ----  -----  ---------
  $0009C-$000A3     8  #1     (top)
  $000A4-$000A7     4  #2     LED[0]
  $000A8-$000AB     4  #2     LED[1]
  $000AC-$000AF     4  #2     LED[2]
  $000B0-$000B7     8  #3     LEFT
  -                 0  #4     LEFT.LOG
  $000B8-$000BF     8  #3     RIGHT
  -                 0  #4     RIGHT.LOG
  -                 0  #4     TRACE

  Stack
  Range          Size  Name
  -------------  ----  -----
  $000C8-$00107    64  STACK

=== OBJECT DETAILS ===

--- #1 map_demo.spin ---

  Methods
  Name  Offset   Address
  ----  -------  -------
  MAIN  +$00030  $00030

  DAT
  Type  Name     Offset   Address
  ----  -------  -------  -------
  BYTE  VERSION  +$00020  $00020

  PASM labels
  Name   Cog   Offset   Address
  -----  ----  -------  -------
  BLINK  $000  +$00024  $00024

  Child slots
  Slot  Name    Image  VAR
  ----  ------  -----  -------
  0     LED[0]  #2     +$00008
  1     LED[1]  #2     +$0000C
  2     LED[2]  #2     +$00010
  3     LEFT    #3     +$00014
  4     RIGHT   #3     +$0001C
  5     TRACE   #4     +$00024

  VAR
  Instance  Type  Name   Size  Offset   Address
  --------  ----  -----  ----  -------  -------
  (top)     LONG  TICKS     4  +$00000  $0009C
  (top)     WORD  COUNT     2  +$00004  $000A0
  (top)     BYTE  FLAG      1  +$00006  $000A2

--- #2 demo_led.spin ---

  Methods
  Name    Offset   Address
  ------  -------  -------
  TOGGLE  +$00008  $00060

  VAR
  Instance  Type  Name   Size  Offset   Address
  --------  ----  -----  ----  -------  -------
  LED[0]    BYTE  STATE     1  +$00000  $000A4
  LED[1]    BYTE  STATE     1  +$00000  $000A8
  LED[2]    BYTE  STATE     1  +$00000  $000AC

--- #3 demo_motor.spin ---

  Methods
  Name  Offset   Address
  ----  -------  -------
  GO    +$0000C  $00074

  Child slots
  Slot  Name  Image  VAR
  ----  ----  -----  -------
  0     LOG   #4     +$00008

  VAR
  Instance  Type  Name   Size  Offset   Address
  --------  ----  -----  ----  -------  -------
  LEFT      LONG  SPEED     4  +$00000  $000B0
  LEFT      WORD  LIMIT     2  +$00004  $000B4
  RIGHT     LONG  SPEED     4  +$00000  $000B8
  RIGHT     WORD  LIMIT     2  +$00004  $000BC

--- #4 demo_buf.spin,demo_twin.spin ---

  Methods
  Name  Offset   Address
  ----  -------  -------
  PUT   +$00014  $00094

  DAT
  Type  Name    Offset   Address
  ----  ------  -------  -------
  BYTE  BUFFER  +$00008  $00088
  BYTE  STORE   +$00008  $00088
  LONG  LAST    +$00010  $00090
  LONG  TAIL    +$00010  $00090

=== ADDRESS INDEX ===

  Address  Type    Owner   Name
  -------  ------  ------  -------
  $00000   IMAGE   #1      (start)
  $00020   DAT     #1      VERSION
  $00024   PASM    #1      BLINK
  $00030   METHOD  #1      MAIN
  $00058   IMAGE   #2      (start)
  $00060   METHOD  #2      TOGGLE
  $00068   IMAGE   #3      (start)
  $00074   METHOD  #3      GO
  $00080   IMAGE   #4      (start)
  $00088   DAT     #4      BUFFER
  $00088   DAT     #4      STORE
  $00090   DAT     #4      LAST
  $00090   DAT     #4      TAIL
  $00094   METHOD  #4      PUT
  $0009C   VAR     (top)   (start)
  $0009C   VAR     (top)   TICKS
  $000A0   VAR     (top)   COUNT
  $000A2   VAR     (top)   FLAG
  $000A4   VAR     LED[0]  (start)
  $000A4   VAR     LED[0]  STATE
  $000A8   VAR     LED[1]  (start)
  $000A8   VAR     LED[1]  STATE
  $000AC   VAR     LED[2]  (start)
  $000AC   VAR     LED[2]  STATE
  $000B0   VAR     LEFT    (start)
  $000B0   VAR     LEFT    SPEED
  $000B4   VAR     LEFT    LIMIT
  $000B8   VAR     RIGHT   (start)
  $000B8   VAR     RIGHT   SPEED
  $000BC   VAR     RIGHT   LIMIT

=== SYMBOL INDEX ===

  Symbol   Type    Owner   Address
  -------  ------  ------  -------
  BLINK    PASM    #1      $00024
  BUFFER   DAT     #4      $00088
  COUNT    VAR     (top)   $000A0
  FLAG     VAR     (top)   $000A2
  GO       METHOD  #3      $00074
  LAST     DAT     #4      $00090
  LIMIT    VAR     LEFT    $000B4
  LIMIT    VAR     RIGHT   $000BC
  MAIN     METHOD  #1      $00030
  PUT      METHOD  #4      $00094
  SPEED    VAR     LEFT    $000B0
  SPEED    VAR     RIGHT   $000B8
  STATE    VAR     LED[0]  $000A4
  STATE    VAR     LED[1]  $000A8
  STATE    VAR     LED[2]  $000AC
  STORE    DAT     #4      $00088
  TAIL     DAT     #4      $00090
  TICKS    VAR     (top)   $0009C
  TOGGLE   METHOD  #2      $00060
  VERSION  DAT     #1      $00020

```

#### Reading the example

- **Declarations to instances.** `map_demo.spin` declares four objects and
  `demo_motor.spin` one: 5 declarations. `led[3]` gives three instances, and
  `log` gives one under each of `LEFT` and `RIGHT`; with the top, 9 instances.
- **Hub base and stack.** The image starts `$00010` bytes into
  `map_demo.binary`. The images and padding end at `$0009B` and the VAR blocks
  at `$000BF`, so `Code/DAT bytes` is 156 and `VAR bytes` 36. The 8 bytes of
  stack frames are `$000C0` to `$000C7`, and the stack starts at `$000C8`: 156
  + 36 + 8 = 200. Its 64 bytes are the 16 longs a program that sets no `_STACK`
  gets, and `MAIN` runs at hub `$00030` + `$00010` = `$00040`.
- **The variables.** The top object declares a byte, a long and a word, in that
  order. They are laid out longs first, words next and bytes last: `TICKS` at
  `+$00000`, `COUNT` at `+$00004` and `FLAG` at `+$00006`, 7 bytes padded to 8.
  The first child slot's `VAR` offset is `+$00008`, so `LED[0]` starts right
  after the top object's own block.
- **One image from two files.** `demo_buf.spin` and `demo_twin.spin` compile to
  the same 28 bytes under other names, so the distiller keeps one copy: image
  `#4` runs under `LEFT.LOG`, `RIGHT.LOG` and `TRACE`, its `Source` lists both
  files, and its `DAT` and `Methods` tables list the names of both. `TRACE` is
  slot 5 of the top object and points at the code `LEFT`'s slot 0 points at.
- **No VAR.** `demo_buf.spin` has no `VAR` block, so `LEFT.LOG`, `RIGHT.LOG` and
  `TRACE` have blocks of 0 bytes: `-` for the range, `0` for the size, and no row
  in `ADDRESS INDEX`.
- **Labels.** `VERSION` is a hub DAT label, 2 bytes at `$00020`. `BLINK` follows
  an `org 0`, so it is a `PASM labels` row, at cog long `$000` and image offset
  `+$00024`: the instruction is padded to a long after the 2 bytes of `VERSION`.
- **Source names.** The `Source` cells are the names the `OBJ` lines give, with
  `.spin` added: `"demo_led"` is `demo_led.spin`.

---

## Notes for parser authors

- Split table rows on runs of whitespace, and the rows of `REMOVED` on runs of
  two or more spaces, since the `Name` cell of a `REACHED` row is a phrase. Every
  row of a table has the same number of cells.
- Recognize a table by the section header or title line above it, not by
  column position.
- Skip the `Generated:` line when comparing maps.
- Add `Hub base` to a map address to get a hub address. Two maps of the same
  source built with and without `-d` differ in that line, and elsewhere too when
  the source contains `DEBUG` statements or tests `__DEBUG__`.
- Within one image's `OBJECT DETAILS`, a name can have several offsets and an
  offset several names; treat the whole row as its identity. An index can repeat
  a line.
- `(top)`, `(start)`, `(none)` and `-` are reserved literals. Instance names
  come from `OBJ` declarations and cannot collide with them.
- Expand `NAME[a..b]` in list cells to `NAME[a]` … `NAME[b]`. A run never
  appears outside a list cell.
- Decode `%XX` in `Source` cells and `OBJECT DETAILS` headings.
- `OBJECT TREE` and the VAR blocks table list the same instances in the same
  order.
- Read the second header line before assuming a shape. A `Spin1` map has no
  `Overrides` column, can have VAR blocks of 0 bytes (`-` for the range, `0` for
  the size), and has a `Stack base` line and a `Stack` table. The checks below
  hold for both.
- Checks a parser can make on any map:
  - every `Offset` plus its base equals its `Address` (image base for image
    rows, the instance's VAR block start for `VAR` rows);
  - images cover `$00000` to `Code/DAT bytes` with 0 to 3 bytes of padding
    after each;
  - VAR blocks are contiguous from `Code/DAT bytes` and total `VAR bytes`;
  - for every instance `P` and child slot `k`, the child's VAR block starts at
    `P`'s VAR block start plus slot `k`'s `VAR` offset;
  - an image's `Instances` list is exactly the tree rows naming that image.

---

> If you like my work and/or this has helped you in some way then feel free to help me out for a couple of :coffee:'s or :pizza: slices or support my work by contributing at Patreon!
>
> [![coffee](https://www.buymeacoffee.com/assets/img/custom_images/black_img.png)](https://www.buymeacoffee.com/ironsheep) &nbsp;&nbsp; -OR- &nbsp;&nbsp; [![Patreon](https://raw.githubusercontent.com/ironsheep/PNut-Fusion/main/docs/images/patreon.png)](https://www.patreon.com/IronSheep?fan_landing=true)[Patreon.com/IronSheep](https://www.patreon.com/IronSheep?fan_landing=true)

---

## How to Contribute

This is a project supporting our P2 Development Community. Please feel free to contribute to this project. You can contribute in the following ways:

- File **Feature Requests** or **Issues** (describing things you are seeing while using our code) at the [Project Issue Tracking Page](https://github.com/ironsheep/PNut-Fusion/issues)
- Fork this repo and then add your code to it. Finally, create a Pull Request to contribute your code back to this repository for inclusion with the projects code.

## Disclaimer and Legal

Parallax, Propeller Spin, and the Parallax and Propeller Hat logos are trademarks of Parallax Inc., dba Parallax Semiconductor

---

## License

Licensed under the MIT License.

Follow these links for more information:

### [Copyright](../../copyright) | [License](../../LICENSE)

[maintenance-shield]: https://img.shields.io/badge/maintainer-stephen%40ironsheep%2ebiz-blue.svg?style=for-the-badge

[license-shield]: https://img.shields.io/badge/License-MIT-yellow.svg

[Release-shield]: https://img.shields.io/github/release/ironsheep/PNut-Fusion/all.svg

[Issues-shield]: https://img.shields.io/github/issues/ironsheep/PNut-Fusion.svg

[go-badge]: https://img.shields.io/github/go-mod/go-version/ironsheep/PNut-Fusion
