# Session identity: what each mechanism continues and what it opens

Measured 2026-11-20 on this machine, for row 2.3 of the-self-restart-wake-up-opens-its-session. The conversation is
chat 123456789, project directory /media/brom/storage/Projects/personal/pibot, session store
/home/brom/.pi/agent/sessions/--media-brom-storage-Projects-personal-pibot--/.

## The records

This conversation has one session record today: 2026-11-20T08-05-26-028Z_01a1f7fd-298b-77d0-a4a5-a64eadaa65e7.jsonl
(6,8–7,3 MB across the day, written until 19:12 local). No second record for this conversation appears after the
ordered hand-off of 14:34:50Z, nor after the self-restart arms of 14:53:53Z and 15:04:37Z and their wake-ups.

The bridge own state (/home/brom/.pi/agent/pibot-state.json) binds chat 123456789 to that same file, with
handoffSpentAt { "abb050c3": 1795185290641 } = 2026-11-20T14:34:50.641Z - the hand-off act is recorded, and the
bound session beside it is unchanged.

## What each mechanism says, in its own words

- Self-restart wake (internal/manager/selfwake.go driveSelfWake -> GetOrCreate -> GetSession): when the overlay
  remembers a session for the chat, GetSession takes attachPersisted (manager.go:752-769), which starts a fresh
  client and then SwitchSession(st.BoundSession()) onto the remembered file. The continuation is the design:
  the reader next message is read by a fresh process of the installed code, on the same transcript.
- Ordered hand-off (internal/manager/session_handoff.go handOffOrder): it ends the host with harness.Revive
  (a fresh process in the same directory, internal/agent/pi/live.go:299-322 - attach does not switch sessions),
  then captureSession, and logs at 14:34:54Z:
  «the ordered command was handed to the fresh process, and the conversation is bound to
  /home/brom/.pi/agent/sessions/--media-brom-storage-Projects-personal-pibot--/
  2026-11-20T08-05-26-028Z_01a1f7fd-298b-77d0-a4a5-a64eadaa65e7.jsonl»
  - the file named is the record that carried the order. The report it emits for the reader is
  contract.ReportSessionHandoffOpened, worded as «Прогон приказал продолжить эту работу в новой сессии», and the
  process it opened works on the transcript of the session that ordered it.

## The fresh host asked directly

A host raised over the same directory with no session flag (internal/agent/pi/raise_read_timings_test.go,
PIBOT_RAISE_PROBE_DIR=...) answers the state read at +836ms with a *different, unsaved* identity:
  path=/home/brom/.pi/agent/sessions/--media-brom-storage-Projects-personal-pibot--/
  2026-11-20T16-12-06-715Z_01a1f9ba-baba-709f-9a02-3eea9fac35bd.jsonl id=01a1f9ba-…
and after it stops no such record remains in the directory: an idle host leaves nothing behind.

## What the pair of readings says

«A fresh process» and «a new session» are different claims, and only one of them is what the hand-off delivers.
The self-restart continues the remembered transcript on purpose and says so. The hand-off ends one host and raises
another, and the conversation stays on the transcript of the session that ordered it - so its own line and the
reader-facing line («в новой сессии») name an identity the records do not show. The reader measured the same thing
as a context status that did not change across a restart.