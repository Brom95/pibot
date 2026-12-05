# Proposal

## Why

Every menu redraw re-reads the agent's whole session store: parseSessionMeta scans each record file to its end - line by line with a JSON parse - for the newest session name and the last message time, no read is cached, and the manage screen pays the scan twice. Measured on the live store of 2026-12-05 (153 files, 559 MB): one full pass takes 3.2 s, and the journal's gap between a press and the screen it redraws runs 7-11 s. The reader named the menu terribly slow and asked whether it is network overhead; it is not - every Telegram call in the same journal returns in under a second.

## What Changes

- The agent's session store parses each record file at most once per file state: its listings (the project directories it holds records in, the records of one project, one record by path) answer from a cache of parsed records keyed by the file's path, modification time and size.
- A record appended to or renamed since the last listing is re-parsed and listed with its new state; a removed record leaves the listing.
- No wording, control or screen changes: the same screens answer the same asks, minus the multi-second wait. The manage screen's second read becomes a cache hit and its gap falls with the first.

## Capabilities

### New Capabilities

- session-store-reading: how the agent's session store answers the listing asks - what it lists, and that it never re-parses a record file whose state has not changed.

### Modified Capabilities

None. The centre, the bridge and the interface keep the asks they hold; only the wait inside the agent side shrinks.

## Impact

- internal/agent/pi: sessions.go - the parse cache behind the store, in a pointer field the value copies the wiring makes share (the store is passed by value at internal/app/app.go wiring).
- Tests: red-first tests in internal/agent/pi that count parses over repeated listings and state that a changed or removed record is re-read.
- The reader's visible effect: the project-list, sessions and manage screens answer in under a second on the live store instead of 3-11 s.
