# Hardware probes

Small Spin2/PASM2 programs that run on a real Propeller 2 to settle what the **chip** does, where a compiler cannot be its own witness, and PNut.exe checks that settle what PNut.exe compiles. The results are the evidence behind [Known Issues](../KnownIssues.md).

| Filename | Purpose | Description |
| --- | --- | --- |
| [calld_far_hub_raw.spin2](calld_far_hub_raw.spin2) | Probe 1 | far `CALLD` written as a raw long: is the 20-bit field bytes or longs? |
| [calld_far_hub_compiled.spin2](calld_far_hub_compiled.spin2) | Probe 1 | the same call encoded by the compiler |
| [calld_far_hub_legs.spin2](calld_far_hub_legs.spin2) | Probe 1b | the same question with positive and negative control legs |
| [calld_far_hub_workaround.spin2](calld_far_hub_workaround.spin2) | Probe 2 | do the two workarounds land on their labels? |
| [pnut-exe/](pnut-exe/) | PNut.exe checks | `exp_tiny` and `exp_tiny_workaround`, with the listings and objects PNut.exe made as `.GOLD` files |
| [logs/](logs/) | Results | the log of each probe run on a P2 |

Each probe is described below: what question it answers, why it is built the way it is, how to run it, and what each possible result means. New probes are added to the end of this page.

## Running a probe

From this folder, with a P2 connected:

```text
pnut-ts -d <probe>.spin2
pnut-term-ts --headless -r <probe>.bin --end-marker --timeout 10
```

Every probe compiles with DEBUG (`-d`) and ends by printing `END_SESSION`, so
the headless run stops by itself. `pnut-term-ts` writes the run's log into
`logs/` here; those logs are the record of each result.

**Every probe from 1b on has positive and negative legs.** A positive leg reaches each
possible outcome by an unambiguous route and shows it reports; a negative leg
shows a wrong landing is caught rather than misread. A probe's answer counts
only when all its control legs pass in the same run.

Before running, compare the probe's listing (`pnut-ts -d -l <probe>.spin2`)
with the addresses stated in the notes at the top of the file. The probes rely on code
being placed at exact hub addresses, and the listing is how that is checked
without trusting the instruction under test.

---

## Probe 1 - far relative `CALLD` from hub: is the 20-bit field bytes or longs?

**Files:** `calld_far_hub_raw.spin2`, `calld_far_hub_compiled.spin2`

**Question.** `CALLD PA|PB|PTRA|PTRB,#label` executed from hub, with the label
too far for the short 9-bit form, uses a 20-bit relative field. PNut v55 stores
a long-aligned distance in that field as a count of **longs**
(`p2com.asm`, `@@op_calld_irh`), and pnut-ts copies it. The P2 knowledge base
says the chip reads the field as **bytes** in hub execution. If the knowledge
base is right, every such call lands at the wrong address.

**Why it is built this way.**

- `calld_far_hub_raw.spin2` writes the CALLD as a raw `long` ($FE10_0400:
  always, CALLD PA, relative, field 1024). No assembler encodes the instruction
  under test, so the result depends only on the chip. A marker sits at each
  possible landing address: `$804` (field read as bytes) and `$1404` (field
  read as longs).
- `calld_far_hub_compiled.spin2` lets the compiler encode `calld pa,#land_target`
  for a label 1024 bytes ahead. pnut-ts writes field 256 (1024/4). The chip
  either reaches the label (`$804`, reading longs) or stops a quarter of the way
  (`$504`, reading bytes). This shows what the bug, if it is one, does to a
  real program.
- Every gap between markers is filled with jumps to a TRAP marker. Zero-filled
  hub memory executes as `NOP`s, so without the fill a wrong landing would slide
  forward into the next marker and print a misleading answer.
- The program starts in cog execution at `$000` and jumps to `$400`, so the
  CALLD runs from hub.

**Expected listing addresses** (checked with pnut-ts 1.55.12, 2026-12-01):

| Probe | `probe` | markers | trap |
|---|---|---|---|
| raw | `$400` = `00 04 10 FE` | BYTES `$804`, LONGS `$1404` | `$1800` |
| compiled | `$400` = `00 01 10 FE` | SHORT `$504`, TARGET `$804` | `$1000` |

**Reading the result.**

| raw prints | compiled prints | Meaning |
|---|---|---|
| `BYTES` | `SHORT` | The chip reads bytes; PNut's encoding is wrong. Report to Parallax with these two programs. |
| `LONGS` | `TARGET` | The chip reads longs; PNut is right and the knowledge-base entry is wrong. |
| `TRAP` or `NEITHER` | (neither) | The probe's assumptions are wrong; stop and re-examine it before concluding anything. |

### Probe 1b - the same question with positive and negative legs: `calld_far_hub_legs.spin2`

