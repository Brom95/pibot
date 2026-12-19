// Package repositorylanguage guards the repository's language: no tracked text file carries Russian outside the
// files the guard names as data under test. Row 1.1 of the-repositories-hold-no-russian-except-data-under-test.
//
// Red first: against the inventory measured 2026-12-18 (git grep -IlP for Cyrillic), the guard fails on the 97
// tracked files outside openspec/changes and scratch, its count and its first lines printed.
//
// The boundary follows the pi-workbench counterpart of the change: openspec/changes/** stands unwritten - a record
// of what the reader said is not rewritten into what he might have said - and scratch/ is working ground, not the
// repository's text. Binary files are skipped; the exceptions named below hold the files whose Russian is data a
// test weighs or a runtime message to the reader carries (row 1.2 names them). The guard does not weigh its own
// package: the exception table below quotes the very Cyrillic it names, so the guard's home stands outside the scan.
//
// Run: go test ./internal/repositorylanguage/
package repositorylanguage

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// dataUnderTest names the paths whose Russian is the data a test weighs or a runtime message carries; row 1.2
// of the-repositories-hold-no-russian-except-data-under-test measured each entry and says why its Russian stands.
var dataUnderTest = []struct{ path, why string }{
	{"internal/mermaid/layout_render.go", "the caption \"цикл: \" is a runtime message: it is drawn on the rendered diagram the reader sees, not source text; the reading carries it"},
	{"internal/mermaid/back_edges_test.go", "Russian node and edge labels inside the mermaid fixture; the layout pipeline weighs them, they are data under test"},
	{"internal/mermaid/mermaid_layout_test.go", "Russian labels inside the mermaid layout fixtures; the layering under test reads them, they are data under test"},
	{"internal/mermaid/mermaid_test.go", "Russian labels inside the mermaid fixtures; the pipeline under test reads them, they are data under test"},
	{"internal/ui/telegram/mermaid_pipeline_test.go", "Russian payload inside the mermaid fence fixtures; the block parser under test weighs them, they are data under test"},
	{"internal/ui/telegram/mermaid_pipeline_live_test.go", "the live measurement's Russian caption and fixture labels; a live run carries them as the message text"},
	{"internal/ui/telegram/deps_live_test.go", "the live measurement's Russian caption; the message a live run carries to the chat"},
	{"internal/ui/telegram/diagram_pipeline_live_test.go", "the live measurement's Russian caption; the message a live run carries to the chat"},
	{"internal/ui/telegram/image_pipeline_live_test.go", "the live measurement's Russian caption and alt text; the messages a live run carries to the chat"},
	{"internal/ui/telegram/photo_refusal_delivery_test.go", "Russian heading and body inside the rich-block fixture; the delivery under test weighs them, they are data under test"},
	{"internal/ui/telegram/pull_quote_test.go", "Russian quote text inside the pull-quote fixture; the pull-quote weighing reads it, it is data under test"},
	{"internal/app/omp_bridge_live_test.go", "the Russian live-invocation prompt; the bridge call under test carries it as its message"},
	{"internal/app/omp_live_invocation_test.go", "the Russian live-invocation prompt; the harness call under test carries it as its message"},
	{"tools/agent-extensions/pibot-integration.wiring.test.mjs", "the Russian statement text quoted from the session record at 13:26:05; the counting under test weighs those exact runes, it is data under test"},
	{"tools/agent-extensions/installer.test.mjs", "the Cyrillic range inside the matcher regex; the absence-check under test reads that class, it is the data the assertion weighs"},
	{"tools/daemon/installer.test.mjs", "the Russian words inside the matcher regexes; the refusals under test may stand in either language, the words are data the assertions weigh"},
}

var cyrillic = regexp.MustCompile("\\p{Cyrillic}")

func repoRoot(t *testing.T) string {
	t.Helper()
	// The test runs in internal/repositorylanguage; the repository root is two levels up.
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatalf("resolving the repository root: %v", err)
	}
	return root
}

func trackedFiles(t *testing.T, root string) []string {
	t.Helper()
	cmd := exec.Command("git", "ls-files")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	var files []string
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		// The guard's own package documents the exceptions - its table quotes the very Cyrillic it guards
		// against - so the guard does not weigh itself; once it is committed that self-reference would fail it.
		if strings.HasPrefix(line, "openspec/changes/") || strings.HasPrefix(line, "scratch/") || strings.HasPrefix(line, "node_modules/") || strings.HasPrefix(line, "internal/repositorylanguage/") {
			continue
		}
		skip := false
		for _, entry := range dataUnderTest {
			if strings.HasPrefix(line, entry.path) {
				skip = true
				break
			}
		}
		if skip {
			continue
		}
		files = append(files, line)
	}
	return files
}

func TestNoCyrillicOutsideTheNamedExceptions(t *testing.T) {
	root := repoRoot(t)
	var hits []string
	filesHit := map[string]bool{}
	for _, file := range trackedFiles(t, root) {
		fh, err := os.Open(filepath.Join(root, filepath.FromSlash(file)))
		if err != nil {
			continue
		}
		reader := bufio.NewReader(fh)
		for number := 1; ; number++ {
			line, readErr := reader.ReadString('\n')
			if readErr != nil && line == "" {
				break
			}
			if strings.ContainsRune(line, 0) {
				break // binary
			}
			if cyrillic.MatchString(line) {
				trimmed := strings.TrimSpace(line)
				if len(trimmed) > 80 {
					trimmed = trimmed[:80]
				}
				hits = append(hits, file+":"+strconv.Itoa(number)+": "+trimmed)
				filesHit[file] = true
			}
			if readErr != nil {
				break
			}
		}
		fh.Close()
	}
	if len(hits) > 0 {
		first := hits
		if len(first) > 5 {
			first = first[:5]
		}
		t.Errorf("the repository carries Cyrillic in %d tracked files outside the exceptions (%d lines); first lines: %s",
			len(filesHit), len(hits), strings.Join(first, " | "))
	}
}
