package pi

import (
	"strings"
	"testing"
)

// TestRebootNoticeNamesTheNewProcessAndHandsTheChoiceBack records the sentence the Master asked for on
// 2026-11-03 for the wake-up of the last working session («При старте менеджера ВСЕГДА поднимается
// экземпляр последней рабочей сессии и в чат с ней всегда отправляется "You were rebooted. Now you can
// continue your work if you needed"»). It says who is speaking (a new process of the bridge is reading
// this session), it puts the decision about unfinished work where the knowledge is, and it is not the
// cut-run sentence: RestartNotice speaks of a run the bridge knows was cut, and at the start of the bridge
// the bridge knows no such thing.
func TestRebootNoticeNamesTheNewProcessAndHandsTheChoiceBack(t *testing.T) {
	lowered := strings.ToLower(RebootNotice)
	for _, needed := range []string{"rebooted", "new process", "continue your work"} {
		if !strings.Contains(lowered, needed) {
			t.Fatalf("RebootNotice reads %q: it does not carry %q, so the agent of a woken session is not told a new process is reading it and may take the work back up", RebootNotice, needed)
		}
	}
	if strings.Contains(lowered, "was cut") {
		t.Fatalf("RebootNotice reads %q: it claims a run was cut, which is a fact the bridge only knows from its records - RestartNotice is the sentence for that", RebootNotice)
	}
}

// TestRebootNoticeSendsTheWokenRunToTheReadingFirst records the reader's word of 2026-11-12, given when asked
// whether to add a line to the notice: «Да, добавь одну строку». The failure the sentence bans is the one a woken
// run commits most: re-deriving what a commit and a closed task already prove, and re-doing a step that has both.
// The reading itself is not named - the machine's rules file names it, and the bridge stays project-agnostic.
func TestRebootNoticeSendsTheWokenRunToTheReadingFirst(t *testing.T) {
	lowered := strings.ToLower(RebootNotice)
	for _, needed := range []string{"read where you stood", "rules file", "not done a second time"} {
		if !strings.Contains(lowered, needed) {
			t.Fatalf("RebootNotice reads %q: it does not carry %q, so a woken run has nothing pointing it away from re-deriving what is already recorded", RebootNotice, needed)
		}
	}
	// And it says nothing about the turns of the run, because at a reboot they are not lost: the new process reads
	// the same session file whole. Naming a recall tool here would send a woken agent to look for something it
	// already has, and the reader said exactly this on 2026-11-12: the recall is for a compaction, not a reboot.
	for _, forbidden := range []string{"recall", "vcc", "compaction", "compacted", "summary"} {
		if strings.Contains(lowered, forbidden) {
			t.Fatalf("RebootNotice reads %q: it carries %q, but a reboot loses no turns - the new process reads the session file whole, so this is the wrong moment to point at the recall of them", RebootNotice, forbidden)
		}
	}
}
