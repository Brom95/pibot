# Proposal

## Why

The manager (`internal/pi/manager.go`) is simultaneously the agent runtime's
callback sink, the Telegram sender, and the session-state owner. It makes blocking
Telegram calls while holding the session lock and from the agent process's
read-loop goroutine — two wedges (Oct 23 `GetUpdates` long-poll, Oct 25 reentrant
lock in `Session.finish()`) proved that a hang in either neighbor freezes the
whole system. This change isolates the manager behind two buses and moves the
Telegram interface into a dedicated UI layer so no neighbor can wedge it.

## What Changes

- Split the system into three layers: `manager` (center, depends on nothing),
  `pi` (agent), and `ui` (the Telegram package = client + accumulation/render +
  command layer + menus). Every dependency points at the manager; the manager
  depends on nothing.
- Own a universal block vocabulary (`answer`, `thinking`, `tool_call`,
  `tool_call_assistant`, …) in the manager. Pi maps its internal blocks into it;
  the UI maps universal blocks into Telegram blocks. Each layer owns its mapping
  in the direction data moves.
- Replace callback-driven stream flow with two pub/sub hubs: the **agent bus**
  (agent processes → manager, routed by `runID`) and the **output bus**
  (manager → UI and future transports). The manager is the only bridge between
  them.
- Move accumulation, rendering, draft lifecycle and chunking into the UI layer;
  detail policy, session state and the queue stay in the manager.
- Make errors a first-class message type: the manager publishes an error and each
  layer decides what to do with it (manager — session/idle + log, UI — plain-text
  to the user).
- Wire the UI package itself (instantiates manager + pi, connects pi to the agent
  bus and the output bus to the UI); `main` only calls `ui.Run()`.

## Capabilities

### New Capabilities

- Pure refactor: no user-facing behavior changes, no new capability. The change
  restructures how the system is organized; externally observable behavior
  (streaming, commands, drafts, error notification) is unchanged. `skip_specs` is
  set; the design is captured in `design.md`.

### Modified Capabilities

- None. Behavior is unchanged; only implementation structure changes.

## Impact

- `internal/pi/manager.go` — drops blocking Telegram calls and lock-while-call
  from the agent read-loop goroutine; owns the two buses and the universal
  vocabulary.
- `internal/pi/manager.go` and the pi process boundary — pi maps internal blocks
  to the universal vocabulary before publishing to the agent bus.
- `telegram` package — becomes the `ui` layer: client + accumulation/render +
  command layer + menus. Depends on `manager` and `pi`.
- Composition root — moves into the ui package; `main` calls `ui.Run()`.
- External agents and transports depend on the manager only.
