## Why

A run that the bridge did not start out of an incoming message is invisible to the run journal, and the bridge
then treats it as a run that already ended. Measured in this machine's live journal on 2026-11-16: the service
restarted at 11:46:35 and woke this session's run - `emit run_start chat=123456789 draft="1"` at 11:46:39, one
`sendRichMessageDraft status=200`. At 11:47:09 the replay pass closed that draft by its own rule: `draft closed
instead of replayed chat=123456789 draft_id=1 blocks=4 delivered=true: no run of this chat is open, so the pass
that keeps a run visible has nothing to keep`. The run was in fact still working: `emit run_block` lines went on
until 11:52:47, when the run reported its ending - `emit run_end chat=123456789 draft="1" stop="stop"` with its
whole answer text in the line - and no `sendRichMessage` or `sendMessage` followed it anywhere in the journal.
The reader saw nothing at all from that turn, and said so: "Я не вижу ничего, не могу ответить тебе". The same
shape is in the journal at 10:18:30-10:25:30, where seven minutes of work reached an empty screen.

The reading that fails is `chatHoldsAnOpenRun` (internal/ui/telegram/bot.go:944), which asks
`RunLedgerStore.HasOpenRun`. That record is opened by exactly two doors: the incoming message
(internal/ui/telegram/bot.go:3865) and the resume director (internal/manager/resume.go:302). A run that begins
by a wake, a self-restart wake-up, or any other door writes no record, so the bridge mistakes a live run for a
settled one, closes its draft, and drops everything that run produces afterwards - including its answer. The same
blindness starves the drain: at 11:46:35 the journal says `drain: nothing was in flight` while a run of this chat
had been in flight since 11:46:39 of the previous process' making.

## What Changes

- The record of a run is opened by the fact that a run began, not by the door it arrived through: the `RunStart`
  event on the output bus opens the open-run record for that chat when no record is open, and leaves a record that
  is already open exactly as it is.
- A run's ending is never lost to a closed draft: when a run ends for a chat that holds no open draft, its answer
  is delivered as a message through the door a closed draft already uses, instead of being emitted to a draft that
  is gone.
- The drain, the resume director and the replay pass are not changed: they read the same record, and that record
  now tells the truth about a run that began without an incoming message.

## Capabilities

### New Capabilities

_None._

### Modified Capabilities

- `agent-message-streaming`: two requirements are added to it. One says that a run opening its stream opens its
  record in the run journal, whatever door the run came in by; the other says that a run's ending with no open
  draft still delivers its answer to the chat.

## Impact

- `internal/ui/telegram/bot.go` - the `contract.RunStart` branch of `handleStreamEvent` gains the record write;
  the `contract.RunEnd` and `contract.RunError` branches gain the delivery for a chat whose draft is gone.
- Tests in `internal/ui/telegram/` name each of these behaviours before the code agrees with them.
- No new file, no new setting, no change to the journal's format: the same one document gains one more writer.
- Deploying this needs the service restarted, which restarts the bridge and every chat's host with it.
