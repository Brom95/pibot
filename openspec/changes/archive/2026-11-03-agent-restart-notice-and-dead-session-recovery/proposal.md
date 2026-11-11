# Agent restart notice and dead-session recovery

## Why

Three failures on 2026-11-03, each measured in the daemon journal rather than imagined:
- a reader was shown raw tool-call markup as the answer, and the agent of that run was never told its run had been cut, because the bridge counted any non-empty text as an answer;
- a restart left one chat permanently marked running with no draft to finalise, so every later reader message logged stage=park behind a run that no longer existed - the bridge stopped being readable;
- the startup command warm and a separate wake-up announcement goroutine both raised the same freshly started agent process within one second (startLocked 17:08:45, command warm 17:08:45, reboot announced 17:08:46, onProcessExit 17:08:46).

## What Changes

- ADDED: at the start of the centre, every conversation the state file remembers with a working session is woken in its own recorded directory and its agent is told the process was restarted, conditioned on nothing about how the previous run ended.
- ADDED: that sentence is carried by the startup command warm - the loop that already raises the session - so one owner speaks to a freshly started process.
- ADDED: a run the daemon ended at shutdown is recorded with its reason, so the next process can tell that agent once, and the note is cleared after it is told.
- CHANGED: the rule that decides whether a run wrote an answer now counts prose words; agent tool-call markup and the bridge own notice lines are not prose.
- FIXED: a process that exits while its chat is marked running with no draft to finalise no longer leaves that mark in place, and the dead session is released so the next message rebuilds a live one.

## Impact

- Affected specs: telegram-bridge.
- Affected code: internal/pi/manager.go, internal/pi/warm_commands.go, internal/agent/pi (notice and answer-word rules), internal/manager run ledger, internal/bot (reconcile, startup).
- Commits already in the tree for this work: b6d8f84, 80e147e, dcac9fd, f8684ad, d62e936.
- Out of scope: why a pi process exits at startup, which stays an open measurement because the journal carried no exit reason.
