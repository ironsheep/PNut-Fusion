# PNut-Fusion (PNuts) - Theory of Operations

How the two compilers work: what happens between your source file and the image your Propeller runs, for the P2 and the P1.

![Project Maintenance][maintenance-shield]

[![License][license-shield]](../LICENSE)

![GO][go-badge]

[![Release][Release-shield]](https://github.com/ironsheep/PNut-Fusion/releases)

[![GitHub issues][Issues-shield]](https://github.com/ironsheep/PNut-Fusion/issues)

## Table of Contents

On this Page:

- [What you'll learn](#what-youll-learn) - and what this page leaves to others
- [The words we use](#the-words-we-use) - object, program part, instance, pass, relaxing
- [A compile from end to end](#a-compile-from-end-to-end) - every step, and what it hands to the next
- [The example](#the-example) - one small program, written for each chip
- [Reading the source](#reading-the-source) - finding files, preprocessing, tokens
- [The object tree](#the-object-tree) - why an object is compiled in two halves
- [Constants and the clock](#constants-and-the-clock) - using a name before it is defined
- [Variables and tables](#variables-and-tables) - what is laid out before any code
- [DAT and the assembler](#dat-and-the-assembler) - two passes, two address counters
- [Methods and bytecode](#methods-and-bytecode) - expressions, flow control and relaxing
- [DEBUG](#debug) - records, and how a statement names one (P2)
- [Linking and distilling](#linking-and-distilling) - one copy of each object
- [The finished object](#the-finished-object) - its format on each chip, byte by byte
- [The program image](#the-program-image) - `.bin`, `.flash`, `.binary` and `.eeprom`
- [Removing unused code](#removing-unused-code) - compiling twice under `-u`
- [The object cache](#the-object-cache) - what a hit has to stand in for
- [Errors](#errors) - stopping at the first, or going on
- [Where the reports come from](#where-the-reports-come-from) - the listing, the map and the rest

Additional pages:

- [README](../README.md) - what PNuts is and how to install it
- [Architecture](architecture.md) - the packages, the seams between them, and the design of dead-code removal
- [CommandLine](../CommandLine.md) - every option, and where we differ from pnut-ts
- [P1](../P1.md) - what the P1 compiler does, and where we differ from OpenSpin
- [DeadCodeRemoval](../DeadCodeRemoval.md) - what `-u` removes, and how to keep what it cannot see
- [Reports](../Reports.md) - the listing, the map, the interface document and the project archive
- [MAP-File-Format](internals/MAP-File-Format.md) - the `.map` format

## What you'll learn

On this page you'll learn how PNut-Fusion (PNuts) turns Spin2 and PASM2, or Spin and PASM, into the bytes a Propeller runs. We follow one small program through every step, on both chips, and show the bytes each step leaves behind.

This page is about what the compilers *do*. Other pages cover the rest:

- **How the code is arranged** - the packages, the interfaces between them and the tests - is in [Architecture](architecture.md).
- **How to use a feature** is in the page for that feature, linked above.

You don't need to know Go to read this page. You do need to know roughly what an object, a method and a cog are.

## The words we use

**Object** - one source file after preprocessing, together with what it compiles to. The file you name on the command line is the **top object**. The files its `OBJ` lines name are its **children**.

**Instance** - one use of an object. `OBJ led[4] : "pin"` makes four instances of one object. The instances share code and `DAT`, and each has its own `VAR`.

**Program part** - the bytes of a compiled object that end up in your Propeller: its tables, its `DAT`, its methods and the program parts of its children.

**Object file** - the program part with a header in front and the object's **interface** behind it. The interface is what a parent can name: the constants, the `PUB` methods and, on the P2, the structures.

**Image** - the whole file that is loaded: the top object's program part with what the chip needs to start it.

**Pass** - one reading of an object's tokens, or of a part of them. Several steps make more than one pass, because Spin lets you use a name before the line that defines it.

**Relaxing** - compiling a flow-control block again and again until its size stops changing, so that each jump takes the fewest bytes that reach.

**Distilling** - removing every duplicate object from a linked program part, so one copy serves all the instances.

**Hub address and cog address** - where a byte sits in hub RAM, and where a long sits in a cog once it is loaded there. An assembler tracks both.

## A compile from end to end

Here's a quick diagram of one compile:

```text
   your source files
          |
          v
   +--------------+   +-----------+   +---------------------------------+
   | find, read   |-->| tokenize  |-->| compile the object tree         |
   | & preprocess |   |           |   |  children first, parents after  |
   +--------------+   +-----------+   +---------------------------------+
          ^                                  |                 |
          |        each OBJ line names       |                 |
          +---------- another file ----------+                 v
                                             +---------------------------+
                                             | place the top object in   |
                                             | an image the chip starts  |
                                             +---------------------------+
                                                |           |
                                                v           v
                                             image(s)    reports
```

**Figure 1** - One compile, on either chip

Basically, this image shows that there is one loop. Compiling an object finds its children, and each child goes through the same steps before its parent is finished. When the top object is finished, everything below it is already inside it.

The steps are the same on both chips. What happens inside most of them is not, because the two languages, the two virtual machines and the two boot processes differ:

| Step | What it takes | What it hands on |
| --- | --- | --- |
| Choose the chip | the command line | P1 or P2, before any option is read |
| Find and preprocess | a file name | the lines that are left, each knowing the file and line it came from |
| Tokenize | the lines | tokens: numbers, names, operators, ends of lines |
| First half of an object | the tokens | constants as far as they are known, and the list of children |
| Children | the list | an object file for each |
| Second half of an object | the tokens again, and the children's interfaces | variables, `DAT`, methods |
| Link and distill | the object's own bytes and its children's | one program part with no duplicates |
| Make the image | the top object's program part | `.bin` or `.binary`, and the flash or EEPROM image |
| Write the outputs | the image, and records kept on the way | the files you asked for |

Two rules hold throughout:

- **Nothing is written until everything has compiled.** The compiler returns bytes, and only then does the command line write files. The exception is `-i`, which writes each file's preprocessed text as soon as it has it, so you can look at it when the compile fails. A build whose compile fails leaves no outputs, and removes those an earlier build left under the same names, so you never load an old program by mistake.
- **The order of the steps can be seen from outside.** It decides which error you get when there are two, and the order of the symbols in the listing. So we keep the order PNut and PNut-TS use on the P2 and the order OpenSpin uses on the P1, even where another order would be simpler.

The compiler is one program with two back ends. These parts are shared: finding and reading files, the walk of the object tree, distilling, dead-code removal, the object cache, the error list and the reports. The preprocessor, the tokenizer, the language itself and the image belong to each chip.

## The example

We use the same small program for both chips. It blinks four LEDs, and flips a fifth pin each time around the loop. It has two children, and both `OBJ` lines name the same file.

The P2 version is **blink.spin2**:

```spin2
CON
  _clkfreq = 160_000_000
  PERIOD   = led.MILLIS / 4

OBJ
  led   : "pin"
  lamp  : "pin"

VAR
  long  count

PUB main() | i
  repeat i from 0 to 3
    led.toggle(56 + i)
    lamp.toggle(60)
    waitms(PERIOD)
  count++
```

It uses **pin.spin2**:

```spin2
CON
  MILLIS = 1_000

PUB toggle(pin)
  pintoggle(pin)

PUB off(pin)
  pinlow(pin)
```

The P1 version is **blink.spin**:

```spin
CON
  _clkmode = xtal1 + pll16x
  _xinfreq = 5_000_000
  PERIOD   = led#MILLIS / 4

OBJ
  led   : "pin"
  lamp  : "pin"

VAR
  long  count

PUB main | i
  repeat i from 0 to 3
    led.toggle(16 + i)
    lamp.toggle(20)
    waitcnt(clkfreq / 1000 * PERIOD + cnt)
  count++
```

It uses **pin.spin**:

```spin
CON
  MILLIS = 1_000

PUB toggle(pin)
  dira[pin]~~
  !outa[pin]

PUB off(pin)
  outa[pin]~
```

Three things in it are there on purpose: `PERIOD` needs a constant from a child, `pin` is named twice, and nothing calls `off`.

You can follow along. `--list-verbose` shows each source line beside the bytes it made:

```bash
pnuts --list-verbose -m blink.spin2
```

This is what it shows for the top object on the P2. We come back to these bytes all the way down the page.

```text
==== blink.spin2  (image #1, hub $01888-$018BD) ====
 line  hub    cog   bytes                     source
    6  01888        38 00 00 00 08 00 00 00     led   : "pin"
    7  01890        38 00 00 00 0C 00 00 00     lamp  : "pin"
   12  01898        18 00 00 80               PUB main() | i
       0189C        36 00 00 00               (method table end)
   12  018A0        01                        PUB main() | i
   13  018A1        42 1F A4 A1 D0 17           repeat i from 0 to 3
   14  018A7        00 42 38 E0 8A 08 00 00       led.toggle(56 + i)
   15  018AF        00 42 3C 08 01 00             lamp.toggle(60)
   16  018B5        42 FA 19 8C                   waitms(PERIOD)
   13  018B9        D0 19                       repeat i from 0 to 3
   17  018BB        C1 1F                       count++
       018BD        04                        (method return)
       018BE        00 00                     (fill)
```

And this is the P1:

```text
==== blink.spin  (image #1, hub $00010-$00047) ====
 line  hub    cog   bytes                     source
       00010        38 00 02 02               (first long)
   13  00014        10 00 04 00               PUB main | i
    7  00018        38 00 04 00                 led   : "pin"
    8  0001C        38 00 04 00                 lamp  : "pin"
   14  00020        35 65                       repeat i from 0 to 3
   15  00022        01 37 03 64 EC 06 02 01       led.toggle(16 + i)
   16  0002A        01 38 14 06 03 01             lamp.toggle(20)
   17  00030        35 C0 39 03 E8 F6 38 FA       waitcnt(clkfreq / 1000 * PERIOD + cnt)
       00038        F4 3F 91 EC 23
   14  0003D        35 37 21 66 02 5F           repeat i from 0 to 3
   18  00043        42 2E                       count++
       00045        32                        (method return)
       00046        00 00                     (fill)
```

## Reading the source

### Finding a file

A name in an `OBJ` line, an `#include` or a `FILE` statement is looked for in a list of folders, in order, and the first match wins. Letter case in the name does not matter, unless a folder holds two names that differ only in case and neither is the one you wrote. That is an error. The lists differ:

| Name in | P2 looks in | P1 looks in |
| --- | --- | --- |
| `OBJ`, `FILE` | the folder of the top source file, then the `lib` folder of your working folder, then each `-I` folder | your working folder, then each `-I` folder, then the folder of the top source file |
| `#include` | each `-I` folder, then the folder of the file holding the `#include` | the same list as for `OBJ` and `FILE` |

### The P2 preprocessor

The P2 preprocessor works on lines. It acts on the lines that begin with `#`, replaces the names `#define` made, and puts the lines of an `#include` in after it. Every line it passes on remembers the file and the line number it came from. That is how an error deep in the compiler can still name the right line of the right file.

Each object file is preprocessed on its own. A symbol one file defines is not seen by the next one, with two exceptions: symbols you define with `-D`, and symbols a file passes on with `#pragma exportdef`.

It also reads the header comments for `{Spin2_v##}`. That number decides which built-in names the tokenizer knows, so a program written before a name existed can go on using it as its own.

### The P1 preprocessor

The P1 preprocessor is a different language, OpenSpin's. Names are case sensitive, and the result is one merged text in which each removed line has become an empty one. A separate table says which file and line each line of the merged text came from.

On both chips an error in this step, such as an `#include` whose file is missing, ends the compile. Every such error in the file is reported first. Nothing after it is, because a program with text missing would give errors that are not yours.

Here symbols do travel. A child is preprocessed with the symbols of the files read before it: its parents and the children declared ahead of it. When a parent has all its children, the symbols they made are dropped.

### Tokens

The tokenizer turns the text into a list of tokens. A token is a number, a name, an operator, a block word such as `PUB`, the end of a line, or the end of the file, and each carries its place in the source. Indentation means something in Spin, so a token's column is part of what it carries.

A name the language defines, such as `waitms`, becomes its meaning at once. Any other name stays a plain name, because the tokenizer doesn't know what your program will define. Its meaning is looked up each time a later step reads it.

The whole file is tokenized once. Every pass after that reads the same list from the start, and goes past the blocks it has no interest in.

## The object tree

An object can't be finished before its children, because its bytes depend on them: it needs their constants, their method numbers and their code. And the children can't be found before the object is started, because its `OBJ` lines name them. So each object is compiled in two halves, with its children in between:

```text
   blink, first half ------------------------------------> blink, second half
        constants, OBJ lines                                  constants again,
             |                                                VAR, DAT, methods,
             |                                                link, distill
             v                                                     ^
        pin (as led)  ---->  pin (as lamp)  -----------------------+
         both halves          both halves       two object files
```

**Figure 2** - The walk of the object tree

Basically, this image shows a depth-first walk. Children are compiled in the order they are declared, and each is complete before the next one begins.

What each half does:

| | P2 | P1 |
| --- | --- | --- |
| **First half** | 1. constants, up to two passes<br>2. `OBJ` lines, which start the table of child instances<br>3. the names of the files `FILE` statements need | 1. constants, first reading<br>2. method declarations, which make the method table<br>3. `OBJ` lines, which make the object table<br>4. the names of the files `FILE` lines need |
| **Children** | each `OBJ` line is compiled | each *file* is compiled once for the object, however many lines name it |
| **Second half** | 1. the children's interfaces are entered<br>2. clock setting<br>3. constants, up to two more passes<br>4. `VAR`<br>5. method declarations, which make the method table<br>6. `DAT`<br>7. methods<br>8. link and distill | 1. the children's interfaces are entered<br>2. constants, second reading<br>3. `VAR`<br>4. `DAT`<br>5. methods<br>6. link and distill<br>7. clock and stack settings |

The P2 compiles a child for each `OBJ` line because a line can change it: `lamp : "pin" | MILLIS = 500` sets a constant in that child alone. The P1 language has no such thing, so one compile serves every line that names the file.

After a child is compiled its interface is entered into the parent's names, marked with the child's number. That is what the listing shows as `MILLIS,01`: the constant `MILLIS` of the first child.

A program may nest 16 levels of objects, the top object included, on either chip. On the P1 an object may not be its own ancestor, and the walk reports a circular reference. On the P2 such a program meets the nesting limit.

**NOTE:** *A P2 object with `DAT` blocks, and no blocks but `CON` and `DAT`, is a PASM-only object. It has no tables and no methods: its `DAT` bytes are its whole program part. Only the top object can be one.*

## Constants and the clock

### Using a name before it is defined

`PERIOD = led.MILLIS / 4` can't be worked out in the first half of **blink**, because the child hasn't been compiled yet. A `CON` block may also use a constant defined further down the file. Both are settled the same way, by reading the `CON` blocks more than once.

An early pass accepts a name it doesn't know and leaves that constant without a value. The last pass requires every name:

| P2 pass | Runs | A name with no value |
| --- | --- | --- |
| A | always, in the first half | leaves the constant for later |
| B | if A left one | leaves the constant for later |
| C | if B left one, after the children are compiled | leaves the constant for later |
| D | always, after the children are compiled | is an error |

The P1 reads them twice: once in the first half, where an unknown name is allowed, and once in the second half, where it is not.

This is why the symbols in a listing are not in the order you wrote them. A constant is entered by the pass that first finds its value. In our example `_CLKFREQ` comes first, then the children's names, and `PERIOD` only after them.

A constant that is read again must come to the same value as before. An expression is either integer or float, and the first constant in it decides which.

### The clock

Your program's clock comes from constants, so it is settled along with them:

- **P2** - the clock is worked out from `_clkfreq`, `_xtlfreq`, `_xinfreq`, `_rcfast` or `_rcslow`. When the PLL is needed, we search for the divider and multiplier that come closest to the frequency you asked for, and it is an error if none comes within `_errfreq` of it. The result is two constants you can use yourself, `clkmode_` and `clkfreq_`. Our example gets mode `$010007FB`.
- **P1** - the clock is worked out from `_clkmode` with `_xinfreq` or `_clkfreq`, at the very end of the top object, together with the stack space `_stack` and `_free` ask for. Our example gets mode `$6F` and 80 MHz.

## Variables and tables

### VAR

Each object's variables are laid out as one block, and a variable's value in the symbol table is its offset in that block. The block is rounded up to a whole long.

| | P2 | P1 |
| --- | --- | --- |
| Order | the order you wrote them | all longs, then all words, then all bytes |
| First variable at | 4 | 0 |
| Alignment | none, unless you ask for it with `ALIGNW` or `ALIGNL` | falls out of the order |

The first long of a P2 block belongs to the interpreter, which keeps the address of the object there. That is why `count` sits at offset 4 on the P2 and at offset 0 on the P1, and why the P2 map shows four bytes of `VAR` for a child that declares none.

### The tables

A program part starts with tables, and they are laid down before any code because code refers to entries in them by number:

- The **method table** has a long for each method, all the `PUB` methods first and then all the `PRI` methods. A call names a method by its place in the table, so a method can be called before it is compiled.
- The **table of child instances** has an entry for each instance. An array of four objects takes four entries.

Entries are written with blanks. Each method's entry is filled in when the method is compiled, and the children's entries are filled in when they are linked. The exact layouts are [below](#the-finished-object).

## DAT and the assembler

`DAT` blocks hold data, PASM, or both. All the `DAT` blocks of an object are one run of the assembler, and their bytes follow the object's tables.

The assembler makes two passes over the same lines:

1. **The first pass finds where everything is.** A name it doesn't know counts as 0. Each line is given its size, and each label its address.
2. **The second pass writes the real bytes.** Every name must be known by now, and the bytes go over the first pass's.

This works because the size of a line never depends on a name that isn't known yet. Where it could, as in the count of `long 0[N]`, the name has to be known on the first pass.

### Two counters

The assembler keeps two addresses as it goes: where the byte is in the hub, and where the long will be in the cog. `ORG` sets the cog address. On the P2 `ORGH` switches to code that runs from the hub, so the hub address is the one that counts. On the P1 `ORGX` holds the cog address at 0. `$` is the address that counts at that moment.

This is the start of a `DAT` block in a listing, where both columns are filled in:

```text
 line  hub    cog   bytes                     source
   18  0241B  000   00 0B 04 FB               entry     rdlong  value, ptra
   19  0241F  001   01 0A 04 F1                         add     value, #1
```

A label in cog code therefore has two meanings, and what you write picks one. As an operand of an instruction, `value` is its cog address. `@value` is its place in the hub, counted from the start of the object.

### An instruction

An instruction becomes one long: its opcode from the instruction table, with the condition, the effects and the operands set into their fields. Two P2 features add to it:

- `##` in front of a value makes the assembler write an `AUGS` or `AUGD` instruction first, which carries the upper bits. The line then takes two longs, or three when both operands have a `##`.
- `DITTO` assembles its lines as many times as you ask, with `$$` counting the repetitions.

### Inline PASM on the P2

A P2 method may hold an `ORG ... END` or `ORGH ... END` block. It runs through the same two-pass assembler, on its own, at the point in the method where it stands. Its labels are forgotten at the `END`.

## Methods and bytecode

Spin methods don't compile to PASM. They compile to **bytecode**, small codes that an interpreter running in a cog reads and carries out. On the P1 the interpreter is in the chip's ROM. On the P2 it is loaded with your program. The two bytecodes have nothing in common, but both are for a **stack machine**: values are pushed, and an operator takes its operands off the top and pushes its result.

### A statement, byte by byte

Take `led.toggle(56 + i)` on the P2:

| Bytes | Meaning |
| --- | --- |
| `00` | make room for a call whose results are dropped |
| `42 38` | push the constant `$38`, which is 56 |
| `E0` | push the first local variable, `i` |
| `8A` | add |
| `08 00 00` | call through child instance 0, its method 0 |

And `led.toggle(16 + i)` on the P1:

| Bytes | Meaning |
| --- | --- |
| `01` | make room for a call whose result is dropped |
| `37 03` | push a constant made from a bit number: 2 shifted left by 3, which is 16 |
| `64` | push the long at offset 4 of the locals, `i` (the result is at offset 0) |
| `EC` | add |
| `06 02 01` | call through entry 2 of the object's table of longs, method 1 |

The shapes are the same, and only the codes differ. Both chips have short forms for constants that are a power of two or a mask, and the P1 line shows one.

### Expressions

Operators are compiled by precedence. To compile the operators of one level, the compiler compiles the level below it, which binds tighter, then emits the operator after both its operands. The innermost level is a single term: a constant, a variable, a call, or an expression in parentheses.

Before it does that, the P2 compiler tries each whole expression as a constant. `1000 * 60` can be worked out now, so only its result is stored, in 3 bytes. The P1 stores both numbers and a multiply, 6 bytes, unless you ask for the result with `CONSTANT(1000 * 60)`.

Constants always take the shortest form there is. The `waitms(PERIOD)` line has `42 FA`: a one-byte constant, 250.

### Blocks, and why some are compiled twice

Indentation makes the blocks. A block goes on as long as its lines are indented further than the line that opened it.

A jump over a block has to be written before the block's length is known, and a jump takes more bytes the further it goes. So the length of the block depends on the jumps, and the jumps depend on the length. The answer to that circle is **relaxing**:

1. Assume that everything ahead is very far away, so every jump forward is long. Compile the block.
2. Go back to the start of the block, and compile it again with the addresses the last pass found.
3. Stop when two passes in a row end at the same place.

Blocks nest, and each pass over an outer block compiles the inner ones again until *they* settle. That would become very slow in deeply nested code. So on the P2 the compiler remembers what each block compiled to, along with everything that result depended on. When it meets the same block in the same situation it uses the bytes it already has. A remembered block gives exactly the bytes a fresh compile would.

### What a method leaves

| | P2 | P1 |
| --- | --- | --- |
| Before the code | the number of longs its local variables take | nothing: the size of the locals is in the method table |
| After the code | `04`, return | `32`, return |
| Strings | in the code, where they are used | after the method, and the code holds their addresses |

## DEBUG

This section is about the P2. The P1 has no `DEBUG` statement.

A `DEBUG` statement would take a lot of room if all its text went into your program. So it is split in two:

- The **record** says what to show: the text, the names and the formats. Records are collected in one table for the whole program, and an identical record is kept once.
- The **code** pushes the values to be shown, and then names the record by its number.

In this listing `debug(udec(i))` is 4 bytes:

```text
   10  02445        E0 41 04 02                   debug(udec(i))
```

`E0` pushes `i`, `41` is the debug code, `04` is the number of bytes of values to take off the stack, and `02` is the number of the record. The record itself is `04 41 69 00 00`: show which cog is talking, show a value as an unsigned decimal with the text `i` (`69 00`), and end.

In PASM a `DEBUG` line becomes one `BRK` instruction, and the number of the record is in its operand.

A record's number is a byte, so a program can have 255 of them. Without `-d` a `DEBUG` statement compiles to nothing at all, and the debugger isn't loaded.

## Linking and distilling

### Linking

When an object's own bytes are finished, they are padded to a whole long and the program parts of its children are copied in behind them. Then the table of child instances is filled in. Each entry gets two things: where the child's program part is, counted from the start of this object, and where that instance's variables are, counted from the start of this object's variables.

Nothing in an object refers to a fixed address in the hub. Everything is counted from the start of the object or of its variables. That is why an object file can be copied into any parent without change.

### Distilling

On the P2 both `led` and `lamp` bring a copy of **pin**, so the linked program part of our example is 96 bytes. Distilling takes it to 76:

```text
   linked                          distilled

   +----------------+ 0            +----------------+ 0
   | blink   led  --+---+          | blink   led  --+---+
   |         lamp --+---|--+       |         lamp --+---+
   +----------------+ 56|  |       +----------------+ 56|
   | pin            |<--+  |       | pin            |<--+
   +----------------+ 76   |       +----------------+ 76
   | pin            |<-----+
   +----------------+ 96
```

**Figure 3** - Distilling the example

Basically, this image shows two entries in the table that come to point at one object.

The steps are the same on both chips:

1. List every object in the linked bytes, each parent before its children.
2. Clear the addresses in every table of child instances, so that two equal objects have equal bytes wherever their children lie.
3. Find an object whose children are all settled, and which has the same bytes and the same children as a later one. Point everything that used it at the later one, and drop it. Do this again until no object is left to drop.
4. Lay out what is left, and write the addresses back into the tables.

Objects settle from the leaves up, so whole equal subtrees collapse. The order matters too: it decides which copy survives, and so where each object lies in your image.

The listing says what was saved: `Redundant OBJ bytes removed 20`. On the P1 our example has nothing to distill, because one compile of **pin** already served both lines. Distilling matters there when two different objects share a child.

Distilling happens each time an object is linked, not only for the top object, so duplicates never pile up on the way.

## The finished object

### P2 program part

| Part | Contents |
| --- | --- |
| Child instances | two longs for each: the offset of the child's program part, and the offset of the instance's variables |
| Method table | a long for each method |
| End of the method table | a long: the length of the object's own bytes |
| `DAT` | the data and the PASM |
| Methods | `PUB` methods, then `PRI` methods |
| Children | their program parts, from the next whole long |

A method's long:

| Bits | Meaning |
| --- | --- |
| 31 | 1: this is a method. It is 0 in a child's entry and in the end of the table, which is how the tables are told apart |
| 30-24 | the number of longs its parameters take |
| 23-20 | the number of longs its results take |
| 19-0 | where its code starts, counted from the start of the object |

In **pin.spin2** `toggle` has the bytes `0C 00 00 81`, the long `$8100_000C`: a method with one parameter and no results, whose code starts at `$C`.

### P2 object file

`-O` writes the object file of the top object.

| Part | Size | Contents |
| --- | --- | --- |
| Variables | long | the bytes of `VAR` the object and everything below it need |
| Program | long | the length of the program part |
| Program part | as given | as above |
| Checksum | byte | makes all the bytes of the file add up to 0 |
| Interface | to the end | the names a parent can use |

An entry of the interface is one byte with the kind in the upper three bits and the length of the name in the lower five, then the name, then what the kind needs:

| Kind | Meaning | After the name |
| --- | --- | --- |
| 1 | integer constant | a long, its value |
| 2 | float constant | a long, its value |
| 3 | structure | the definition of the structure |
| 4 | `PUB` method | a byte for its parameters and a byte for its results |

Our example's object file is 116 bytes: a header of 8, a program part of 76, the checksum, and an interface of 31 bytes with `_CLKFREQ`, `PERIOD` and `MAIN`.

### P1 program part

| Part | Contents |
| --- | --- |
| First long | the object's own length (word), where the object table starts, in longs (byte), and how many entries it has (byte) |
| Method table | a long for each method: where its code starts (word), and the bytes its locals take (word) |
| Object table | a long for each child instance: the offset of the child's program part (word), and the offset of the instance's variables (word) |
| `DAT` | the data and the PASM |
| Methods | `PUB` methods, then `PRI` methods, each followed by its strings |
| Children | their program parts, from the next whole long |

In **blink.spin** the first long is `38 00 02 02`: the object is `$38` bytes long, its object table starts at long 2, and it has 2 entries. `main` is `10 00 04 00`: its code starts at `$10`, and it has 4 bytes of locals.

Everything is 16 bits wide here, which fits the P1's 64 KB address space. It also puts a limit on an object, which we report when a program passes it.

### P1 object file

The P1 compiler makes an object file for every object too, but no option writes it. It has a word for the variables, a word for the program part, the program part, a checksum byte, and the interface.

## The program image

The top object's program part can't start itself. The last step puts it where the chip expects it and adds what starts it.

### P2, a Spin program

The image is the Spin2 interpreter with your program part right behind it, as Parallax wrote the interpreter and PNut built it. All the compiler changes is a handful of longs near the start of it, which tell it where things are:

| At | Meaning | In our example |
| --- | --- | --- |
| `$30` | where the program part starts | `$0000_1888` |
| `$34` | where the variables start, and above bit 20 the table index of the first method | `$0040_18D4` |
| `$38` | where the stack starts | `$0000_18E4` |
| `$3C` | how many longs of variables and stack there are, less one | `$0000_0103` |
| `$40` | the clock mode | `$0100_07FB` |
| `$44` | the clock frequency | `$0989_6800` |

The interpreter is 6,280 bytes, which is `$1888`, and that is why hub addresses in the listing start there. 6,280 and 76 are the 6,356 bytes of **blink.bin**. The program starts in the first method of the table, so the first `PUB` in your top file is where your program begins.

The compiler checks here that everything fits in the 512 KB of the hub: the interpreter, the program part, the variables and at least 1 KB of stack. A `DEBUG` build keeps another 16 KB free.

### P2, a PASM-only program

A PASM-only program *is* its image. The chip's boot ROM puts it in the hub at address 0 and starts cog 0 from there. If your constants set a clock, we put a 64-byte **clock setter** in front. It sets the clock, moves your program down to address 0 and starts cog 0 from there again. You can turn it off with `_autoclk = 0` and set the clock yourself.

### P2, a DEBUG build

With `-d` three parts stand in a row: the debugger, the table of `DEBUG` records, and then the program image described above. The debugger is given the clock, the pins and the baud rate to talk over, and the size of your program. A PASM-only program has no clock setter then, because the debugger sets the clock.

### P2, the flash image

`-F` writes one more file, **.flash**: a 144-byte flash loader and then the same image. The chip's boot ROM starts a flash image only if the first 1,024 bytes add up to a fixed number, so one long of the loader is there to make them do that. The file is always at least 1,024 bytes, for the same reason.

### P1, the RAM image

The P1 has its interpreter in ROM, so the image is short: 16 bytes that set it up, and then the program part.

| At | Size | Meaning | In our example |
| --- | --- | --- | --- |
| `$0` | long | the clock frequency | `$04C4_B400`, 80 MHz |
| `$4` | byte | the clock mode | `$6F` |
| `$5` | byte | the checksum | `$D6` |
| `$6` | word | where the program part starts, always `$10` | `$0010` |
| `$8` | word | where the variables start | `$0064` |
| `$A` | word | where the stack starts | `$0070` |
| `$C` | word | where the first `PUB` method's code starts | `$0020` |
| `$E` | word | the first free long of the stack | `$0078` |

That is **blink.binary**, 16 bytes and 84 bytes.

### P1, the EEPROM image

`-F` writes **.eeprom**: the RAM image, then zeros, to the size of the EEPROM, which is 32 KB unless `-M` says otherwise. Just below the stack it also holds 8 bytes, `FF FF F9 FF` twice, which are two stack frames for the interpreter. The checksum counts those 8 bytes in both files, though only this one has them.

## Removing unused code

With `-u` the program is compiled twice:

1. **The analysis compile** is the ordinary compile, with a recorder attached. Each time code names something, such as a method, a variable, a `DAT` label or a child, the recorder notes who named it and what was named.
2. **The mark** starts from the first `PUB` of the top object and follows those notes. Whatever it reaches is kept.
3. **The second compile** compiles the program again with only what is kept. It makes every output.

In our example the mark reaches `main`, both children and `toggle`. It never reaches `off`:

```text
pnuts: Removed unused code: 1 method
pnuts: Hub bytes freed: 8 program, 0 variables
```

Those 8 bytes are a long of the method table and the 4 bytes of the method.

Compiling twice is slower than cutting unused parts out of the finished bytes, but it is much simpler to trust. The second compile numbers the methods, lays out the variables and relaxes the jumps as it would for a program that never had the unused parts. Nothing has to be patched.

Some uses can't be followed. When code takes the address of a variable, the compiler can't tell how far past it your code will reach, so it keeps the whole `VAR` statement the variable is in. And when a P2 program reads `$` outside `DAT`, what it reads would move, so nothing is removed at all. [DeadCodeRemoval](../DeadCodeRemoval.md) has the rules from your side, and [Architecture](architecture.md#4-dead-code-removal-both-targets) has the design of the graph.

## The object cache

With `-C` every finished child object is kept in a folder, and a later build takes it from there when nothing it depends on has changed. The cache answers two questions:

- **Is this the same compile?** The name of an entry, its **key**, is a SHA-256 of everything that decides what the object compiles to and is known before compiling it: its preprocessed text, the constants its parent set, the symbols in force, the search folders, the version of the compiler, and the chip.
- **Are its files still the same?** The entry lists every file the object *and everything below it* was made from, with the SHA-256 of each. If one has changed, the entry isn't used.

A hit skips a whole subtree. So the entry also has to leave behind everything that compiling the subtree would have left: its `DEBUG` records, which are numbered again in this program, the symbols it passed on, its names for the map, and so on. The rule we hold it to is simple: a build that uses the cache makes the same files as one that doesn't. `--cache-verify` checks that on your own project.

The top object is always compiled. A build with `-u` doesn't use the cache, because what is kept of an object depends on the whole program.

## Errors

By default a compile ends at its first error, as the compilers we follow do.

With `--max-errors` it goes on, and the hard part is to stay quiet about things that are only wrong *because* of an earlier error. The rules:

- A part that fails is passed over as a whole: a statement, a `DAT` line, a `CON` item, an `OBJ` line or a method header.
- A name whose definition failed is still a name. Using it is not a second error.
- An object with a failed child is not finished, but its other children are compiled, and their errors are reported.
- After an error the limits that measure the whole program, such as its size, are no longer reported, because the program being measured isn't the one you wrote.
- An error that swallows the rest of the file, such as a comment that is never closed, ends the compile.

A program with any error makes no image, however far the compile went. [CommandLine](../CommandLine.md#several-errors-in-one-compile) describes the list.

## Where the reports come from

The reports never read your source a second time to guess what the compile did. They are made from records kept while it ran:

| Report | Made from |
| --- | --- |
| listing | the symbols, in the order the compile defined them, and the final bytes |
| annotated listing | a **line table**: which source line wrote which run of bytes |
| map and object tree | the tables in the *finished* image, joined to the names the compile recorded |
| interface document | the source lines of the top object, and which of them the preprocessor left active |
| project archive | the list of every file the compile read |

The line table has to move with the bytes. When a child is linked into its parent, when distilling drops a copy, or when a relaxed block is written again, its records move or go with them. That's how a byte at hub address `$18BB` can still be traced to line 17 of your file.

The map takes its addresses from the image itself, following the tables as the interpreter does when it runs. If the tables were wrong, the map would show it.

From here, [Architecture](architecture.md) tells you where in the code each of these steps lives. Enjoy the tour.

## How to Contribute

This is a project supporting our P2 Development Community. Please feel free to contribute to this project. You can contribute in the following ways:

- File **Feature Requests** or **Issues** (describing things you are seeing while using our code) at the [Project Issue Tracking Page](https://github.com/ironsheep/PNut-Fusion/issues)
- Fork this repo and then add your code to it. Finally, create a Pull Request to contribute your code back to this repository for inclusion with the projects code. See [BUILD-RUN](../BUILD-RUN.md#preparing-a-pull-request)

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

### [Copyright](../copyright) | [License](../LICENSE)

[maintenance-shield]: https://img.shields.io/badge/maintainer-stephen%40ironsheep%2ebiz-blue.svg?style=for-the-badge

[license-shield]: https://img.shields.io/badge/License-MIT-yellow.svg

[Release-shield]: https://img.shields.io/github/release/ironsheep/PNut-Fusion/all.svg

[Issues-shield]: https://img.shields.io/github/issues/ironsheep/PNut-Fusion.svg

[go-badge]: https://img.shields.io/github/go-mod/go-version/ironsheep/PNut-Fusion
