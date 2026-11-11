# The tree as it is, re-measured 2026-11-10

> The nine open rows of this change carry measurements taken between 2026-11-02 and 2026-11-05, and the tree
> moved under them: `internal/pi` went from 7 344 production lines to 4 394, `internal/bot` grew from 4 935 to
> 6 125, `internal/format` shrank to one file, and `internal/app` learned to import a concrete agent adapter.
> This page is the measurement the open rows now have to be read against. It restates nothing that was decided;
> it says where the work the decisions point at actually sits today, and in what order the tree can be walked.
>
> Where a number here disagrees with a number inside a row, both are dated and the disagreement is the point: a
> row's note is a measurement of the commit it names, not of `HEAD`.

## How each number below was taken

| number | the command |
| --- | --- |
| package line counts | `for p in $(go list ./internal/...); do …; done` over `*.go` excluding `*_test.go` for production and `*_test.go` for tests |
| the import graph | `go list -f '{{.ImportPath}} {{range .Imports}}…{{end}}' ./internal/... .` — `Imports` is the **production** import set; `TestImports` names what the tests of that package reach |
| symbol sites | a line-oriented scan per package with the test files excluded by path, not by `grep -h` |

Two traps that changed a number on the way here and are written down so they are not walked again:

- `grep -rh` cannot exclude a test file, because `-h` throws the filename away before any `grep -v '_test'` can see
  it. A count taken that way reported `pi.AgentCommand` at 78 uses in the bridge; the same scan by path reports 8.
  Every count below is the path-filtered one.
- A `grep -r` given both a directory argument and a trailing `.` searches the whole repository while looking like it
  searched one package. Two earlier counts in this change's notes were taken that way.

## 1. The packages, with what the tree reports today

| package | prod files | prod lines | test lines | what it holds today |
| --- | --- | --- | --- | --- |
| `internal/contract` | 5 | 522 | 731 | the shared vocabulary. Imports nothing in the module. |
| `internal/agent` | 8 | 670 | 1013 | nine ports (`RunDriver`, `SessionCatalog`, `SessionRecords`, `ProjectSource`, `CommandSource`, `RuntimeFacts`, `ModelCatalog`, `Resumer`, `RestartDoor`) = 29 methods, plus `Reporter` and `DialogHost`. Imports `contract`. |
| `internal/agent/pi` | 12 | 3 428 | 4 356 | the concrete agent side. Imports `agent`, `contract`. |
| `internal/ui` | 1 | 317 | 314 | `Host` (14 asks), `Presenter` (8 deliveries), the screen, menu, row and statusline shapes. Imports `contract`. |
| `internal/ui/telegram` | 23 | 4 666 | 3 211 | the concrete interface side: wire shape, keyboards, cadence, rendering, wording, key maps. Production imports are `contract` **and the standard library only** — it does not even import `internal/ui`. |
| `internal/manager` | 18 | 4 713 | 6 121 | the centre as specified: bindings, queue, idle, detail, projects, state store, run ledger and its store, drain, resume, dialogs, buses, `Reporter`, and the `Centre` facade. Imports `agent`, `contract`, `ui`. |
| `internal/pi` | 14 | 4 394 | 6 803 | the orchestration that runs today: the live session pools, the prompt path, the closing ask, the warm, steer, emergency stop, trace, the reader doors. 125 methods on `*Manager` (85 of them exported). Imports `agent`, `agent/pi`, `contract`, `format`, `manager`. |
| `internal/bot` | 9 | 6 125 | 17 975 | the bridge: updates and offsets, screen and keyboard composition, draft and buffer, the drain's chat half, reconcile, restart, delivery handles. 326 methods on `*Bot`; `bot.go` alone is 4 962 lines / 182 functions. Imports `agent`, `config`, `contract`, `format`, `manager`, `pi`, `telegram`, `ui/telegram`. |
| `internal/format` | 1 | 51 | 71 | two functions, `TruncateContent` and `TruncateTotal`. Reached from 3 production files: `internal/bot/bot.go`, `internal/pi/manager.go`, `internal/pi/shutdown.go`. |
| `internal/app` | 2 | 313 | 794 | the composition root. Imports `agent`, `agent/pi`, `bot`, `config`, `contract`, `manager`. |
| (module root) | 1 | 19 | — | `config.Load()` plus `app.Run`. |

What the three packages 9.3 deletes amount to: **10 570 production lines and 24 849 test lines** (pi 4 394 / 6 803,
bot 6 125 / 17 975, format 51 / 71), 1 002 functions and methods, in 24 production and 135 test files.

## 2. The import graph, production imports only

