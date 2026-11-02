package telegram

import (
	"os"
	"strings"
	"testing"
)

// TestTheCentreNoLongerSpellsTheDetailWording is the clause 4.6 asks for in the one place it was still
// violated: the detail-levels menu. The centre decides which stream and which level a chat is looking
// at; the words a reader of Telegram reads are this table's. A source scan is what makes that a check
// rather than an intention - the literals below are the sentences themselves, so a future edit that
// spells one of them back into the centre fails here.
func TestTheCentreNoLongerSpellsTheDetailWording(t *testing.T) {
	raw, err := os.ReadFile("../../bot/bot.go")
	if err != nil {
		t.Fatalf("the scan could not read the bridge source: %v", err)
	}
	code := stripGoComments(string(raw))
	for _, spelling := range []string{"\u25c0 \u041d\u0430\u0437\u0430\u0434", "\u25c0 Back", "Tool actions", "\"Tools: \"", "Status line:", "Status line \u25b8", "Detail levels:", "\" detail: \"", "\"\u2713\"", "\"Enabled: \"", "\"Visibility: \"", "\"State \u25b8\"", "\"Project \u25b8\"", "\"Context \u25b8\"", "\"Tokens \u25b8\"", "\"Session \u25b8\"", "Failed to update statusline", "\"Position: \"", "\"Footer: \"", "\"Header: \""} {
		if strings.Contains(code, spelling) {
			t.Fatalf("the bridge spells %s in its own source; the words a reader reads belong to this package, and the table already has a code for it", spelling)
		}
	}
}

// TestEveryDetailWordingCodeCarriesWords guards the other half of the swap: a code the centre asks for
// must actually carry a sentence, because Sentence answers an unknown code with an empty string and a
// menu built from empty strings is a menu with blank buttons.
func TestEveryDetailWordingCodeCarriesWords(t *testing.T) {
	for _, code := range []Code{DetailLevelsHeader, DetailStreamThinking, DetailStreamToolActions, DetailStreamToolsShort, DetailLevelOff, DetailLevelSummary, DetailLevelFull, DetailLevelMark, StatusLineOn, StatusLineOff, StatusLineSubmenu, StatusLineLabel, BackToMenu, BackShort, StatusLineMenuHeader, StatusLineElementState, StatusLineElementProject, StatusLineElementContext, StatusLineElementTokens, StatusLineElementSession, StatusLineEnabled, StatusLineVisibility, ToggleOn, ToggleOff, FailedStatuslineOption, FailedStatuslinePosition, FailedStatuslineVisibility, PositionLabel, PositionHeader, PositionFooter, PositionButtonHeader, PositionButtonFooter} {
		if Sentence(code) == "" {
			t.Fatalf("code %q carries no sentence", code)
		}
	}
	if got := DetailMenuHeader(DetailLevelOff, DetailLevelSummary, true); got != "Detail levels:\nThinking: off\nTool actions: summary\nStatus line: on" {
		t.Fatalf("the composed header reads %q, which is not what a reader reads today", got)
	}
	if got := DetailStreamHeader(DetailStreamToolActions, DetailLevelFull); got != "Tool actions detail: full" {
		t.Fatalf("a stream header reads %q", got)
	}
	if got := Marked(DetailLevelFull); got != "full \u2713" {
		t.Fatalf("the current level reads %q", got)
	}
	// The state line sits between the menu's own line and its entries because that is the order a
	// reader reads it in. Composing the block here is what keeps that order a table's decision
	// instead of something a caller has to remember.
	if got := StatusLineMenu(true); got != "Status line:\non\nState \u25b8\nProject \u25b8\nContext \u25b8\nTokens \u25b8\nSession \u25b8" {
		t.Fatalf("the statusline menu reads %q, which is not the order a reader reads it in", got)
	}
	if got := Toggle(StatusLineEnabled, false); got != "Enabled: off" {
		t.Fatalf("a labelled switch reads %q", got)
	}
	if got := Failure(FailedStatuslineOption, "chat is muted"); got != "Failed to update statusline option: chat is muted" {
		t.Fatalf("a refusal reads %q, and a refusal without its reason is one the reader cannot act on", got)
	}
	if got := Labelled(PositionLabel, Sentence(PositionFooter)); got != "Position: footer" {
		t.Fatalf("a labelled value reads %q", got)
	}
	if got := ElementHeader("state"); got != "state:" {
		t.Fatalf("an element submenu opens with %q", got)
	}
	if got := Toggle(PositionButtonHeader, true); got != "Header: on" {
		t.Fatalf("a position button reads %q, which is not the capitalised offer a reader sees today", got)
	}
	if got := Toggle(PositionButtonFooter, false); got != "Footer: off" {
		t.Fatalf("the other position button reads %q", got)
	}
}

// stripGoComments drops whole-line comments and trailing line comments so the scan reports a sentence
// spelled in code rather than a mention of one in a comment.
func stripGoComments(src string) string {
	lines := strings.Split(src, "\n")
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "//") {
			lines[i] = ""
			continue
		}
		if at := strings.Index(line, "//"); at >= 0 {
			lines[i] = line[:at]
		}
	}
	return strings.Join(lines, "\n")
}
