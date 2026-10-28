# Design: Manager Isolation and Telegram UI Layering

## Context

The manager (`internal/pi/manager.go`) is the heart of the system: it owns
sessions, runs, the queue, detail levels, and the draft lifecycle. It also makes
blocking Telegram calls and spawns the agent process — but it does so *while
holding the session lock* and *from the agent process's read-loop goroutine*.
Two production wedges proved the hazard:

- **Oct 23** — the update loop froze inside `telegram.GetUpdates` long-poll;
  the network never returned.
- **Oct 25** — a pi read-loop goroutine held `s.mu` inside `Session.finish()`
  while calling into Telegram (`emitBlock` → `streamUpdate`), and a re-entrant
  `s.mu.Lock()` dead-locked; the update loop then froze in `Manager.State`
  waiting on `m.mu`.

The root cause is entanglement: the manager is simultaneously the agent
runtime's callback sink, the Telegram sender, and the session-state owner. A
hang in either neighbor wedges the manager.

## Target architecture

Three layers. Every dependency points at the manager; the manager depends on
nothing.

```
                           manager (center, depends on nothing)
                           universal vocabulary + 2 buses + orchestration

   pi (agent)   ──▶ depends on manager ──▶ maps internal → universal → publishes to agent bus
   ─────────────────────────────────────────────────────────────────────────────────────────────────────
   ui (telegram package)  =  client + accumulation/render  +  bot + UI
     • client: GetUpdates, SendMessage, SendRichMessageDraft, EditMessage, DownloadFile
     • accumulation + render: universal → Telegram blocks, draft accumulation, draftID, persist
     • chunking, MarkdownV2, retry/timeout — all here
     • bot (command layer): Telegram commands/callbacks → manager calls
     • UI: menus, keyboards (start, projects, settings)
     • wiring: instantiates manager + pi, wires pi→agent bus, output bus→ui
   └── depends on: manager (center), pi (agent)
```

### Manager (center)

- Owns the universal vocabulary: `answer`, `thinking`, `tool_call`,
  `tool_call_assistant`, …
- Owns two buses (see below) and an event loop that consumes the agent bus and
  emits the output bus.
- Owns orchestration: session state, run lifecycle, queue, detail policy, idle
  cleanup.
- Holds locks only in brief critical sections — never while making a blocking
  call.
- Depends on nothing. The universal vocabulary lives in the manager, so every
  other layer depends on it and the manager never depends on any of them.

### Pi (agent)

- Spawns the agent process and emits events on the agent bus.
- Maps its internal block types into the manager's universal vocabulary *before*
  publishing — the manager only ever sees universal concepts.
- Knows nothing about Telegram, drafts, sessions, or the manager's internals;
  it only knows the universal vocabulary it maps into.

### UI (telegram package)

- The entire Telegram interface: the low-level client (`GetUpdates`,
  `SendMessage`, `SendRichMessageDraft`, `EditMessage`, `DownloadFile`),
  accumulation and rendering, the command layer (bot), and the menus/keyboards.
- Subscribes to the manager's output bus, maps universal blocks into Telegram
  blocks, accumulates them into a draft, assigns the draft id, and persists.
  Accumulation and rendering are a transport concern — they live only here.
- Detail policy, session state, and the queue stay in the manager (cross-cutting,
  not Telegram-specific).

## Universal vocabulary and directional mapping

Each layer owns its own block vocabulary and maps at the boundary, in the
direction data moves:

- **pi → manager:** the manager's agent-facing mapping turns the agent's internal
  blocks into universal types (`thinking` → `thinking`, tool action →
  `tool_call`, final text → `answer`). This mapping is the manager's concern —
  it interprets what the agent produced.
- **manager → ui:** the ui's mapping turns universal types into Telegram blocks
  (`thinking` → blockquote, `tool_call` → preformatted, `answer` → paragraph).
  This mapping is the ui's concern — it decides how to render.

The manager operates only with universal concepts internally; it never references
the agent's internal types nor Telegram's block types. The universal vocabulary
is the lingua franca on the output bus.

## The two buses

```
   pi agent 1 ─┐
   pi agent 2 ─┼──▶ agent bus (hub, pub/sub) ──▶ manager ─▶ output bus (hub, pub/sub) ─┬──▶ ui
   pi agent N ─┘   (multi-publishers,             │       │                        ├──▶ future transport
               routed by runID)                   │       │  (run output: run_start /
                                            eventLoop:│  run_block / run_end)
                                                        consumes → orchestrates → emits
```

- **Agent bus** — a pub/sub hub. Publishers: all agent processes (routed by
  `runID`). Subscriber: the manager.
- **Output bus** — a pub/sub hub. Publisher: the manager. Subscribers: the ui
  (and any future transport).
- **The manager is the only bridge** between the two buses. It owns both; every
  other layer depends on the manager's buses.

This structure directly serves the logging goal: events on the agent bus are
logged by the manager/pi layer, events on the output bus by the ui layer.
Stopping logging on a given bus immediately isolates which layer is in question.

The hub is modelled as a bus interface from the start so it can grow to
multi-subscriber without a contract rewrite:

```go
type Bus interface {
    Publish(topic string, e Event) error
    Subscribe(topic string, ch chan Event)
    Unsubscribe(topic string, ch chan Event)
}
```

## Errors as a first-class message type

Errors are a distinct message type, not a variant of run output. Each layer
decides for itself what to do with an error:

- The manager handles its own (marks the session idle, runs idle cleanup, logs).
- The ui handles its own (sends a plain-text message to the user).
- Any future subscriber handles it per its own concern.

The manager publishes the error on the output bus under its own topic; each
subscriber reacts according to its responsibilities. No single layer owns the
"what happens to an error" decision — that is delegated to each layer.

## Composition root

The ui package wires itself: it instantiates the manager and the pi agent and
connects pi to the agent bus and the output bus to the ui. `main` only calls
`ui.Run()`.

## Verification

- Build passes: `go build ./...` and `go vet ./...`.
- The Oct 25 deadlock shape is gone: no stream callback is invoked while holding
  a session lock, and no stream callback runs in the agent process's read-loop
  goroutine — stream events flow through the manager's event loop.
- The universal vocabulary is referenced by pi, ui, and manager, and by nothing
  else; the manager imports no other layer.
