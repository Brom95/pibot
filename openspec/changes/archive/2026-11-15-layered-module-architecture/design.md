# Design

## Context

See proposal.md - Why. The state that constrains the approach:

- The system is one Go binary (`main.go`, 51 lines) wiring `internal/config`, `internal/pi` (16 files,
  ~7000 lines incl. tests) and `internal/bot` (15 files, ~11000 lines incl. tests). `internal/telegram`
  is a clean protocol-only package and stays as it is.
- `internal/pi` holds the centre, the vocabulary and the contracts, all under the type `Manager`
  (`internal/pi/manager.go`: 2612 lines, 105 methods), which also speaks pi's RPC protocol: it decodes
  pi event names, formats pi prompts, reads pi's session files and composes pi's command lines.
- The `Harness` interface in that same file has 42 methods; `internal/bot` implements 30 of them and
  consumes 16, and `internal/bot/bot_test.go` stubs 44 methods. The Telegram bridge carries run
  bookkeeping, the resume budget, the drain state machine, the drain's unit-escape fallback, systemd
  unit construction and the rebuild directory.
- The archived change `2026-10-26-manager-ui-layering` already specified this split and marked all of
  its tasks done; what it actually delivered was the concept split (blocks, drafts, coalescing,
  statusline, a `Harness` seam), not a package split. Architectural claims lived in a `design.md` and
  that change has no `specs/` at all, so nothing in the repo could fail when the boundary drifted.
  `layer-boundaries` exists to make the claim checkable.
- Persisted state that must survive unchanged: `pibot-state.json` (bindings, per-chat settings incl.
  ten statusline fields, queue), `pibot-runs.json` (run facts plus the delivery record), the poll
  offset file, `pibot.env`, `pibot.install.dir`, pi's own session tree under `~/.pi/agent`.
- Behavior is specified by five specs (`telegram-bridge` 86 requirements, `agent-message-streaming` 25,
  `chat-detail-settings` 15, `telegram-ui-menu` 11, `statusline-element-placement` 9,
  `message-slot-coalescing` 4, `prompt-steering` 4, `telegram-typing-status` 4) and by ~11000 lines of
  characterization tests that mostly drive exported bridge behavior.
