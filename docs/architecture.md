# PNut-Fusion Architecture Plan

Status: **proposal for review** before the P2 port begins. It is based on a study of the PNut-TS v1.55.12 source, and of how two existing Propeller compilers remove unused code: OpenSpin (`-u`) and Spin Tools ("remove unused methods").

## 1. Principles

1. **The compiler is a library; the CLI is a thin shell.**
   - `compile.Run(cfg) → Result` returns every output as bytes, plus diagnostics.
   - Only `internal/cli` touches the filesystem for outputs: it writes them and removes them when a build fails.
   - This is what lets the regression suite run in-process, in parallel and under coverage.
2. **No process-global state.**
   - There is no `os.Chdir`, no package-level mutable variables and no static counters. PNut-TS has `SpinDocument.nextDocumentId` and `SymbolEntry.nextInstanceNumber`; in Go these become per-compile counters.
   - The working directory, include folders, clock source (`__DATE__`/`__TIME__`, the map's `Generated:` line) and output streams are all injected through `Config`.
3. **Fidelity is traceable.** PNut-TS is a translation of Chip Gracey's x86 PNut. Each ported Go function keeps the PNut routine name in its doc comment (`// PNut compile_con_blocks`), so that a mismatch with a golden file can be traced back to its source routine.
4. **Organize by compile stage and the data passed between stages, not by TypeScript class.** PNut-TS's 12,000-line `SpinResolver` class becomes one Go package. State is split into explicit sub-structs, and each functional region gets its own file.
5. **P1 is a second target, not an afterthought.**
   - Object recursion, deduplication, distillation, caching, dead-code removal, source loading, diagnostics and output writing are target-agnostic.
   - They work with a `Target` interface.
   - Each language back end implements that interface.

## 2. Package layout

```
cmd/pnut-fusion/            main: version, os.Exit(cli.Run(...))
internal/
  cli/                      pnut-ts-compatible option parsing (commander semantics, help/version
                            text, "PNut-TS:"-style prefixes), dispatch by .spin/.spin2, writes
                            outputs, removes outputs after a failed build
  diag/                     Diagnostic{File, Line, Severity, Text, Code}; Logger (CRLF-terminated,
                            as pnut-ts writes); file:line:error: formatting
  source/                   file location (top-file folder, -I folders, library), decoding,
                            Document = lines + line map back to file/line
  preproc/                  #define/#ifdef/.../#include/#error/#warn/#pragma, by Dialect
                            (P2: PNut-TS rules incl. exportdef; P1: OpenSpin rules)
  image/                    growable little-endian byte image (ObjImage), checksums
  symtab/                   case-insensitive symbol tables, OBJ parameter overlays
  fp32/                     PNut float32 constant math (pnutFloat); P1 checked separately
  objtree/                  target-agnostic recursive OBJ compile: depth limit, circular-ref check,
                            per-variant identity (file + parameter overrides), byte-level dedup,
                            logical→physical child map, recorded instances (for the map)
  distill/                  object distiller algorithm over a target-supplied ImageLayout
  cache/                    object cache: key, manifest, sidecars (target codec for the payload)
  dce/                      dead-code elimination: call graph, mark from roots, UsedSet
  regress/                  golden-file regression harness (exists)
  p2/
    tables/                 generated PASM2/flexcode/opcode/automatic-symbol tables, versioned
    lex/                    elementizer: TextLine → []Element
    compile/                the resolver: one package, one file per region (below)
    isa/                    pure PASM2 instruction encoders (no compiler state)
    cordic/                 QLOG/QEXP for constant folding
    clock/                  clock mode and PLL selection
    debug/                  DEBUG record building and collapsing
    compose/                interpreter, debugger, clock-setter and flash-loader insertion; .bin/.flash
    ext/                    go:embed of Spin2_interpreter/debugger/clock_setter/flash_loader .obj
    listing/                .lst writer
    layout/, mapfile/       object layout decode and .map writer
    regression/             .elem / .pre / .resolv report writers
  p1/
    lex/, compile/, compose/ (eeprom/.binary), listing/   (from OpenSpin, same seams)
  compile/                  top-level driver: Config → target → objtree → compose → Result
```

### The resolver package (`internal/p2/compile`)

PNut-TS's `SpinResolver` shares a few kinds of state across every region: the element cursor, `objImage`, the symbol tables, and the evaluator stack. Splitting the regions into separate Go packages would mean exporting all of that state. Instead it is one package, with the state in named sub-structs (`cursor`, `symbols`, `eval`, `pasm`, `blocks`, `debug`, `object`) on a `compiler` struct. Each region is its own file:

| File | PNut-TS region (spinResolver.ts lines) |
|---|---|
| `pass.go` | compile1 / compile2 drivers, PASM-mode detection (487-615) |
| `con.go` | CON blocks, structs, imported-param overrides (5156-5717) |
| `eval.go` | constant evaluator and fold ALU: resolveExp, getConstant, resolveOperation (8759-9490, 11505-12040) |
| `var.go` | VAR blocks (617-840) |
| `dat.go` | DAT blocks and FILE (842-935, 1313-1855) |
| `pasm.go` | instruction assembly, calling `p2/isa` (1855-3210) |
| `methods.go` | PUB/PRI headers and bodies (3212-3775) |
| `blocks.go` | IF/CASE/REPEAT, block stack, optimizer (3776-4510, 7800-8050) |
| `expr.go`, `terms.go`, `vars.go` | expression, term and variable bytecode (5719-5845, 7227-8760, 9494-11150) |
| `inst.go` | statements, inline ORG (5845-6460) |
| `debug.go` | DEBUG compile (6458-7225) |
| `obj.go` | OBJ id/symbols/blocks, distill call (4732-5155) |
| `final.go` | compile_final (5565-5615) |
| `elements.go` | token navigation (11150-11500) |

## 3. The target interface (sketch)

```go
type Target interface {
    Dialect() preproc.Dialect
    // Pass1 returns the object's OBJ and DAT FILE references.
    Pass1(doc *source.Document, overrides symtab.Overlay) (Refs, error)
    // Pass2 builds the object image from compiled children.
    Pass2(children []objtree.Child, datFiles [][]byte, used dce.UsedSet) (*image.Object, dce.Edges, error)
    Layout() distill.ImageLayout
    Compose(top *image.Object, cfg Config) (Outputs, error)
}
```

`objtree` owns the recursion that `compileRecursively` performs in PNut-TS. That includes re-running pass 1 on the parent after its children compile. PNut-TS has to do this because its resolver instance is shared; in Go, each object gets its own compiler state, so the extra pass is not needed. The output must still be byte-identical.

## 4. Dead-code removal (both targets)

This takes the stronger half of each model studied:

- **OpenSpin** compiles twice. It finds calls by scanning the first image's bytecode, then recompiles without the unused methods and objects.
- **Spin Tools** reference-counts call edges as it compiles and deletes unreferenced methods before layout.

The design:

- **Edges recorded at the semantic level** during pass 2, as in spin-tools. An edge is recorded wherever a method index is emitted:
  - P2: calls, `@method` / `@obj.method`, `COGSPIN`, `TASKSPIN` and method pointers.
  - P1: calls and `COGNEW`/`COGINIT` of a method.
  - This avoids bytecode scanning, along with its string-data false positives.
- **Global mark from the roots**, not reference counting. The roots are the top object's first PUB, plus every method whose address is taken. This removes cycles. It is also independent of order, so it fixes the problems in both OpenSpin's cognew handling and spin-tools' sweep order.
- **Object identity is file + parameter overrides**, not the filename alone.
- **Applied by recompiling with a `UsedSet`**, as OpenSpin does. PNut assigns method indices eagerly, so removing methods after compilation would need relocation. Recompiling lays out indices, offsets and VAR space again for free.
- **Objects with no live methods are dropped**, but their CONs stay resolvable, as in OpenSpin. This includes objects referenced only for constants.
- The feature is **off by default**, so default output stays byte-identical to the reference compilers. It is turned on with `-u`. It gets its own test suite: pruned output is compared against a hand-verified expected set. The suite also checks that every program in the corpus still compiles with `-u`.

## 5. Testing and coverage

- `make regress` runs the 893-case P2 golden corpus in-process. `make regress-ref` runs the same harness against the reference `pnut-ts` at the corpus's `REFERENCE` level, which proves the harness itself: 893/893 pass.
- **Coverage.** `make coverage` runs the unit tests and every regression suite in one `go test` run with `-coverpkg` over the packages the release binary links, so the profile is merged by the go command and unfiltered. The figure is the `go tool cover -func` total to one decimal place.
- **Coverage audit.** A committed review, `coverage/reviewed.json`, records every unexecuted block as `needs-test`, `defensive` or `host-failure`, each with a one-line reason, keyed by file, enclosing function and normalized text. `make coverage-check` (`tools/covercheck`) exits 0 when every unexecuted block is reviewed, 1 for a new one, 2 when the run is not evaluable (a filtered run, no profile) and 3 when an entry has no real reason. There is no percentage threshold. `make coverage-report` writes the history index and the current release's detail under `docs/coverage/`.
- **Release gate.** `make release-gate` runs, in order, lint, tests, the regression suites, the coverage run, the review, the report, the Coverage.md row, the CHANGELOG.md section and a strict document audit, and stops at the first failure. It runs locally on the tree to be tagged and never tags or pushes.
- **Suites still to port.** These depend on features that don't exist yet, so each will be ported alongside its feature:

| PNut-TS suite | Tests |
|---|---|
| `CLI-tests/*` | option and diagnostic behaviour |
| `CLEANUP-tests` | removing outputs after a failed build |
| `CACHE-*`, `CACHE-SWEEP` | the object cache |
| `COV-tests` unit tests (pnutFloat, cordicQ, constantScanAndCompare) | become Go unit tests of `fp32`/`cordic` |
| `SHORT` | startup messages |

- **P1:** the OpenSpin golden corpus, once provided, goes in `testdata/p1/` and runs through the same harness.

## 6. P2 port milestones (each gated by suites turning green)

| # | Scope | Suites |
|---|---|---|
| 1 | cli, diag, source, preproc | FULL-preproc, PREPROC (.pre), CLI preprocessor cases |
| 2 | lex, symtab, eval, CON | FULL-resolver, CON |
| 3 | DAT, PASM2, isa | DAT-PASM, ENCODING |
| 4 | VAR, methods, blocks, expressions | SPIN, VAR, LANG-FEAT, LANG-VER |
| 5 | OBJ, objtree, distill | OBJ, INCLUDE |
| 6 | DEBUG, compose, ext, flash, clock | DBG, DBG-CROP, COL, FLASH, LOADER, V52A |
| 7 | error paths | EXCEPT, LARGE, COV |
| 8 | map, cache, remaining CLI | MAP, CACHE*, CLI*, CLEANUP |

Then comes the P1 port (OpenSpin), which reuses everything outside `p2/`. Dead-code removal follows for both targets.

## 7. Command line

The P2 options are identical to pnut-ts v1.55.12 (see `CommandLine.md` in PNut-TS). The target is chosen from the file extension. P1-only options are added as a union. Where an OpenSpin letter collides with a pnut-ts letter, the pnut-ts meaning wins and the OpenSpin feature gets a long-form name:

| OpenSpin option | pnut-ts already uses the letter for | OpenSpin feature gets |
|---|---|---|
| `-d` doc mode | DEBUG | `--doc` |
| `-a` alternate preprocessor rules | `.binary` name | `--alt-preproc` |

The full mapping table will be settled with the P1 port.
