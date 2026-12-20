# PNut-Fusion (PNuts) - Errata

Known errors that PNut-Fusion (PNuts) carries from PNut v55 and PNut-TS on purpose, so its output stays byte-identical to theirs, with the way around each.

![Project Maintenance][maintenance-shield]

[![License][license-shield]](LICENSE)

![GO][go-badge]

[![Release][Release-shield]](https://github.com/ironsheep/PNut-Fusion/releases)

[![GitHub issues][Issues-shield]](https://github.com/ironsheep/PNut-Fusion/issues)

On this page you'll learn which errors in PNut v55 and PNut-TS reach your program through PNut-Fusion, how to recognise each one in your code and your listing, and what to write instead. Each entry has its evidence: a program that was run on a P2 or compiled with PNut.exe, with control legs in the same run. An entry is listed here only when it has that.

PNut-Fusion matches PNut and PNut-TS, which are kept in step, so it matches their errors. We do not fix them here: a fix would make our output differ from theirs. The errors are reported to the PNut developer. When PNut changes, PNut-TS follows it, and this page changes with our release after that.

## Table of Contents

On this Page:

- [Release 0.1.0](#release-010) - the errata of this release
  - [E1 - far relative CALLD from hub](#e1---far-relative-calld-from-hub) - lands at a quarter of the distance
  - [E2 - EXP2, EXP10 and EXP of a tiny constant](#e2---exp2-exp10-and-exp-of-a-tiny-constant) - folds to a value that is not 1.0

Additional pages:

- [README](README.md) - what PNut-Fusion is and how to install it
- [CommandLine](CommandLine.md) - every option, and where we differ from pnut-ts
- [Porting](Porting.md) - what PNut-Fusion and PNut-TS accept that PNut does not
- [ChangeLog](CHANGELOG.md) - history of releases

## Release 0.1.0

Compiled against the PNut v55 runtime and checked against PNut-TS 1.55.13. Both errors below are in PNut v55, and PNut-TS carries both.

### E1 - far relative CALLD from hub

**Symptom.** A `CALLD PA|PB|PTRA|PTRB,#label` in hub code, where the label is too far for the short 9-bit form and its distance is a multiple of 4, assembles to the 20-bit relative form with the distance counted in **longs**. The chip reads that field as **bytes** when it executes from hub, so the call lands at one quarter of the distance to the label. This holds for calls forward and backward.

**Affected code.** Only a `CALLD` with PA, PB, PTRA or PTRB as the register, written with a relative label (`calld pa,#label`), executed from hub, to a label beyond the short form's reach. The absolute form `#\label` is not in it (see the first workaround). The probes ran hub execution only, so nothing here is claimed about any other code.

**How to recognise it.** In the listing, the instruction long of such a call starts with `$FE1`, `$FE3`, `$FE5` or `$FE7` (PA, PB, PTRA, PTRB), and its low 20 bits hold one quarter of the byte distance to the label. A label 1024 bytes ahead assembles to `$FE10_0100`, where the chip wants `$FE10_0400`. At run time the call returns from the wrong place, or never lands on the label.

**Workaround one.** Use the absolute form, for code that runs at the hub address it was assembled for:

```spin2
DAT
              orgh      $400
              calld     pa,#\far_label           ' absolute, lands on the label
```

**Workaround two.** Write the instruction as a raw long holding the byte distance. This one is position independent, and works forward and backward. The register is chosen by the constant: `$FE10_0000` for PA, `$FE30_0000` for PB, `$FE50_0000` for PTRA, `$FE70_0000` for PTRB:

```spin2
DAT
              long      $FE10_0000 | ((far_label - ($ + 4)) & $F_FFFF)    ' calld pa,#far_label
              long      $FE50_0000 | ((far_label - ($ + 4)) & $F_FFFF)    ' calld ptra,#far_label
```

**Evidence.** A 14-leg program run on a P2 showed the chip reads the field as bytes, for both distances and all four registers, with control legs that reach each marker and a leg that shows a stray landing is caught. A second program, **hw-probes/calld_far_hub_workaround.spin2**, ran all 12 legs on 2026-12-02 with no unexpected result: both workarounds land on their label forward and backward, and the compiler's own relative form lands wrong in both directions. The log is **hw-probes/logs/debug_261202-003644.log**, and the [probe notes](hw-probes/README.md) explain each leg.

### E2 - EXP2, EXP10 and EXP of a tiny constant

**Symptom.** When the compiler folds `EXP2(x)`, `EXP10(x)` or `EXP(x)` for a constant `x` with `0 < |x * log2(base)| < 2^-32`, the folded value is not 1.0: it is up to a factor of two away from it. `EXP2(2.3e-10)` folds to about 1.98 (`$3FFD_DA0E`) and `EXP2(-2.3e-10)` to about 0.50 (`$3F01_154D`). In single precision the correct answer for every argument in that range is exactly 1.0 (`$3F80_0000`).

**Affected code.** A constant expression that calls `EXP2`, `EXP10` or `EXP` with a nonzero argument that small, such as `EXP2(1e-20)`. These functions need `{Spin2_v51}` or later. The run-time `EXP2` of a variable is not in it: this is a compile-time fold only. Arguments of 2.4e-10 and above, and zero, fold correctly.

**How to recognise it.** A constant that should be 1.0 reads another value in the listing. `EXP2(1e-20)` reads `$3F91_7578`, `EXP10(1e-20)` reads `$3FC3_BD30` and `EXP(1e-20)` reads `$3F99_EE12`.

**Workaround.** Guard the call so the fold never sees a tiny argument, or write `1.0` where the argument is known. The guard is exact for `EXP2`, `EXP10` and `EXP` alike, and leaves ordinary arguments alone:

```spin2
{Spin2_v51}
CON
  tiny = 1e-20
  e2   = FABS(tiny) <. 1e-9 ? 1.0 : EXP2(tiny)
  e10  = FABS(tiny) <. 1e-9 ? 1.0 : EXP10(tiny)
  ee   = FABS(tiny) <. 1e-9 ? 1.0 : EXP(tiny)
```

**Evidence.** Compiled with PNut.exe v55: **hw-probes/pnut-exe/exp_tiny.spin2** reproduces the three wrong values with its controls reading as stated. **hw-probes/pnut-exe/exp_tiny_workaround.spin2** shows the guarded forms and the literal read `$3F80_0000`, the guarded `EXP2(0.5)` reads `$3FB5_04F3`, and the unguarded `EXP2(2.3e-10)` still has the defect. The listing is **hw-probes/pnut-exe/exp_tiny_workaround.lst.GOLD**. PNut-Fusion's listing for `exp_tiny.spin2` carries the same three values.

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
