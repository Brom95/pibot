# Architecture as it is, not as it was planned

Written 2026-11-02, during `layered-module-architecture`; re-measured 2026-11-10 against the tree it describes.
Every line here is a fact about this tree at this commit, checked against `go list ./...`, `go vet ./...`,
`go test ./...` and the guard tests named below, not a restatement of an intention. Where a package is
transitional, the sentence says what ends it and which task ends it. (`go mod tidy -diff` is not a flag this
toolchain has — `go1.22.2` answers `flag provided but not defined: -diff`, and row 10.1 of
`layered-module-architecture` records the check that replaced it: copy `go.mod`/`go.sum`, run a plain
`go mod tidy`, compare.)

The line counts below are production lines, `*.go` minus `*_test.go`, and they are the counts a session that
starts on this page should expect to find; the same numbers with their test lines beside them, and the
constructor-by-constructor picture of who builds what, are in
`openspec/changes/layered-module-architecture/research-architecture-2026-11-10.md`.

## The packages, and what each one is allowed to know

| package | what it is | may import |
| --- | --- | --- |
| `internal/contract` | the shared vocabulary: identities, blocks, events. No project package at all. | nothing in this module |
| `internal/agent` | the agent abstraction: the operations a conversation needs, and the shape of what comes back. | contract |
| `internal/agent/pi` | the agent adapter: the client for the agent runtime. | agent, contract |
| `internal/ui` | the interface abstraction: what an interface must be able to show and accept. | contract |
| `internal/ui/telegram` | the interface adapter: Telegram's wire shape and the update loop. | ui, contract |
| `internal/manager` | the centre: drain, resume, run records and their store, delivery windows, drafts, bindings, dialogs, output hub, and the `Centre` facade that answers `ui.Host` — 4 713 lines, and the facade is built only by tests today. | agent, contract, ui |
| `internal/app` | the composition root: configuration, restartability and the door it justifies, the drain window, signals, the order of startup, and the one concrete value it hands down — the agent's own record store. 313 lines. | its declared row (everything, but audited: it is one of the two packages the adapter rule allows to name an adapter) |
| (root of the module) | the launcher: configuration plus one call into the root. | app, config |
| `internal/bot` | the bridge, **transitional**: 6 125 lines, 326 methods on `*Bot`, `bot.go` alone 4 962. Still builds the centre (`pi.NewManager`, `bot.go:610`) and the transport client (`telegram.New`, `:609`), still composes every screen and keyboard, still holds the state files and the draft/buffer formatting. | its declared row |
| `internal/pi` | the orchestration that runs today, **transitional**: 4 394 lines, the live session pools, the prompt path, the closing ask, the warm, steer, emergency stop, trace, and the reader doors. 125 methods on `*Manager`, 85 of them exported. Dissolved by 9.3. | its declared row |
| `internal/format` | two truncation contracts (`TruncateContent`, `TruncateTotal`), 51 lines, reached from three production files. 9.1 dissolved everything else that lived here. | — |
| `internal/telegram` | the Bot API protocol client, protocol-only by rule. | — |
| `internal/config` | configuration loading. | — |

There is no `internal/transport` package, and task 6.2 closed without creating one: the wire lives where it is
already physical — `internal/telegram` for the Bot API client and `internal/ui/telegram` for everything a reader
sees — and an empty package would let the guard read as progress while the wire stayed where it was. What is
still in the bridge is the *calling* of the interface adapter: 309 production sites naming 209 distinct
`internal/ui/telegram` symbols, as a library rather than through `ui.Presenter`, which no package in the tree
implements.

## The guards, and the exemptions they carry

`architecture_test.go` at the module root holds the two import guards, and `go test ./...` runs them: no separate
command, no Makefile target, nothing a reviewer has to remember. A third guard lives beside the wiring,
`internal/app/replaceability_test.go` / `TestTheCoreSpeaksOnlyGeneralizedEntities`, and it asks a different
question: not "is this import allowed" but "does the core speak only generalized entities" — it groups every
non-test package under `internal/` into the core, the centre, the two concrete sides and the wiring, and refuses
the core naming a concrete side and one concrete side reaching the other past the core. Its one recorded debt is
`internal/pi` importing `internal/agent/pi`, carried by row 14.5 of `layered-module-architecture`.

1. **Dependency arrows.** Each package has a row naming exactly the project packages it may import. The
   rule and the tables are one object: a row may name a package the rule forbids only beside a non-empty
   `because` saying what transitional edge it excuses and which task ends it. `TestTransitionalRowsAre-
   Auditable` refuses a named exemption with no reason; `TestExceptionTableHasNoStaleEntry` refuses one
   that is no longer exercised. What keeps the table honest is that pairing, not a tidy pass: the production
   imports are read with `go/parser` from the files themselves (test files excluded, so an adapter's own tests may
   build the adapter), an import the source declares and the row does not fails the arrow test, and an edge the row
   signs and the source no longer declares fails the audit test. (`go mod tidy` is run by hand when `go.mod` is
   touched — `go1.22.2` has no `-diff`, and row 10.1 records the copy-then-compare check that answers the question.)
