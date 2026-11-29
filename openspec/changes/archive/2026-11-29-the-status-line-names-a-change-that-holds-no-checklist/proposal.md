## Why

The reader's status line names neither the change a chat's work stands on nor the share of its tasks closed, so the surface that exists to say what the agent is working on says nothing at all. Measured 2026-11-29: the workbench root held one open change and the chat bound to the project directory above it got a status line with the change and progress elements switched on and no text in them.

## What Changes

- The bridge's reading of a project reports a change directory whose checklist is not written yet, so the status line names that change and says it holds no tasks written yet, instead of skipping the directory.
- The progress element stays out of the status line for such a change: no share of tasks is invented for a checklist that does not exist.
- The bridge process that answers the reader is rebuilt from the tree before the service restarts, and the row's evidence quotes the revision the installed binary carries against the revision the tree holds.

## Capabilities

### Modified Capabilities

- `statusline-element-placement`: the change element names an open change whose checklist is not written yet, and says it holds no tasks written yet rather than staying silent.

## Impact

- `internal/openspec/workstate.go` — the reading of a store's change directories.
- `internal/manager/chatwork.go` and `internal/ui/telegram` — the answer and the line drawn from it, for a change with no checklist.
- `~/.local/bin/pibot` is rebuilt from the tree and `pibot.service` restarts; the reading that walks the planning roots under a bound directory reached the tree on 2026-11-28 and is not in the binary the machine runs.