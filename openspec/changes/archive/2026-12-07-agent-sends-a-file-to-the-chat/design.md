# Design

## Context

See proposal.md - Why. What the explore read and what stands today:

- The send path is whole on the bridge side: `telegram.Client.SendDocumentFromPath`
  (internal/telegram/client.go), the budgets in internal/telegram/limits.go
  (`DocumentSendMaxBytes` = 50 MiB, read from core.telegram.org on 2026-11-19), and the press
  flow in internal/ui/telegram/file_send.go with its guards: budget before upload, containment
  inside the chat's project directory with links resolved, a journal line carrying the file name
  and its size (rows 3.1-3.3 of files-travel-between-the-chat-and-the-project).
- pi's RPC extension UI protocol is a fixed set of methods (docs/rpc-extension-ui.md of the
  installed pi 1.8.0): select, confirm, input, editor, and the fire-and-forget notify, setStatus,
  setWidget, setTitle, set_editor_text. There is no file method, and `custom()` answers undefined
  under the bridge, so no new method can be asked of pi.
- The channel this project already walks twice: the extension appends its own entry with
  `pi.appendEntry(customType, data)`, pi persists it and emits `entry_appended` on the RPC
  stream, the daemon reads it (internal/agent/pi/run_ending_statement.go for pibot:run-ending,
  session_handoff.go for the handoff order), the reading leaves the agent adapter as an
  `agent.Notice` (internal/agent/live.go), and the centre routes notices per conversation
  (internal/manager/manager.go's type switch). Custom entries never enter the LLM context.

## Goals / Non-Goals

**Goals:**
- One tool the agent calls to hand one file to the reader's chat, carrying the file's own name and
  an optional caption.
- The ask travels under the guards the press flow already holds, through the code that owns them.

**Non-Goals:**
- No delivery acknowledgement travels back to the agent session.
- No multi-file send, no photo path, no chat-selected destination: the chat that owns the session
  is the one that receives.
- No change to pi, to the /files listing, or to the press flow.

## Decisions

1. **The ask travels as a custom session entry, `pibot:send-file`.** The tool appends
   `{path, caption, at}` with `pi.appendEntry`; the daemon reads `entry_appended` events whose
   customType is that name, beside the readings of the run-ending and the handoff order. Rejected:
   a new RPC method (pi's protocol is fixed and `custom()` answers undefined under the bridge);
   writing protocol records to stdout from the extension (it bypasses pi's own framing and collides
   with the ids pi mints); the dialog host (it holds a question open for an answer this act does
   not have - the reader is never asked anything).
2. **The ask is fire-and-forget, and the tool says so.** `appendEntry` has no answer path, and
   inventing one through the dialog host would park the run on a question the reader never sees.
   The tool's result names what it knows - the ask stands written into the record - and no delivery
   outcome; the outcome belongs to the journal and the chat, as the spec requires.
3. **The tool refuses what no chat carries, before writing anything.** A path that is not a file
   the machine can stat (missing, a directory), a harness that offers no appendEntry, and a
   session whose mode says no bridge reads its stream (terminal modes, as
   READER_TERMINAL_MODES in pibot-integration.ts already names them) are each refused by name,
   and the refusal of a missing appendEntry goes to the journal, as stateSessionHandoff's does.
4. **The guards stay where they are, on the delivery side.** Containment is judged against the
   chat's project root, which only the bridge holds at delivery time, so the check reuses the
   press flow's rule - resolve links, require the file inside the root, name the refusal in the
   journal - rather than a copy in the tool. The budget check (before any upload) and the journal
   line with name and size are the same code path the press takes. The caption is measured against
   Telegram's bound for one document caption - 0-1024 characters after entities parsing, read from
   the Bot API text of sendDocument (web_search of 2026-12-07; the project's own reference copy
   carries no sendDocument page) - declared in internal/telegram/limits.go beside the other
   Telegram-imposed budgets, and a caption over it is refused by name, not cut.
5. **Every file travels as a document**, through the existing `SendDocumentFromPath`: one send
   path, one naming rule - the name the file has on disk. Rejected: a photo path for image files -
   a second naming rule (photos lose their file name) for no behaviour the reader asked for.

## Risks / Trade-offs

- [The agent asks for a file that changes or disappears between the ask and the delivery] ->
  the delivery re-stats the file and names it as gone, the same rule the press flow already holds
  (file_send.go), instead of uploading remembered bytes.
- [An agent under the bridge sends files outside the project] -> the containment guard refuses at
  delivery, and the journal names every refusal, so the ask is auditable after the fact.
- [The entry type drifts between the two languages] -> one spelling in each place, and the test
  rows name both files, the way RUN_ENDING_ENTRY_TYPE's row already does.
- [A caption or path over Telegram's bounds is cut silently on the way] -> both are refused by
  name before the send, per the spec.
