package manager

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// Row 14.5 of layered-module-architecture. The centre and the pi translation share one package, and the
// clearest sign of it is this one: the orchestration here reads the agent's own session records directly.
// It builds the adapter's store value, names the store's record type, and derives the directory that
// store walks. A centre that opens an agent's files cannot be given a different agent, which is the
// property row 14.5 exists to remove.
//
// The test is written against the tree as it stands, so it names sites rather than describing them. It
// reads production sources only: a test of this package may build the real store, because what the guard
// protects is what the running daemon compiles.

// recordVocabularyItem names one spelling of the agent record store that this centre must stop naming.
type recordVocabularyItem struct {
	token    string
	why      string
	replaces string
}

// recordVocabulary is that list, each entry carrying why it is the centre's own machinery and what the
// port answer puts in its place. The shared shapes are agent.SessionMeta, agent.SessionRef,
// agent.QAExchange and agent.ProjectMeta, carried by the port agent.SessionRecords.
var recordVocabulary = []recordVocabularyItem{
	{token: "agentpi.SessionStore", why: "the centre constructs the adapter's store value", replaces: "an agent.SessionRecords value handed to this centre by the wiring"},
	{token: "agentpi.SessionRecord", why: "the centre reads the adapter's record type", replaces: "agent.SessionMeta"},
	{token: "agentpi.SessionExchange", why: "the centre reads the adapter's exchange type", replaces: "agent.QAExchange"},
	{token: "agentpi.ParseSessionInfo", why: "the centre parses a store record", replaces: "the adapter's own reading, answered through its port"},
	{token: "sessionStore(", why: "the centre reaches the store of its own accord", replaces: "m.records, the capability the wiring handed it"},
	{token: "sessionsDir", why: "the centre names the directory an agent's store walks", replaces: "the directory the wiring gives the adapter it built"},
}

// TestTheCentreReadsAgentRecordsOnlyThroughThePort refuses every site where this package reaches the
// agent record store as its own machinery. It is red on the tree it was written against, at the sites
// row 14.5 measured.
func TestTheCentreReadsAgentRecordsOnlyThroughThePort(t *testing.T) {
	files, err := productionSources()
	if err != nil {
		t.Fatalf("cannot read this package's production sources: %v", err)
	}
	if len(files) == 0 {
		t.Fatal("the guard found no production sources to read")
	}
	var offenders []string
	for path, src := range files {
		for _, item := range recordVocabulary {
			for n, text := range strings.Split(src, "\n") {
				if !strings.Contains(text, item.token) {
					continue
				}
				if strings.HasPrefix(strings.TrimSpace(text), "//") {
					continue // a comment that names the debt is not the debt
				}
				offenders = append(offenders, path+":"+strconv.Itoa(n+1)+": "+item.token+" reaches the agent record store as this package's own machinery: "+item.why+" — the port answer replaces it with "+item.replaces)
			}
		}
	}
	sort.Strings(offenders)
	if len(offenders) > 0 {
		t.Errorf("this centre reaches the agent record store directly at %d site(s):\n  %s",
			len(offenders), strings.Join(offenders, "\n  "))
	}
}

// productionSources returns every non-test .go file of this package, keyed by a repository-relative
// path so a failure names a file a reader can open.
func productionSources() (map[string]string, error) {
	out := map[string]string{}
	entries, err := os.ReadDir(".")
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		src, err := os.ReadFile(e.Name())
		if err != nil {
			return nil, err
		}
		out[filepath.Join("internal", "pi", e.Name())] = string(src)
	}
	return out, nil
}