- Internet check of the target pattern (OpenSpec is a planning tool, so the reference is the
  architecture itself): hexagonal architecture describes ports as the application's own inputs/outputs
  and adapters as the implementations depending on them; Go guidance (Go blog "Share string for
  error message", `package main` composition, `internal/` visibility) is to declare interfaces where
  they are *used* and keep the concrete dependency at the wiring. Both support the shape chosen below:
  the centre owns the abstractions, adapters implement them, and only `main` knows implementations.

## Goals / Non-Goals

**Goals**

- One physical package per layer, so a boundary violation is visible in a compiler error, not in a doc.
- Every concept declared in the layer that explains it; the shared vocabulary limited to what both
  sides must see.
- Adapters replaceable independently: an agent adapter that lacks a capability degrades instead of
  failing the daemon.
- The split lands without changing any specified behavior and without changing any persisted value or
  key format.
- Behavior preserved by moving code with its tests, and by tests added *before* a move when a
  responsibility changes owner.

**Non-Goals**

- No new user-visible feature, no new command, no new screen, no change to what pi is invoked with.
- No change to `internal/telegram` (protocol only) or `internal/config`.
- No DI framework, no reflection-based wiring, no plugin registry, no runtime adapter discovery.
- No rewrite of rendering, menu, session-list or ledger logic: relocation only, except where a
  responsibility's owner genuinely changes (run facts, resume budget, drain waiting, restart issue).

## Decisions

### D1. Packages: `contract` / `agent` + `agent/pi` / `ui` + `ui/telegram` / `manager` / `app`

`internal/agent` and `internal/ui` are abstraction modules — they hold the concepts and the ports, and
no implementation of another layer. Concrete implementations sit one level below them
(`internal/agent/pi`, `internal/ui/telegram`) and depend on their own abstraction plus `contract`.
`internal/manager` implements `ui.Host` and `agent.Reporter` and consumes `agent` ports.
`internal/app` is the only package allowed to import implementations.

```
contract  ← agent ← agent/pi
contract  ← ui    ← ui/telegram
contract  ← manager
agent,ui  ← manager            (manager consumes abstraction modules only)
everything ← app                (composition root; the only place naming pi.Client or the telegram transport)
```

*Why this over the alternatives.* (a) Keeping one `Harness` god-interface: cheapest, but it is what
already let the layering claim rot, and the model feature would become its 43rd method. (b) Letting
the manager own UI and agent concepts (today's shape): rejected by the ownership rule - the manager
would then know Telegram's byte limits and pi's session layout. (c) Putting every concept in
`contract`: rejected because it forwards each layer's private vocabulary to the other layer
transitively, which is the same coupling under a better name.

### D2. Ports are capability-sized and are *probed*, not assumed

The 42-method `Harness` is replaced by capability interfaces: seven agent ports
(`RunDriver`, `SessionCatalog`, `ProjectSource`, `CommandSource`, `RuntimeFacts`, `ModelCatalog`,
`Resumer`) plus `RestartDoor`, and one presentation-facing `Host` (~14 methods: commands, nav,
settings, run posting, restart request). Each adapter's capability is expressed by implementing the
port; the centre asks for it with a type assertion once, at wiring time, and stores the result as an
optional field. The 42 methods being replaced are the ones `Harness` really declares today (`SendPrompt`,
`Abort`, `Compact`, `State`, `SetDir`, `Close`, `CloseAll`, `GetOrCreate`, `Create`, `LastDir`, `Detach`,
`Reattach`, `Init`, `SetRegistered`, `ProjectDirs`, `MergedProjectDirs`, `LastSession`, `SessionName`,
`SessionKey`, `SessionFromKey`, `ListSessions`, `SessionEntryByPath`, `DeleteCompletedSessions`,
`SwitchSession`, `DetailLevels`, `SetDetailLevel`, `StatusLineEnabled`, `SetStatusLineEnabled`,
`StatusLineOption`, `SetStatusLineOption`, `StatusLineVisibility`, `SetStatusLineVisibility`,
`StatusLinePosition`, `SetStatusLinePosition`, `SessionTokenStats`, `SessionContextUsage`, `SessionModel`,
`LastQAEntries`, `AgentCommands`, `SetAgentCommands`, `RefreshAgentCommands`, `SessionCount`), and the
probe is already the shape one capability uses today: `pi.ServiceRestarter` is asserted in
`internal/bot/restart.go` before a restart is issued.

*Why.* Adding a capability then touches exactly one adapter and never the other layer: this is what
makes the model feature cheap (D9). Adding a required method to one big interface is exactly the cost
this design removes. **Alternative considered:** one fat interface per adapter, i.e. 42 methods split
into 21+21 - rejected: adapters would still have to implement methods that belong to the other side
(`AvailableCommands`, `CommandOwner`, `DraftID`, `RegisterDraft`), and each new fake would still carry
them.

### D3. Ports return data; they do not receive callbacks

An agent port answers with values (`Prompt` → `RunResult`; `ResumeRun` → accepted/refused-with-reason)
and the adapter *pushes* into the one door the centre exposes (`agent.Reporter`). No port takes a
callback or an event sink as a parameter, and nothing imports anything upward.

*Why.* A callback-registration port inverts the dependency the moment a handler closure captures
adapter state - this is the shape today's subscription has: `Client.Subscribe` (`internal/pi/client.go:173`)
and `Client.SetOnExit` (`client.go:189`) take closures from the caller, and the handler they invoke is the
session's own method. **Alternative considered:** keep
callback registration for streaming. Rejected on the ground that the router variant (the agent adapter
pushes onto the centre's reporter; the centre pushes onto the presentation `Presenter`) keeps every
arrow pointing at abstractions, which is what hexagonal ports-and-adapters prescribes: the application
owns the port, the adapter implements it.

### D4. Two typed buses with explicit overflow policy

One bus from the centre to the presentation and one from the adapter to the centre. Today both are the
same generic `hub[T]` (`internal/pi/vocabulary.go:78`) with `Publish`/`Subscribe`/`Unsubscribe`, and
`Publish` is already non-blocking with a `select`/`default` that drops the event for a subscriber whose
buffer is full (`vocabulary.go:95-103`) — the rule this design keeps, with the payloads separated (2.2).
Two things the first draft claimed today has are corrected here: the hub does **not** count what it
dropped, and the "newest snapshot wins" rule is not in the bus at all — it is the bridge's draft and
batch machinery (`saveDraft`, `addBatchBlock`, `flushBatch` in `internal/bot/bot.go`), which is why 5.3
has to add the counter instead of inheriting it.
already specified in `agent-message-streaming`). One claim this paragraph used to make is corrected here: the manager does **not** coalesce the agent bus by tool call id / item id, because no such coalescing exists in the tree today - `itemId`, `toolCallId`, `callId` and `tool_use_id` appear nowhere in `internal/` - the only `item[...]` writes in the tree are Telegram rich-list block fields inside `richListState.block` (`internal/bot/bot.go:3967-3990`), and the adapter reconstructs a run's blocks by content index (`blobs map[int]streamBlob` in `internal/agent/pi/stream.go`) rather than by an id the protocol supplies. What the tree coalesces is the bridge's draft and batch machinery, which 4.4 moves; 5.3 therefore moves the buses and adds the counter, and invents no coalescing to fill the old wording. The
item id exactly as today. The bus is owned by the centre; the transports are its two ends.

*Why.* These are already the two seams that carry every observable stream today, and keeping them
bounded keeps the daemon's memory flat. **Alternative:** drop the buses and let the presentation layer
pull. Rejected: delivery cadence and backpressure are observable behavior (draft edits every ~5s,
buffer flush at 30s) and pulling would move cadence decisions into the wrong owner.

### D5. Identities, and what stays opaque

`contract` carries: `ConversationID` (decimal string, identical to today's `chatID` values),
`RunRef` (the centre's run identity; the Telegram draft id stays in `internal/ui` as `DraftRef`),
`TraceID`, `Provenance`, `Block`/`BlockKind`, `ToolAction`, `Event`, `EventKind`, `MediaRef`, and two
opaque tokens: `DeliveryRef` (the interface layer's delivery identity) and `StopCause`. The interface
layer stamps provenance (`[telegram]` for non-commands, none for slash commands, per the existing
requirement); the centre relays it; the agent adapter may render it as text.

*Why opaque tokens.* Today `RunInfo.Delivery` (`messageID`/`chatID`/`partialSent`/`textSig`/…),
`pi.Session` and `pi.RpcResponse` all cross the centre. Naming a transport message id or an agent
process handle in the shared vocabulary is the leak this spec forbids; an opaque token keeps the
guarantee ("a run cut short must not be re-sent", "a partial answer is not re-delivered") without
letting either side read the other's vocabulary. **Alternative:** a fully typed `Delivery` struct in
`contract`. Rejected: it is Telegram's vocabulary, and it forced `fakeHarness` and the ledger tests to
know it.

### D6. Persistence: one document per owner, opaque sections carried by the centre

`pibot-state.json` keeps its current keys and values; the ten statusline fields and the detail level
move from manager-typed fields into a `ui`-owned settings blob the centre stores opaquely per
conversation. `pibot-runs.json` keeps its current keys; the delivery record becomes an opaque section
the centre carries, and the resume budget fields move to the centre's own fields. The poll-offset file
moves to the interface layer, defaulting to the same path derived from the data dir. `pibot.env` and
`pibot.install.dir` move to `internal/app`.

*Why.* A daemon mid-upgrade reads a file written by the previous daemon; every key and value format
that exists today must still be readable. Therefore no value or key format changes, no migration step
is written, and a byte-level test pins today's JSON before anything moves. **Alternative:** a fresh
schema (`schema_version: 1`) with a migration - rejected: it adds a migration path and a state-loss
risk for no behavioral gain.

### D7. Wording ownership: the centre stores keys

The centre keeps no user-facing sentence. A correction is owed, because this decision was first written
against names that do not exist in this tree or in its history: there is no `Capabilities` struct, no
`Capability*` constant, no `capabilityMissingEnglish` and no `runCutShortEnglish` at HEAD or in
`git log -S`. What is real, and what this decision therefore actually moves: the bridge's given-up
sentence (`giveUpRun`, `internal/bot/reconcile.go:122`, "⚠️ I stopped trying to continue your run in this
chat (%s)…"), the sentences the bridge composes around errors (`"Failed to reattach: "+err.Error()`,
`bot.go:3050`, and its neighbours), and the `"default"` argument spelling the bridge compares against at
`bot.go:1616`. Capability absence is expressed today only by a type assertion (`pi.ServiceRestarter`) and
by an error value, so `agent.Capability` is a **new** name for a real need rather than a consolidation of
an existing duplicate, and 5.5 has to prove it earns its place. The adapter side already does the right
thing: the sentence the agent is told lives in the adapter (`restartNotice`, `internal/pi/resume.go:29`),
and that is the pattern the rest follows. pi-worded things (model and reasoning-level identifiers, pi tool
names, pi's own command list) come from `internal/agent/pi` as
`agent.ModelRef`/`agent.ThinkingLevel`/`agent.CommandSpec`.

*Why.* Every spec requirement about wording is satisfied by the layer that renders it, and a wording
change stops requiring a change in the centre or the agent adapter. **Alternative:** keep manager-owned
sentences. Rejected: it is a concept-ownership violation the new spec would flag.

### D8. Deployment knowledge moves to the composition root; drain ownership moves to the centre

`internal/app` owns: systemd-run unit construction (`pibot-restart-<nonce>`), the `install.sh`
directory record, `pibot.env` read/write, the drain window (90s grace of 30s + 60s) as a deployment
choice passed to the centre, and SIGTERM/SIGINT handling. The centre owns the drain *state machine*:
what it waits for, when it asks the agent to end a turn, when the restart request may be issued, and
what counts as an unsettled run (end reported but record not closed).

*Why.* The spec requirement "Restart the daemon service on command" today embeds a systemd mechanism
in the bridge and makes the bridge the arbiter of its own waiting. Keeping the mechanism in `app` and
the decision in the centre is what lets an interface adapter be replaced without dragging deployment
with it, and it matches the archived change's own rule ("no layer other than main may name a concrete
implementation"). **Risk accepted:** this is the one place where behavior could silently change, so the
drain and restart sequencing tests are moved to the centre *before* the code moves (tasks §5).

### D9. The model feature plugs into `agent.ModelCatalog`

`internal/agent` declares `ModelRef`, `ThinkingLevel`, `ModelCatalog` (`AvailableModels`,
`CurrentModel`, `SetModel`, `SetThinkingLevel`, `DefaultModel`) and `Usage`/`TokenStats`
(`ContextUsed`, `ContextWindow`, `InputTokens`, `OutputTokens`, `CostUsual`). `internal/agent/pi`
implements them from data the rpc client already reads: `get_available_models`, `set_model`,
`set_thinking_level`, `get_available_thinking_levels` (`internal/pi/client.go:322-338`), `get_state`
(`client.go:275`, whose `model` and `thinkingLevel` fields the installed pi docs define), and
`get_session_stats`, which is where today's figures actually come from — `data["tokens"]{input, output,
total}` (`manager.go:1789-1812`) and `data["contextUsage"]{tokens, contextWindow, percent}`
(`manager.go:1846-1849`), read today by `SessionTokenStats` and `SessionContextUsage`. Two claims the
first draft of this decision made are invented and are not implemented: the installed pi docs define
**no** `model_changed` or `model_update` event, and `Session` has no `ContextWindow` field today. The
centre exposes them through `Host` to the interface layer; `internal/ui/telegram` composes the picker.

*Why now, in this change:* the abstraction has to exist before a feature is added to it, otherwise the
feature becomes the reason the boundary fails. Declaring it here costs types only — no pi call is
added, and `internal/agent/pi` wires only calls that already exist in `internal/pi/client.go`.
**Alternative:** defer the port to the model change. Rejected: the model change would then have to
both create the abstraction and use it, which is where a 43rd method would have landed.

### D10. Enforcement is code, not prose

Three checks in the repo: (1) a dependency check (`go list -deps`) asserting the arrow rules, run as a
test in `internal/app/boundary_test.go`; (2) a concept-leak test asserting `contract` and the two
abstraction modules name no transport or agent-protocol identifier and carry no implementation type;
(3) the existing characterization tests, moved with their subject. Where a responsibility changes
owner (D8), a test is written against the new owner first (red), then the code moves (green), per the
project's bugfix rule.

*Why.* The archived refactor's failure mode was a claim with no check. **Alternative:** a linter or CI
rule only. Rejected as insufficient on its own: a Go test travels with the code and cannot be skipped
by forgetting a config.

### D11. Wording ownership is an adapter chain, not a single table

The open half of D7 is settled by the chain the Master stated: an adapter translates concepts one step
at a time. The adapter of a *concrete* agent (pi today) turns that agent's own concepts into the
general agent concepts `contract` and `internal/agent` name; the centre orchestrates the general
concepts and knows no implementation; an interface adapter turns the centre's concepts into its own
interface concepts; the adapter of a *concrete* interface (Telegram today) turns those into what a
Telegram reader actually reads - sentences, buttons, byte limits.

So a mid-run status report crosses a boundary as a concept - what happened, which attempt, and the
implementation's own reason or error value - never as a finished sentence. Pi's event names stay
inside the pi adapter, which is the translation that adapter exists to do. The sentences belong to the
Telegram table.

*Why.* A sentence is a rendering. Two concrete interfaces word the same concept differently, so the
only shape that does not force one interface's wording onto the other is: translate once at the agent
boundary, word again at each interface boundary. **Alternative considered:** option (b) of the open
question - a vocabulary package of sentences that both sides import. Rejected: a sentence in such a
package is readable by two concrete interfaces at once, which is what the chain forbids, and it
contradicts where this change says the wording table lives. A third shape, the agent adapter
importing `internal/ui/telegram`, is refused by the dependency rules and `internal/app/boundary_test.go`
is where it would show.

*Consequence written down rather than discovered later:* `contract` gains a report concept (a kind,
an attempt number, and the agent's own detail value). That is a change to the shared vocabulary and it
is specified in `specs/layer-boundaries/spec.md` under "An adapter translates what its implementation
names", not left to implementation. Rows 4.8-4.10 of tasks carry it.
## Risks / Trade-offs

- **[40+ files move at once; a silent behavior change hides in the move]** → Legs are ordered by
  dependency (contract → pi → ui → manager → app) and each leg ends with the full test suite green plus
  `./install.sh` and a live `is-active` check. No leg mixes a move with a behavior change except leg 5,
  which is preceded by new tests against the new owner.
- **[The JSON layout changes and a running daemon loses state]** → Byte-level golden test on
  `pibot-state.json` and `pibot-runs.json` written *before* any storage code moves; opaque sections are
  added as new keys, never replacing existing ones; the resume budget fields are the only fields that
  change owner, and they keep their key names.
- **[Replacing `fakeHarness` loses coverage that only the fake provided]** → Enumerate what
  `fakeHarness` is used to prove today (its 44 stubs, its scripted events, its call counters) before
  deleting it, and re-establish each use as a per-port fake in the package that now owns the test.
- **[The agent adapter pushes events into the centre; a deadlock appears where today a callback closed
  over bridge state]** → The reporter door is a bounded queue with the current overflow semantics; the
  drain test set (nine drain tests) and the tool-emitter tests run in the same leg the bus moves.
- **[Manager's 105 functions are not all classified correctly]** → The classification table in tasks §1
  is produced by reading every function (not sampling), and each leg re-derives ownership from the
  concept a function needs, verified by the concept-leak test rather than by review.
- **[Two vocabularies grow near-duplicates (`BlockKind` vs `DraftKind`, `EventKind` vs
  `DraftUpdate`)]** → Accepted trade-off: a deliberate mapping function per boundary, with a test
  asserting every shared kind maps to a presentation kind and back, rather than sharing one enum and
  letting both layers depend on it.
- **[A big refactor lands on a live daemon]** → Each leg ships a working daemon (reinstall + live check),
  so any leg can be stopped and the daemon left running the last good binary; rollback is `git revert`
  of the leg plus `./install.sh`.

## Migration Plan

1. **L1 `contract`** — extract vocabulary, identities, blocks, events, opaque types. No behavior change.
2. **L2 `agent` + `agent/pi`** — declare agent concepts and ports; move pi protocol code, session-store
   reading, client, and the event decoding that runs today as `Session.handleEvent`. `Harness` deleted;
   per-port fakes replace `fakeHarness`.
3. **L3 `ui` + `ui/telegram`** — declare presentation concepts and `Host`; move menus, drafts, batches,
   buffer, rendering, callback keys, delivery, poll loop, statusline composition, wording; move the poll
   offset store and interface settings blob.
4. **L4 `manager`** — the centre as its own package implementing `Host` + `Reporter`; run facts, queue,
   idle policy, detail policy, registry, settings storage, both buses, draft-id issuance.
5. **L5 ownership moves** — resume budget, drain state machine, restart serialization move to the centre;
   the systemd runner, rebuild directory, env record and signal handling move to `internal/app`;
   wording moves to `internal/ui/telegram`; the delivery record becomes opaque. Regression tests written
   against the new owner first.
6. **L6 `app` + enforcement** — `internal/app` composition root, `main.go` reduced to wiring, dependency
   test and concept-leak test added, dead shared helpers removed (the duplication pass the project rules
   require), docs/specs cross-references refreshed.

Each leg ends with: full test suite green, `./install.sh`, `systemctl --user is-active pibot.service`
active. Rollback is per-leg `git revert` plus reinstall; state files are never rewritten by a leg, so a
revert restores a daemon that can still read them.

## Open Questions

- Whether the presentation abstraction lives at `internal/ui` or `internal/presentation` (naming only;
  no dependency or concept changes).
- Whether `internal/agent/pi`'s session-store reader stays a package-level service or becomes an injected
  component inside the adapter — internal to one adapter either way.
- Whether the per-chat "detail level" blob is keyed by the interface layer or the centre after the
  wording move; both keep the same JSON key, so the choice can wait until L3/L4 land.

## Decision 15: every Telegram-imposed budget is declared in `internal/telegram`

The Master's rule: budgets live in the Telegram module. Applied literally to the budgets Telegram itself imposes, which is what the measurement supports.

- What moves to `internal/telegram`: the message length budget today declared at `internal/format/telegram.go:8` (`MaxMessageLength = 4096`), the callback-key byte budget today declared at `internal/ui/telegram/wire.go:11` (`MaxCallbackBytes = 64`), the menu command count today declared at `internal/bot/bot.go:159` (`maxTelegramMenuCommands = 100`), the command description length at `internal/bot/bot.go:338` (256), and the per-entity budget that is not declared anywhere yet: `core.telegram.org/bots/api` states 1024 characters after entities parsing per message entity.
- What makes this possible without breaking the layer rule: `internal/telegram` already imports `internal/format`, so the constant can live in the transport and the transport keeps its own validation. `internal/format` cannot import the transport, so its copy of the number is deleted rather than aliased, and the bridge reads the transport's name.
- The presentation layer still receives the numbers as parameters, not as imports. `architecture_test.go` forbids `internal/ui/telegram` from importing `internal/telegram`, and the existing call sites already pass limits as arguments (`internal/ui/telegram/keyboard.go:24` takes a `LayoutLimits` value, `internal/ui/telegram/assemble.go:35` takes an `AssembleLimits` value, and `internal/bot/bot.go:2592` builds both). So the bridge reads the budget from the transport and hands it down; the presentation never names a Telegram limit.
- Two numbers are ours and not Telegram's, and the rule does not hide that: the 100 rows and 100 buttons per row are our own layout ceiling, and the 60-character tool summary at `internal/agent/pi/stream.go:13` is our own choice of how much of a call fits one line. Telegram does not impose either. They stay with the layer that chose them, and the code says so at each declaration.
- Verification this decision requires: one place per number (a source-grep guard for the Telegram-imposed ones), the limit probe run against a live daemon to prove the chosen paragraph budget end-to-end, and a test that an entity longer than 1024 characters cannot be produced by the renderer - the last one needs a measurement first, because the bridge today only trims total rendered length and has never checked per-entity length.

### Path map, measured 2026-07-02, so an older note is not read as the current tree

This change was proposed against a tree that has since moved under it. The names below appear in
this change's own proposal, design, research and tasks notes, and in archived changes, and a reader
who follows them today lands on a path that is not there. The archives are left as written - a record
of what was measured at the time - but this change states the map once, here.

| name a doc uses | what the tree holds today |
|---|---|
| internal/telegram/ui (14 mentions in this change alone) | internal/ui/telegram - keyboard.go, layout.go, list.go, navigation.go, pagination.go, wire.go, wording.go |
| internal/telegram/ui/navigation, /keyboard, /layout, /pagination | the same single package: internal/ui/telegram/navigation.go and friends |
| internal/pi/client | no such file. The Telegram transport is internal/telegram (client.go, retry.go, offset.go, callback.go, limits.go, types.go) |
| internal/pi/detail | no such file. internal/pi holds manager.go, restart.go, resume.go, trace.go, vocabulary.go, protocol_bindings.go and tests |
| internal/format/entities | no such directory. internal/format is one package (telegram.go, table_helpers_test.go and friends) |
| internal/app, internal/transport, internal/presentation, internal/telemetry | proposed names this change has not created. internal/ today is: agent, bot, config, contract, format, manager, pi, telegram, ui |
| internal/bot, internal/pi, internal/format as final homes | dissolved by task 9.3, not deleted yet |

Archived changes under openspec/changes/archive keep their own stale paths untouched on purpose: they
record what was true when they were archived, and rewriting a measurement would make it a fiction.


## Decision: adapters form a chain, and a concept is worded only at the interface that shows it

Taken by the Master on 2026-11-02 when asked where the agent's six status sentences (a context being
compressed, a repeated attempt) belonged. His answer was not a placement of six strings but a shape: there
can be several adapters, the adapter of a concrete agent re-lays that agent's concepts onto concepts shared
by all agents, and that adapter in turn re-lays the concepts of a generalized agent onto its own.

For this change it means the sentence is the last thing a report becomes, never something that travels.
The agent adapter names which of its own private events happened and hands over a kind plus the values the
agent gave - an attempt number, a compaction reason, the error text it produced - and its event name stops
there. The centre carries the kind and values. An interface words the kind in its own table, so the same
report reaching two interfaces is worded twice rather than carrying one interface's wording into the other.

This is what makes rows 4.9 and 4.10 one piece of work rather than two renamings, and it is why the tests
sit on both ends of the chain: the scan that forbids a reader-facing sentence inside the agent adapter, and
the scan that forbids the agent's event names inside the package that does the wording. A chain that only
exists in prose would let a sentence back in from either side without a test noticing.

## Decision: what a plugin can ask a chat for, and where that stops

The Master asked what this solution lacks so that extensions like pi-goal-x work through the bridge. Two of the
gaps turned out to be plumbing and one turned out to be a wall, and the three are written down separately because
they are answered differently.

What already works is the part that needed a protocol: a slash command reaches pi unchanged (the facing-message
rule hands over a message starting with `/` verbatim specifically so pi recognises it), pi states that extension
commands execute immediately even while a run is streaming, and the four blocking dialog methods - select,
confirm, input, editor - are already decoded by the agent adapter into the same dialog the bridge renders for an
agent tool question. A plugin that asks is therefore already legible to a Telegram reader.

What is missing cheaply: the fire-and-forget half of the same subprotocol. The decoder answers four method names
and answers every other name by refusing to carry it, so a notification, a status line, a widget or a title from an
extension is dropped. The extension measured here uses that half constantly - it says "the draft was discarded",
"a draft is already active; resuming it", "No open goals" through notifications, and a reader of Telegram hears
none of it. Rows 4.11 and 4.12 carry those into the report concept the same chain already moves, and the wording
table words them: a plugin message is agent-side content, so the adapter may only name it, never phrase it.

What is missing as a fact of the transport, corrected against installed pi 1.5.0 on 2026-11-03: the transport does
answer `get_commands`, which lists extension commands, prompt templates and skills with each one's `source`
(`prompt` / `extension` / `skill`) and `sourceInfo` (`path`, `source`, `scope`, `origin`), and the agent adapter
already reads it into `agent.CommandSpec`. So the bridge can learn that `/goal` exists - but only from a live
session, which is why the composition measured on the running daemon carried `total=11 bot=11 agent=0`: agent
commands are merged only while a session is bound, so a menu applied at startup or straight after `/stop` advertises
the interface's own set alone. What stays genuinely missing is the declared half. pi's manifest declares files, not
commands: each installed package carries a `package.json` block `pi.extensions` (`pi-goal-x` →
`extensions/goal.ts`, `pi-background-tasks` → two compiled extension files), and `pi list` prints the loaded sources
held in `~/.pi/agent/settings.json` under `packages`, while command spellings are registered at runtime by
`pi.registerCommand()` and in pi-goal-x's case retitled by its own controls. A declared command list therefore means:
the composition root states which extensions it loads, the live agent states which commands those extensions
registered and out of which file, and neither the bridge nor the centre invents a name. Telegram's own budgets decide
what survives the advert - at most 100 commands per `setMyCommands` call, a name of 1-32 characters of `a-z0-9_`
(the bridge already maps `goal-list` to the safe spelling `goal_list` and maps a press back to the harness-accurate
name), and a description of 1-256 characters.

Where the wall is, named instead of wished away: RPC degrades the terminal-owned surface. `custom()` returns
undefined, `onTerminalInput()` is a no-op unsubscribe, working-message and indicator controls, footer, header and
autocomplete providers are unavailable, `getEditorText()` returns empty and theme switching refuses. The extension
measured here builds its richest interaction on exactly that surface - a modal owning keyboard input, keybinding
hints, a widget - so the keyboard-driven goal dialog has no Telegram form. What a bridge can honestly offer is a
button and a line of text. Writing the wall down matters: a bridge that pretended otherwise would ship a plugin
integration that works only as long as nobody looks at it.

## Decision: a one-way word from the agent side is carried as its own report, never as a run

Measured on 2026-11-03 while closing row 4.11. An extension that says something - `ctx.ui.notify`, `ctx.ui.setStatus` - waits for nothing and, when its words ride a slash command, says them while no run is in flight. There were two ways to deliver that, and only one of them is honest.

The way that looks cheap is to reuse the run draft: open a draft, put the block on it, close it. That is what was tried first, and the test that checked the chat side caught what it fabricated. Opening a draft makes the interface compose a live message that begins with a thinking placeholder about a chat where nothing was thinking; closing it with a `RunEnd` that carries no text and no cause makes this interface say out loud that the run was interrupted before its answer finished - a sentence about a run that never existed. A delivery path may not invent a run, a draft, or a reason a reader has to explain.

The way that landed: the centre carries a one-way word as `contract.AgentReport` - a kind plus values, attributed to a conversation, with no run on it - and the interface decides what its reader is shown and words it from its own table. Three consequences are decisions rather than details. A notice is shown as an open paragraph, not folded into a collapsed report group: a group is how a report sits among a run's other blocks, and a word the chat has to read cannot hide behind a fold. It is delivered without a notification: it is news about what the agent did, not an answer the chat is waiting behind, and a status line an extension restates every turn would otherwise buzz its reader. And a concept the wording table has no sentence for is named in the daemon's own log rather than turned into an empty or invented line - the same rule that keeps an unmapped report visible as a missing report.

The decision also names what a chat is never shown at all. Of the fire-and-forget methods pi RPC answers, `setWidget`, `setTitle` and `set_editor_text` belong to the terminal-owned surface the transport cannot carry (pi own RPC documentation lists custom rendering, footer, header and terminal input as unavailable, and `getEditorText()` returns empty); refusing them is that limit recorded, and the daemon says which one it refused instead of staying silent about a decision it made. What is shown: a notification and a status line, once each - a restated status is not carried twice, and clearing one is not news.

The interim half stays named: *when* a reader sees such a report is currently decided in the agent adapter at `ShowOnlyReader`, which the layered rule does not allow. Row 4.11 carries the concept and its wording; rows 4.4 and 5.x move that cadence decision onto the interface that owns its reader.

## Decision: the last active session is asked for its commands when the daemon starts

Measured 2026-11-03, on the running daemon and on the state it writes. The persisted chat state already
carries what a restart needs - `~/.pi/agent/pibot-state.json` names, for the chat, the project directory it is
bound to and the session file it was working in - while the bridge's memory of the chat it last served is an
in-memory field (`lastChat`) that dies with the process, so the menu re-registration `Bot.Run` already
performs at startup reaches no chat at all after a restart. What the restart instead recorded was
`menu registered chat=123456789 total=11 bot=11 agent=0`: a complete declared half and no agent half,
because a menu assembled while no agent client exists has nothing to ask.

The decision is to ask. When the daemon starts it resolves the chats it persisted, and for a chat with a
stored session it spawns that project's agent client once and asks it the question row 4.12 already
answers at runtime - `get_commands`, which pi answers locally without reaching a model - then caches the
answer under that agent kind and re-applies the menu, so the reader gets the whole command list before
they type anything. Three rules keep this from becoming the bug the centre already documents:

- a warm that fails caches nothing. The centre refuses today to record "there was no session" as "this
  agent kind has no commands", and the comment there names a real freeze: caching an empty answer left
  the menu without the agent's commands for the rest of the process's life. A warm follows the same rule -
  failure leaves the cache empty so a later question can still be answered.
- the answer is per project, and it is never reused across projects. pi reports each command's scope and
  origin (`sourceInfo.scope` of `user` / `project`), which is why a warmed answer belongs to the chat that
  owns that project directory and to no other.
- the declared half is never gated on the warm. A daemon whose agent is unreachable still registers the
  interface's own commands, exactly as it does now.

This is the reader-visible half of row 4.12: a declared command list only matters when the reader is handed
it whole, and a menu that lost the agent's commands to a restart is indistinguishable, to that reader, from
a bot whose agent has no commands at all.

## Decision taken by the Master on 2026-11-03: the agent's private working text stays, but folded

Measured the same day. The stored detail levels on this daemon read `{"thinking":"full",
"toolAction":"full"}`, while `manager.DefaultDetailLevels()` is off for both streams - the levels that
put planning prose into the reader's chat were therefore chosen at some point, not defaulted, and
the reader complained about exactly that prose twice (2026-11-03, and earlier the same day). Asked
how the thinking stream should be carried, the Master chose: keep it, but fold it - the agent side's
private working text reaches the chat as a collapsed stream of its own, never as the prose of an
answer (row 12.1). Turning the stream off was declined outright: the reader wants to see what the
agent side is doing, just not dressed as the answer it gave. This settles the wording half of row
12.1 ahead of the work: what has to change is the shape a thinking block takes on the way to a
reader, not whether the reader may see it at all.

Measured again the same day, on this daemon's own live draft, and the question was put to the Master a second time with the numbers in front of him: one run's draft carried three separate `🧠 Thinking` expanders (17, 4 and 5 nested paragraphs) interleaved with `🔧` tool expanders, and the ~30-second buffer re-sent that whole list as its own message mid-run. Asked whether the working text should be coalesced into one collapsed stream per run, left as separate expanders, or moved out of the message into a status line, he answered: leave the blocks as they are - but in the streaming, the thoughts and the tool actions are **open**.

So the ruling lands on the open/closed default and on what a block may never become, not on how many blocks a run has. Reasoning and tool blocks are minted open in the live run stream (`thinkingStreamBlock`, `toolStreamBlock`), a report block stays collapsed because `agent-stream-reports` says a notice about the run is collapsed, and no reasoning or tool text may be carried into the prose of an answer or marked with the prose marker. The held-answer rule is untouched: an interim `💬` answer release is the agent speaking as an answer by protocol, and the row about private working text does not reach it.

## Decision 16: the manager controls, the adapter launches one specific harness (the Master, 2026-11-11)

The last fork row 14.5 ran into was not about names. Something has to own the live agent process, and today the
same package that holds the control decisions also raises the process and speaks its wire words:
`internal/pi/manager.go` spawns the client (`startLocked` :1073, `startClientFresh` :1051), holds it as
`Session.Client`, composes the prompt text the harness reads (`AgentFacingMessage` :1272, `PromptCommand`
:1288) and glues its notices onto it (`CarryRestartNotice` :1277) - 46 uses of the concrete agent package in
production, measured 2026-11-11.

The choice was put to the Master with three shapes on the table (the harness into the adapter; the small groups
first; the live session set into `internal/manager`). He answered with the rule rather than the shape:
«Менеджер отвечает за управление, а адаптер за запуск одного конкретного харнеса». The manager answers control;
the adapter answers launching one specific harness.

**What that settles.** `internal/agent/pi` raises a harness in a project directory, holds its process, ends it,
and says the words that harness reads. `internal/pi` - and after 9.3 `internal/manager` - holds the control:
which conversation works in which project, which run is open, what is parked in a queue, what a reader is owed,
what a restart left cut. The boundary is not a rename of one package into two: the control side stops naming a
harness at all, and the harness side grows no opinion about which conversation it serves.

**The seam, measured rather than designed from hope.** Production `internal/pi` reaches a live harness at the
raise (`startClient`, a field whose default is the adapter's own spawn) and through 15 methods over 25 call
sites in 5 files: `Stop` 6, `SendAwaiting` 4, `AgentCommandSpecs` 2, `GetState` 2 (the readiness probe inside
`startClientFresh`), and one site each for `Subscribe`, `SetOnExit`, `SetDialogHost`, `Cut`, `Compact`,
`SwitchSession`, `SetSessionName`, `SessionInfo`, `SessionStats`, `ModelState`, `OutstandingDialogs`. Those 25
sites are the inventory: each becomes an ask in the generalized agent's words, answered by the concrete agent
side, before `internal/pi` can stop importing it.

**What it does not license.** It does not move the run state machine into `internal/agent/pi` (a harness with
an opinion about runs would be the same entanglement, mirrored), and it does not let the control side keep a
concrete client value beside a port that answers the same asks - which is the two-answers-to-one-question shape
the project refuses. The event stream is the part of this seam with no core vocabulary yet: 14 of the 46 uses
are pi's own event and message shapes read into presentation blocks (groups 3 and 4), and a concept for what the
agent says while it works joins the core only after the four named implementations are compared (row 14.5,
slice 2 records the method).

## Decision 17: only pi is integrated now, so the concepts this change needs are designed from pi's own surface (the Master, 2026-11-11)

Row 14.5's step 2c holds two groups - the agent's event stream read into presentation blocks (9 uses) and an
agent reply read (5 uses) - behind "a concept decision of its own, with its own comparison", because the
practice since row 14.5 slice 2 was that a concept joins the core vocabulary only after four named agent
implementations are compared (pi, opencode, dsh, qwen-code). Asked nothing, and interrupting that research as
it started, the Master said: «Тебе сейчас не нужно интегрировать ничего кроме pi».

**What that changes.** The comparison is not a gate for the concepts this row needs, and the research done
before the word arrived is not carried as a blocker: what the four surfaces were measured for was whether a
"what the agent says while it works" shape transfers at all, and pi's own documented stream answers the design
question better than a survey would (`docs/json.md`: `agent_start` / `agent_end` / `agent_settled`,
`turn_start` / `turn_end`, `message_start` / `message_update` / `message_end`, `tool_execution_start` /
`_update` / `_end`, `queue_update`, `compaction_start` / `_end`, the retry family, `session_info_changed`,
`thinking_level_changed`; `docs/rpc-commands.md`: `prompt`, `steer`, `follow_up`, `abort`, `clear_queue` - which
is pi stating that the *reason a text is sent* is a different command each time, not a field of one).

**What it does not change.** The core still names no engine word. `internal/agent/agent_test.go` keeps
`agentProtocolVocabulary` (the pi spellings above, plus `prompt`, `steer`, `follow_up`, `stopReason`,
`toolName`, `thinkingLevel`, `assistantMessageEvent`) and `transportWords` (`message`, `chat`, `draft`,
`update`, `poll`, `callback`, `keyboard`, `inline`, `markup`) as names a shared-vocabulary package may not
carry, and the only exemption is a port member the plan named. So the concepts are designed *from* pi's facts
and *named* in this project's own words, which is what makes an adapter an adapter: pi's `message_update` and
whatever a second harness would say both become the same core thing, and only the side that knows pi reads a
pi spelling. Rows 14.4, 14.6 and the 2026-11-04 re-scope at the head of section 14 stand unchanged.

## Decision 18: the whole bridge is the interface adapter's, and the composition root keeps only the wiring (the Master, 2026-11-11)

Row 9.3 deletes `internal/pi`, `internal/bot` and `internal/format` — measured 2026-11-11: 10 570 production
lines and 24 849 test lines, 159 files, 1 002 functions and methods — and no row of this change had said where
that code goes. D1 draws the target package set (`contract`, `agent` + `agent/pi`, `ui` + `ui/telegram`,
`manager`, `app`) and never says which of them inherits the bridge's 6 125 production lines. That is a choice the
tree cannot measure, so it was put to the Master with three shapes on the table: the whole bridge into
`internal/ui/telegram`; the update loop and reconcile into `internal/app` with only the rendering in the adapter;
or closing every row but the deletion and leaving the deletion to its own run. He took the first.

**What that settles.** `internal/ui/telegram` becomes the one concrete interface side, holding what the bridge
holds today: the update loop and its dispatch, the screens and the keyboards, the draft and batch cadence,
delivery, the drain's chat half, reconcile, the restart and reboot sentences as they reach a reader, the delivery
handles. `internal/app` keeps the wiring and nothing else — `telegram.New`, the construction of the orchestration
and of the interface side, the `manager.Centre` the daemon has never built, the signal handling, the drain window,
the restart door — and gains no behaviour of its own, which is what keeps 14.1's clause ("the wiring names the
adapters") a fact about the tree rather than a name for a second god-package. `internal/pi` goes into
`internal/manager`: one centre, as D1 draws it.

**What the guard has to say at 9.3, decided now rather than discovered on the day.** `internal/ui/telegram` gains
an import row for `internal/telegram`, the transport client: `TestTheCoreSpeaksOnlyGeneralizedEntities` already
classifies `internal/telegram`, `internal/ui/telegram` and `internal/bot` as one group whose members may reach each
other, so the edge is the same side of the boundary on both ends. The ceiling `{internal/ui, internal/contract}` in
`finalArrows` is rewritten to name the packages the merged adapter really reaches, with each reason written beside
it — that is 8.1's rule ("an edge carries its reason"), applied to a final row rather than only to a transitional
one. Two edges do *not* survive the merge and are closed by the work before it rather than exempted by it:
`internal/config` (measured 2026-11-11: three names in the bridge — `config.Config` three sites, `config.Save`,
`config.ErrNoConfigFile`) is handed in by the wiring, and `internal/format` (two truncation functions, reached from
three production files) disappears with its own package, its functions going to the side that reads them.

**What it does not license.** Not the interface side naming a concrete agent side: 14.3 and 14.5 are what make
that impossible in the tree, and after the merge the guard would only be recording the impossibility. Not
`internal/ui/telegram` growing behaviour that is not translating: the merge gives it roughly 10.8k production
lines against 4 666 today, which is a reason to hold that line, not a reason to relax it.

## Decision 19: the centre's way off the concrete adapter, measured site by site (2026-11-11)

Decision 16 named the split; row 14.5 is the split; D17 is the vocabulary it speaks. What was missing was
the map: a centre with 46 reads of one implementation cannot be moved in one motion, and a plan that says
"migrate the centre" without naming each read is a plan that gets re-derived from scratch by whoever
resumes it. This decision is that map, measured on 2026-11-11 with the comments stripped (a comment naming
`agentpi.` inflates a raw grep).

Already in place, measured green at commit b7fd29c: `internal/agent/pi/live.go` raises one pi per
conversation and answers the asks of a live one — `Raise`, `Release`, `Revive`, `PromptRun`, `CutTurn`,
`Abort`, `Compact`, `ParkedQuestions`, `Commands`, `RefreshCommands`, `CurrentSession`, `SetSession`,
`NameSession`, `Stats`, `AnsweringModel` — and `internal/agent/pi/report.go` reads pi's events into the
core's notices, in the order pi spoke them. Nine tests hold that launcher with two conversations and no
pi process anywhere, which is D4's requirement and the reason the raising is reached through a pipe the
test writes into rather than through a process the test waits on.

The debt, `agentpi.` in production `internal/pi`: 31 in `manager.go`, 12 in `protocol_bindings.go`, 2 in
`steer.go`, 1 in `emergency_stop.go`. Six groups, and what each becomes:

1. **Events read into presentation blocks** (17 of `manager.go`'s reads: `RunStream` ×2,
   `NewRunStream` ×2, `ShowOnlyReader`, `NewShowOnlyReader`, `ReportBlock`, `ToolActionFromEvent`,
   `ToolResultFromEvent`, `FormatToolAction` ×2, `ExtractThinking`, `ExtractAssistantText` ×2,
   `LastAssistantText` ×2, `EndingKind` ×2, `AnswerWords`) → the session's switch on `ev["type"]` becomes a
   switch on `agent.NoticeKind`. The four facts the session used to ask a `RunStream` about — did the
   answer arrive piece by piece, what did it stream, did reasoning stream, how many actions did the run
   perform — become the session's own counters, because each is now a thing the session *saw arrive*
   rather than a structure it rebuilds. What does not move: the detail levels (a rule about readers), the
   compaction clock (a rule about replacing), the held ending and its bounded grace (a rule about what a
   reader is promised).
2. **The prompt path, with the closing and reboot notices** (`PromptCommand`, `AgentFacingMessage`,
   `ClosingAskCommand`, `ClosingAskWithToolName`, `ClosingAskAfterRestart`, `RebootNotice`,
   `RestartNotice`, `CarryRestartNotice`, and `steer.go`'s `SteerCommand` + `AgentFacingMessage`) →
   `agent.RunDriver.PromptRun`, with the reason a text goes in carried as `agent.Prompt.Purpose`. Whether a
   cut-run notice could travel in front of the words is answered by `RunResult.CutRunNoticeCarried`, and
   the centre puts an undelivered notice back on what that conversation is owed — which is the rule
   unchanged, now stated instead of inferred.
3. **The harness's own endings** (`ErrStopped`, `ErrProcessGone`, `ErrAwaitingCeiling`,
   `ErrCutUnacknowledged`) → the core's identities `agent.ErrHarnessStopped`, `ErrHarnessGone`,
   `ErrGaveUpWaiting`, `ErrCutUnacknowledged`, plus the refusal names on `RunResult` and `CutVerdict`,
   which is what lets the centre decide about replacing without matching an implementation's error text.
4. **The figures and the model** (`SessionStats`, `ModelState`) → `agent.LiveFigures.Stats` and
   `agent.AnsweringModel`. Both declared apart from the wide port they sit inside, because a centre holding
   one of them should not be handed the other: figures belong to a process that is standing, and "is a run
   in flight" is the centre's own fact.
5. **The twelve aliases of `protocol_bindings.go`** (`Client`, `RpcResponse`, `ImageContent`,
   `AwaitingBound`, `Minutes`, `Milliseconds`, `ToolAction`, `Start`, `NewSilentClient`, and three error
   identities) — this file is how the centre hands one implementation's types to the bridge, so it cannot
   go by editing `internal/pi` alone: it goes with the slices of row 14.3, in the order that row measured.
   Image content first (`agent.Image`, which exists and is what the bridge should build from what Telegram
   delivered), then the errors the bridge matches on, then the duration spellings.
6. **`LogResolvedCLI`** (1) → the wiring, not the centre. Which pi this machine resolved is a fact about
   this machine; a centre that logs it has read the command line it was never given.

Two consequences the map forces, rather than allows:

- **The centre's tests mock the ports, not the adapter.** They drive the centre today through
  `s.handleEvent(map[string]any)` and `s.Client = newSilentClient()` — a client with no pi behind it, which
  is the adapter's own test shape. Re-pointed, they hand the centre a fake of `agent.RunDriver`,
  `agent.HarnessLauncher`, `agent.LiveSession` and the notice door, and they hold two of them at once the
  way the adapter's tests do. The mock harness in `internal/agent/pi/live_test.go` stays where it is: it
  mocks *being* pi, and only a test of the adapter has any business wanting that.
- **`AgentEvent` stops carrying a map.** It is the centre's own bus, and once its payload is
  `agent.Notice`, the third assertion of `TestTheCentreRaisesNoHarnessOfItsOwn` has something to bite on
  rather than a field it cannot see.

The guard closes the row in this order: while any production file of `internal/pi` imports the concrete
agent side, the guard counts them and states the number in its skip reason — the debt measured, not hidden.
When the last import goes, the guard asserts its three properties and the self-check that proves its reader
is not blind turns onto fixture values that hold an adapter value on purpose. A row closed without that
inversion has a self-check asserting a debt that no longer exists, which is a test that passes by being
out of date.
