# PNut-Fusion - Installing on Linux and Raspberry Pi

A native, cross-platform compiler for the Parallax Propeller (P1 and P2), written in Go.

![Project Maintenance][maintenance-shield]

[![License][license-shield]](LICENSE)

[![Release][Release-shield]](https://github.com/ironsheep/PNut-Fusion/releases)

On this page you'll install PNut-Fusion on a Raspberry Pi or another Linux machine, and compile your first program with it.

## Table of Contents

On this Page:

- [Before you start](#before-you-start) - which download fits your machine
- [Install PNut-Fusion](#install-pnut-fusion) - download it and move it into place
- [Set the PATH](#set-the-path) - so you can run `pnuts` from any folder
- [Your first compile](#your-first-compile) - one small program for each chip
- [Update PNut-Fusion](#update-pnut-fusion) - and how to go back to the version you had
- [If something goes wrong](#if-something-goes-wrong) - what the common messages mean
- [Next steps](#next-steps) - VS Code, and loading your program onto a board

Additional pages:

- [README](README.md) - what PNut-Fusion is
- [Installing on Windows](INSTALL-Windows.md)
- [Installing on macOS](INSTALL-macOS.md)
- [Using VS Code](VSCODE.md) - compile from the editor
- [CommandLine](CommandLine.md) - every option of the compiler

## Before you start

Ask your machine what processor it has:

```bash
uname -m
```

| It answers | Download |
| --- | --- |
| `aarch64` | `pnut-fusion-linux-arm64-{MMmmpp}.zip`, for a Raspberry Pi with the 64-bit Raspberry Pi OS |
| `x86_64` | `pnut-fusion-linux-x64-{MMmmpp}.zip`, for an Intel or AMD computer |

`{MMmmpp}` is the version: `000402` is v0.4.2.

If it answers `armv7l` or `armv6l`, the Pi runs a 32-bit system, which PNut-Fusion does not support. Install the 64-bit Raspberry Pi OS if your Pi can run it (a Pi 3 or later, or a Zero 2 W).

There is nothing else to install. PNut-Fusion is one program and needs no runtime.

## Install PNut-Fusion

Download the .zip file for your machine from the [PNut-Fusion Releases](https://github.com/ironsheep/PNut-Fusion/releases) page, under **Assets**.

PNut-Fusion goes in `/opt/pnut_fusion`, beside PNut-TS in `/opt/pnut_ts` if you have it. You can keep both. We recommend this place because the Spin2 extension for VS Code looks for compilers in `/opt`, and because we can help each other more easily when our machines are set up the same.

These commands are for version 0.4.2 on a Raspberry Pi. Put the name of your own download in their place:

```bash
cd ~/Downloads
unzip pnut-fusion-linux-arm64-000402.zip
sudo mv pnut-fusion-linux-arm64-000402/pnut_fusion /opt
rmdir pnut-fusion-linux-arm64-000402
```

`sudo` is there because an ordinary user cannot write in `/opt`.

**To check the download first** (optional), compare its sum with the line for it in `checksums.txt`, which is on the same release page:

```bash
sha256sum pnut-fusion-linux-arm64-000402.zip
```

## Set the PATH

The PATH is the list of folders your terminal searches for programs. Open `~/.bashrc` in an editor, for example with `nano ~/.bashrc`, and add these lines at the end:

```bash
# set PATH so it includes PNut-Fusion if it is installed
if [ -d "/opt/pnut_fusion" ] ; then
    PATH="$PATH:/opt/pnut_fusion"
fi
```

On Raspberry Pi OS, Debian and Ubuntu, `~/.bashrc` is read both by a terminal on the desktop and when you log in over SSH, so you need it in this one file only.

Open a **new** terminal, and check it:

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

Compile it from the folder you saved it in. The file's ending tells `pnuts` which chip it is for:

```text
$ pnuts -q blink1.spin
pnuts: Wrote blink1.binary (48 bytes)
$ pnuts -q blink2.spin2
pnuts: Wrote blink2.bin (6300 bytes)
```

The `.binary` or `.bin` file is your program, ready to load onto the board. `-q` leaves out the lines that name the compiler and its version.

If you make a mistake, `pnuts` tells you the file, the line and what it found there. Try it: take the `:` out of `:=`, or misspell a name.

## Update PNut-Fusion

Keep the version you have until you know the new one works for all your projects. With the new .zip file in `~/Downloads`:

```bash
# remove the version before the one you have, if there is one
sudo rm -rf /opt/pnut_fusion-prior
# set aside the one you have
sudo mv /opt/pnut_fusion /opt/pnut_fusion-prior
```

Then [install](#install-pnut-fusion) the new one as you did the first. The PATH stays as it is.

If a project does not compile as it did, you still have the earlier version and can run it by its full name:

```bash
/opt/pnut_fusion-prior/pnuts blink2.spin2
```

To go back to it for good:

```bash
sudo rm -rf /opt/pnut_fusion
sudo mv /opt/pnut_fusion-prior /opt/pnut_fusion
```

Please tell us when this happens, on the [issues page](https://github.com/ironsheep/PNut-Fusion/issues).

## If something goes wrong

| You see | It means |
| --- | --- |
| `pnuts: command not found` | The terminal was open before you set the PATH, or the folder is in another place. Open a new terminal, then check that `ls /opt/pnut_fusion/pnuts` finds the program |
| `cannot execute binary file: Exec format error` | The download is for another processor. See [Before you start](#before-you-start) |
| `unzip: command not found` | Install it with `sudo apt install unzip` |
| `mv: cannot move ... Directory not empty` | There is a `/opt/pnut_fusion` already. [Update](#update-pnut-fusion) says how to set it aside |

## Next steps

- **Compile from your editor**: [Using VS Code](VSCODE.md).
- **Load your program onto a board.** `pnuts` compiles, and another program does the loading. For the P2 that is [PNut-Term-TS](https://github.com/ironsheep/PNut-Term-TS/releases), which also shows the output of `debug()`; the setup steps for it are on the Spin2 extension's [Raspberry Pi page](https://github.com/ironsheep/P2-vscode-langserv-extension/blob/main/TASKS-User-RPi.md#installing-pnut-term-ts-on-rpilinux). For the P1, `proploader` from [FlexProp](https://github.com/totalspectrum/flexprop/releases) loads a `.binary` file.
- **See what else it can do**: [CommandLine](CommandLine.md) has every option.

## License

Licensed under the MIT License.

Follow these links for more information:

### [Copyright](copyright) | [License](LICENSE)

[maintenance-shield]: https://img.shields.io/badge/maintainer-stephen%40ironsheep%2ebiz-blue.svg?style=for-the-badge

[license-shield]: https://img.shields.io/badge/License-MIT-yellow.svg

[Release-shield]: https://img.shields.io/github/release/ironsheep/PNut-Fusion/all.svg