The two programs above each answer once, but nothing in them shows the
instrument working: the LONGS, TRAP and NEITHER markers never print, so a
broken marker could not be told from a true answer. This program runs every
leg in one session and reports each one.

**How it works.** One launch slot at hub `$400`. For each leg the runner
writes an instruction word into the slot and jumps to it. Wherever control
lands, a marker records its id and reports; every other long in the landing
area jumps to TRAP (id 0). Each leg carries two predictions: the id if the
chip reads the 20-bit field as bytes, and the id if it reads longs.

| Id | Address | Meaning |
|---|---|---|
| 1 | `$0404` | fell through: the slot did not transfer |
| 2 | `$0724` | the short-form control's target |
| 3 | `$0804` | `$404 + 1024` |
| 4 | `$1404` | `$404 + 4096` (= `$404 + 1024 × 4`) |
| 5 | `$4404` | `$404 + 4096 × 4` |
| 0 | `$4700` | TRAP: anywhere else |

| Leg | Instruction in the slot | Bytes → | Longs → | Purpose |
|---|---|---|---|---|
| 1–5 | `jmp #\` each marker | that marker | that marker | **positive controls**: every marker reports when reached |
| 6 | `jmp #\$7EC` (inside the fill) | 0 | 0 | **negative control**: a stray landing reaches TRAP, never a marker |
| 7 | `calld pa,#rel9` field 200 | 2 | 2 | **positive control** for a relative CALLD: the short form, documented as ×4 in hub |
| 8 | `calld pa,#rel20` field 1024 | 3 | 4 | test |
| 9 | `calld pa,#rel20` field 4096 | 4 | 5 | test, a second distance |
| 10–12 | `calld pb/ptra/ptrb,#rel20` field 1024 | 3 | 4 | test, every register variant (the COV golden uses PTRA) |
| 13 | `calld pa,#rel20` field 1000 | 0 | 0 | **negative test**: no marker either way |
| 14 | the compiler's `calld pa,#m804` (read from the slot at start) | 0 | 3 | what pnut-ts's encoding does |

Every hand-encoded word was cross-checked against the assembler (2026-12-02):
`calld pa,#rel9` assembles to `$FB27ECC8`, and the absolute 20-bit forms for
PA/PB/PTRA/PTRB to `$FE00…`, `$FE20…`, `$FE40…`, `$FE60…` (R=1 adds `$0010_0000`).

**Reading the result.** Every leg prints the word it ran, the id it landed on,
both predictions and a verdict. **Legs 1–7 and 13 must all say
"as predicted"**; if any does not, the probe is broken and the test legs mean
nothing. Then legs 8–12 all say BYTES, or all say LONGS, and leg 14 agrees
with them (BYTES: it landed in the trap 256 bytes ahead; LONGS: on its label).
The SUMMARY line counts each verdict; any "unexpected" fails the run.

### Probe 1 results

**Probe 1 (2026-12-02, PNut-Term-TS v1.1.2, binaries built by pnut-ts 1.55.12):**

| Probe | Printed | Log |
|---|---|---|
| raw | `BYTES: hub CALLD relative field is a byte offset` | `logs/debug_261202-001214.log` |
| compiled | `SHORT: compiled CALLD landed 1/4 of the way (chip read the long-count field as bytes)` | `logs/debug_261202-001158.log` |

Both runs read as bytes, but neither had control legs, so the conclusion
waits for probe 1b.

**Probe 1b (2026-12-02, `logs/debug_261202-001804.log`):** `SUMMARY: legs 14  bytes 6  longs 0
unexpected 0`.

- Controls: legs 1–7 and 13 all "as predicted". Every marker reports when reached, a stray
  landing reaches TRAP, and the short form `calld pa,#rel9` lands at `$404 + 200×4`.
- Tests: legs 8–12 all BYTES, for both distances and all four registers (PA, PB, PTRA, PTRB).
- Leg 14: pnut-ts's own `calld pa,#m804` assembles to `$FE10_0100` and lands in the trap
  256 bytes ahead, not on its label.

**Conclusion (probe 1).** Executed from hub, the 20-bit relative field of `CALLD PA|PB|PTRA|PTRB` is a
**byte** offset. (The 9-bit short form is scaled by 4.) PNut v55 and pnut-ts 1.55.12 store a far,
long-aligned distance as a count of longs, so such calls land at a quarter of the distance.

---

## Probe 2 - do the workarounds for far hub `CALLD` land on their labels?

**File:** `calld_far_hub_workaround.spin2`

**Question.** PNut-Fusion carries the far hub `CALLD` error as a known erratum, with two
workarounds. Before they are published, do both land on their label, forward and backward?

- **Absolute:** `calld pa,#\label`, for code that runs at its assembled hub address.
- **Raw long:** `long $FE10_0000 | ((label - ($ + 4)) & $F_FFFF)`, position-independent (PTRA
  shown with `$FE50_0000`).

