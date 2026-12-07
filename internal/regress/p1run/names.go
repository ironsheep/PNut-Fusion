package p1run

import (
	"net/url"
	"path"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
)

// GoldSuffix ends the name of every golden file.
const GoldSuffix = ".GOLD"

// Format is the kind of file a run writes as its output image.
type Format string

// The output images a run can write. OpenSpin names a non-raw run's output
// after its top file, with the extension the run's options select
// (SpinSource/openspin.cpp:343-373).
const (
	FormatBinary Format = "binary" // the program image: the default, and binary
	FormatEeprom Format = "eeprom" // the eeprom image: eeprom not followed by binary
	FormatDat    Format = "dat"    // the DAT sections only: dat-only, whatever else is named
	FormatRawOut Format = "out"    // a raw run's output, of a kind its arguments do not decide: judged whole
)

// Names are the golden files of one run: slash paths relative to the case
// folder, each Key + "." + artifact + GoldSuffix. A field is "" where the run
// has no golden of that kind. Which named files exist is the capture's
// record of the run's outcome:
//
//   - A plain run (quiet, and none of tree, files or symbols) prints nothing
//     but errors. It has Image when it compiles and Errout when it fails,
//     never both: an Errout means the run must fail, exit 1 unless it has an
//     Exit golden, which names the code, and write no output image. A plain
//     run that compiles must print nothing on stdout and exit 0.
//   - A report run (not quiet, or tree, files or symbols, or raw) is kept
//     whole. Exit always exists; Stdout, less the banner (StripBanner), exists
//     when stdout is not empty; Image exists when the run writes its output.
//   - Stderr exists when the run writes to stderr; otherwise stderr must be
//     empty.
//   - In the PROGRAMS corpus, a run that names unused and listing without
//     quiet is the removal leg: it has Removed in place of Stdout, holding
//     only the removal block (RemovalBlock), which exists when the run
//     compiles. Its other goldens are a report run's.
//
// An Image that is absent means the run must not write Output.
type Names struct {
	// Key is the stem every name shares (see NamesOf).
	Key string
	// Output is the file the run writes its image to, a slash path relative
	// to the run's working folder; "" for a raw run with no output
	// placeholder, or a top with no ".spin", whose output is not judged.
	Output string
	// Format is the kind of image Output holds.
	Format Format
	// Image is the expected output image. For FormatEeprom it holds the
	// program part, the first vbase bytes, from which the eeprom image is
	// derived (DeriveEeprom), so no eeprom image is committed.
	Image string
	// EepromSize is the eeprom size the run gives the compiler, for deriving
	// its eeprom image; 0 when the run's value is not a size an eeprom can be
	// derived for.
	EepromSize int
	// Errout is a plain run's stdout when its compile fails.
	Errout string
	// Stdout is a report run's stdout, less the banner.
	Stdout string
	// Removed is a PROGRAMS removal leg's removal block.
	Removed string
	// Exit is the run's exit code: decimal digits and a line feed. A report
	// run always has it. A plain run has it only when its exit code breaks the
	// plain pattern, 0 with Image or 1 with Errout; without it the pattern
	// holds.
	Exit string
	// Stderr is the run's stderr.
	Stderr string
}

// Report reports whether the run is a report run, whose stdout and exit code
// are kept whole. A plain run has the Errout name instead.
func (n Names) Report() bool { return n.Errout == "" }

// All returns every golden name the run has, in a fixed order.
func (n Names) All() []string {
	var all []string
	for _, name := range []string{n.Image, n.Errout, n.Stdout, n.Removed, n.Exit, n.Stderr} {
		if name != "" {
			all = append(all, name)
		}
	}
	return all
}

// loud marks the key of a run that does not name quiet. Quiet runs are the
// corpus's usual form and carry no mark, as P2's goldens carry none for
// their usual options.
const loud = "loud"

// Kind is the kind of corpus a run belongs to, the one thing besides the run
// that its golden names depend on.
type Kind int

// The corpus kinds.
const (
	// Focused is a focused area directory (testdata/p1/<AREA>-tests): every
	// stdout is kept whole.
	Focused Kind = iota
	// Programs is testdata/p1/PROGRAMS, the imported programs, whose removal
	// leg keeps only its removal block: the -v listing around it is already
	// kept by the program's own listing leg.
	Programs
)

