# Architecture as it is, not as it was planned

Written 2026-11-02, during `layered-module-architecture`. Every line here is a fact about this tree at
this commit, checked against `go list ./...`, `go mod tidy -diff` and the two guard tests, not a restatement
of an intention. Where a package is transitional, the sentence says what ends it and which task ends it.

## The packages, and what each one is allowed to know

| package | what it is | may import |
| --- | --- | --- |
| `internal/contract` | the shared vocabulary: identities, blocks, events. No project package at all. | nothing in this module |
| `internal/agent` | the agent abstraction: the operations a conversation needs, and the shape of what comes back. | contract |
| `internal/agent/pi` | the agent adapter: the client for the agent runtime. | agent, contract |
| `internal/ui` | the interface abstraction: what an interface must be able to show and accept. | contract |
| `internal/ui/telegram` | the interface adapter: Telegram's wire shape and the update loop. | ui, contract |
| `internal/manager` | the centre: drain, resume, run records, delivery windows, drafts, bindings, output hub. | agent, contract, ui |
| `internal/app` | the composition root: configuration, restartability and the door it justifies, the drain window, signals, the order of startup. | anything |
| (root of the module) | the launcher: configuration plus one call into the root. | app, config |
| `internal/bot` | the bridge, **transitional**: still builds the centre and the adapters it drives, still holds Telegram wire shape, the state files and the draft/buffer formatting. | its declared row |
| `internal/pi` | the harness seam, **transitional**: the wiring point for the agent client today. Dissolved by 9.3. | its declared row |
| `internal/format` | message formatting. Awaiting 9.1: its Telegram-shaped parts move to the interface adapter. | — |
| `internal/telegram` | the Bot API protocol client, protocol-only by rule. | — |
| `internal/config` | configuration loading. | — |

There is no `internal/transport` package yet. Task 6.2 says so plainly: today the transport lives inside
`internal/bot`, and creating an empty package would let the guard read as progress while the wire stayed
where it was.

## The two guards, and the exemptions they carry

`architecture_test.go` at the module root holds both, and `go test ./...` runs them: no separate command,
no Makefile target, nothing a reviewer has to remember.

1. **Dependency arrows.** Each package has a row naming exactly the project packages it may import. The
   rule and the tables are one object: a row may name a package the rule forbids only beside a non-empty
   `because` saying what transitional edge it excuses and which task ends it. `TestTransitionalRowsAre-
   Auditable` refuses a named exemption with no reason; `TestExceptionTableHasNoStaleEntry` refuses one
   that is no longer exercised. `go mod tidy -diff` runs first: if the declared table were fiction, tidy
   would have removed the import before the table was ever consulted.
2. **Only the root names a concrete adapter.** `internal/agent/pi` and `internal/ui/telegram` are the
   adapters. `internal/app` and the launcher are the roots, each audited rather than assumed — a package
   added to that map without owning what the root owns is the second root the rule exists to prevent.
   Two exemptions are declared with their ending task: `internal/pi` wires the agent client today (9.3
   dissolves it) and `internal/bot` composes the interface adapter directly (4.3 moved the wire shape
   into the adapter and 5.x moves what is left).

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

- `internal/bot` is 4,615 lines of non-test source (5,013 before the durable run record moved to
  the centre) and still builds the centre and the adapters it drives. 7.1 stays open until the root
  constructs them, and until then `internal/pi` and `internal/bot` remain declared exemptions in the
  adapter table rather than disappearing from it.
- The agent seam in `internal/pi` is 37 members wide. The shared abstraction has eight operations and a
  `Resumer`; the seam is what 4.6 / 9.3 have to shrink.
- Identity conversions between a transport identity and a shared one are legal only where the table
  declares them (`contract.ConversationID` ↔ `int64`, the `ui` boundary records). A new conversion
  requires a new row with a reason.
- The durable run record has one home now: `internal/manager/runledger_store.go` holds the document shape,
  the temporary-file-plus-rename writer and its file mode, and answers the durability seam the resume
  director asks for. What the bridge keeps is this deployment's choice of where the file sits and the
  conversion of a Telegram chat number into a `contract.ConversationID`.
