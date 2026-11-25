package translate

import (
	"fmt"
	"strings"
	"testing"
)

// Row 2.1 of a-long-answer-is-translated-in-chunks-or-says-so (design decision 1). The piece of an
// answer the service is asked about has to fit what it can hold - measured on this machine, a
// 12060-character source answered half translated and a 24120-character source was refused outright
// (HTTP 400). A prose run longer than the budget is cut at a paragraph boundary first, at a sentence
// boundary when no paragraph boundary fits, and only then hard. Nothing here decides what is prose:
// segments already separated it from code, and a piece never carries a fence.
//
// Run: go test ./internal/translate/ -run Split

func paragraphs(count int, words int) string {
	chunks := make([]string, 0, count)
	for i := 0; i < count; i++ {
		chunks = append(chunks, fmt.Sprintf("Paragraph %d: %s", i, strings.Repeat("word ", words)))
	}
	return strings.Join(chunks, "\n\n")
}

func TestAParagraphBoundaryIsPreferred(t *testing.T) {
	source := paragraphs(9, 120) // ~9 paragraphs of ~600 bytes, 9000+ characters in all
	pieces := splitProseRun(source, 3000)
	if len(pieces) < 2 {
		t.Fatalf("a %d-character run was not split at all: %d piece(s)", len(source), len(pieces))
	}
	for index, piece := range pieces {
		if len(piece) > 3000 {
			t.Errorf("piece %d is %d bytes, over the budget of 3000", index, len(piece))
		}
		if strings.HasSuffix(strings.TrimSpace(piece), " ") {
			t.Errorf("piece %d ends in the middle of a sentence: %q", index, piece[len(piece)-40:])
		}
	}
	if strings.Join(pieces, "") != source {
		t.Errorf("the pieces do not rejoin to the source: %d bytes back instead of %d", len(strings.Join(pieces, "")), len(source))
	}
	for _, piece := range pieces {
		if !strings.HasPrefix(piece, "Paragraph ") {
			t.Errorf("a piece starts mid-paragraph: %q", piece[:40])
		}
	}
}

// A single paragraph with no paragraph boundary is cut where its sentences end, not where the
// budget happens to fall.
func TestASentenceBoundaryIsUsedWhenNoParagraphFits(t *testing.T) {
	sentence := "This sentence is long enough to matter."
	source := strings.Repeat(sentence+" ", 60) // one paragraph, ~2400 bytes, no blank line in it
	pieces := splitProseRun(source, 1000)
	if len(pieces) < 2 {
		t.Fatalf("no split happened in a %d-byte run with a 1000-byte budget", len(source))
	}
	for index, piece := range pieces {
		if len(piece) > 1000 {
			t.Errorf("piece %d is %d bytes, over the budget", index, len(piece))
		}
		if !strings.HasSuffix(piece, ". ") && index != len(pieces)-1 {
			t.Errorf("piece %d was cut somewhere other than a sentence end: %q", index, piece[len(piece)-30:])
		}
	}
	if strings.Join(pieces, "") != source {
		t.Errorf("the pieces do not rejoin to the source")
	}
}

// A run that fits the budget is not touched, and a run with no boundary at all is handed back whole
// rather than chopped: a piece the service cannot hold is its own named failure, not a cut word.
func TestARunWithinTheBudgetIsLeftAlone(t *testing.T) {
	source := "One short paragraph. It stays as it is."
	pieces := splitProseRun(source, 3000)
	if len(pieces) != 1 || pieces[0] != source {
		t.Errorf("a run within the budget was changed: %q", pieces)
	}
	long := strings.Repeat("supercalifragilisticexpialidocious", 200) // one word, 5600 bytes, no boundary
	pieces = splitProseRun(long, 1000)
	if len(pieces) != 1 || pieces[0] != long {
		t.Errorf("a run with no boundary was chopped into %d pieces", len(pieces))
	}
}
