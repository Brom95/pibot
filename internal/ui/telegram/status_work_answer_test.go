// The /status answer left the interface with this change: the command is no longer offered, so the
// sentences it was composed from stay in the wording table, and the test below keeps a renderer
// from writing them by hand.
package telegram

import (
	"os"
	"strings"
	"testing"
)

// 9.2: every new sentence of that answer is the table's, and none of them sits in the renderer's source.
func TestTheStatusWorkSentencesAreInTheWordingTableAndNotInTheRenderer(t *testing.T) {
	// The codes the work answer is composed from, by their values: a code name is a Go identifier and the
	// point of the row is the wording, so the values are what is pinned here.
	wantCodes := []string{
		"status-work-change-line",
		"status-work-tasks-line",
		"status-work-no-checklist-line",
		"status-goal-line",
		"status-goal-hands-line",
		"status-goal-task-line",
		"status-holder-other-line",
		"status-holder-here-line",
		"status-work-several-line",
		"status-work-unreadable-line",
	}
	table, err := os.ReadFile("wording.go")
	if err != nil {
		t.Fatalf("read the wording table: %v", err)
	}
	text := string(table)
	declared := 0
	for _, code := range wantCodes {
		if !strings.Contains(text, `Code = "`+code+`"`) {
			t.Errorf("the wording table declares no code %q", code)
			continue
		}
		declared++
		// The code has a sentence: the table maps it to a non-empty string.
		sentence, ok := sentenceOfCode(text, code)
		if !ok {
			t.Errorf("code %q has no sentence entry in the table", code)
			continue
		}
		if strings.TrimSpace(sentence) == "" {
			t.Errorf("code %q maps to an empty sentence", code)
		}
	}
	if declared != len(wantCodes) {
		t.Errorf("only %d of %d work sentences have a code in the table", declared, len(wantCodes))
	}

	// And the same sentences are not written out in the place that composes the answer. The sentence bodies
	// are read out of the table, so a body cannot hide in the renderer while the code still exists.
	renderer, err := os.ReadFile("bot.go")
	if err != nil {
		t.Fatalf("read the renderer: %v", err)
	}
	body := sentencesOf(text, wantCodes)
	for _, s := range body {
		seed := strings.TrimSpace(s)
		if seed == "" {
			continue
		}
		// The first four words of a sentence are what would have to be typed by hand in a renderer.
		words := strings.Fields(seed)
		if len(words) > 4 {
			words = words[:4]
		}
		seed = strings.Join(words, " ")
		if strings.Contains(string(renderer), seed) {
			t.Errorf("the renderer writes the wording table's sentence %q in its own source - the answer must be composed by calling Sentence(code)", seed)
		}
	}
}

// sentenceOfCode reads the sentence a code maps to out of the table's own text: the declaration gives the
// constant the code is declared on ("Name Code = "value""), and the sentence table keys by that constant.
func sentenceOfCode(table, code string) (string, bool) {
	decl := `Code = "` + code + `"`
	at := strings.Index(table, decl)
	if at < 0 {
		return "", false
	}
	lineStart := strings.LastIndex(table[:at], "\n")
	name := strings.Fields(table[lineStart:at])[0]
	entry := name + ":"
	at = strings.Index(table, entry)
	if at < 0 {
		return "", false
	}
	rest := table[at+len(entry):]
	start := strings.Index(rest, `"`)
	if start < 0 {
		return "", false
	}
	rest = rest[start+1:]
	end := strings.Index(rest, `"`)
	if end < 0 {
		return "", false
	}
	return rest[:end], true
}

// sentencesOf reads the sentence each code maps to, in order.
func sentencesOf(table string, codes []string) []string {
	out := []string{}
	for _, code := range codes {
		if sentence, ok := sentenceOfCode(table, code); ok {
			out = append(out, sentence)
		}
	}
	return out
}
