# PNut-Fusion - Installing on Windows

A native, cross-platform compiler for the Parallax Propeller (P1 and P2), written in Go.

![Project Maintenance][maintenance-shield]

[![License][license-shield]](LICENSE)

[![Release][Release-shield]](https://github.com/ironsheep/PNut-Fusion/releases)

On this page you'll install PNut-Fusion on a Windows computer, and compile your first program with it.

## Table of Contents

On this Page:

- [Before you start](#before-you-start) - which download fits your computer
- [Install PNut-Fusion](#install-pnut-fusion) - download it and move it into place
- [Set the PATH](#set-the-path) - so you can run `pnuts` from any folder
- [Your first compile](#your-first-compile) - one small program for each chip
- [Update PNut-Fusion](#update-pnut-fusion) - and how to go back to the version you had
- [If something goes wrong](#if-something-goes-wrong) - what the common messages mean
- [Next steps](#next-steps) - VS Code, and loading your program onto a board

Additional pages:

- [README](README.md) - what PNut-Fusion is
- [Installing on macOS](INSTALL-macOS.md)
- [Installing on Linux and Raspberry Pi](INSTALL-Linux.md)
- [Using VS Code](VSCODE.md) - compile from the editor
- [CommandLine](CommandLine.md) - every option of the compiler

## Before you start

PNut-Fusion needs Windows 10 or later. Open **Settings**, then **System**, then **About**, and look at **System type**:

| It says | Download |
| --- | --- |
| x64-based processor (most computers) | `pnut-fusion-win-x64-{MMmmpp}.zip` |
| ARM-based processor | `pnut-fusion-win-arm64-{MMmmpp}.zip` |

`{MMmmpp}` is the version: `000402` is v0.4.2.

There is nothing else to install. PNut-Fusion is one program and needs no runtime.

## Install PNut-Fusion

PNut-Fusion goes in `C:\Programs\IronSheepProductions\pnut_fusion`, beside PNut-TS in `C:\Programs\IronSheepProductions\pnut_ts` if you have it. You can keep both. We recommend this place because the Spin2 extension for VS Code looks for compilers there, and because we can help each other more easily when our machines are set up the same.

1. Download the .zip file for your computer from the [PNut-Fusion Releases](https://github.com/ironsheep/PNut-Fusion/releases) page, under **Assets**.
1. In File Explorer, right-click the .zip file, choose **Extract All...**, and then **Extract**.
1. Create the folder `C:\Programs\IronSheepProductions`, if you do not have it. This is `C:\Programs`, and not the `C:\Program Files` that Windows has already.
1. In the extracted folders, find the one named `pnut_fusion`, which has `pnuts.exe` in it. Windows may have put it two folders down.
1. Move that `pnut_fusion` folder into `C:\Programs\IronSheepProductions`. You can then delete the empty folders around it.

You should now have `C:\Programs\IronSheepProductions\pnut_fusion\pnuts.exe`.

The Windows program is not signed, so Windows may warn you about it. **To check the download**, open **PowerShell** and compare its sum with the line for it in `checksums.txt`, which is on the same release page (PowerShell prints it in capitals, which makes no difference). For version 0.4.2 on an x64 computer:

```powershell
Get-FileHash "$HOME\Downloads\pnut-fusion-win-x64-000402.zip"
```

## Set the PATH

The PATH is the list of folders Windows searches for programs.

1. Open **Settings** and search for `environment`.
1. Choose **Edit the system environment variables** to set it for everyone on this computer, which we prefer, and then the **Environment Variables...** button. To set it for yourself alone, choose **Edit environment variables for your account**.
1. Select **Path**, in **System variables** for everyone or in **User variables** for yourself, and choose **Edit...**.
1. Choose **New**, and enter `C:\Programs\IronSheepProductions\pnut_fusion`.
1. Choose **OK** in each window to close it.

Open a **new** Command Prompt or PowerShell window, and check it:

```text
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

In File Explorer, open the folder you saved it in, type `cmd` in the address bar and press Enter. A Command Prompt opens in that folder. Then compile it. The file's ending tells `pnuts` which chip it is for:

```text
> pnuts -q blink1.spin
pnuts: Wrote blink1.binary (48 bytes)
> pnuts -q blink2.spin2
pnuts: Wrote blink2.bin (6300 bytes)
```

The `.binary` or `.bin` file is your program, ready to load onto the board. `-q` leaves out the lines that name the compiler and its version.

If you make a mistake, `pnuts` tells you the file, the line and what it found there. Try it: take the `:` out of `:=`, or misspell a name.

## Update PNut-Fusion

Keep the version you have until you know the new one works for all your projects. In `C:\Programs\IronSheepProductions`:

1. Delete `pnut_fusion-prior`, if there is one.
1. Rename `pnut_fusion` to `pnut_fusion-prior`.
1. [Install](#install-pnut-fusion) the new version as you did the first. The PATH stays as it is.

If a project does not compile as it did, you still have the earlier version and can run it by its full name:

```text
C:\Programs\IronSheepProductions\pnut_fusion-prior\pnuts blink2.spin2
```

To go back to it for good, delete `pnut_fusion` and rename `pnut_fusion-prior` to `pnut_fusion`. Please tell us when this happens, on the [issues page](https://github.com/ironsheep/PNut-Fusion/issues).

## If something goes wrong

| You see | It means |
| --- | --- |
| `'pnuts' is not recognized` | The window was open before you set the PATH, or the folder is in another place. Open a new window, then check that `pnuts.exe` is in the folder you put in the PATH, and not one folder further down |
| `Windows protected your PC` | Windows does not know the program, because it is not signed. If you downloaded it from our releases page, and the sum matches, choose **More info** and then **Run anyway** |
| A message that the app can't run on your PC | The download is for another processor. See [Before you start](#before-you-start) |
| A window opens and closes at once | `pnuts` was started with a double-click. It is run from a Command Prompt, with the name of a file to compile |

## Next steps

- **Compile from your editor**: [Using VS Code](VSCODE.md).
- **Load your program onto a board.** `pnuts` compiles, and another program does the loading. For the P2 that is [PNut-Term-TS](https://github.com/ironsheep/PNut-Term-TS/releases), which also shows the output of `debug()`; the setup steps for it are on the Spin2 extension's [Windows page](https://github.com/ironsheep/P2-vscode-langserv-extension/blob/main/TASKS-User-win.md#installing-pnut-term-ts-on-windows). For the P1, `proploader` from [FlexProp](https://github.com/totalspectrum/flexprop/releases) loads a `.binary` file.
- **See what else it can do**: [CommandLine](CommandLine.md) has every option.

## License

Licensed under the MIT License.

Follow these links for more information:

### [Copyright](copyright) | [License](LICENSE)

[maintenance-shield]: https://img.shields.io/badge/maintainer-stephen%40ironsheep%2ebiz-blue.svg?style=for-the-badge

[license-shield]: https://img.shields.io/badge/License-MIT-yellow.svg

[Release-shield]: https://img.shields.io/github/release/ironsheep/PNut-Fusion/all.svg
