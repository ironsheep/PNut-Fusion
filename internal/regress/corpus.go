package regress

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// SuiteFiles returns the source files of suite that are cases, in dir (the
// suite's directory, or a copy of it): the files its glob matches, less those
// its selection and its CaseGold rule leave out, sorted. It is an error for a
// suite to select nothing.
func SuiteFiles(suite Suite, dir string) ([]string, error) {
	glob := suite.Glob
	if glob == "" {
		glob = "*.spin2"
	}
	matches, err := filepath.Glob(filepath.Join(dir, glob))
	if err != nil {
		return nil, err
	}
	var files []string
	for _, m := range matches {
		stem := strings.TrimSuffix(m, ".spin2")
		if suite.Select != nil && !suite.Select(filepath.Base(stem)) {
			continue
		}
		if suite.CaseGold != "" && !fileExists(stem+suite.CaseGold+".GOLD") {
			continue
		}
		files = append(files, m)
	}
	sort.Strings(files)
	if len(files) == 0 {
		return nil, fmt.Errorf("suite %s selected no files in %s", suite.Name, filepath.Join(dir, glob))
	}
	return files, nil
}

// CaseCount returns how many cases the P2 golden corpus has: the files every
// suite selects under corpusRoot (the testdata/p2 directory), which is what
// TestP2 compiles and what the corpus's 893/893 pass tally counts. The three
// fixed cases of TestP2Include are not part of it.
func CaseCount(corpusRoot string) (int, error) {
	if _, err := os.Stat(corpusRoot); err != nil {
		return 0, err
	}
	total := 0
	for _, suite := range P2Suites {
		files, err := SuiteFiles(suite, filepath.Join(corpusRoot, suite.Dir))
		if err != nil {
			return 0, err
		}
		total += len(files)
	}
	if total == 0 {
		return 0, errors.New("the corpus selects no cases")
	}
	return total, nil
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
