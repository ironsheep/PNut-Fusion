package p1run

import "testing"

func TestStripBanner(t *testing.T) {
	const (
		title   = bannerTitle + "\n"
		version = "Version 1.00.81 Compiled on Dec  7 2026 12:34:56\n"
	)
	for _, tc := range []struct{ name, in, want string }{
		{"empty", "", ""},
		{"no banner", "top.spin(3:1) : error : Expected\n", "top.spin(3:1) : error : Expected\n"},
		{"compile", title + version + "Compiling...\ntop.spin\nDone.\n", "Compiling...\ntop.spin\nDone.\n"},
		{"another build time", title + "Version 1.00.81 Compiled on Jan  1 2030 00:00:00\nDone.\n", "Done.\n"},
		{"a later OpenSpin", "Propeller Spin/PASM Compiler 'OpenSpin' (c)2012-2027 Parallax Inc. DBA Parallax Semiconductor.\nVersion 1.00.82 Compiled on a b\nDone.\n", "Done.\n"},
		{"another program's title is kept", "Propeller Spin/PASM Compiler 'OpenSpin' (c)2012-27 Parallax Inc. DBA Parallax Semiconductor.\n", "Propeller Spin/PASM Compiler 'OpenSpin' (c)2012-27 Parallax Inc. DBA Parallax Semiconductor.\n"},
		{"not first", "x\n" + title + version + "y", "x\ny"},
		{"crlf", bannerTitle + "\r\nVersion 1.00.81 Compiled on a b\r\nDone.\r\n", "Done.\r\n"},
		{"no final line feed", title + "Version 1.00.81 Compiled on a b", ""},
		{"our banner", ownBannerTitles[0] + "(c)2026 Iron Sheep Productions, LLC\nVersion 0.2.0-3-gabc1234-dirty Compiled on Dec  9 2026 08:00:00\nDone.\n", "Done.\n"},
		{"our banner under the alias", ownBannerTitles[1] + "(c)2026 Iron Sheep Productions, LLC\nVersion 0.2.0-3-gabc1234-dirty Compiled on Dec  9 2026 08:00:00\nDone.\n", "Done.\n"},
		{"our title alone is a near line", " " + ownBannerTitles[0] + "x\n", " " + ownBannerTitles[0] + "x\n"},
		{"a near line is kept", "Version 1.00.81 compiled on a b\n " + bannerTitle + "\n",
			"Version 1.00.81 compiled on a b\n " + bannerTitle + "\n"},
	} {
		if got := string(StripBanner([]byte(tc.in))); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestBannerVersion(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{bannerTitle + "\nVersion 1.00.81 Compiled on Dec  7 2026 12:34:56\nCompiling...\n", "1.00.81"},
		{bannerTitle + "\r\nVersion 1.00.80 Compiled on a b\r\n", "1.00.80"},
		{"top.spin(3:1) : error : Expected\n", ""},
		{"Version 1.00 Compiled on a b\n", ""},
	} {
		got, ok := BannerVersion([]byte(tc.in))
		if got != tc.want || ok != (tc.want != "") {
			t.Errorf("%q: got %q, %v; want %q", tc.in, got, ok, tc.want)
		}
	}
}
