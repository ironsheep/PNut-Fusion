# PNut-Fusion (PNuts) - Using VS Code

A native, cross-platform compiler for the Parallax Propeller (P1 and P2), written in Go.

![Project Maintenance][maintenance-shield]

[![License][license-shield]](LICENSE)

[![Release][Release-shield]](https://github.com/ironsheep/PNut-Fusion/releases)

On this page you'll set up Visual Studio Code so that one key compiles your program with PNut-Fusion (PNuts) and shows each error at its line. The steps are the same on Windows, macOS, Linux and Raspberry Pi.

## Table of Contents

On this Page:

- [Before you start](#before-you-start) - the compiler, VS Code and its Spin2 extension
- [Choose the compiler](#choose-the-compiler) - tell the extension to use `pnuts`
- [Add the build tasks](#add-the-build-tasks) - once, for all your projects
- [Name the top-level file](#name-the-top-level-file) - once for each project
- [Compile](#compile) - the everyday round
- [Several machines](#several-machines) - keeping them the same
- [If something goes wrong](#if-something-goes-wrong) - what to check first

Additional pages:

- [README](README.md) - what PNuts is
- [Installing on Windows](INSTALL-Windows.md)
- [Installing on macOS](INSTALL-macOS.md)
- [Installing on Linux and Raspberry Pi](INSTALL-Linux.md)
- [CommandLine](CommandLine.md) - every option of the compiler
- [Spin2 extension: toolchain reference](https://github.com/ironsheep/P2-vscode-langserv-extension/blob/main/Spin2-ToolChain.md) - every setting of the extension
- [VS Code: tasks](https://code.visualstudio.com/docs/editor/tasks) - how VS Code runs other programs

## Before you start

1. Install PNuts for [Windows](INSTALL-Windows.md), [macOS](INSTALL-macOS.md) or [Linux and Raspberry Pi](INSTALL-Linux.md), and check that `pnuts -V` prints its version in a terminal.
1. Install [Visual Studio Code](https://code.visualstudio.com/).
1. In VS Code, open **Extensions** and install **Spin2**, by Iron Sheep Productions. It colours your source, shows its outline and finds your compilers. It must be a version that knows PNuts.
1. If you like, install [Error Lens](https://marketplace.visualstudio.com/items?itemName=usernamehw.errorlens) as well. It shows each error on the line it belongs to.

## Choose the compiler

1. Open VS Code's **Settings** and search for `spinExtension.toolchain.advanced.enable`.
1. Turn on **Advanced: Enable**.
1. Open the Command Palette (**Ctrl+Shift+P**, or **Cmd+Shift+P** on a Mac), run **Spin2: Select Compiler**, and choose `pnuts`. When `pnuts` is the only compiler it finds, the extension chooses it for you and says so.

The extension looks in the folder our install pages use, and then in your PATH. If you put the compiler in another place, run **Spin2: Add Compiler** and show it the program.

## Add the build tasks

A task is how VS Code runs another program. These two compile the file you are editing, and the top-level file of your project. You add them once, and they serve all your projects.

If you have these tasks already, for PNut-TS or FlexProp, keep them. They run whichever compiler you chose.

1. Open the Command Palette and run **Tasks: Open User Tasks**. If it asks for a template, choose **Others**.
1. Replace what is in the file with this. If you have other tasks in it, add these two to the list instead:

```json
{
  // See https://go.microsoft.com/fwlink/?LinkId=733558
  // for the documentation about the tasks.json format
  "version": "2.0.0",
  "tasks": [
    {
      "label": "compileP2",
      "type": "shell",
      "command": "\"${config:spin2.fSpecCompiler}\" ${command:spinExtension.getCompilerArguments} \"${fileBasename}\"",
      "args": [],
      "options": {
        "cwd": "${config:spin2.fDirSource}"
      },
      "problemMatcher": {
        "owner": "Spin2",
        "fileLocation": ["autoDetect", "${config:spin2.fDirSource}"],
        "pattern": {
          "regexp": "^(.*):(\\d+):\\s*(warning|error):\\s*(.*)$",
          "file": 1,
          "line": 2,
          "severity": 3,
          "message": 4
        }
      },
      "presentation": {
        "panel": "dedicated",
        "focus": false,
        "showReuseMessage": false,
        "echo": true,
        "clear": true,
        "close": false,
        "reveal": "always",
        "revealProblems": "onProblem"
      },
      "group": {
        "kind": "build",
        "isDefault": true
      }
    },
    {
      "label": "compileTopP2",
      "type": "shell",
      "command": "\"${config:spin2.fSpecCompiler}\" ${command:spinExtension.getCompilerArguments} \"${config:spin2.fNameTopLevel}\"",
      "args": [],
      "options": {
        "cwd": "${config:spin2.fDirSource}"
      },
      "problemMatcher": {
        "owner": "Spin2",
        "fileLocation": ["autoDetect", "${config:spin2.fDirSource}"],
        "pattern": {
          "regexp": "^(.*):(\\d+):\\s*(warning|error):\\s*(.*)$",
          "file": 1,
          "line": 2,
          "severity": 3,
          "message": 4
        }
      },
      "presentation": {
        "panel": "dedicated",
        "focus": false,
        "showReuseMessage": false,
        "echo": true,
        "clear": true,
        "close": false,
        "reveal": "always",
        "revealProblems": "onProblem"
      },
      "group": {
        "kind": "build",
        "isDefault": true
      }
    }
  ]
}
```

The names end in `P2` because the Spin2 extension's own pages use them. With `pnuts` they compile for either chip: a `.spin` file for the P1, and a `.spin2` file for the P2.

## Name the top-level file

Your project's top-level file is the one that uses all the others. Naming it lets you compile the whole project whichever file you are editing.

In your project's folder, make a folder named `.vscode`, and in it a file named `settings.json`:

```json
{
  "spin2.fNameTopLevel": "blink2.spin2"
}
```

Put your own file's name there, with its `.spin` or `.spin2` ending.

## Compile

1. Open your project's folder in VS Code, and a source file in it.
1. Press **Ctrl+Shift+B** (**Cmd+Shift+B** on a Mac), and choose `compileP2` for the file you are editing or `compileTopP2` for the project.
1. If there is an error, it is listed in the **Problems** panel. Click it to go to its line.
1. When it compiles, load it onto your board. The **Next steps** of your install page name a loader for each chip.

`pnuts` stops at the first error, as `pnut-ts` does. To see all of them in one compile, add `--max-errors 0` after `getCompilerArguments}` in each task ([CommandLine](CommandLine.md#several-errors-in-one-compile)).

## Several machines

If you work on more than one computer:

- Turn on VS Code's **Settings Sync**, so that your settings, tasks and extensions follow you.
- Install the compiler in the same place on every machine of one kind, such as `/opt/pnut_fusion` on each of your Raspberry Pis. You then always know where it is, and the extension finds it.

## If something goes wrong

| You see | Check |
| --- | --- |
| `pnuts` is not among the compilers | That `pnuts -V` works in a new terminal. Then restart VS Code, which reads the PATH when it starts. If it is still missing, your Spin2 extension may be an older version: update it |
| The task says it cannot find the file | That the file is saved, and for `compileTopP2` that `settings.json` has its exact name, with the ending |
| Nothing is in the **Problems** panel though the compile failed, or an error there leads nowhere | That the task has the `problemMatcher` part above, and that you have not added `--diagnostics gcc` to it: that form puts the column after the line, and the pattern above then reads the column as the line |

## License

Licensed under the MIT License.

Follow these links for more information:

### [Copyright](copyright) | [License](LICENSE)

[maintenance-shield]: https://img.shields.io/badge/maintainer-stephen%40ironsheep%2ebiz-blue.svg?style=for-the-badge

[license-shield]: https://img.shields.io/badge/License-MIT-yellow.svg

[Release-shield]: https://img.shields.io/github/release/ironsheep/PNut-Fusion/all.svg