// NamesOf returns the golden names of run, in a corpus of kind. They are a
// function of the run and kind alone, so adding or removing another run
// never renames a golden.
//
// Key is a stem and a mode. The stem of a run with a top is the top's path in
// the case folder (dir= joined to the top) less its ".spin" suffix, so a
// top's goldens sit beside it; the stem of a raw run is "raw", in the case
// folder. The mode is a list of tokens, each added to the key after a dot:
//
//   - "dir=<folder>" when the run names a working folder;
//   - for a raw run, each argument as written;
//   - "loud" when the run does not name quiet;
//   - each option but quiet, in manifest order, as OpenSpin's letter, with
//     "=<value>" after a valued one.
//
// Values, folders and raw arguments are percent-escaped as path segments
// (url.PathEscape), so a slash or a character no file name may hold cannot
// reach a name. Two examples, for the top top.spin:
//
//	top.spin quiet            top.binary.GOLD, top.errout.GOLD, top.stderr.GOLD
//	top.spin quiet unused     top.u.binary.GOLD, top.u.errout.GOLD, top.u.stderr.GOLD
//
// A PROGRAMS removal leg's Removed is "<stem>.u.removed.GOLD", the name the
// corpus's removal-block readers use.
//
// A raw run's output placeholder file is Key + ".out.GOLD". Its format and
// eeprom size are read from its arguments as OpenSpin reads them
// (rawImage); arguments that do not decide them leave it FormatRawOut,
// judged whole.
//
// An option that has no OpenSpin letter is an error.
func NamesOf(run p1corpus.Run, kind Kind) (Names, error) {
	var tokens []string
	if run.Dir != "" {
		tokens = append(tokens, "dir="+url.PathEscape(run.Dir))
	}
	if run.Raw {
		return rawNames(run, tokens), nil
	}
	if !run.Has(p1corpus.Quiet) {
		tokens = append(tokens, loud)
	}
	for _, o := range run.Options {
		if o.Term == p1corpus.Quiet {
			continue
		}
		spec, err := spelling(o)
		if err != nil {
			return Names{}, err
		}
		token := spec.letter
		if spec.valued {
			token += "=" + url.PathEscape(o.Value)
		}
		tokens = append(tokens, token)
	}
	stem := strings.TrimSuffix(path.Join(run.Dir, run.Top), ".spin")
	report := !run.Has(p1corpus.Quiet) || run.Has(p1corpus.Tree) || run.Has(p1corpus.Files) || run.Has(p1corpus.Symbols)
	n := names(withTokens(stem, tokens), report)
	if kind == Programs && run.Has(p1corpus.Unused) && run.Has(p1corpus.Listing) && !run.Has(p1corpus.Quiet) {
		n.Stdout, n.Removed = "", stem+".u.removed"+GoldSuffix
	}
	n.EepromSize = eepromSizeOf(run)
	n.Format = formatOf(run)
	n.Output = outputOf(run.Top, n.Format)
	if n.Output == "" {
		n.Format = ""
		return n, nil
	}
	imageExt := n.Format
	if imageExt == FormatEeprom {
		imageExt = FormatBinary
	}
	n.Image = n.gold(string(imageExt))
	return n, nil
}

// rawNames names a raw run's goldens: a report run's, and Key + ".out.GOLD"
// when an argument holds the output placeholder.
func rawNames(run p1corpus.Run, tokens []string) Names {
	for _, a := range run.RawArgs {
		tokens = append(tokens, url.PathEscape(a))
	}
	n := names(withTokens("raw", tokens), true)
	for _, a := range run.RawArgs {
		if strings.Contains(a, p1corpus.OutPlaceholder) {
			n.Output, n.Image = OutName, n.gold("out")
			n.Format = FormatRawOut
			if format, size, ok := rawImage(run.Argv(OutName)); ok {
				n.Format, n.EepromSize = format, size
			}
			break
		}
	}
	return n
}

func withTokens(stem string, tokens []string) string {
	if len(tokens) == 0 {
		return stem
	}
	return stem + "." + strings.Join(tokens, ".")
}

// names returns the stream goldens of the run whose key is key.
func names(key string, report bool) Names {
	n := Names{Key: key}
	n.Stderr, n.Exit = n.gold("stderr"), n.gold("exit")
	if report {
		n.Stdout = n.gold("stdout")
	} else {
		n.Errout = n.gold("errout")
	}
	return n
}

func (n Names) gold(artifact string) string { return n.Key + "." + artifact + GoldSuffix }

// formatOf is the image a non-raw run writes: dat-only wins over everything,
// and otherwise the later of eeprom and binary decides
// (SpinSource/openspin.cpp:275-289, :360-371).
func formatOf(run p1corpus.Run) Format {
	if run.Has(p1corpus.DatOnly) {
		return FormatDat
	}
	format := FormatBinary
	for _, o := range run.Options {
		switch o.Term {
		case p1corpus.Eeprom:
			format = FormatEeprom
		case p1corpus.Binary:
			format = FormatBinary
		}
	}
	return format
}

// outputOf is where OpenSpin writes a non-raw run's image: the top as given,
// cut after the dot of its first ".spin", with the format's extension
// (SpinSource/openspin.cpp:347-371). A top with no ".spin" writes nothing.
func outputOf(top string, format Format) string {
	i := strings.Index(top, ".spin")
	if i < 0 {
		return ""
	}
	return top[:i+1] + string(format)
}
