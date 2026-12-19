# P2 LANG-EXCEPT-tests

This project's own P2 error cases: programs the compiler must refuse, for the errors and version limits that no case of the PNut-TS corpus proves. The programs that compile are in [LANG-tests](../LANG-tests/README.md).

- **One error, one file.** The first comment of a source says what is refused, and why.
- **Options.** A case is built with no options, or with `-d` when its name starts with `debug_`.
- **A folder as a file.** `folder.dat` is a folder on purpose: `dat_file_unreadable` names it where a data file belongs.
- **Nothing is written.** A case also fails when the refused compile leaves a `.lst`, `.obj` or `.bin` behind.

The goldens are the standard error of pnut-ts at the level that [REFERENCE](../REFERENCE) names. To add a case, run pnut-ts with the options above in an empty folder that holds only the case and what it names, and copy its standard error here as `<case>.errout.GOLD`. Its lines end with CR LF, as pnut-ts writes them; with LF alone the case passes, but `make language-coverage` does not count it. A golden is never edited.

`make regress-ref` holds pnut-ts to every golden, and `make regress-diff` compares our messages with its messages line for line.

- [Top README](../../../README.md) - Return to the top-level README for this repository
