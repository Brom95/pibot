# Tasks

## 1. Restart notice that reaches the agent

- [x] 1.1 A session woken after a restart is told it was restarted, through the same door a reader message travels on (a prompt), measured red first in internal/pi, internal/agent/pi and internal/bot tests.
- [x] 1.2 Every remembered conversation is woken at the start of the centre and told, conditioned on nothing (the Master, 2026-11-03: «Уведомлять сессию нужно независимо от того, закончен ран или нет»). Tests in internal/pi/announce_reboot_test.go.
- [x] 1.3 The notice rides the startup command warm instead of running beside it (the Master: «Почему бы не сделать это уведомление частью прогрева?»). Manager.AnnounceReboots and the AnnounceReboots call in bot.New are gone. Said out loud: these wake tests were green before the fold as well, because the warm alone already woke both sessions - this is a re-shaping the Master asked for, not a red-first defect.

## 2. Runs a restart cut

- [x] 2.1 A run the drain ended is recorded with its reason and is told to its agent once, through RunLedger.MarkStopNote and RunLedgerStore.MarkStopNote plus ReconcileRuns reading and clearing the notes. Red first in internal/pi/cut_run_drive_test.go and internal/bot/drain_cut_notice_test.go.
- [x] 2.2 Having no answer is measured by words: tool-call markup and the bridge own notice lines do not count as an answer, while prose beside markup still does. Red first in internal/agent/pi/answer_words_test.go and internal/pi/agent_words_guard_test.go.

## 3. A dead process must not strand a chat

- [x] 3.1 The process-exit path clears the running mark and releases the dead session so the next message rebuilds a live session instead of parking behind a run that no longer exists. Red first in internal/pi/dead_process_state_test.go.
- [x] 3.2 The wake-up prompt travels on an unbounded context of its own: a prompt opens a run, and the run must not die when the notice carrier finishes its short job.

## 4. Verification

- [x] 4.1 Suite green (13 packages), go vet silent, openspec validate --strict passes.
- [x] 4.2 Live journal proof: reboot announced to chat=123456789 at the wake-up of its session: owed=false at 17:25:49 with run_start draft=1 and no stage=park, after a reinstall that ran as a transient systemd unit and survived the restart it performed.
- [ ] 4.3 Still open, recorded honestly: why a pi process exits at startup - the journal carried no exit reason, and nothing in this change claims a cause.