2. **Only the root names a concrete adapter.** `internal/agent/pi` and `internal/ui/telegram` are the
   adapters. `internal/app` and the launcher are the roots, each audited rather than assumed — a package
   added to that map without owning what the root owns is the second root the rule exists to prevent.
   Two exemptions are declared with their ending task: `internal/pi` wires the agent client today (9.3
   dissolves it) and `internal/bot` composes the interface adapter directly (4.3 moved the wire shape
   into the adapter and 5.x moves what is left).

One more assertion to read honestly while 5.2 is worked: `internal/manager/centre.go` carries
`var _ ui.Host = (*Centre)(nil)` and `var _ agent.Reporter = (*Centre)(nil)` in the production file, so the seam
cannot drift silently — and nothing in the suite notices that no production path builds that centre. The test
named `TestHostAndPresenterAreNotYetImplementedByAnythingInThisTree` (`internal/ui/ui_test.go`) does not scan the
tree for implementors: it pins the two method-name lists and compares two nil interface variables with
themselves.

## What the composition root decides today

`internal/app` owns the questions no layer may answer about itself:

- **Can this process be brought back up at all.** `RestartFact` / `declaresRestartability` read the
  rebuild directory the deployment recorded (`PIBOT_RESTART_PROJECT_DIR`) and say the reason in both
  directions. A directory carrying no installer is not a restartable process, and the working directory
  is never a fallback. `TestTheRootDeclaresRestartabilityOnlyOverARebuildDirectoryItCanUse`.
- **The door that fact justifies.** `RestartDoor` is one method, `Ask(ctx, chat)`: it reports a refusal
  with its reason rather than failing, because refusing truthfully and starting a rebuild are the same
  capability measured at different moments. The door the root hands out for a process it declared
  unstartable is the refusal itself, and the process stays up
  (`TestARootWithNoWorkingDoorRefusesInsteadOfSelfTerminating`).
- **How long a drain may wait.** `drainWindowFromEnvironment` reads `PIBOT_DRAIN_WINDOW_SECONDS` /
  `PIBOT_DRAIN_GRACE_SECONDS`, reports an unusable value and leaves the centre's default standing, and
  hands the window over through `Bot.SetDrainWindow`, which reports rather than obeys a window offered
  to a drain that already exists.
- **Where an agent keeps its own records.** `agentpi.DefaultStoreDir(cfg.StateFile)` is built here and handed
  down through `bot.Run` (`app.go:118`); the centre no longer derives a sessions directory, and its fallback when
  nothing was handed to it is a refusal, not an empty answer. This is the one concrete value the root names today,
  and the reason `transitionalArrows["internal/app"]` carries an `internal/agent/pi` row.
- **Startup order.** `ReconcileRuns` runs before the polling loop: a previous process's unfinished runs
  are reconciled before this one can be asked to answer.

`main.go` is `config.Load()` plus `app.Run`. It names no adapter, bridge, centre or transport.

## The drain, in the order it actually spends its time

grace → ask the adapter to end the turns that outlived it → wait the delivery that an ended turn was
promised → **give up on a run whose record is still open at that point** → wait out the rest of the
window for what is left → give up on what the window could not settle. The give-up is a decision of the
centre and is made in one function, so it cannot happen twice or in two places; the words a chat reads
are the interface half's. A run that reported its end and still owes its delivery keeps the rest of the
window: the give-up is for the run that will not end, which is the run a process was measured standing
still for, for four minutes, on the way to a restart its own run had asked for.

## What is still transitional, stated as debt

- `internal/bot` is 6 125 lines of non-test source and 17 975 of test source; it still builds the centre and the
  transport and still composes every screen. 7.1 stays open until the root constructs them, and until then
  `internal/pi` and `internal/bot` remain declared exemptions in the adapter table rather than disappearing from
  it. `internal/app` is not an exemption: it is one of the two packages `compositionRoots` names as the root, so
  naming `internal/agent/pi` for the record store is what the rule allows a root to do, and its arrow row in
  `transitionalArrows` declares that import with the task that put it there.
- The seam in `internal/pi` is no longer one wide interface: `internal/pi/ports.go` declares ten reader doors and
  40 methods between them, and `*Manager` itself has 125 methods (85 exported). The `Harness` type the proposal
  removed is gone from the tree. What has not shrunk is the reach: production `internal/pi` still names the
  concrete agent side 46 times, in `manager.go` (30), `protocol_bindings.go` (12 — five type aliases and six bound
  values onto `internal/agent/pi`), `steer.go` (3) and `emergency_stop.go` (1), and production `internal/bot`
  names `internal/pi` at 29 sites across 19 distinct symbols. Those two numbers are row 14.5 and row 14.3.
- `internal/manager` holds the centre's side of the seam — `Centre` answers six of `ui.Host`'s 14 asks and refuses
  eight by name — and no production path constructs it. The daemon the reader talks to therefore answers none of
  those asks; the bridge still goes through `internal/pi`'s thin wrappers. A package that is correct and unused is
  still debt, and 7.1 is what spends it.
- Identity conversions between a transport identity and a shared one are legal only where the table
  declares them (`contract.ConversationID` ↔ `int64`, the `ui` boundary records). A new conversion
  requires a new row with a reason.
- The durable run record has one home now: `internal/manager/runledger_store.go` holds the document shape,
  the temporary-file-plus-rename writer and its file mode, and answers the durability seam the resume
  director asks for. What the bridge keeps is this deployment's choice of where the file sits and the
  conversion of a Telegram chat number into a `contract.ConversationID`.
