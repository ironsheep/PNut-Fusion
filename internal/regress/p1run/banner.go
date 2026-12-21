package p1run

import (
	"bytes"
	"regexp"
	"slices"
)

// bannerTitle is the first line of the pinned OpenSpin's banner, which a run
// that is not quiet prints first (SpinSource/openspin.cpp:26-30).
const bannerTitle = "Propeller Spin/PASM Compiler 'OpenSpin' (c)2012-2018 Parallax Inc. DBA Parallax Semiconductor."

// bannerTitleLine matches the first line of OpenSpin's banner whatever year
// its copyright runs to, so that a later OpenSpin's banner is kept out of a
// run's output as the pinned one's is.
var bannerTitleLine = regexp.MustCompile(`^Propeller Spin/PASM Compiler 'OpenSpin' \(c\)2012-\d{4} Parallax Inc\. DBA Parallax Semiconductor\.$`)

// bannerVersion matches the banner's second line, which ends in the date and
// time the tool was built.
var bannerVersion = regexp.MustCompile(`^Version (\d+\.\d+\.\d+) Compiled on .*$`)

// BannerVersion returns the version the banner in stdout reports, such as
// "1.00.81", from its first line that is the banner's second line.
func BannerVersion(stdout []byte) (string, bool) {
	for _, line := range bytes.Split(stdout, []byte("\n")) {
		if m := bannerVersion.FindSubmatch(bytes.TrimSuffix(line, []byte("\r"))); m != nil {
			return string(m[1]), true
		}
	}
	return "", false
}

// ownBannerTitles start the first line of PNut-Fusion's P1 banner, which has
// OpenSpin's two-line shape under the name the program was started as: pnuts
// or its alias pnut-fusion.
var ownBannerTitles = []string{
	"Propeller Spin/PASM Compiler 'pnuts' ",
	"Propeller Spin/PASM Compiler 'pnut-fusion' ",
}

// hasOwnBannerTitle reports whether text begins PNut-Fusion's banner.
func hasOwnBannerTitle(text []byte) bool {
	return slices.ContainsFunc(ownBannerTitles, func(t string) bool { return bytes.HasPrefix(text, []byte(t)) })
}

// ownBannerVersion matches the second line of PNut-Fusion's P1 banner: the
// version it was built as, then the build date, as OpenSpin's line has them.
var ownBannerVersion = regexp.MustCompile(`^Version \S+ Compiled on .*$`)

// StripBanner returns stdout less the two banner lines, OpenSpin's or
// PNut-Fusion's. They are found by their text wherever they stand, never by
// position, and every other byte is kept. The second line carries the tool's
// build time, so a golden that kept it would change with every build.
func StripBanner(stdout []byte) []byte {
	var kept []byte
	for _, line := range bytes.SplitAfter(stdout, []byte("\n")) {
		text := bytes.TrimSuffix(bytes.TrimSuffix(line, []byte("\n")), []byte("\r"))
		if bannerTitleLine.Match(text) || bannerVersion.Match(text) ||
			hasOwnBannerTitle(text) || ownBannerVersion.Match(text) {
			continue
		}
		kept = append(kept, line...)
	}
	return kept
}
