package telegram

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

// TestUserFacingSentencesAreNotWrittenInTheCentre is the guard for task 4.6: the words a
// reader of Telegram reads live in this package, keyed by code. A sentence written in the
// centre or in an agent adapter cannot be reworded or checked against what a user actually
// sees without touching the code that decides what happens.
//
// The scan is deliberately narrow and honest: it reports a top-level const or var whose whole
// value is one double-quoted string on one line, long enough to be a sentence, holding a space
// and a capital letter. A marker, a key prefix or a format pattern is not a sentence and is
// not reported. A sentence assembled at runtime is outside what a source scan can see.
func TestUserFacingSentencesAreNotWrittenInTheCentre(t *testing.T) {
	decl := regexp.MustCompile(`^(const|var)\s+(\w+)\s*=\s*"(.*)"$`)
	dirs := []string{"../../bot", "../../agent", "../../agent/pi", "../../format"}
	var found []string
	for _, dir := range dirs {
		matches, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			t.Fatalf("glob %s: %v", dir, err)
		}
		for _, path := range matches {
			if strings.HasSuffix(path, "_test.go") {
				continue
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read %s: %v", path, err)
			}
			for n, line := range strings.Split(string(data), "\n") {
				m := decl.FindStringSubmatch(strings.TrimRight(line, " "))
				if m == nil {
					continue
				}
				value := m[3]
				if len(value) < 18 || !strings.Contains(value, " ") {
					continue
				}
				if !strings.ContainsFunc(value, unicode.IsUpper) {
					continue
				}
				found = append(found, path+":"+strconv.Itoa(n+1)+" declares "+m[2])
			}
		}
	}
	if len(found) != 0 {
		t.Fatalf("%d user-facing sentence(s) are written outside the presentation:\n  %s", len(found), strings.Join(found, "\n  "))
	}
}
