package telegram

// Row 8.4 of the-agent-restarts-its-own-host: the two lines of a self-restart are this package's sentences, and
// the age of the window is a value the interface lays into one of them. The reader chose the visible half of the
// act («одна строка с причиной: с возрастом окна и тем, кто его попросил»), and a sentence that says how long ago
// an ask was accepted is a different sentence from one that says only that the agent woke - which is why the
// wake-up concept has two codes here and the bridge spells neither.

import (
	"strings"
	"testing"
	"time"
	"unicode"

	"github.com/brom/pibot/internal/contract"
)

func TestTheTwoSelfRestartLinesAreWordedHereAndNotInTheCentre(t *testing.T) {
	ended := ReportLine(contract.ReportInfo{Kind: contract.ReportSelfRestartHostEnded})
	if ended == "" {
		t.Fatal("this interface has no word for a host that ended by its reader's own ask: the conversation is left with nothing, which is the act of 2026-11-14 20:42:05")
	}
	if !strings.Contains(ended, "по твоей заявке") {
		t.Fatalf("the ending line does not name whose act this was: %q", ended)
	}
	if strings.Contains(ended, IntervalSlot) {
		t.Fatalf("the ending line carries an unfilled interval slot: %q", ended)
	}

	woke := ReportLine(contract.ReportInfo{Kind: contract.ReportSelfRestartWakeUp})
	if woke == "" {
		t.Fatal("this interface has no word for an agent woken by the ask its reader made")
	}
	if strings.Contains(woke, IntervalSlot) {
		t.Fatalf("the untimed wake-up line carries an interval slot: %q", woke)
	}
	if woke == ended {
		t.Fatalf("the ending and the wake-up are one sentence, and a reader shown one word for two facts is shown a sentence the bridge cannot prove: %q", woke)
	}
}

// TestTheWakeUpLineNamesTheAgeOfTheWindowItWasGiven measures the choice the reader tapped: the age of the window
// stands beside the wake-up. The age is a duration the bridge measured - the moment the ask was accepted against
// this wake-up - and never a sentence the centre wrote.
func TestTheWakeUpLineNamesTheAgeOfTheWindowItWasGiven(t *testing.T) {
	age := 5*time.Minute + 12*time.Second
	aged := ReportLine(contract.ReportInfo{Kind: contract.ReportSelfRestartWakeUp, Elapsed: age})
	untimed := ReportLine(contract.ReportInfo{Kind: contract.ReportSelfRestartWakeUp})
	if aged == untimed {
		t.Fatalf("a wake-up with an age measured is worded exactly like one without: %q", aged)
	}
	if strings.Contains(aged, IntervalSlot) {
		t.Fatalf("the age was measured but never laid into the sentence, slot left standing: %q", aged)
	}
	want := humanInterval(age)
	if want == "" || !strings.Contains(aged, want) {
		t.Fatalf("the wake-up line %q does not carry the age this package renders for %v (%q)", aged, age, want)
	}
	if !strings.Contains(aged, "заявк") {
		t.Fatalf("the age is named but not what the age of is - whose ask, and when it was accepted: %q", aged)
	}
}

