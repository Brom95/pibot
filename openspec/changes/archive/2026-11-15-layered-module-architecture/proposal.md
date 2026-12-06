# Proposal

## Why

The three-layer split this project already specified (archived change `2026-10-26-manager-ui-layering`)
was never carried into packages. The system's centre, its universal vocabulary and its contracts live
inside the agent adapter package `internal/pi`, represented by the same type that speaks pi's RPC
protocol (`Manager`, 2612 lines, 105 functions, three kinds of knowledge interleaved), and the
Telegram bridge carries the run lifecycle, the resume budget, the drain state machine and the
deployment mechanics (systemd units, install directory). The dependency `ui -> agent` therefore still
exists, which is exactly the arrow the target architecture forbids, and the archived refactor drifted
because nothing in the repo checks the boundary.

Making the layers physical is also the precondition for the next feature (switching the model the
agent uses): a capability added today would otherwise become a 43rd method on a 42-method interface
that both the agent adapter and the interface layer must carry, with 44 fake methods in the bridge
tests to match it.

## What Changes

- New abstraction modules, each owning its own concepts: `internal/contract` (shared vocabulary and
  identities), `internal/agent` (agent-side concepts and the ports an agent must satisfy),
  `internal/ui` (presentation concepts, what the centre may deliver to an interface, and what an
  interface may ask for). Concrete implementations depend on their own layer's abstraction and never
  on another layer's.
- The centre becomes a package of its own: `internal/manager` owns orchestration — conversation
  bindings, run lifecycle, queue, idle policy, detail policy, resume budget, project registry,
  settings storage, output routing, restart coordination. It implements the presentation layer's
  `Host` and the agent layer's `Reporter`, and consumes only agent ports.
- pi-specific behavior moves to `internal/agent/pi` (rpc client, pi event decoding and stream
  reconstruction, pi session store reading, `--mode rpc` spawn, pi-worded strings).
- Telegram-specific behavior moves to `internal/ui/telegram` (menus, keyboards, navigation, draft and
  batch cadence, rich-block rendering, entity encoding, callback key mapping, poll loop and offset,
  statusline composition, delivery record, user-facing strings), on top of the unchanged pure-protocol
  package `internal/telegram`.
- Deployment mechanics move to `internal/app`, the composition root: systemd transient unit, rebuild
  directory, env record, file paths, signal handling, wiring. `main.go` reduces to construction.
- **BREAKING** (internal API): the 42-method `Harness` is removed and replaced by agent capability
  ports plus a ~14-method presentation-facing `Host`. No adapter type crosses a boundary any more:
  `*pi.Session`, `pi.Client`, `RpcResponse` disappear from the shared contract. `fakeHarness`
  (44 methods) is replaced by small per-port fakes.
- Concept renames inside the shared vocabulary: chat id becomes `ConversationID` (same decimal values
  on disk, no migration), the centre's `DraftID` becomes `RunRef` (the Telegram draft id stays
  interface-owned), `TelegramPrefix` becomes a provenance stamp produced by the interface layer.
- Run facts and the resume budget move from the bridge into the centre; delivery identity (which
  message the interface last delivered) stays interface-owned and crosses the boundary only as an
  opaque token.
- The drain state machine and the serialization of a restart request move to the centre; the
  mechanism that actually restarts the service is supplied by the composition root, and no layer
  other than the composition root names a concrete implementation.
- The boundary becomes enforceable: a dependency test over `go list -deps`, a concept-leak test, and
  the `layer-boundaries` spec.
- No user-visible behavior changes, and no function is removed: every capability the daemon has today
  survives, re-parented to the layer that owns its concepts.

## Capabilities

### New Capabilities
- `layer-boundaries`: what the layers are, which concepts each one owns, which dependencies are
  allowed, how an adapter that lacks a capability degrades, and where deployment mechanics live.

### Modified Capabilities
- `telegram-bridge`: the *owner* wording of five requirements changes; their behavior does not.
  Startup reconciliation and the resume budget are attributed to the centre (`Reconcile unfinished runs
  at startup by driving the agent, not the chat`, `Bound resume attempts the way a supervisor bounds
  restarts`); the drain's waiting and the run-record bookkeeping are attributed to the centre (`The
  drain asks the manager to end a run it cannot wait for`, `A drain does not end the process before a
  run it ended is recorded`); and the restart command is split between the interface layer (the
  command), the centre (when it may be issued) and the composition root (how it is performed) in
  `Restart the daemon service on command`. Requirements that name no owner (`Keep the two facts a
  restart needs`, `The rebuild happens in the directory the deployment recorded`) are left untouched:
  what they guarantee is unchanged.

## Impact

- Packages created: `internal/contract`, `internal/agent`, `internal/agent/pi`, `internal/ui`,
  `internal/ui/telegram`, `internal/manager`, `internal/app`. `internal/pi`, `internal/bot`,
  `internal/format` are dissolved into them; `internal/telegram` and `internal/config` stay.
- Every file in `internal/pi` and `internal/bot` is touched; `main.go` becomes wiring. Test files
  move with their subject and `internal/bot/bot_test.go`'s `fakeHarness` is replaced.
- Persisted state: `pibot-state.json` gains an interface-owned opaque section (the ten statusline
  fields move into it); `pibot-runs.json` splits into centre run facts plus an opaque delivery token;
  the poll offset file becomes interface-owned. No value or key format changes, so no migration.
- Runtime behavior is unchanged; the daemon is rebuilt and reinstalled (`./install.sh`) after each leg
  that changes the binary, and verified live.
- Out of scope: the model-selection feature (next change, plugs into an `agent` model port), any new
  UI surface or command, any Telegram-visible behavior change, any change to the Telegram protocol
  layer, and any change to how pi is invoked.
