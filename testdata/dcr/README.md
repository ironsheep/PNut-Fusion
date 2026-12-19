# dcr

The test cases for dead-code removal (`-u`), for both chips. They are here to prove that the compiler works. They are not here for you to use or pass on.

**NOT FOR DISTRIBUTION: modified copies of other authors' code.** Each `p1/prog_*/` folder tests removal on a real program from the Parallax Object Exchange. The sources in the folder itself are unmodified copies. The sources in its `pruned/` folder are **modified by us**: the code the program never reaches was taken out, and nothing else marks them as changed. They are not the authors' releases, and they lack methods you would expect to find.

One of them, `BS2_Functions_1_3_5.spin` in `p1/prog_Eight_Talking_Cogs/pruned/`, is by Martin Hebel, who asks in the file that it be distributed only unmodified. Please do not pass on that copy.

If you want one of these objects for your own project, get the author's original from the [Parallax Object Exchange](https://github.com/parallaxinc/propeller/tree/master/libraries/community/p1). Every file stays under its author's own licence, and PNut-Fusion's licence does not cover it. [SOURCES](../p1/SOURCES.md) says where each program came from and under what terms: the case `prog_<name>` is the program `<name>` there.

| Filename | Purpose | Description |
|---|---|---|
| [p1/](p1) | the P1 cases | One folder for each case: its sources, the `pruned/` sources with the unused code taken out, and the expected image and report. The `prog_*` cases are other authors' programs, the rest are ours. |
| [p2/](p2) | the P2 cases | The same for Spin2. |
| [CENSUS](CENSUS) | places removal cannot judge | Each place in the test programs where an address is worked out at run time. |

- [Top README](../../README.md) - Return to the top-level README for this repository
