# P2 LANG-tests

This project's own P2 cases: programs for the names and forms of Spin2 and PASM2 that no case of the PNut-TS corpus proves. They have a folder of their own, so that a new level of that corpus never overwrites one.

- **One family, one file.** The first comment of a source says which names or forms it covers, and every case holds at least one that no other golden covers.
- **Options.** Each case is built with `-v -l -O`, and with `-d` before them when its name starts with `debug_`.
- **Objects.** A source whose name starts with `child_` is an object that a case uses. It is not a case.

The goldens are the output of pnut-ts at the level that [REFERENCE](../REFERENCE) names. To add a case, run pnut-ts with the options above in an empty folder that holds only the case and its objects, then copy its `.lst`, `.obj` and `.bin` here, each with `.GOLD` added to its name. A golden is never edited, and `make regress-ref` holds pnut-ts to every one of them.

`make language-coverage` shows which names and forms are proven, and by which case.

- [Top README](../../../README.md) - Return to the top-level README for this repository
