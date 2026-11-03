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
