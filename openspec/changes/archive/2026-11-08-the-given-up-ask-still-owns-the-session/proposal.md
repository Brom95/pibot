# Proposal: the closing ask the bridge gave up on still owns the session

## What the reader saw, measured

Telegram chat 123456789 on 2026-11-08, journal of `pibot.service` (pid 1664116), local time:

| Время | Строка журнала |
|---|---|
| 20:15:59 | `run closed with no answer chat=123456789 stop="stop" kind=call_not_executed tool=write: asking the agent for the answer it did not write` |
| 20:15:59 | `agent settled with the closing ask still owed chat=123456789: the run is held 30s longer for the answer the ask may produce` |
| 20:16:29 | `closing ask brought no continuation chat=123456789 within 30s: the held run closes with its outcome line` |
| 20:16:31 | `bot: run-end text was harness tool-call markup chat 123456789 tool=write, treated as no answer` + the 🛁 line delivered |
| 20:17:07 | `telegram update id=988562498 ... text="ты что-то вызвал неправильно…"` → `stage=dispatch`, and **no `run_start`** |
| 20:19:58 | `/status` answered in the same second (the control lane is fine) |
| 20:20:35 | four `tool_execution_start` / `tool_execution_end` pairs and a `turn_start` — the agent is still working |
| 20:20:52 | `/stop` → `emit run_error chat=123456789 draft="1" text="Request was aborted"` → only now `stage=handoff detail="ты что-то вызвал неправильно…"` and `emit run_start draft="2"` |
| 20:20:52 | `ledger: cannot replace /home/brom/.pi/agent/pibot-runs.json: rename …/pibot-runs.json.tmp …/pibot-runs.json: no such file or directory` |

The reader's message was polled at 20:17:07 and reached the agent at 20:20:52 — three minutes forty-five
seconds later, and only because his own `/stop` ended what the session was busy with. That is the symptom he
describes as "the bridge stopped passing new messages to the bot": the polling is alive, the message is read,
and no run opens.

## Why

The ask the bridge sent at 20:15:59 opens a turn of its own. The bridge gives up on that turn after 30 s of
grace, closes the run, and tells the reader "no answer came" — but the turn is not ended. The agent keeps
working on the ask (the events at 20:20:35 are that work) while the bridge holds no run, and the session takes
one turn at a time, so the reader's next message waits in pi's queue behind a turn the bridge has already
declared dead. Nothing in the chat says so: the reader pressed send, got silence, and pressed `/stop`.

The same 30 s of grace is right and stays: it is how a slow-but-alive answer is caught (`agent resumed the held
run` at 20:15:59 is that path working). What is wrong is that giving up is only half an action.

## The second thing the journal shows

`StoreLedger` writes `pibot-runs.json` through the fixed name `pibot-runs.json.tmp`
(`internal/manager/runledger_store.go`, and the same spelling in `internal/manager/dialogs.go` for the open
questions). Two saves in flight — the `/stop` give-up and the handoff at 20:20:52 — race on that one name: the
first rename takes the tmp file, the second rename finds nothing to rename and logs `no such file or directory`.
A run record the centre believed it wrote was not written, and an un-written record is what a later restart
pays for (the standing measurement in `AGENTS.md`: 75 s of drain over a record set an hour before the run).

## What this change does

1. Ending the ask the bridge gave up on: the grace-expiry branch cuts the abandoned turn through the same cut
   the reader's `/stop` uses, and journals what the cut reported. The compaction valve that already refuses to
   cut a compaction applies unchanged — a narrowing of context is not the bridge's to throw away.
2. One writer per file: the store serialises its write and renames a name that is its own, so a second save
   cannot steal the tmp file from the first. Shared with the dialog ledger's identical spelling, which is the
   same defect waiting on a different file.

## What this change does not do

It does not lengthen the 30 s of grace, and it does not move the closing ask off the path a reader prompt
travels. It does not touch why the run wrote a call as text (`the-run-reached-for-a-tool-it-was-not-given`,
implemented and archived the same day: the 🛁 line the reader quoted is that change working - it named `write`
because the bridge read the name out of the text).
