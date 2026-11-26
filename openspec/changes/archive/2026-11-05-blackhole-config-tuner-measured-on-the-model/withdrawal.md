# Why this change's rows stayed open

Stopped on purpose: the Master cancelled the config tuner at 18:44 UTC 2026-11-05; six rows (7.1, 7.2, 8.2, 9.1, 9.2, 9.3) stayed open because the tool the change built was deleted, and the record at the end of this change's tasks.md names the cancellation, what the deletion commit removes, and what was dropped without ever being committed.
Whose hand: the reader - the Master named the cancellation and the choice "one commit deletes it".
Recorded in: pibot commit 344a2c1 ("tune: remove the config tuner the Master cancelled") and pibot commit e82aac8 ("openspec: archive the cancelled tuner change and record the cancelled carrier").
Read by: the agent on 2026-11-26, from the cancellation lines in this file's own tasks.md rows and the record at the end of that file. No row, tick or Verify line was changed here.
