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

Those counts were last re-measured on 2026-11-10, and no test computes them. A reading made on 2026-11-18, under
row 5.2 of `run-ending-policy-belongs-to-the-extension`, found `internal/manager` at 10 995 production lines
over 41 non-test files and `internal/ui/telegram` at 13 087 over 37, with 26 473 of its own test lines in 152
files: the rows below understate both. The numbers were left standing rather than quietly replaced, because the
counts in this document also carry test lines and a method count whose definitions that reading did not repeat;
the row that re-lays this table owes the command it used.

## The packages, and what each one is allowed to know

| package | what it is | may import |
| --- | --- | --- |
| `internal/contract` | the shared vocabulary: identities, blocks, events. No project package at all. | nothing in this module |
| `internal/agent` | the agent abstraction: the operations a conversation needs, and the shape of what comes back. | contract |
| `internal/agent/pi` | the agent adapter: the client for the agent runtime. | agent, contract |
| `internal/ui` | the interface abstraction: what an interface must be able to show and accept. | contract |
| `internal/ui/telegram` | the interface adapter: Telegram's wire shape and the update loop. | ui, contract |
| `internal/manager` | the centre, and one package rather than two since row 16.13 carried the run machinery out of the seam package into it: drain, resume, run records and their store, delivery windows, drafts, bindings, dialogs, output hub, the two shortening contracts (`TruncateContent`, `TruncateTotal`), and the `Centre` facade that answers `ui.Host` — 4 818 production lines, and the facade is built only by tests today. | agent, contract, ui |
| `internal/app` | the composition root: configuration, restartability and the door it justifies, the drain window, signals, the order of startup, and the values it hands down — the agent's record reading, its live-agent side, the settings restated for the interface side and the store that writes back what that side learns, the transport client and the centre it raises itself (16.10). 400 lines. | its declared row (everything, but audited: it is one of the two packages the adapter rule allows to name an adapter) |
| (root of the module) | the launcher: configuration plus one call into the root. | app, config |
| `internal/ui/telegram` | the one concrete interface side, since row 16.14 (Decision 18) took the bridge into it: Telegram's wire shape, every screen and keyboard, the update loop and its dispatch, the draft and batch cadence, delivery, the drain's chat half, reconcile, the restart sentences as they reach a reader. 11 227 production lines in 34 files, 23 329 lines of its own tests in 125 files, 173 methods on `*Bot`. | ui, contract, telegram, manager, agent |
| `internal/telegram` | the Bot API protocol client, protocol-only by rule. | — |
| `internal/config` | configuration loading. | — |
| `internal/openspec` | the planning reader agent-works-until-the-change-closes (7.1) added: the open changes of a project directory, each with its row counts and share, the state of its goal and its next open row, read off `openspec/changes/<name>/tasks.md` and the `work.json` the agent's own door writes beside it. It makes no call to the OpenSpec CLI, so the figures a reader reads in the status line and the figures an agent's tool answers are one reading of the same two files rather than two derivations that can drift. A leaf like `internal/config`: `architecture_test.go` declares its row as `imports: nil`, and this table renders that row as no imports. | — |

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
the core naming a concrete side and one concrete side reaching the other past the core. The debt it used to
record - the centre importing the concrete agent side - is gone: row 14.5 closed on `go list`, which names the
composition root as the only production package that reaches an agent adapter, and the guard's ledger of signed
edges now holds no rows.

The leaf that reads a project's planning state is carried by the same guard: `internal/openspec` declares no
imports and reaches nothing, and the one production package allowed to name it is the composition root —
`internal/app`'s row gained `internal/openspec` at row 8.3 of that change, because the root is where that
reading is mapped into the centre's own projection and handed across the seam. Neither the centre nor the
interface side names a planning file: the centre asks a `WorkSource` port, the bridge asks a `ChatWorkReader`
port, and both answers are read when the question is asked.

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
   The exemptions this rule used to carry are gone with the edges they excused: the seam package stopped
   naming the agent client (16.5) and was carried into the centre (16.13), and the bridge moved inside the
   interface side (16.14), so the package that shows the keyboards is the package that composes them and
   names itself. The guard refuses an exemption whose edge is no longer in the tree, which is why the table
   is empty rather than tidied.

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

## Who states an ending, and who closes a draft

**The agent side states its own ending.** The extension this machine installs with its agent files writes it:
`tools/agent-extensions/pibot-integration.ts` — the bridge unit, installed beside the workbench unit — declares
`RUN_ENDING_ENTRY_TYPE = "pibot:run-ending"` (line 768) and appends one custom entry to the agent's own session record at the
`agent_end` boundary: the call site is one, `pibot-integration.ts:931`.
A run that never reaches that boundary says nothing about itself, and naming that absence is the centre's job,
below. The adapter is the only reader of the entry (`internal/agent/pi/run_ending_statement.go`), and what it
gives back is one question answered in this project's words: `agent.SessionRecords.EndingStatement` returning
`agent.RunEndingStatement`. The centre asks that question and never opens the file, and
`TestTheCentreRaisesNoHarnessOfItsOwn` counts the production files of the centre that name the entry's shape
— the custom type, the `entry_appended` event, the slots of the entry's data — printing 0 in the tree
`run-ending-policy-belongs-to-the-extension` starts from (`7a38869`) and 0 in the tree it hands on (row 5.1).