```text
contract     -> -
agent        -> contract
agent/pi     -> agent contract
ui           -> contract
ui/telegram  -> contract
manager      -> agent contract ui
pi           -> agent agent/pi contract format manager
bot          -> agent config contract format manager pi telegram ui/telegram
app          -> agent agent/pi bot config contract manager
(main)       -> app config
```

Against the guard: `finalArrows` (contract, agent, agent/pi, ui, ui/telegram) is satisfied, `manager` is inside its
ceiling, and the three transitional rows (`bot`, `pi`, app's adapter edge) are exactly the three this change has
not closed. Two edges are worth naming because the notes do not: `internal/pi` → `internal/agent/pi` (row 14.5's
recorded debt, still exercised) and `internal/app` → `internal/agent/pi` (added by row 14.5 slice 1, signed in
`transitionalArrows["internal/app"]`).

## 3. Who constructs what — the question 7.1 and 14.1 are about

| what | constructed by | site |
| --- | --- | --- |
| the Telegram client (`telegram.New`) | the bridge | `internal/bot/bot.go:609` |
| the orchestration (`pi.NewManager`) | the bridge | `internal/bot/bot.go:610` |
| the session-key map (`tui.NewSessionKeys`) and the directory-key map (`tui.NewDirKeys`) | the bridge | `internal/bot/bot.go:4319`, `:4331` |
| the concrete agent's reading of the agent's own records (`agentpi.SessionStore`) | **the root** | `internal/app/app.go:118`, handed through `bot.Run(…)` |
| the drain window, the restart door, the signal handling | the root | `internal/app/app.go:120-127`, `Start` |
| `manager.Centre` | **nothing in production** | its only constructor calls are in `internal/manager/centre_test.go` and `centre_statusline_test.go` |

This is 14.1 in one line: the root names one concrete thing, and the bridge names the rest. It is also the
answer to "is `internal/app` already the only non-main package naming an adapter" (7.1's clause): it is the only
non-main package naming `internal/agent/pi` today, and it names none of the interface side — the bridge reaches
309 sites of `internal/ui/telegram` (209 distinct symbols) as a library, not through `ui.Presenter`, which no
package in the tree implements.

## 4. `ui.Host` has an implementation and no user

`internal/manager/centre.go` asserts `var _ ui.Host = (*Centre)(nil)` and `var _ agent.Reporter = (*Centre)(nil)`
in the production file. Of `Host`'s 14 asks it answers 6 for real (`Details`, `SetDetail`, `StatusSettings`,
`SetStatusEnabled`, `SetStatusElementVisibility`, `SetStatusElementPosition`) and refuses 8 by name (`Menu`,
`Screens`, `Sessions`, `ForgetSession`, `Submit`, `StartRun`, `EndRun`, `Pressed`). What none of it has is a caller:
the production tree contains no `NewCentre` call, so the running daemon answers none of these asks. The bridge
still asks `internal/pi`'s thin wrappers, which is what 9.3 removes.

One guard to read carefully while 5.2 is worked: `TestHostAndPresenterAreNotYetImplementedByAnythingInThisTree`
(`internal/ui/ui_test.go:203`) keeps its name without scanning the tree — it compares two nil interface variables
with themselves and pins the two method-name lists. Its sibling
`TestTheCentreSatisfiesTheSeamsOnceGroupFiveLands` skips as soon as `../manager` exists, and says where the real
assertion lives. So nothing in the suite contradicts `centre.go`'s assertion, and nothing in the suite notices if
the Centre stops being built.

Where each refused ask's capability lives today:

| ask | the capability it needs | its home today |
| --- | --- | --- |
| `Menu` | the agent's command answer for the conversation's project, and the menu composition | answer cached and curated in `internal/pi` (`CommandWarmer`, `internal/pi/ports.go:146`); the offer composed in `internal/bot/menu_startup.go` and `internal/ui/telegram/menu.go` |
| `Screens` | the decision which views a conversation may show | the bridge (`parsed nav action=` at `internal/bot/bot.go:2192`) with the screen shapes in `internal/ui/telegram/navigation.go` |
| `Sessions` | the rows a reader is shown | `internal/bot` (the session list and its keyboard), reading the catalogue through `agent.SessionCatalog` since 3.4 |
| `ForgetSession` | owning the session that would be dropped | `internal/pi` |
| `Submit`, `StartRun`, `EndRun` | the prompt path and the live run | `internal/pi` (`*Manager`'s prompt path), entered from `internal/bot` |
| `Pressed` | the table saying what a key means | `internal/bot` |

## 5. What the bridge still asks the centre for, and what the centre still asks the adapter for

`internal/bot`, production files only, naming `internal/pi`: **29 sites, 19 distinct names**, in 3 files
(`bot.go` 27, `drain.go` 1, `menu_startup.go` 1). Eleven of the 19 are doors declared in `internal/pi/ports.go`
(`PromptRunner`, `ChatSessionBinder`, `SessionNamer`, `SessionCatalogReader`, `RestartNoticeCarrier`,
`VerbositySettings`, `StatuslineSettings`, `StreamCadenceSettings`, `UsageReader`, `CommandWarmer`, `DialogDoor` in
`internal/pi/dialogs.go`); the rest are the constructor `NewManager`, the command type `AgentCommand`, the trace
and steer values (`Trace`, `ArrivalNone`, `ArrivalJoined`), `PersistedChat`, `DefaultCutWait`, and `ImageContent`,
which `internal/pi/protocol_bindings.go:19` binds as an alias to `internal/agent/pi`. None of the 19 is declared
in `internal/manager`, `internal/contract`, `internal/agent` or `internal/ui`.

The doors themselves are 10 interfaces and **40 methods** (`internal/pi/ports.go`) — not the 37-member `Harness`
`ARCHITECTURE.md` still describes, and not the 42-method `Harness` the proposal removed: that type no longer
exists in the tree (`grep -rn "type Harness" internal/` answers nothing outside tests).

`internal/pi`, production files only, naming the concrete agent side `agentpi.`: **46 uses** — `manager.go` 30,
`protocol_bindings.go` 12, `steer.go` 3, `emergency_stop.go` 1. `protocol_bindings.go` is five type aliases and
six bound values onto `internal/agent/pi`, kept so the shrinking bridge keeps compiling; the remaining 30 in
`manager.go` are the prompt building, the event-to-block reading, the two agent-facing sentences and `ErrRPCTimeout`.
Row 14.5's slices 1 and 2a are in the tree (the record port, the conversation-keyed live pools); its step 2b and
the groups it named are not, and the recorded edge stands.

## 6. The two residue rows, measured against their own text

**12.5c.** Of the three clauses the row states, two are now satisfied and one is not. The `sessionKeyPrefix` /
`sessionKey(` call sites the row lists (`internal/pi/manager.go:1367`, `internal/bot/bot.go:2463`, `:2571`,
`:2741`, `:2984`) answer **0** hits today — the conversion finished. `SessionActionCallback(project, sessionID)`
at `internal/ui/telegram/navigation.go:68` still discards `project` and builds `nav:action:sessions:<sessionID>`.
`DirKeys` and `SessionKeys` are still per-process, constructed by the bridge at `bot.go:4319` and `:4331`. The
blocker the row names (4.3/5.x screen-state work) is closed, so this row is no longer waiting on anybody: it is a
decision about one durable mapping and the argument `project` exists to carry.

**14.7.** Still exactly as 10.3 measured it, with the line numbers moved: `ModelCatalog`, `SetModel`,
`AvailableModels`, `ModelOptions`, `ModelSetting` appear in production in three places only — the port
(`internal/agent/ports.go:174-192`), a comment naming the level (`internal/agent/identity.go:63`) and the pi
client's own answer (`internal/agent/pi/client.go:830`, `:834`). No caller exists, so scenario 19's THEN still has
no code path. What the row waits on has changed: it named 5.5 closing as its blocker, and 5.5 is closed; what
remains is 7.1 and the interface actually asking.

## 7. Dangling references inside this change's own artifacts

`research.md` was rewritten as the four-implementation comparison (pi / dsh / opencode / qwen-code) and carries no
numbered sections, yet twelve rows cite `research.md §7 / §8 / §13 / §14 / §15`. The map, once, so the citations
stop needing the file to have sections it does not have:

| cited as | what it was | where it is now |
| --- | --- | --- |
| `research.md §7` | the three `internal/agent` placement decisions | in row 3.1's own note |
| `research.md §8` | the binary-provenance form (`go version -m`) | in rows 4.7, 7.3, 8.4, 10.2 |
| `research.md §13` | Telegram draft / rich-message spellings | folded into `internal/ui/telegram` and the guards that read it; the wording rule lives in `internal/ui/telegram/wording_boundary.go` |
| `research.md §14` | the callback-key findings (64-byte rule, one mapping through interface state) | rows 12.5, 12.5a, 12.5c and 4.3's notes in this file |
| `research.md §15` | the systemd and kubelet resume-ladder research | row 5.1's note in this file |

`ARCHITECTURE.md` — "Architecture as it is, not as it was planned", written 2026-11-02 — describes a tree this
change has since moved. Its stale claims, each with today's measurement beside it:

| ARCHITECTURE.md says | the tree says |
| --- | --- |
| "`internal/bot` is 4,615 lines of non-test source" | 6 125 |
| "The agent seam in `internal/pi` is 37 members wide" | 40 door methods in 10 door interfaces, plus 125 methods on `*Manager` |
| "`internal/format` … its Telegram-shaped parts move to the interface adapter" (9.1 open) | one file, 51 lines, two truncation functions; 9.1 is closed |
| "There is no `internal/transport` package yet. Task 6.2 says so" | row 6.2 is closed and no such package was created; the transport lives in `internal/telegram` and `internal/ui/telegram` |
| "`internal/app` … names no adapter" is implied by the table's "anything" row and the root paragraph | the root names `internal/agent/pi` today, signed in `transitionalArrows["internal/app"]` |
| nothing about `internal/manager.Centre` | the facade answers 6 of `ui.Host`'s 14 asks and is constructed only by tests |

## 8. The order the tree can walk, and the order the plan states

The plan's order (the Master's, 2026-11-04, recorded under row 5.4): **5.4 → 5.2 → 7.1 → 9.3 → 10.1 and 10.2**.
5.4 is closed. Read against §3, §4 and §5 above, the remaining rows do not fit that order: 5.2's eight refusals
name capabilities that live in `internal/pi` and `internal/bot` (§4's table), and 7.1 asks the root to hand the
core adapters the core cannot yet express, because the bridge still carries 19 of the names that make the adapters
speakable (§5). So the dependency the measurements support runs:

1. **14.5 step 2b/2c** — the 46 `agentpi.` uses in `internal/pi` move behind `agent` ports, group by group. This
   is what lets the orchestration stop naming an implementation, and it is where the "one centre" the change has
   been building gets its independence.
2. **14.3 slices** — the 19 names the bridge asks through become asks in the generalized agent's language, in the
   order row 14.3 already lists (detail and verbosity settings, the readers, the command vocabulary, the image and
   detail-level shapes). This is what lets the bridge's work be asked through `ui.Host` instead of done beside it.
3. **7.1** — the root constructs the transport, the orchestration and the interface side, and hands the core a
   `Centre` it actually built. 14.1 closes with it, because "the wiring names the adapters" is the same fact.
4. **5.2** — the eight refusals answer, one per capability the two steps above moved, and the moved tests pass with
   their names.
5. **9.3** — `internal/pi`, `internal/bot`, `internal/format` are deleted; nothing is left to delete before this
   happens, which is why the row has stayed open through every re-measurement.
6. **10.1** — the gate on the final tree: `go build ./...`, `go vet ./...`, `go test ./...`. The live half this
   step once carried with 10.2 and 12.4 is settled, not owed: the Master ruled on 2026-11-11 that rows are
   proven by well-written unit tests, and he opens a change with the bug himself if the installed service
   misbehaves.

Rows 12.5c and 14.7 sit outside that chain: neither blocks another row, and each now waits on one decision, not on
a closed row.

The order in this section re-decides the part of the order the Master gave on 2026-11-04 that put 5.2 before
7.1. He answered on 2026-11-11, and his answer is a criterion rather than a choice: «сначала адаптируй все под
реальность в кодовой базе. суть этого изменения была в том, чтобы развести разные элементы системы по разным
слоям абстракций» — which is what §4's table and §5's counts say the tree needs. What his word changes first is
this page's own kind of object: the row headers were rewritten against the tree of 2026-11-11 (tasks.md records
each rewrite), because a row that describes a tree which no longer exists cannot be the completion criterion of
anything.

## 9. The gate on the day this page was written

`go build ./...` silent, `go vet ./...` silent, `go test ./... -count=1` reports **13 packages `ok`**, **1 116
PASS lines**, **1 SKIP**. The running daemon carries `vcs.revision=9c1e8b5…` with `vcs.modified=false`; the two
commits since touch `tools/agent-extensions/` and `openspec/` only, so the Go tree the daemon runs is this Go tree.
`openspec validate --all --strict`, run today: **21 items, 13 passed, 8 failed, and every
failure is a WARNING-level complaint read as a failure by `--strict`** — no ERROR anywhere in the
tree. The three active changes pass clean: `carry-agent-questions-to-the-interface`,
`layered-module-architecture` (after the delta repair recorded under "Workflow follow-up"), and
`tool-search-names-the-index-tools-for-code-tasks`. The eight that fail are main specs, not
changes: `agent-message-streaming`, `agent-questions`, `knowledge-hygiene`,
`message-footer-statusline`, `openspec-workflow-access`, `repo-index-tooling`,
`statusline-element-placement`, `telegram-bridge`. Their complaints are of three kinds — a
requirement text over 500 characters, a requirement without SHALL/MUST, and a scenario ending
without a THEN — and they belong to a hygiene change of their own, not to this one. A session that
recites "two main specs failing" from a note in `tasks.md` is quoting 2026-11-04.
