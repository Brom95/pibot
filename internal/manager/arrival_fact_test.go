package manager

// Row 3.1 of reader-text-steers-the-run: the centre carries one fact per reader message - it joined the run
// that was going, or it waits for one - and it spells no sentence about it. The same separation the project
// already holds elsewhere (TestThePiAdapterNamesTheReportConceptAndCarriesNoSentence,
// TestNoReadersSentenceIsSpelledInTheAgentAdapter): a kind is a concept and its values are names, because
// shared vocabulary carrying prose forces one interface's words onto every interface that arrives after it.
// The footer row 3.2 asks for will be Russian, and it belongs in internal/ui/telegram.

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

// TestTheCentreCarriesTheArrivalAsAFactAndSpellsNoSentence holds both halves of the row.
//
// The fact is a closed set of three names, and the zero value is the one that says nothing: a chat whose
// reader message started its own run, or whose run has closed, has nothing for an interface to report, and a
// default that claimed "joined" would show a wait that finished. The underlying kind is checked because the
// fact crossing to an interface is the whole point of the type: the moment it is spelled as a string, the
// centre has chosen the words and the interface inherits them.
func TestTheCentreCarriesTheArrivalAsAFactAndSpellsNoSentence(t *testing.T) {
	if kind := reflect.TypeOf(ArrivalNone).Kind(); kind != reflect.Int {
		t.Fatalf("PromptArrival is carried as %v; a string carrying the reader's words is one interface's wording forced onto every other", kind)
	}
	if ArrivalNone != 0 {
		t.Fatal("ArrivalNone is not the zero value: a session assembled without this fact would answer as if a reader's text were in flight")
	}
	if ArrivalJoined == ArrivalWaiting || ArrivalJoined == ArrivalNone || ArrivalWaiting == ArrivalNone {
		t.Fatalf("the three answers are not three: joined=%d waiting=%d none=%d", ArrivalJoined, ArrivalWaiting, ArrivalNone)
	}
}

// TestNoReadersSentenceIsSpelledAboutTheArrivalInTheCentre scans the centre's own sources for the wording
// row 3.2 will put in the footer. The needles are the reader's words for the two answers, in the interface's
// language: whoever writes the footer writes it in internal/ui/telegram, where the rest of the reader-facing
// Russian of this bridge already lives.
func TestNoReadersSentenceIsSpelledAboutTheArrivalInTheCentre(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("the scan could not read the centre package: %v", err)
	}
	needles := []string{
		"присоедин", "ждёт ран", "ждёт его ран", "к рану", "уже в ран", "скажет позже",
	}
	var found []string
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || strings.HasSuffix(name, "_test.go") || !strings.HasSuffix(name, ".go") {
			continue
		}
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("the scan could not read %s: %v", name, err)
		}
		for _, needle := range needles {
			if strings.Contains(string(raw), needle) {
				found = append(found, name+": "+needle)
			}
		}
	}
	if len(found) > 0 {
		t.Fatalf("the centre spells the reader's wording about where his message stands, which is an interface's table to own: %v", found)
	}
}