**The centre decides that a draft is closed.** Its process is gone, and the exit works through three questions
in this order; `exitAnswerClause` (`internal/manager/manager.go`) names the three answers in the journal line
it writes. Has this bridge already published the ending of that draft — then those words are left alone. Does a
statement of the agent side cover this run — then the kind it stated travels as the cause of the closing. Did
nobody state anything — then the exit names the absence itself, `contract.RunEndingUndeclaredDeath`
(`process_death_without_statement`), rather than handing the interface an empty cause to guess at; the shape it
replaced, `stop="" kind=""`, is what the journal carried at 2026-11-14 19:27:54 and again at 2026-11-17
13:26:06. The three kind names a statement can carry — `without_answer_words`, `call_not_executed`,
`run_aborted` — are spelled once in `internal/contract/run_ending.go`, and the extension copies those spellings
(`pibot-integration.ts:774-776`), because a name that drifts by one word arrives as an unrecognised cause. The
fourth name above, `process_death_without_statement`, is never stated by the agent side: it names an absence,
and only the side that watched the process go can name one. The same unit writes the statement of an
ordered hand-off: `HANDOFF_ENTRY_TYPE = "pibot:session-handoff"` (line 423), appended at `pibot-integration.ts:908` — the
workbench unit appends no such entry. The
reading that owns the exit's order is `internal/manager/exit_uses_the_statement_test.go`; the sentence a reader
is given for an undeclared death is pinned in `internal/ui/telegram/undeclared_death_notice_test.go`.

## The drain, in the order it actually spends its time

grace → ask the adapter to end the turns that outlived it → wait the delivery that an ended turn was
promised → **give up on a run whose record is still open at that point** → wait out the rest of the
window for what is left → give up on what the window could not settle. The give-up is a decision of the
centre and is made in one function, so it cannot happen twice or in two places; the words a chat reads
are the interface half's. A run that reported its end and still owes its delivery keeps the rest of the
window: the give-up is for the run that will not end, which is the run a process was measured standing
still for, for four minutes, on the way to a restart its own run had asked for.

## The agent surface installs as one declared package

