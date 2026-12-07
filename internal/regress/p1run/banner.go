package p1run

import (
	"bytes"
	"regexp"
)

// bannerTitle is the first line of OpenSpin's banner, which a run that is
// not quiet prints first (SpinSource/openspin.cpp:26-30).
const bannerTitle = "Propeller Spin/PASM Compiler 'OpenSpin' (c)2012-2018 Parallax Inc. DBA Parallax Semiconductor."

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

// StripBanner returns stdout less OpenSpin's two banner lines. They are found
// by their text wherever they stand, never by position, and every other byte
// is kept. The second line carries the tool's build time, so a golden that
// kept it would change with every build of the reference.
func StripBanner(stdout []byte) []byte {
	var kept []byte
	for _, line := range bytes.SplitAfter(stdout, []byte("\n")) {
		text := bytes.TrimSuffix(bytes.TrimSuffix(line, []byte("\n")), []byte("\r"))
		if string(text) == bannerTitle || bannerVersion.Match(text) {
			continue
		}
		kept = append(kept, line...)
	}
	return kept
}
