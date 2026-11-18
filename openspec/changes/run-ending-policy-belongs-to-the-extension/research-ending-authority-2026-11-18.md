# Research: where the fact "this run ended" may live

Dated 2026-11-18, for `run-ending-policy-belongs-to-the-extension`. Rule 4 of the machine's rules file: a research
step goes beyond the checkout, and a search claim names the engine swept and what that engine returned.

## What the harness's own documentation settles

Read from the installed pi package (`@earendil-works/pi-coding-agent` 1.5.2, under
`node_modules/@earendil-works/pi-coding-agent/docs`):

- `docs/rpc-extension-ui.md`: in RPC mode the extension's outbound channels are the dialog methods
  (`select`, `confirm`, `input`, `editor`), which block on an answer, and the fire-and-forget methods `notify`,
  `setStatus`, `setWidget`, `setTitle`, `set_editor_text`. `custom()` **returns `undefined`** in RPC mode. So an
  extension cannot invent a private method that reaches the host over the UI sub-protocol, and a fact meant for the
  bridge cannot be smuggled through `notify` - the bridge carries a `notify` message to the reader as a report
  (`internal/agent/pi/showonly.go`). This rules out the in-band private call that the first sketch of this change
  assumed.
- `docs/extensions.md` ("pi.appendEntry(customType, data?)"): `appendEntry` persists extension data and custom
  entries do not participate in the LLM context.
- `docs/json.md` ("Queue and state events"): `{"type":"entry_appended","entry":{...}}` is emitted on the RPC stream
  when an extension appends a custom session entry, and "the `entry` value uses a persisted session entry type". So
  the same write is on the stream of the living process and in the file that outlives it - one artefact, two readers.
- `docs/session-format.md` (entry types): a custom entry is written as
  `{"type":"custom","id":"...","parentId":"...","timestamp":"...","customType":"my-extension","data":{"count":42}}`
  (the line quoted from that document is the shape the Go-side fixture is copied from, row 2.2).
- `docs/extensions.md` (agent_start / agent_end / agent_before_settle / agent_settled): `agent_end` "fires when that
  run ends, but Pi may still auto-retry, auto-compact and retry, or continue with queued follow-up messages";
  `agent_settled` is "final and notification-only". An aborted run goes `agent_end` -> `agent_settled`, skipping
  `agent_before_settle`. Measured on this machine 2026-11-17 09:43:52 in the wiring test's own comment: all three
  arrived in the same second for a normal run. Consequence for the ordering question: the statement is written at
  `agent_end` (the earliest durable moment), and the abort case is readable there from the assistant message's own
  stop reason `aborted`, which `internal/contract/run_ending.go` already records as measured on 2026-11-09
  (`run_error` with "This operation was aborted" at 16:08:36, 16:30:46, 16:34:09).

## What upstream is doing with the same problem

Swept 2026-11-18 with this machine's search tool (its default engines) and read with `web_fetch`:

- Query `"Pi Durable" Mario Zechner coding agent process dies session durable design` returned six results including
  `https://earendil.com/posts/pi-durable/` (Earendil Engineering, 2026-10-01) and a third-party summary at
  `redreamality.com` phrasing the same point as "pulls agent sessions out of process memory into a commitable,
  recoverable, forkable ... state machine, and makes 'what may auto-retry' the tool author's job via replay".
  `web_fetch` on the Earendil post returned readable text. Its position: the harness is "storage plus the machinery",
  the conversation is "recorded as a transcript", and durability comes from that storage - so a process that died is
  answered from the record, not from an observer's guess. That is the same shape decision 1 chooses for one fact: the
  record the agent keeps states what its run reached.
- Query `transactional outbox pattern declare terminal state durable process crash avoid inferring completion from
  process exit` returned `microservices.io/patterns/data/transactional-outbox.html` and two implementors' notes. The
  pattern's point transfers directly: the fact is written by the actor in the same step as its own state, and the
  reader of that fact never reconstructs it from the actor's absence.
- Query `who owns job completion status producer reports outcome supervisor must not infer from process exit
  idempotent terminal state` returned noise: a Russian e-commerce comparison page, a Stack Overflow answer on
  idempotency, an AMD press release, YouTube shorts and a Yandex translator link - no relevant result. Recorded so a
  later reader knows the claim rests on the two sweeps above, not on this one.

## What the machine's own history adds

- `2ff26f1`'s commit note carries the live pair that started this: `emit run_end chat=123456789 draft="3"
  text="Этот процесс сейчас завершится..."` at 13:26:05, then `emit run_end chat=123456789 draft="3" text="" stop=""
  kind=""` at 13:26:06, and three drafts closed `outcome=refused` (13:35:23, 13:41:44, 13:50:12). Its own sentence
  names why the exit could do it: "the draft mark on a session comes off when an ending is *delivered*, not when it
  is published".
- `7b28cb6`'s note is the precedent for a durable statement crossing a death: "the marker is a file, the wake debt is
  a file, and the act's own fact was the only one kept in memory", and the repair gave the act a record on disk.
- The Go half of the durable read already exists: `SessionStore.TurnEnding` with `recordTailWindow = 4 << 20`, whose
  comment carries the 2026-11-06 measurement over 80 live records (longest record 33,928,520 bytes, longest single
  entry 378,027 bytes) and the prohibition on scanning a whole record at start.
