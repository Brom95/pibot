package telegram

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestTheCentreNoLongerSpellsTheDetailWording is the clause 4.6 asks for in the one place it was still
// violated: the detail-levels menu. The centre decides which stream and which level a chat is looking
// at; the words a reader of Telegram reads are this table's. A source scan is what makes that a check
// rather than an intention - the literals below are the sentences themselves, so a future edit that
// spells one of them back into the centre fails here.
func TestTheCentreNoLongerSpellsTheDetailWording(t *testing.T) {
	raw, err := os.ReadFile("bot.go")
	if err != nil {
		t.Fatalf("the scan could not read this side's source: %v", err)
	}
	code := stripGoComments(string(raw))
	for _, spelling := range []string{"\u25c0 \u041d\u0430\u0437\u0430\u0434", "\u25c0 Back", "Tool actions", "\"Tools: \"", "Status line:", "Status line \u25b8", "Detail levels:", "\" detail: \"", "\"\u2713\"", "\"Enabled: \"", "\"Visibility: \"", "\"State \u25b8\"", "\"Project \u25b8\"", "\"Context \u25b8\"", "\"Tokens \u25b8\"", "\"Session \u25b8\"", "Failed to update statusline", "\"Failed to \"", "\"Position: \"", "\"Footer: \"", "\"Header: \""} {
		if strings.Contains(code, spelling) {
			t.Fatalf("this side spells %s in its own source; the words a reader reads belong to this package, and the table already has a code for it", spelling)
		}
	}
	// The offers a reader presses are labelled by code too: no Text: literal is left in the bridge, and
	// none of these labels survives there. This is measured, not remembered - the count of spelled-out
	// button labels in the bridge source is zero, and this is what keeps it zero.
	if strings.Contains(code, "\"Text: \"") {
		t.Fatalf("the bridge builds a button from a sentence it spelled itself; the table has a code for every offer a reader presses")
	}
	for _, label := range []string{"🚀 New session", "🗂 Projects", "⬅ Prev", "➕ New session", "▸ Удалить", "Отмена"} {
		if strings.Contains(code, label) {
			t.Fatalf("this side spells the offer %s in its own source", label)
		}
	}
}

