## Why

An extension that wants to tell the reader what it is doing already has a channel to the bridge - `setStatus` stands in the list of records the agent side emits without waiting for an answer - but the channel ends nowhere. The record is turned into a report block whose wording the bridge deliberately declines, on the ruling of 2026-11-03 that an agent's own status reaches the reader as one live line rather than as messages arriving mid-stream. The reader's word of 2026-11-29: any extension may publish a status, the bridge shows the relayed status in Telegram, and the showing belongs to the status line settings.

## What Changes

- A status an extension publishes has a destination: the status line - the one live line the reader already sees under the messages of a run - rather than a report block rendered as an empty answer.
- A published status becomes a named element of the status line with its own visibility and position, alongside state, project, context, tokens, session, change and progress; the reader switches it and places it the way he does every other element, and the choice survives a restart.
- A published status stands in the line while it holds a value, is replaced when the extension restates it, and leaves when it is cleared. Identical restatements do not stack.
- The run state the centre already answers (the icon for running, idle, stopped) keeps its own element: a published status is a second thing and never overwrites it.
- **BREAKING** The path that would carry a published status into the stream as a report block is closed, so no status arrives as a message of its own. The ruling it follows is unchanged.

## Capabilities

### New Capabilities

- `published-work-status`: what an extension may publish as a status, how a published status stands and is cleared, and how it reaches the reader as part of the one live line.

### Modified Capabilities

- `statusline-element-placement`: the elements a status line is made of gain the published status, with the same visibility and position controls the other elements have.
- `agent-stream-reports`: the report block that carried a published status is no longer produced, in the same words the 2026-11-03 ruling uses.

## Impact

- `internal/agent/pi/dialog.go` (`showOnlyMethods`), `internal/agent/pi/showonly.go` (the reader that decides what a show-only record becomes), `internal/ui/telegram/wording.go` (the declined wording), `internal/ui/telegram/bot.go` (the element loop), `internal/manager` (the element set and its per-chat settings).
- The pi side needs the named way an extension hands a status over - today only the adapter's own `setStatus` record exists, and no extension of this machine uses it (measured 2026-11-29: no `setStatus` or `statusKey` call in the workbench or the ask-door units).