The two extension units this repository ships — the workbench and the bridge unit — are installed by
`tools/agent-extensions/install.sh` into `<agent dir>/packages/pibot-agent`: `units/<unit>/index.ts` for each
unit, a manifest generated by the installer and naming exactly the units that run declares, and the install
record `.pibot-installed` beside the manifest. The installer then asks the harness that runs sessions to declare
the package (`pi install <package dir>`), so `pi list` names the surface and `pi config` can switch it. Before
agent-surface-travels-as-one-declared-package the units stood as loose directories in the directory pi
discovers extensions in, where no package command could see them (measured 2026-11-25: `pi list` named three
npm packages and neither unit). The same installer retires the loose unit directories it wrote earlier, keyed
on the bytes it ships or the hash its record says it left there, and refuses a directory whose bytes are
neither. `PIBOT_PI_BIN` names the harness a caller means; a package under the system temporary directory is a
rehearsal and is never offered to the machine (measured the same day, after a scratch suite put 57 throwaway
package paths into the machine's own settings). The surface door `agent_surface` reads both records — the
package's and the layout it replaced — so a machine in the middle of the upgrade is answered as one.

**Only the bridge unit is tied to the Go package.** The reader's word of 2026-11-25: the unit that integrates with
pibot (`pibot-integration`) is the one extension allowed to depend on the Go bridge, because what it does is
answer the bridge's own doors. Everything else this repository puts on the machine - the workbench doors, the
skills, a service like the translator (a repository of its own: pi-translator) - stands on its own: its own installer, its own
record, its own `--check`, and a decision a reader can make about whether it is installed at all. A thing that
can only be had together with the Go package has no place in this tree. Splitting the current single package
into units that can each be taken or left is a change of its own, recorded in BACKLOG; nothing here pretends it
has happened.

The same door answers the machine: `agent_surface { action: "installed" }` returns the packages the harness
declares (read from its settings file), the installer's own check line, and the counts a session started after
the install registers. The door starts that reading itself — one scratch directory it made, a timeout it owns,
and no caller argument that moves either — because a probe harness started inside this repository on 2026-11-25
was handed this repository's doors and its work loop and asked for a further turn on the open change. A reading
the door could not take is named with the command it asked for; it never arrives as an empty answer.

## What is still transitional, stated as debt

- **The bridge is no longer a package.** Row 16.14 of `layered-module-architecture` (Decision 18; the change
  is archived as `2026-11-15-layered-module-architecture`, and its spec delta is the live
  `openspec/specs/layer-boundaries/spec.md`) moved it
  under the concrete interface side, so the screens, the update loop and the delivery cadence are one
  package: `internal/ui/telegram`, 11 227 production lines in 34 files and 23 329 lines of tests of its own
  in 125 files, 173 methods on `*Bot`. What it still holds — the drafts, the batches, the buffer windows, the
  stopped chats, the run-ledger file it reads at startup — is the half row 9.3 has not moved. The exemptions
  the adapter table used to declare for the bridge and the seam package are gone, and the guard refuses an
  exemption whose edge is gone, so their absence is a fact about the tree rather than a cleaned-up list.
- **The seam package and its reach are history, and the numbers that replaced them are stated here rather
  than remembered.** `internal/pi` was the orchestration and the harness seam until row 16.13 carried its run
  machinery into the centre and row 16.5 deleted the last alias to the concrete agent side; rows 14.3 and 14.5
  closed on the measurement, not on the intention. What stands now, measured at `go list`: the centre imports
  `internal/agent`, `internal/contract` and `internal/ui` and names no implementation; the interface side asks
  the centre at 272 sites across 68 distinct names (70 until the debt slice of row 5.2 retired the bridge's second spelling of the statusline
  element switch, `StatusLineOption` and `SetStatusLineOption`, each already a two-line delegation to the other name) and the abstraction at 199 across 19, and no name it asks is
  declared in an adapter; `internal/agent/pi` is named by exactly one production package, `internal/app`, the
  composition root, which is what the rule allows a root to do and what its arrow row declares with the task
  that put it there.
- `internal/manager` holds the centre's side of the seam, and it answers all thirteen of `ui.Host`'s asks
  once it is handed the doors (`NewCentreFor` raises it over the orchestration the daemon is already
  running: `Menu` projects the agent's own command answer through `Doors.Commands`, `StartRun` and `EndRun`
  write and close the one run record, `Sessions` answers the catalogue as state, `Submit` sends what a
  reader said through
  the orchestration's own prompt path, and that last one refuses a prompt carrying media because the core
  has no ask that resolves a media handle into what the agent side is asked with). The last two asks came
  in the shape the boundary allows rather than the shape the seam first asked with. `Screens` answers
  `ui.View` values - an identity, whether this conversation can be shown that view, and a barrier code
  naming the state that closes it - because `ui.Screen` carries a title and rows that carry keys, and the
  spec gives a sentence shown to a reader to the layer that shows it and a key to the layer that mints one;
  `manager.ScreenIDs` is cross-checked against this module's own drawing entry points in both directions by
  `internal/ui/telegram/screen_inventory_test.go`, so neither side can drift into naming a screen the other
  does not have. `Pressed` arrives as `ui.PressedIntent` - the owner of the control and the item inside that
  owner - because a callback key is minted where the transport's byte rules live; the centre acts for the
  owners whose meaning it holds (`manager.PressedOwners`: `detail`, `statusline`) and refuses any other
  owner by name, and a statusline press reads the chat document before it flips anything, so the press
  states an intent rather than a value some screen had computed for itself. What refuses is a case rather
  than an ask now: an identity with no chat behind it, a store or a door the centre was not handed, or a
  prompt carrying media.
- **The seam is stood in the running daemon, and what that has and has not spent is counted here.** The
  composition root raises the centre's side of the seam over the orchestration it has already raised
  (`manager.NewCentreFor`, internal/app/app.go:204) and hands it to the interface side, which refuses to
  start without one ("no centre was handed to the bridge"). Counted in the running bridge: two of the
  thirteen asks are asked through the seam (`Details`, `SetDetail` — two sites in internal/ui/telegram/bot.go),
  and the detail screens the reader opens are drawn from the centre's answer. The other eight answered asks
  are answered but not yet asked: the interface side still reaches them through the orchestration's ports,
  at 272 sites across 68 names, and a bridge assembled by hand (a test's) has no centre and travels those
  same ports - two doors onto one store, never two answers. The remaining debt is that consumption, not the
  answers: row 5.2 closed with every ask answered, and the asks the bridge still asks through the
  orchestration's ports are the debt that is left. The refusals are written against the tree as it stands
  (commit
  54fa373, then the doors commit), and they name their own blockers: the run's store is built by the root and
  reached by the interface side at 136 production sites, while the centre's own machinery operates on the
  same ledger handed to it by reference (measured: one store instance, one document, no second copy to
  diverge); the per-record session drop left the seam on the reader's decision of 2026-11-15 because no
  screen offers it; a callback key stays where the transport mints it, which is why a press travels as an
  intent and not as a key; and the offer a reader is shown is composed in the interface side's menu and
  session files. `ui.Presenter` stays unwired by
  the root for the same reason until that composition has one home.
- Identity conversions between a transport identity and a shared one are legal only where the table
  declares them (`contract.ConversationID` ↔ `int64`, the `ui` boundary records). A new conversion
  requires a new row with a reason.
- The durable run record has one home now: `internal/manager/runledger_store.go` holds the document shape,
  the temporary-file-plus-rename writer and its file mode, and answers the durability seam the resume
  director asks for. The composition root raises the store and hands it to the side that reads it (the
  first piece of row 5.2's run-ownership slice), with its path spelling held by a guard test in
  `internal/app`; what the interface side keeps is the conversion of a Telegram chat number into a
  `contract.ConversationID`, and nothing else.
