# PNut-Fusion - Installing on macOS

A native, cross-platform compiler for the Parallax Propeller (P1 and P2), written in Go.

![Project Maintenance][maintenance-shield]

[![License][license-shield]](LICENSE)

[![Release][Release-shield]](https://github.com/ironsheep/PNut-Fusion/releases)

On this page you'll install PNut-Fusion on a Mac, and compile your first program with it.

## Table of Contents

On this Page:

- [Before you start](#before-you-start) - which download fits your Mac
- [Install PNut-Fusion](#install-pnut-fusion) - download it and drag it into place
- [Set the PATH](#set-the-path) - so you can run `pnuts` from any folder
- [Your first compile](#your-first-compile) - one small program for each chip
- [Update PNut-Fusion](#update-pnut-fusion) - and how to go back to the version you had
- [If something goes wrong](#if-something-goes-wrong) - what the common messages mean
- [Next steps](#next-steps) - VS Code, and loading your program onto a board

Additional pages:

- [README](README.md) - what PNut-Fusion is
- [Installing on Windows](INSTALL-Windows.md)
- [Installing on Linux and Raspberry Pi](INSTALL-Linux.md)
- [Using VS Code](VSCODE.md) - compile from the editor
- [CommandLine](CommandLine.md) - every option of the compiler

## Before you start

PNut-Fusion needs macOS 13 (Ventura) or later. From the Apple menu choose **About This Mac** and look at the chip or processor:

| It says | Download |
| --- | --- |
| Apple M1, M2 or any later Apple chip | `pnut-fusion-macos-arm64-{MMmmpp}.zip` |
| Intel | `pnut-fusion-macos-x64-{MMmmpp}.zip` |

`{MMmmpp}` is the version: `000402` is v0.4.2.

There is nothing else to install. PNut-Fusion is one program and needs no runtime.

## Install PNut-Fusion

PNut-Fusion goes in `/Applications/pnut_fusion`, beside PNut-TS in `/Applications/pnut_ts` if you have it. You can keep both. We recommend this place because the Spin2 extension for VS Code looks for compilers there, and because we can help each other more easily when our machines are set up the same.

1. Download the .zip file for your Mac from the [PNut-Fusion Releases](https://github.com/ironsheep/PNut-Fusion/releases) page, under **Assets**.
1. Double-click the .zip file. It leaves a .dmg file.
1. Double-click the .dmg file. A window opens.
1. In that window, drag the `pnut_fusion` folder onto the **Applications** folder.
1. Close the window, and eject **PNut-Fusion** in the Finder.

The .dmg file and the program in it are signed, and Apple has checked them, so macOS opens them without a warning.

**To check the download first** (optional), compare its sum with the line for it in `checksums.txt`, which is on the same release page. In the Terminal, for version 0.4.2 on an Apple chip:

```bash
shasum -a 256 ~/Downloads/pnut-fusion-macos-arm64-000402.zip
```

## Set the PATH

The PATH is the list of folders your terminal searches for programs. Macs use the zsh shell unless you chose another. Open the **Terminal** app and run this line once:

```bash
echo 'export PATH="$PATH:/Applications/pnut_fusion"' >> ~/.zshrc
```

If you use bash, the file is `~/.bash_profile` in place of `~/.zshrc`. `echo $SHELL` tells you which shell you have.

Open a **new** Terminal window, and check it:

```bash
pnuts -V
```

It prints its version, for example `pnuts v0.4.2 (Spin2 v41–v55)`.

## Your first compile

Each of these programs blinks an LED. Make a folder for them, and save the one for your chip.

**For the P1**, save this as `blink1.spin`:

```spin
CON
  _clkmode = xtal1 + pll16x
  _xinfreq = 5_000_000
  LED = 16                      ' the pin your LED is on

PUB main
  dira[LED] := 1
  repeat
    !outa[LED]
    waitcnt(clkfreq / 2 + cnt)
```

**For the P2**, save this as `blink2.spin2`:

```spin2
CON
  _clkfreq = 160_000_000
  LED = 56                      ' the pin your LED is on

PUB main()
  repeat
    pintoggle(LED)
    waitms(500)
```

In the Terminal, go to the folder you saved it in: type `cd` and a space, drag the folder onto the window, and press Return. Then compile it. The file's ending tells `pnuts` which chip it is for:

```text
$ pnuts -q blink1.spin
pnuts: Wrote blink1.binary (48 bytes)
$ pnuts -q blink2.spin2
pnuts: Wrote blink2.bin (6300 bytes)
```

The `.binary` or `.bin` file is your program, ready to load onto the board. `-q` leaves out the lines that name the compiler and its version.

If you make a mistake, `pnuts` tells you the file, the line and what it found there. Try it: take the `:` out of `:=`, or misspell a name.

## Update PNut-Fusion

Keep the version you have until you know the new one works for all your projects. In the Finder, in the **Applications** folder:

1. Move `pnut_fusion-prior` to the Trash, if there is one.
1. Rename `pnut_fusion` to `pnut_fusion-prior`.
1. [Install](#install-pnut-fusion) the new version as you did the first. The PATH stays as it is.

If a project does not compile as it did, you still have the earlier version and can run it by its full name:

```bash
/Applications/pnut_fusion-prior/pnuts blink2.spin2
```

To go back to it for good, move `pnut_fusion` to the Trash and rename `pnut_fusion-prior` to `pnut_fusion`. Please tell us when this happens, on the [issues page](https://github.com/ironsheep/PNut-Fusion/issues).

## If something goes wrong

| You see | It means |
| --- | --- |
| `command not found: pnuts` | The Terminal window was open before you set the PATH, or the folder is in another place. Open a new window, then check that `ls /Applications/pnut_fusion/pnuts` finds the program |
| `bad CPU type in executable` | The download is for the other kind of Mac. See [Before you start](#before-you-start) |
| The Finder says an item named `pnut_fusion` already exists | You have a version already. [Update](#update-pnut-fusion) says how to set it aside |

## Next steps

- **Compile from your editor**: [Using VS Code](VSCODE.md).
- **Load your program onto a board.** `pnuts` compiles, and another program does the loading. For the P2 that is [PNut-Term-TS](https://github.com/ironsheep/PNut-Term-TS/releases), which also shows the output of `debug()`; the setup steps for it are on the Spin2 extension's [macOS page](https://github.com/ironsheep/P2-vscode-langserv-extension/blob/main/TASKS-User-macOS.md#installing-pnut-term-ts-on-macos). For the P1, `proploader` from [FlexProp](https://github.com/totalspectrum/flexprop/releases) loads a `.binary` file.
- **See what else it can do**: [CommandLine](CommandLine.md) has every option.

## License

Licensed under the MIT License.

Follow these links for more information:

### [Copyright](copyright) | [License](LICENSE)

[maintenance-shield]: https://img.shields.io/badge/maintainer-stephen%40ironsheep%2ebiz-blue.svg?style=for-the-badge

[license-shield]: https://img.shields.io/badge/License-MIT-yellow.svg

[Release-shield]: https://img.shields.io/github/release/ironsheep/PNut-Fusion/all.svg
