# Proposal

## Why

A file reaches the reader's chat today only when the reader presses it in the /files listing; an
agent working in its session has no way to hand a finished artifact - a report, a picture, a
generated file - to the chat the reader reads. The bridge already carries the whole send path
(transport, budgets, containment, journal) from files-travel-between-the-chat-and-the-project,
but nothing on the agent side asks it.

## What Changes

- The pibot extension gains a tool that asks for one file to be delivered to the reader's chat:
  the file's path, an optional caption.
- The ask travels as the extension's own entry in the agent's session record (pi.appendEntry),
  the way pibot:run-ending and the session handoff already travel; the bridge reads it from the
  agent's event stream and routes it to the chat that owns the session.
- The delivery goes through the document send the bridge already owns, under the same guards as a
  press on the file listing: the transport's send budget is checked before any upload, the file
  must stand inside the project directory the chat works in, and the send is recorded in the
  journal with the file's name and size.
- A session that runs where no chat listens is told so by the tool, and nothing is written for it.
- The tool's result promises no delivery outcome: the ask being written is what it knows, and the
  outcome belongs to the journal and the chat.

## Capabilities

### New Capabilities
- `agent-file-delivery`: the agent asking for a file to be delivered to the reader's chat - the
  ask's shape, what the tool refuses, and the guards every ask travels under.

### Modified Capabilities
None. The document send, the budgets and the journal of the press flow already stand in their
specs and change nothing here.

## Impact

- `tools/agent-extensions/pibot-integration.ts`: the new tool and the entry type beside
  RUN_ENDING_ENTRY_TYPE, with its tests under node --test.
- `internal/agent/pi`: the reading of the new entry from entry_appended events (beside
  run_ending_statement.go), a new notice kind in `internal/agent/live.go`.
- `internal/manager`: routing the notice to the chat that owns the session.
- `internal/ui/telegram` and `internal/telegram`: the delivery itself, through the existing
  SendDocumentFromPath and its guards.
- pi itself is not modified: the channel is the appendEntry-to-entry_appended path pi's own
  documentation describes (docs/extensions.md, docs/json.md).