**How it works.** The instructions are assembled in place at fixed sites; the runner jumps to each
site. Markers BACK (`$404`, id 1) and FWD (`$1824`, id 2) report; every other long traps (id 0).
Sites E and F hold the compiler's own relative form, placed so its wrong landings (`$C24`, `$728`)
fall on aligned trap longs.

| Leg | Jumps to | Expect | Purpose |
|---|---|---|---|
| 1, 2 | BACK, FWD | 1, 2 | positive controls: each marker reports |
| 3, 4 | `$C24`, `$728` | 0, 0 | negative controls: the compiler form's wrong landings trap |
| 5, 7 | `calld pa,#\` FWD / BACK | 2, 1 | absolute workaround, both directions |
| 6, 8 | raw long PA, FWD / BACK | 2, 1 | raw-long workaround, both directions |
| 9, 10 | raw long PTRA, FWD / BACK | 2, 1 | another register |
| 11, 12 | the compiler's `calld pa,#` FWD / BACK | 0, 0 | the erratum still present (2/1 here would mean the compiler is fixed) |

**Expected listing** (pnut-ts 1.55.12, 2026-12-02): `$800` `FE001824` `FE10101C` `FE000404`
`FE1FFBF4`, `$810` `FE501010` `FE5FFBEC`, `$820` `FE100400`, `$830` `FE1FFEF4`; markers at `$404`,
`$1824`; TRAP `$2000`.

**Reading the result.** Every leg must print "as expected" and the SUMMARY must show
`unexpected 0`. A failing control (1–4) invalidates the run; a failing workaround leg (5–10) means
that workaround must not be published.

**Result (2026-12-02, `logs/debug_261202-003644.log`):** `SUMMARY: legs 12  unexpected 0`.
Controls 1–4 as expected. Both workarounds land on their labels forward and backward, with PA and
PTRA (legs 5–10). The compiler's own relative form lands wrong in both directions (legs 11–12):
the erratum affects backward calls too. **Both workarounds are proven and may be published.**

---

## PNut.exe checks - `pnut-exe/`

Some questions are about what PNut.exe itself compiles, not about the chip: a constant it folds,
a message it prints. These files are compiled with PNut.exe on Windows (no P2 needed), and the
listing is read against the controls in the notes at the top of each file. As with the probes, the answer counts
only when every control reads as stated.

### Check 1 - `pnut-exe/exp_tiny.spin2`: `EXP2`/`EXP10`/`EXP` of a tiny constant

**Question.** PNut's float `EXP` routine shifts the fraction by a count that can reach 32 or more
for tiny inputs; x86 uses only the low 5 bits of that count. Does PNut.exe fold `EXP2(1e-20)` to
1.0, or to the wrong value pnut-ts (a transcription of that routine) gives?

**Reading the result.** Controls `C0`–`C2` must read `$3F80_0000`, `$4000_0000`, `$3F80_0000`.
Then `T1`–`T3` all `$3F80_0000` means PNut is correct and pnut-ts is not; any other value (pnut-ts
gives `$3F91_7578`, `$3FC3_BD30`, `$3F99_EE12`) means PNut folds them wrong.

**Result (PNut.exe v55, 2026-12-02, `pnut-exe/exp_tiny.lst.GOLD`):** controls `$3F80_0000`, `$4000_0000`,
`$3F80_0000` as stated; `T1`–`T3` read `$3F91_7578`, `$3FC3_BD30`, `$3F99_EE12`. **PNut folds them
wrong**, and pnut-ts matches it (the `.obj` is byte-identical to PNut.exe's).

### Check 2 - `pnut-exe/exp_tiny_workaround.spin2`: the workaround for Check 1

**Question.** Does the guard `FABS(x) <. 1e-9 ? 1.0 : EXP2(x)` (and the `EXP10`, `EXP` forms) fold
to 1.0 on PNut.exe, while leaving normal arguments alone? Where exactly does the defect start?

**Reading the result.** Controls `C0`–`C2` and the defect lines `D1`, `D2` must read as the file's
notes state (`D1`/`D2` show the compiler still has the defect, so the workaround legs test something).
Then `W1`–`W5` must read as stated.

**Result (PNut.exe v55, 2026-12-02, `pnut-exe/exp_tiny_workaround.lst.GOLD`):** every line reads as stated:
`EXP2(2.4e-10)` correct, `EXP2(2.3e-10)` `$3FFD_DA0E` and `EXP2(-2.3e-10)` `$3F01_154D` (the
defect, just below 2^-32), guarded forms `$3F80_0000`, guarded `EXP2(0.5)` `$3FB5_04F3`.
**The workaround is proven and may be published.** pnut-ts's `.obj` is byte-identical to PNut.exe's.

---

- [Top README](../README.md) - Return to the top-level README for this repository
