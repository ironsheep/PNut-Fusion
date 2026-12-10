# P1 MAPS

Sources and expected memory maps for the P1 `.map` file, whose format is in [MAP-File-Format](../../../docs/internals/MAP-File-Format.md#the-p1-map).

| Filename | Purpose | Description |
|---|---|---|
| [spec-example/](spec-example) | the P1 worked example | Five sources (`map_demo.spin` and the four objects it declares). A test compiles them with `-m` and compares the map with the text the format page prints for them, which it reads from the page. |
| [programs/](programs) | the maps of five programs of the P1 corpus | One `.map` for each program, named after it: a program with no object, a chain of three, an array of eight, an array of objects that each hold children, and an array beside a single child. The sources are the corpus's own, in [PROGRAMS](../PROGRAMS); a test stages each, compiles it with `-m` and compares the map, apart from its `Generated:` line. |

These maps are not goldens of a reference compiler: OpenSpin writes no map. Each was written once from this compiler's output, after its facts were checked against the image and against OpenSpin's own symbol dump (`-v`) of the same program: the sizes, method entries and child tables of each object against the image's tables, and the DAT and VAR values against the symbols OpenSpin lists. A test reads the same facts back from the image beside every map it makes.

- [Top README](../../../README.md) - Return to the top-level README for this repository
