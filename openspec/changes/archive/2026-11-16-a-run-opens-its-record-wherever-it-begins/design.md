## Context

The bridge already keeps exactly one record of the runs it thinks are in flight (`manager.RunLedgerStore`, one
JSON document replaced atomically). Every decision that depends on "is a run of this chat open?" reads it: the
replay pass that closes a settled draft (`bot.chatHoldsAnOpenRun`, internal/ui/telegram/bot.go:944), the drain's
list of chats it must wait for (`manager/drain.go`), the resume director's unfinished runs
(`manager/resume.go:174`), and the reconciliation at startup (`ui/telegram/reconcile.go:86`). Only two doors write
it: an incoming message (`bot.go:3865`) and the resume director (`resume.go:302`). Measured live on 2026-11-16,
a run begun by the wake at a restart wrote nothing, and every one of those readers then said the false thing.

## Goals / Non-Goals

**Goals:** one writer for the fact "a run of this chat has begun", so every reader of the record sees a woken run
as what it is; no answer lost to a draft that is gone.
**Non-Goals:** no change to the record's format or location, no new setting, no change to what the drain or the
resume director decide - they are right about a record that exists and wrong only about a record that was never
written.

## Decisions

**1. The record is opened where the bridge learns that a run began, not at each door.** The `contract.RunStart`
branch of `handleStreamEvent` (bot.go:715) is the one place every door's run passes through: the prompt came from
the reader, from a wake, from a resume, from the self-restart wake-up, or from a closing ask, and in every case the
output bus carries a `RunStart`. Opening the record there means a new door cannot forget to write it. The other
shape - adding a write to each door that starts a run - was rejected: it is the shape that produced this defect,
and the wake path is not one place either (a restart wake, a self-restart wake and a startup wake are separate
code paths).

**2. An open record is left alone.** `RunLedgerStore.OpenRun` overwrites the entry for a chat
(`runledger.go:194-204`), so the new write is guarded by `HasOpenRun`: a record the message door already opened
keeps its start and its session reference, and the drain's window for that run is not reset mid-flight. When the
record is opened by `RunStart` with no session reference known yet, the session is named later by the existing
`SetSession` call, which is what that method is for.

**3. A block arriving for a chat with no draft reopens the live view instead of returning.**
`StreamUpdateHandler` (bot.go:4020) returns on `ds == nil` with the comment "Ignore updates after the run already
finalised (draft gone)". The comment names the only case that used to happen; measured on 2026-11-16 it is not the
only one. The guard becomes: no draft and a run the journal counts as open means this run is live - open a draft
the way `StreamStartHandler` does and carry the block into it. A block for a chat with no open record stays
dropped, which is the case the comment describes.

**4. An ending for a chat with no draft delivers its answer as a message.** The ending carries the answer text in
the event (`emit run_end ... text=` measured 11:52:47). `StreamFinaliseHandler` today needs the draft to deliver
through; with none, the answer vanished. The ending path keeps its delivery order: what the draft carried was
already delivered when it was closed ("A closed draft is delivered, not left behind"), so the answer goes out as a
message of its own, and `RecordDelivery`/`CloseRun` run as they always do, which is what stops a phantom resume.

## Risks / Trade-offs

Opening the record at `RunStart` makes a woken run visible to the drain, so a shutdown now waits for it instead of
cutting it. That is the intended behaviour and it costs shutdown time up to the drain window; the journal line
`drain: nothing was in flight` at 11:46:35 is the counter-evidence that the current speed comes from blindness.
A reopened draft could in principle replay a draft the reader already saw closed; the guard that the chat's record
is open bounds this to runs that are genuinely still working, and the draft's own hash check (the
`LastDraftHash` the replay pass clears) keeps an unchanged draft from being pushed again.

## Migration

Deploy is a rebuild plus a service restart, which ends every chat's host and wakes each session with its own
notice - the very path this change fixes. Nothing to migrate in the journal file: it gains one more writer and no
new field.

## Open Questions

Should the drain's window for a run begun by a wake be the full window or a shorter one? Left as the window the
bridge already uses; no row of this change depends on the answer.
