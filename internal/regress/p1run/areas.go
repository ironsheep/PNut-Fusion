package p1run

// Area is one area directory of the P1 corpus: where the harness and the
// golden capture look for manifests.
type Area struct {
	Name string // the area's short name, as its test names it
	Dir  string // its directory under the corpus root
	Kind Kind   // the kind of corpus, which some golden names depend on
}

// Areas is the P1 corpus: one area per directory of focused cases, and the
// imported whole programs as an area of kind Programs.
var Areas = []Area{
	{Name: "CON", Dir: "CON-tests"},
	{Name: "VAR", Dir: "VAR-tests"},
	{Name: "SPIN", Dir: "SPIN-tests"},
	{Name: "DAT-PASM", Dir: "DAT-PASM-tests"},
	{Name: "OBJ", Dir: "OBJ-tests"},
	{Name: "PREPROC", Dir: "PREPROC-tests"},
	{Name: "EXCEPT", Dir: "EXCEPT-tests"},
	{Name: "CLI", Dir: "CLI-tests"},
	{Name: "UNUSED", Dir: "UNUSED-tests"},
	{Name: "PROGRAMS", Dir: "PROGRAMS", Kind: Programs},
}