// TestTheRebootNoticeCarriesOnlyWhatTheReaderCanActOn holds the sentences this bridge says when a
// restart is asked for, and the sentences it says about the restart it was asked for. Row 6.9 of the
// change the-bridge-says-everything-in-english-and-says-less-on-a-restart wrote it before the sentences
// move, and it is red against the table as it stands: seven of the eight renderings below name no control
// the reader has; the sentence that sends him to the daemon journal for the unit name and the control names
// neither of them in the message the chat holds; and the reboot notice as restart.go composes it glues the
// door's own reason onto the table's sentence without a separator, so the reader of that line is shown one
// word made of two sentences.
//
// What the row measured first (journalctl --user -u pibot, 2026-11-01 to 2026-12-04): the owed wake-up path
// fired 8 times, the blocked one 17, a wake-up 55, the host end at a run's settle 48; a reboot request was
// answered with the door's own caveat 28 times and collapsed as already underway twice. The journal answers
// the promise the reboot notice carries: the runs of the same journal pushed a draft the transport refused
// (400 RICH_MESSAGE_TEXT_TOO_LONG), split the payload into two parts, and closed the draft with
// outcome=nothing-to-send. And the reader's own two messages of 2026-11-20, quoted by the row's record, say
// that the wake-up the wake-up sentence promises had not happened.
//
// The two ban lists are written in the language the wording table moves to (row 6.13), and they are the
// guard a rewrite has to pass. Today's text is caught by the positive half: a sentence that sends the reader
// to the journal for a control, or that hands him nothing to do, fails the control check.
func TestTheRebootNoticeCarriesOnlyWhatTheReaderCanActOn(t *testing.T) {
	// The control the reader stands at a terminal with, word for word as the unit this project's installer
	// writes it (install.sh: SERVICE_NAME=pibot, PIBOT_SYSTEMD_UNIT="${SERVICE_NAME}.service",
	// PIBOT_RESTART_CONTROL="systemctl --user restart ${SERVICE_NAME}.service"). The journal names it
	// whether a chat message carries it or not.
	const terminalControl = "systemctl --user restart pibot.service"

	// The words the restart door really answers with when the reader took the emergency path
	// (internal/app/restart.go RestartCaveat), so the notice is composed here as restart.go composes it.
	const doorCaveat = "the binary was not rebuilt: the emergency path brings the service back on the artifact already installed"

	// The controls this bridge answers in the chat itself. A sentence about a restart that carries one of
	// them leaves the reader something to do without leaving the chat.
	ownControls := []string{
		"/" + rebootCommandName,
		"/" + restartCommandName,
		"/stop",
		terminalControl,
	}

	// Words of the promise the reboot notice carries today - that everything the run had already written
	// arrives - and that the journal of the runs it was said in never shows kept.
	unkeptPromises := []string{
		"will arrive", "arrives", "will be delivered", "is delivered", "are delivered",
		"will reach you", "is queued", "will be queued",
		"everything it managed to write", "everything it wrote", "all it managed to write",
	}

	// A pointer into the journal where the message could carry the fact itself.
	journalPointers := []string{"journal", "journalctl", "the log", "log file"}

	caveated := strings.Join([]string{Sentence(RebootIssued), Failure(RebootBinaryNotRebuilt, doorCaveat)}, "\n")

	rendered := []struct {
		name string
		text string
	}{
		{"the reboot notice", Sentence(RebootIssued)},
		{"the reboot notice with the door's own caveat", caveated},
		{"the reboot request that collapsed into one already underway", Sentence(RebootAlreadyUnderway)},
		{"the host that ended at the run's settle", ReportLine(contract.ReportInfo{Kind: contract.ReportSelfRestartHostEnded})},
		{"the wake-up", ReportLine(contract.ReportInfo{Kind: contract.ReportSelfRestartWakeUp})},
		{"the wake-up with the age of the ask", ReportLine(contract.ReportInfo{Kind: contract.ReportSelfRestartWakeUp, Elapsed: 5 * time.Minute})},
		// Row 6.10 moved the control from the journal into the value the centre hands this report
		// (internal/manager/selfwake.go emitSelfWakeOwedReport), so the rendering below carries the control the
		// centre really names: the record the installer writes, or the fallback selfWakeUnitNames gives a
		// deployment whose unit predates the record.
		{"the wake-up still owed", ReportLine(contract.ReportInfo{Kind: contract.ReportSelfRestartWakeOwed, Elapsed: 5 * time.Minute, Control: terminalControl})},
		{"the wake-up that could not open a session", ReportLine(contract.ReportInfo{Kind: contract.ReportSelfRestartWakeBlocked, Control: terminalControl})},
	}

	for _, r := range rendered {
		if strings.TrimSpace(r.text) == "" {
			t.Errorf("%s: this interface has no sentence for it", r.name)
			continue
		}
		lower := strings.ToLower(r.text)

		var carried string
		for _, c := range ownControls {
			if strings.Contains(lower, strings.ToLower(c)) {
				carried = c
				break
			}
		}
		if carried == "" {
			t.Errorf("%s carries nothing the reader can act on: %q", r.name, r.text)
		}
		for _, p := range unkeptPromises {
			if strings.Contains(lower, p) {
				t.Errorf("%s carries a promise the bridge has never shown it kept (%q): %q", r.name, p, r.text)
			}
		}
		for _, p := range journalPointers {
			if strings.Contains(lower, p) {
				t.Errorf("%s sends the reader to the journal for a fact the message could carry itself (%q): %q", r.name, p, r.text)
			}
		}
	}

	// Failure() hands the door's reason to the sentence with no separator of its own, so the table line is
	// the one that has to end where a value begins. A sentence that stops in the middle of a word leaves the
	// reader a line he cannot read, whatever the two parts say on their own.
	caveatLine := Sentence(RebootBinaryNotRebuilt)
	if last := []rune(caveatLine)[len([]rune(caveatLine))-1]; unicode.IsLetter(last) {
		t.Errorf("Failure(RebootBinaryNotRebuilt, reason) glues the door's own words onto a sentence that ends in a letter, and the reader is shown one word of two sentences: %q", caveated)
	}
}