// TestEveryDetailWordingCodeCarriesWords guards the other half of the swap: a code the centre asks for
// must actually carry a sentence, because Sentence answers an unknown code with an empty string and a
// menu built from empty strings is a menu with blank buttons.
func TestEveryDetailWordingCodeCarriesWords(t *testing.T) {
	for _, code := range []Code{DetailLevelsHeader, DetailStreamThinking, DetailStreamToolActions, DetailStreamToolsShort, DetailLevelOff, DetailLevelSummary, DetailLevelFull, DetailLevelMark, StatusLineOn, StatusLineOff, StatusLineSubmenu, StatusLineLabel, CadenceSubmenu, CadenceLabel, CadenceMenuHeader, CadenceEachBlock, CadenceWindows15, CadenceWindows, BackToMenu, BackShort, StatusLineMenuHeader, StatusLineElementState, StatusLineElementProject, StatusLineElementContext, StatusLineElementTokens, StatusLineElementSession, StatusLineElementChange, StatusLineElementProgress, StatusLineElementPublished, StatusLineEnabled, StatusLineVisibility, ToggleOn, ToggleOff, FailedStatuslineOption, FailedStatuslinePosition, FailedStatuslineVisibility, PositionLabel, PositionHeader, PositionFooter, PositionButtonHeader, PositionButtonFooter, LostOneDelivery, LostSeveralDeliveries, LostDeliveryKindsLabel} {
		if Sentence(code) == "" {
			t.Fatalf("code %q carries no sentence", code)
		}
	}
	if got := DetailMenuHeader(DetailLevelOff, DetailLevelSummary, true, CadenceEachBlock); got != "Detail levels:\nThinking: off\nTool actions: summary\nStatus line: on\nDelivery: each block as its own message" {
		t.Fatalf("the composed header reads %q, which is not what a reader reads today", got)
	}
	// The delivery submenu names every cadence the centre offers in full and marks the one the chat
	// holds, because a reader choosing between two words that differ by one letter chooses by accident.
	// The 15-second window joined that list on 2026-12-03 (the-chat-chooses-15-or-30-second-delivery-
	// windows, row 2.2), so the block a reader reads carries three choices in the order the centre lists
	// them.
	if got := CadenceMenu(CadenceWindows); got != "Delivery of a run's stream:\neach block as its own message\nblocks gathered into 15-second windows\nblocks gathered into 30-second windows \u2713" {
		t.Fatalf("the delivery submenu reads %q", got)
	}
	if got := CadenceMenu(CadenceWindows15); got != "Delivery of a run's stream:\neach block as its own message\nblocks gathered into 15-second windows \u2713\nblocks gathered into 30-second windows" {
		t.Fatalf("the delivery submenu does not mark the 15-second window the chat holds: %q", got)
	}
	if got := CadenceMenu(CadenceEachBlock); got != "Delivery of a run's stream:\neach block as its own message \u2713\nblocks gathered into 15-second windows\nblocks gathered into 30-second windows" {
		t.Fatalf("the delivery submenu marks the wrong cadence: %q", got)
	}
	if got := DetailStreamHeader(DetailStreamToolActions, DetailLevelFull); got != "Tool actions detail: full" {
		t.Fatalf("a stream header reads %q", got)
	}
	if got := Marked(DetailLevelFull); got != "full \u2713" {
		t.Fatalf("the current level reads %q", got)
	}
	// The state line sits between the menu's own line and its entries because that is the order a
	// reader reads it in. Composing the block here is what keeps that order a table's decision
	// instead of something a caller has to remember. The two parts a project's work adds (change, progress)
	// join the entries at the end, which is what agent-works-until-the-change-closes (10.1) pinned the order
	// to on both sides of the seam: the five rows a reader already learned keep their places.
	if got := StatusLineMenu(true); got != "Status line:\non\nState \u25b8\nProject \u25b8\nContext \u25b8\nTokens \u25b8\nSession \u25b8\nChange \u25b8\nProgress \u25b8\nPublished status \u25b8" {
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
	if got := Folder("pibot"); got != "📁 pibot" {
		t.Fatalf("a directory button reads %q", got)
	}
	if got := Command("logs"); got != "/logs" {
		t.Fatalf("a command button reads %q", got)
	}
	if got := Toggle(PositionButtonHeader, true); got != "Header: on" {
		t.Fatalf("a position button reads %q, which is not the capitalised offer a reader sees today", got)
	}
	if got := Toggle(PositionButtonFooter, false); got != "Footer: off" {
		t.Fatalf("the other position button reads %q", got)
	}
}

// TestTheBridgeStopsSpellingRestartSentences is the clause 4.6 asks for at its next site: the restart
// outcomes a chat is told about. The centre names which outcome happened - issued, held behind a run in
// flight, already pending, dropped by a shutdown, refused for a missing door, refused with an error -
// and this table words each one. The scan reads every source of the bridge package, so a sentence
// spelled back into any file of it fails here rather than in a chat.
func TestTheBridgeStopsSpellingRestartSentences(t *testing.T) {
	dir := filepath.Join(".")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("the scan could not read this package: %v", err)
	}
	needles := []string{`"Restart not issued`, `"Restarting:`, `"Restart scheduled`, `"Restart already underway`}
	var found []string
	for _, entry := range entries {
		if entry.IsDir() || strings.HasSuffix(entry.Name(), "_test.go") || !strings.HasSuffix(entry.Name(), ".go") {
			continue
		}
		// Row 16.14 (Decision 18) moved the side that asks into the package that holds the table, so the
		// file this guard delegates to is now inside the scan. The sentences belong there and nowhere
		// else, and that is exactly what the guard asks of every other file in this package.
		if strings.HasPrefix(entry.Name(), "wording") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			t.Fatalf("the scan could not read %s: %v", entry.Name(), err)
		}
		code := stripGoComments(string(raw))
		for lineNo, line := range strings.Split(code, "\n") {
			for _, needle := range needles {
				if strings.Contains(line, needle) {
					found = append(found, entry.Name()+":"+strconv.Itoa(lineNo+1)+": "+strings.TrimSpace(line))
				}
			}
		}
	}
	if len(found) > 0 {
		t.Fatalf("this side spells %d restart sentence(s) in its own source; naming the outcome is the centre's job and wording it is this table's:\n%s", len(found), strings.Join(found, "\n"))
	}
}

// TestEveryRestartWordingCodeCarriesItsOutcome guards the swap the other way: a code the bridge asks
// for must actually carry the sentence a reader acts on, including the refusal prefix that carries the
// reason the centre gave. An empty sentence here is a chat told nothing about why its restart did not
// happen.
func TestEveryRestartWordingCodeCarriesItsOutcome(t *testing.T) {
	for _, code := range []Code{RestartIssued, RestartScheduled, RestartAlreadyUnderway, RestartDuringShutdown, RestartNoDoor, RestartUnreportable, RestartFailed} {
		if Sentence(code) == "" {
			t.Fatalf("code %q carries no sentence", code)
		}
	}
	if got := Failure(RestartFailed, "systemd-run refused"); got != "Restart not issued: systemd-run refused" {
		t.Fatalf("a refused restart reads %q, and a refusal without its reason is one the operator cannot act on", got)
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
