# PNut-Fusion - Architecture

How PNut-Fusion is put together: the packages, the seams between them, and what is still to build.

![Project Maintenance][maintenance-shield]

[![License][license-shield]](../LICENSE)

![GO][go-badge]

[![Release][Release-shield]](https://github.com/ironsheep/PNut-Fusion/releases)

[![GitHub issues][Issues-shield]](https://github.com/ironsheep/PNut-Fusion/issues)

## Table of Contents

On this Page:

- [Principles](#1-principles) - the rules the design follows
- [Package layout](#2-package-layout) - every package, and the resolver's shape
- [The seams](#3-the-seams) - objtree, distill and the target
- [Dead-code removal](#4-dead-code-removal-both-targets) - the planned design
- [The P1 compiler](#5-the-p1-compiler) - the planned design
- [Testing and coverage](#6-testing-and-coverage) - corpus, coverage, release gate
- [P2 port milestones](#7-p2-port-milestones) - what was ported, in order
- [Command line](#8-command-line) - options and the P1 collisions

Additional pages:

- [README](../README.md) - what PNut-Fusion is and how to install it
- [BUILD-RUN](../BUILD-RUN.md) - how to build, run tests, etc.
- [MAP-File-Format](internals/MAP-File-Format.md) - the `.map` format
- [CommandLine](../CommandLine.md) - every option, and where we differ from pnut-ts

Status: **the design as built for release 0.1.0, which ships the P2 compiler; the tree since then also holds the P1 regression corpus and its harness.** The P2 compiler follows the behaviour of PNut-TS 1.55.13. The P1 compiler (Spin1/PASM1, after OpenSpin) and dead-code removal for both targets are designed here and are **not built yet**; each is marked *planned* where it appears. The design of dead-code removal rests on a study of how two existing Propeller compilers remove unused code: OpenSpin (`-u`) and Spin Tools ("remove unused methods").

## 1. Principles

1. **The compiler packages return bytes; the command line is a thin shell.**
   - A compile returns every output as bytes, plus diagnostics.
   - Only `internal/cli` touches the filesystem for outputs: it writes them, and removes them when a build fails.
   - This is what lets the regression suite run in-process, in parallel and under coverage.
2. **No process-global state.**
   - There is no `os.Chdir`, no package-level mutable variable and no static counter. PNut-TS has `SpinDocument.nextDocumentId` and `SymbolEntry.nextInstanceNumber`; in Go these are per-compile counters.
   - The working directory, include folders, clock source (`__DATE__`/`__TIME__`, the map's `Generated:` line) and output streams are all injected through `cli.Env`.
3. **Fidelity is measured, not asserted.** PNut-TS is a translation of Chip Gracey's x86 PNut, and its output is the specification. The golden corpus in `testdata/p2` is compared byte for byte, and `make regress-diff` compares diagnostics with `pnut-ts` line for line. Where PNut's order of steps has to be kept, it is kept inside the Go structure and never as it (see `internal/p2/compile/doc.go`).
4. **Organize by compile stage and the data passed between stages, not by TypeScript class.** PNut-TS's 12,000-line `SpinResolver` class is one Go package, `internal/p2/compile`, whose state is split by how long it lives.
5. **P1 is a second target, not an afterthought.** *Planned.*
   - Object recursion, distilling, caching, source loading, diagnostics and output writing do not depend on the language.
   - They are written against small interfaces (`objtree.Target`, `distill.Layout`) that each language back end implements. The P2 back end implements them today.

## 2. Package layout

```
cmd/pnut-fusion/            main: carries the version, calls cli.Run
internal/
  cli/                      pnut-ts-compatible command line for both chips: takes out the target
                            words (-p1, -p2, --openspin), chooses the target, dispatches the
                            compile, writes outputs, removes outputs after a failed build,
                            reports in pnut-ts's channels
    cmdline/                the option table both chips read, argument parsing (commander
                            semantics), the chip each option is refused on, help and version
                            text, suggestions for a mistyped option
    openspinargs/           OpenSpin's command line, for --openspin: its first-letter options,
                            its second pass for -D, its usage text
  diag/                     the messages the compiler writes about a line of a file
  source/                   finds, reads and decodes the files of a compile; a Document keeps
                            the lines and the map back to file and line
  preproc/                  #define/#ifdef/.../#include/#error/#warn/#pragma, with PNut-TS's rules
  jsstr/                    JavaScript string and regular-expression behaviour where the output
                            depends on it
  objtree/                  target-agnostic walk of the object tree (see below)
  distill/                  removal of duplicate child objects from a linked image, over
                            distill.Layout
  layout/                   the memory layout of a compiled program, for either chip: images,
                            instances, VAR blocks and the names of their symbols
  mapfile/                  the .map writer, from a layout, and the OBJECT TREE section that -t prints
  linetable/                which source line put which bytes in an object's image (both chips)
  cache/                    the on-disk object cache: key, manifest, sidecars
  archive/                  the project zip --archive writes: the README and its object tree, one
                            entry for each file the compile read, and the refusal of two files
                            that would share a name
  trace/                    the --log trace: lines per area, written as the compile goes
  regress/                  the golden-file regression harness for both targets, and the comparison with pnut-ts
    p1run/                  the rules a P1 run shares between harness and capture: golden names,
                            OpenSpin arguments and their unified translation, per-run staging,
                            the derived eeprom, the banner
  p1corpus/                 the P1 corpus under testdata/p1: each area's MANIFEST (cases, inputs,
                            runs), the checks that hold an area to it, and path portability
  testkit/                  scaffolding shared by tests that drive the command
    mapcheck/               the witness the .map file is judged against
  tools/
    docaudit/               make doc-audit: drift of the documents from the built binary
    refextract/             make ref-extract: the extract of PNut's p2com.asm
    p1gen/                  makes the large P1 corpus inputs the manifests name by generator and
                            sha256, into a staging folder (a library the P1 harness calls)
    p1gold/                 captures the P1 goldens from the pinned OpenSpin, by the rules p1run
                            shares with the harness; never overwrites a golden, and refuses a
                            golden for a run the sanitizer build finds host-varying behaviour in
    p1spinc/                generates testdata/p1/spinc-classes.txt, the adjudicated disagreements
                            between Spin Tools' spinc and OpenSpin, from the corpus research
    p1refcover/             make p1-refcover: runs every P1 corpus run through OpenSpin's gcov build
                            and merges its line coverage into dist/p1-refcover/
    p1import/               imports the OBEX P1 programs under the licence rule, proving each program's
                            read set, and keeps the case folders of its keep.txt in testdata/p1/PROGRAMS;
                            writes SOURCES.md, NONCOMPILING.md
  p2/
    token/                  the tokenizer: preprocessed source to tokens
    symbols/                the symbol tables: built-ins, PASM2 and flexcode tables, operators
    spin2/                  facts about the Spin2 language that more than one package needs
    errtext/                the texts of the compiler's error messages
    pfloat/                 compile-time floating point and the CORDIC functions (QLOG, QEXP)
    fold/                   the arithmetic of the constant folder
    isa/                    PASM2 instruction encoders, with no compiler state
    clock/                  clock mode and PLL selection
    debugdata/              the records of a program's DEBUG statements
    compile/                the resolver: one package, one file per region (below)
    objfile/                the codec of a compiled object file (.obj)
    objlayout/              reads the tables of a linked object image (implements distill.Layout)
    layout/                 reads the shared layout of a compiled program from its final image
    compose/                places the object in hub RAM with the interpreter, debugger and
                            clock setter; produces the .bin
    ext/                    the four Parallax runtime images, embedded with go:embed
    flash/                  the flash image (.flash)
    listing/                the .lst writer
    regression/             the reports the regression suite compares (.pre, .resolv)
  p1/                       the P1 compiler, from OpenSpin (§5)
    preproc/                OpenSpin's preprocessor dialect
    token/                  the lexer: the whole file at once, and OpenSpin's text decoding
    symbols/                the built-in table and the object and method scopes
    errtext/                the texts of the compiler's error messages
    expr/                   the constant resolver and the CON blocks
    clock/                  the _clkmode, _xinfreq, _clkfreq, _stack and _free rules
    isa/                    the PASM1 encoder
    compile/                the object compiler: blocks, DAT and PASM1, methods and Spin bytecode
    objfile/                the codec of a compiled object, as the object heap keeps it
    objlayout/              reads the tables of a linked object image (implements distill.Layout)
    program/                the program: the object tree walked by objtree, the object heap,
                            the link of the children, distilling; the P1 objtree.Target; the
                            shared layout read from the program's final image
    compose/                the RAM image, the eeprom image and the DAT-only image
tools/
  covercheck/               make coverage-check, coverage-report and the release summary; with -gcov,
                            make p1-coverage-check over OpenSpin's line coverage, same review rules
  coverage-row.sh           the Coverage.md row check of the release gate
  changelog-section.sh      prints the CHANGELOG.md section of a version, and fails without one
  p1-tools.sh               make p1-tools: builds the pinned P1 reference tools into dist/ref
  p1ref/                    the checksum list that pins OpenSpin's source, and the signal shim
                            linked into OpenSpin's coverage build
```

*Planned, not built:* `internal/p1/listing/` and `internal/p1/doc/` (the P1 listing, symbol report and documentation: [§5](#5-the-p1-compiler)), `internal/dce/` (call graph, mark from the roots, the used set). `internal/cli` picks the target from the file extension or a target word, and compiles P1 through `internal/p1/program`; it refuses, with a message, the P1 outputs whose packages are not built.

### The resolver package (`internal/p2/compile`)

PNut-TS's `SpinResolver` shares a few kinds of state across every region: the element cursor, the object image, the symbol tables and the evaluator stack. Splitting the regions into packages would mean exporting all of that state. The package is split by how long state lives:

- `Session` is one compile of a program: the symbol sequence that orders the listing, and the few values PNut lets one object leave to the next.
- `object` is one object's compile: its cursor, symbol tables, interface, clock, VAR layout and image.
- `datAssembler` is one pass of the assembler over DAT blocks, or over one inline `ORG`/`ORGH` block.
- `cursor` walks an object's tokens and holds the token read last, where an error is reported.

Regions are files: `con.go` (CON blocks and structs), `eval.go` (the constant evaluator), `varblocks.go`, `dat*.go` and `datasm.go` (DAT and the assembler), `spinmethod.go`, `spinblock.go`, `spinexpr.go`, `spininstr.go`, `spinvar.go` (methods, statements, expressions), `debug.go`, `objblocks.go` and `objlink.go` (OBJ and linking), and `cachehit.go` and `cachepayload.go` (the cache's side of the compile).

## 3. The seams

### objtree

`objtree.Compile` walks the tree of objects a program is made of, depth first, in the order they are declared, and leaves the compiling of each object to its target. The walk loads each child through the target, enforces the limit on how deep objects nest, and totals the bytes the distillers removed over the objects below each one. Everything that depends on the language is the target's. It does not deduplicate: that is `distill`'s.

```go
type Target[S, D, R any] interface {
    Load(d D) (S, error)                              // find and load the file a declaration names
    TooDeep(d D) error                                // the error for a declaration past the depth limit
    Begin(src S, d D, depth int) (Unit[D, R], error)  // start an object: its first pass
}

type Unit[D, R any] interface {
    Children() []D                // the declarations the first pass found, in order
    Adopt(children []R) error     // take the compiled children's results
    Finish() (R, int, error)      // complete the object; the bytes its distilling removed
}
```

S is a loaded source file, D a child declaration as the language writes it, and R what an object compiles to. A target is the state of one compile, called from one goroutine.

PNut-TS re-runs pass 1 on a parent after its children compile, because its resolver instance is shared. Here each object has a state of its own, so nothing re-runs pass 1. The output is still byte-identical.

### distill

`distill` removes the duplicate child objects from a linked image. It works over `distill.Layout`, which reads and rewrites an image's tables without knowing the language: `Object` reads the tables of the object at an offset, `SubOffset` reads the offset of a child's program, and `SetSubOffset` writes it. `internal/p2/objlayout` is the P2 implementation, and lies beside `internal/p2/objfile`, which is the codec of a single compiled object file. A P1 layout would implement the same interface.

### The target

A language back end is what implements `objtree.Target` and `distill.Layout`, together with its tokenizer, compiler, composer and listing. Today that is the P2 side; the interface the P1 side must meet is the one above.

## 4. Dead-code removal (both targets)

*Planned, not built.* This takes the stronger half of each model studied. **OpenSpin** compiles twice: it finds calls by scanning the first image's bytecode, then recompiles without the unused methods and objects. **Spin Tools** records call edges as it compiles and deletes unreferenced methods before layout. Here the edges are Spin Tools' and the way removal is applied is OpenSpin's; the used set is computed by one mark from one root, which neither model does.

### Two passes in the compile layer

With removal on, one compile runs the object tree twice over sources loaded once:

1. **Analysis pass.** A full compile with every method compiled, so an error in an unused method is still an error. It records the call graph and produces no output. It does not compose, and it defers the limits that removal can cure (hub RAM and the DEBUG capacity). An error here is reported once.
1. **Emit pass.** A full recompile with the used set, which is known before the walk begins. It produces every output. A diagnostic here is an internal defect and is reported as one.

With removal off, only the emit pass runs, with no used set. That is today's code path, unchanged. Both passes run inside the compile layer, never as a second run of the command, so the state a second run would leak (exportdef exports, trace lines, cache counters) does not exist.

The recompile is what makes the removal sound. PNut fixes a method's index, an object's instance slots and a DEBUG record's number at the moment each is emitted, and a call operand shrinks when its index does, so removing methods after compilation would need relocation and re-encoding. A recompile lays all of it out again.

### The graph (`internal/dce`, planned)

- **Node:** an object's compile key and a method name. Names are unique within an object and stable across passes; indices are not.
- **Object identity is the compile key**, not the file name and not the file with its parameter overrides. Every `OBJ` line is compiled on its own, and `distill` merges two only afterwards, when their images are equal. An object's bytes depend on its preprocessed text, the defines and exportdefs in force, and `-d`: the inputs of the cache key. Usage is keyed by that, and is the union over every `OBJ` line with the same key.
- **Edge:** recorded at the semantic level where the back end emits a method index, with the method being compiled as the caller. For P2 that is three sites: a local call, a call into a child (`obj.m`, `obj[i].m`), and the address of a method (`@m`, `@obj.m`), which `COGSPIN` and `TASKSPIN` also encode through. A method pointer called through `var(...)` has no static callee. For P1 it is `call`, `callobj` and `callobjx`, plus `COGNEW` and `COGINIT` of a Spin method. This avoids scanning bytecode, along with its false positives on string data.
- **No method address occurs outside a method body**, because the constant evaluator has no method type and `OBJ` overrides take constants only. So `DAT`, `CON` and `VAR` need no edges.
- **One root:** the top object's first PUB, and nothing else. An `@m` is emitted inside the method that contains it, so it is an edge from that method like a call. A method whose address is taken only in a dead method is dead.
- **Mark** from the root over the edges. It is exact, it removes cycles and it does not depend on declaration order. The **used set** is the marked methods of each compile key. An object with no marked method is **dropped**.

### Applying the used set

- The method table enters only kept methods, PUBs then PRIs in source order, only kept bodies are compiled, and the interface lists only kept PUBs. A child's PUB index in its parent is positional, so all three must come from one used set in one recompile.
- A **dropped object is replayed as its interface only**: its `CON` and struct entries, no PUBs, no image, no `VAR`, and its subtree is not walked. Its `OBJ` symbol stays, so `obj.CONST` and `obj.struct` resolve, but it gets no instance slots, which are written when the parent begins. That is why the used set has to be known before the walk starts. An object used only for its constants is dropped, and in P2 every child carries code, so this is where most of the size comes from.
- A dropped subtree **replays what its compile left behind**: the download baud and the exportdefs. It does not replay DEBUG injects or the total of bytes removed by distilling, since it has no image. The object cache's hit path already holds this record, so one mechanism owns it.
- **Guard:** a `$` read in a `VAR` block reads the previous object's `DAT` location counter, which pruning would change. If the analysis pass sees one, nothing is pruned: the report names the line and the output is the default output.

### The cache

The used set goes into an object's cache key only when removal is on, so default keys are unchanged. An object's outgoing edges become part of the cache payload, so an analysis pass can use cache hits, which needs a bump of the cache format version. `--cache-verify` keeps working: its uncached run is also a removal run.

### Outputs

`.bin`, `.lst`, `.map`, `.obj` and `.flash` come from the emit pass only, so each describes the pruned program and they agree with each other. With removal on, the default is that `-O` writes the same pruned top object as the `.bin`. The map may gain a section listing what was removed, written only when removal is on.

### Command line and report

- **`-u` is the deepest removal on both targets, and is off by default**, so default output stays byte-identical to the reference compilers. There is no OpenSpin-exact mode. P1 `-u` therefore removes more than OpenSpin's `-u` does, and builds programs OpenSpin's `-u` rejects: OpenSpin runs its `COGNEW` pass once per object in table order and does not repeat it, so a target reached only through another object's `COGNEW` target is left unmarked and the second compile then fails on the live `COGNEW` that names it.
- **A long option, for regression testing only,** takes an externally supplied removal list. For P1 that is the list OpenSpin's `-u -v` prints under "Unused Objects:" and "Unused Methods:". The emit pass applies that list instead of the analysis's used set, so removal is tested apart from analysis. Its name is not chosen yet.
- The report goes on the `info` channel (methods removed, objects removed, bytes saved) and the per-method list on the verbose channel. The guard reports on `info`.
- **Size invariant:** removal never makes the output larger, and the output is byte-identical to the default when nothing is removed.

### What the P1 back end provides from its first commit

The edge sites above, recorded from the method that contains each; eager method and object indices as OpenSpin assigns them, applied by the same recompile; dropped objects as interface only, through the same `objtree` result shape as P2; and the compile key as object identity, which in P1 is more than the file name because OpenSpin's preprocessor makes it so.

### How the output is proved

No reference compiler produces this output, so it is certified by legs:

1. **Default invariance:** every suite passes unchanged with removal off.
1. **The whole corpus with removal on:** every program that compiles by default also compiles with removal, with no diagnostic in the emit pass, and the size invariant holds.
1. **Identity:** a program with nothing to remove is byte-identical with and without removal, and adding one uncalled PRI makes the two differ, which shows the leg can fail.
1. **Pruned-source oracle:** a test tool rewrites a source tree from the used set, deleting the unused methods and, for a dropped object, its `OBJ` line with the constants it supplied inlined. The reference compiler (`pnut-ts` for P2, OpenSpin for P1) compiles that tree with no removal, and the result must equal our `.bin` byte for byte. Cases that cannot be written as pruned source are pinned by hand-verified cases.
1. **Against OpenSpin `-u` (P1):** feeding each case's captured OpenSpin removal list through the regression-only option must give OpenSpin's `-u` output byte for byte on every case where OpenSpin's `-u` succeeds. Separately, where it succeeds, our kept set must be contained in its kept set.
1. **Minimality:** hand-verified used sets for cycles, `@m` in a dead method, `COGSPIN` and `TASKSPIN` targets, object arrays, diamonds, constants-only children, and DEBUG-only calls with and without `-d`.

## 5. The P1 compiler

*Built, except the listing, the symbol report, the documentation and unused-method removal.* The P1 compiler implements OpenSpin 1.00.81 in Go. OpenSpin's C++ specifies behaviour only: the output bytes, which error is reported and in what order, the error text and position, and the text of the listing, documentation and reports. Its structure does not carry over. OpenSpin is unmaintained, so where it is proven wrong PNut-Fusion is correct, and each difference is published to P1 users.

### Stages

```
source bytes -> decode -> preprocess -> lex (whole file) -> object compile -> distill -> compose
```

| Stage | Input and output | What must be kept |
|---|---|---|
| decode | file bytes to text | OpenSpin's three-way sniff: a UTF-16 LE byte-order mark or a zero second byte means UTF-16, a UTF-8 byte-order mark means UTF-8, and anything else is Latin-1 |
| preprocess | text to one flat source per object | OpenSpin's preprocessor dialect: `#` in column 0, case-sensitive names, single-pass substitution, and the comment depth carried across lines. Defines pass from object to object as a value. Messages are returned and never fail the compile, except `#error` under the alternate rules |
| lex | flat source to tokens, plus the first lexical error | **The whole file is lexed before anything else is compiled**, so every lexical error is reported before any parse error, however early the parse error comes. Backing up is a move of the token index |
| object compile | tokens to declarations (pass 1); the compiled children to the object image (pass 2) | OpenSpin's order: the block index, CON in two passes, VAR, DAT in two passes, PUB and PRI headers and bodies, the interface, the clock and stack checks, the listing and the documentation. Each method block is compiled again until two passes agree on its size |
| distill | linked image to the image without duplicate children | the shared `internal/distill` over a P1 layout |
| compose | the top object to `.binary`, `.eeprom` or the DAT-only image | the eeprom image is the binary padded to the eeprom size, with the two stack markers below the start of the stack |

### Packages

Everything P1-specific lives under `internal/p1/`, mirroring `internal/p2/`:

```
internal/p1/
  preproc/      OpenSpin's preprocessor dialect (different in almost every rule from internal/preproc,
                so a package of its own, not a mode)
  token/        the lexer: columns with a tab stop of 8, number parsing, the whole-file lex
  symbols/      the built-in table as Go data, three scopes (built-in, object, method locals),
                ASCII-only case folding
  errtext/      the texts of the compiler's error messages
  expr/         the constant resolver: a typed value (integer or float32), the operator table and
                OpenSpin's float32 rules
  compile/      the object compiler: per-object state, the block passes, the method compiler with its
                size-relaxation loop, the string pool, DAT and the assembler
  isa/          the PASM1 encoder
  clock/        the _clkmode, _xinfreq, _clkfreq, _stack and _free rules and their error order
  listing/      the -v listing and the -s symbol report (planned)
  doc/          the -d documentation (planned)
  objfile/      the codec of a compiled object, as the object heap keeps it
  objlayout/    the P1 distill.Layout over the object header and its 16-bit offset words
  program/      the program as a whole: the P1 objtree.Target, the object heap, the link and
                distilling, the runtime memory check
  compose/      the RAM image, the eeprom image and DAT-only output
```

These packages are shared and unchanged: `objtree`, `distill` (with the additions below), `source` (with P1's search order), `diag` (the position data) and `cli` (output writing and channels).

### The object cache on P1

The object cache (`internal/cache`) keeps P1 objects too, from cache format 2. Every key names its chip, so an entry is never served to the other chip, and a format 1 cache (v0.1.0) is not read. A P1 key holds, beside the P2 inputs it shares (the object's name and preprocessed text, the compiler's version, the working folder and the search folders), the defines in force when the object's preprocess began, with their text and in OpenSpin's case, the brace comments open where the text before it ended, the preprocessor's rules, whether the object is compiled with no preprocessor, and the memory size.

The P1 side is `internal/p1/program/cache.go` and `cachepayload.go`. The object below the top is looked up after its own file and `#include`s are read, in `Begin`. A hit replays what the compile of the object and the objects below it left: the objects themselves, every one of them that the compile stored in the object heap, with what the stages after the compile read of each (file, methods, edges, names, clock, distilled bytes); the files read, which a record of the reads (`--archive`) is told of; the opens, which count toward OpenSpin's 2048-file limit in their order; the preprocessor's messages and the state it handed on; the child files reached, for OpenSpin's `-t` tree; and how deep the subtree nests and the paths of its objects, for the circular reference check. An entry is not served where the compile it stands for would not have done what it holds here: where it would nest too deep, reach an object it is declared under, pass the file limit, or meet an object the heap already holds. The object then compiles, and fails as it would without a cache. An object whose subtree linked an object stored in the heap before the subtree began is not kept.

### Where OpenSpin's global state goes

OpenSpin keeps nearly everything in globals. Here each piece has an owner, under the no-global-state principle (§1):

| OpenSpin state | Owner in Go |
|---|---|
| the compiler data block (the whole compile) | split three ways: compile-wide options in a configuration value, per-object state in the object compiler, per-pass state in the pass |
| the first PUB's parameters and the current file name, which OpenSpin restores after compiling the children | fields of the object's own state, so nothing has to be restored |
| the elementizer and its back-up ring | a token slice and an index |
| the object heap (the first copy stored wins, case-insensitive key, every load counted toward the file limit) | the P1 `objtree.Target` |
| the preprocessor's defines | a state value returned by one object's preprocess and passed to the next |
| the unused-method tables | the dead-code-removal design (§4): a used set keyed by the object's compile key. The removal report keeps OpenSpin's text |

### The seams

- **`objtree.Target`** fits P1 as it stands. `Load` returns the source and the recorded path, which is also the key for the circular-reference check. `Begin` runs pass 1. `Adopt` takes the children, after loading the file again and running pass 1 again with the defines it started with, as OpenSpin does after compiling the children. `Finish` loads the DAT files, runs pass 2, checks the size and returns the bytes. OpenSpin's `-u` second compile is a second whole walk with a used set, driven around the walk, not inside it.
- **`distill`** gains three things for P1: a record limit (`Options{MaxWords}`, reporting overflow as an error), skipping images over 0x20000 bytes (the caller's decision), and the 16-bit offset words of P1 object headers.
- **Errors.** P1 reports `file(line:col) : error : message`, followed by the `Line:` and `Offending Item:` lines, on stdout, with exit code 1. The position is the last token read. This text is P1-specific; it uses the shared position data but not the P2 diagnostic format. Preprocessor messages go to stderr.

### One defined result where OpenSpin has none

OpenSpin's output depends on the machine it was built for in a few places: the signedness of plain `char`, an integer divide by zero in a constant, and float-to-integer conversion out of range. OpenSpin's charter is the same output on every platform, so each of these is an OpenSpin defect. PNut-Fusion gives each one a single, documented result, the same on every host. A divide by zero in a constant is a compile error, and a byte-order mark is always skipped. Go has corners of its own of the same kind: an out-of-range float-to-integer conversion is implementation-dependent, and map iteration order is random. The compiler range-checks every such conversion to one defined result and never lets map order reach its output. Its tests run on both arm64 and amd64.

## 6. Testing and coverage

- `make regress` builds `dist/pnut-fusion` with the release flags and runs the 893-case P2 golden corpus against that binary, which must report the version the build stamped into it; `make regress-inproc` runs the same suites in-process. `make regress-ref` runs the same harness against the reference `pnut-ts` at the corpus's `REFERENCE` level, which proves the harness itself: 893/893 pass.
- **Coverage.** `make coverage` runs the unit tests and every regression suite in one `go test` run with `-coverpkg` over the packages the release binary links, so the profile is merged by the go command and unfiltered. The figure is the `go tool cover -func` total to one decimal place.
- **Coverage audit.** A committed review, `coverage/reviewed.json`, records every unexecuted block as `needs-test`, `defensive` or `host-failure`, each with a one-line reason, keyed by file, enclosing function and normalized text. `make coverage-check` (`tools/covercheck`) exits 0 when every unexecuted block is reviewed, 1 for a new one, 2 when the run is not evaluable (a filtered run, no profile) and 3 when an entry has no real reason. There is no percentage threshold. `make coverage-report` writes the history index and the current release's detail under `docs/coverage/`.
- **Release gate.** `make release-gate` runs thirteen steps, in order: lint, tests, the P2 regression suites, the P1 corpus against OpenSpin, the P1 corpus against `spinc`, the coverage run, the review, OpenSpin's coverage and its review, the report, the Coverage.md row, the CHANGELOG.md section and a strict document audit. It stops at the first failure, and a missing reference tool is a failure, never a skip. It runs locally on the tree to be tagged and never tags or pushes.
- **Suites outside the corpus.** The PNut-TS suites that were not golden-file cases are Go tests: the command line, clean-up after a failed build, the object cache and the startup messages are under `internal/cli` and `internal/cache`; the `pnutFloat` and `cordicQ` unit tests are under `internal/p2/pfloat`, and the constant-scan unit tests are in `internal/cli/constant_scan_test.go`.
- **P1 corpus and harness (built).** `testdata/p1/` holds 677 P1 golden cases: the focused cases, one folder per case in nine `<AREA>-tests` directories, and `PROGRAMS/`. Each directory's `MANIFEST` names every case's inputs and runs in neutral option terms, and `internal/p1corpus` parses it and holds the directory to it. Large inputs the repository can make are named by generator and sha256, not committed. A run whose OpenSpin result rests on undefined behaviour names its entry of the committed ledger, `testdata/p1/OPENSPIN-DEFECTS.md`, and never gets a golden; `internal/p1corpus` reads that ledger and refuses a marker whose entry is missing or names no case. A run on which PNut-Fusion corrects a ledgered defect carries `corrects=<entry>`, and its `.EXPECT` files, beside the goldens, hold what PNut-Fusion's compiler must produce instead; only our compiler is judged on them, and a reference compiler is always judged on the goldens. A CI test also keeps every path portable to case-insensitive and Windows file systems. `testdata/p1/PROGRAMS/` holds a sample of whole programs from the Parallax OBEX, each under its author's licence (`testdata/p1/SOURCES.md` is the notice). Each program runs the default and unused-method compiles, the removal report and the four report modes, with the shared `lib/` folder as an include folder.
- **P1 goldens.** They were captured once from OpenSpin 1.00.81 by `internal/tools/p1gold`, which runs every capture through a sanitizer build of OpenSpin and refuses a golden for a run whose behaviour varies by host. They are never edited or regenerated. The eeprom image is never a golden: the harness derives it from the binary golden and compares.
- **P1 harness.** `TestP1` runs every manifest run in its own staging folder against an external P1 compiler (`PNUT_FUSION_P1_COMPILER`), which must report the level `testdata/p1/REFERENCE` names; `make regress-p1-ref` runs it against the pinned OpenSpin, built by `make p1-tools` into `dist/ref/`. `make regress-p1-spinc` compiles the default and unused-method runs with Spin Tools' `spinc` as a disagreement detector: the disagreements it finds must equal the committed baseline `testdata/p1/spinc-classes.txt`, each in a named class. It never decides what is correct. `make p1-refcover` measures OpenSpin's line coverage over the whole corpus, and `make p1-coverage-check` holds every line not run to a review, `coverage/openspin-reviewed.json`, as `make coverage-check` does for the Go profile. The P1 targets use one job unless `P1_PARALLEL` says otherwise. [Testing](../Testing.md#the-p1-corpus) and [Coverage](../Coverage.md#openspins-coverage) describe them for contributors.

## 7. P2 port milestones

All eight milestones are complete: every case of the golden corpus passes, byte for byte.

| # | Scope | Suites |
|---|---|---|
| 1 | cli, diag, source, preproc | FULL-preproc, PREPROC (.pre), CLI preprocessor cases |
| 2 | token, symbols, eval, CON | FULL-resolver, CON |
| 3 | DAT, PASM2, isa | DAT-PASM, ENCODING |
| 4 | VAR, methods, blocks, expressions | SPIN, VAR, LANG-FEAT, LANG-VER |
| 5 | OBJ, objtree, distill | OBJ, INCLUDE |
| 6 | DEBUG, compose, ext, flash, clock | DBG, DBG-CROP, COL, FLASH, LOADER, V52A |
| 7 | error paths | EXCEPT, LARGE, COV |
| 8 | map, cache, remaining CLI | MAP, CACHE*, CLI*, CLEANUP |

Next come the P1 port (OpenSpin), which reuses everything outside `p2/`, and then dead-code removal for both targets.

## 8. Command line

The P2 options are those of pnut-ts 1.55.13, apart from the deliberate differences that [CommandLine.md](../CommandLine.md#where-pnut-fusion-differs-from-pnut-ts) lists. In the P1 port the target will be chosen from the file extension, and P1-only options will be added as a union. Where an OpenSpin letter collides with a pnut-ts letter, the pnut-ts meaning wins and the OpenSpin feature gets a long-form name:

| OpenSpin option | pnut-ts already uses the letter for | OpenSpin feature gets (planned) |
|---|---|---|
| `-d` doc mode | DEBUG | `--doc` |
| `-a` alternate preprocessor rules | `.binary` name | `--alt-preproc` |

Two more differences share a letter's meaning but not its form, so the port decides them deliberately:

| OpenSpin option | OpenSpin takes | pnut-ts takes |
|---|---|---|
| `-o` | the output file name, used verbatim | a base name, to which the extension is added |
| `-D`, `-I` | exactly one value per option | one or more values per option |

Neither `--doc` nor `--alt-preproc` exists yet. The full mapping table will be settled with the P1 port. The P1-only letters with no pnut-ts meaning (`-L -b -e -c -t -f -p -M -s -u`) join as a union.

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

[go-badge]: https://img.shields.io/badge/Go-v1.27-blue
