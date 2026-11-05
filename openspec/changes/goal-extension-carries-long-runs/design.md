# Design

## Context

See proposal.md - Why. The constraints that shape the approach, all measured on 2026-11-05:

- A run already survives compaction. Compaction report blocks landed inside live runs at 08:58:36, 10:24:55 and 11:00:00, and the run that compacted at 11:00:00 reached its own `run_end` at 11:00:57. Runs of 22 min 14 s, 25 min 09 s, 25 min 17 s and 23 min 45 s were measured in the journal.
- The continuation boundary is a real facade handle, and its admissibility rule is measured in this host rather than read from docs: a bare `continue: true` is refused with `turn_end requested continuation without runnable model context`, and a follow-up message plus a request is accepted (`agent-session.js:634-660`, `:1597-1601`; measured 2026-11-05 in row 1.1).
- `pi` has no goal facade. Its docs name a goal only inside its own compaction summary format (`docs/compaction.md`:236 "Both formats include Goal, Constraints and Preferences, Prog...", :241 "## Goal"). No doc page describes a goal entity, a goal state or a goal tool.
- The facade handles the continuation act does expose: `agent_before_settle` returns entries and `continue: true` (`docs/extensions.md`:663-695); `turn_end` returns entries and `continue`, and "continue: true ensures one next provider request for that boundary invocation" (:741-750); "Each `turn_end` or `agent_before_settle` handler sees the entries and continuation decision proposed so far" (:422); "agent_end is therefore not a final-idle signal" (:336). If a run is aborted while `agent_before_settle` handlers run, valid entries are still committed but the requested continuation is dropped (:695).
- Durable state has a documented handle: "Session persistence - Store state that survives restarts via `pi.appendEntry()`" (`docs/extensions.md`:17, :1681-1687).
- The closest working precedent inside `pi` own examples: `examples/extensions/plan-mode/index.ts` (394 lines) - `pi.appendEntry("plan-mode", ...)` at :117, a `context` handler at :177, `before_agent_start` at :203, `turn_end` at :254, `agent_end` at :266 with `pi.sendMessage(..., { deliverAs: "followUp" })` at :329 and :337, `persistState()` at :278, a `session_start` restore at :344-351, and "On resume: re-scan messages to rebuild completion state" at :363.
- The adapter in this repo recognises none of that today: a search over `internal/agent/pi/protocol.go` for `custom`, `extension`, `entry`, `followUp` and `steer` returned no hits (measured 2026-11-05).
- An agent-side notice already reaches the reader through an existing path: `internal/contract/content.go`:54-56 defines `ReportAgentNotice` and `ReportAgentStatus` as what the agent side asks a host to show, with the asking side own text carried unchanged in `ReportInfo.Detail`. Live precedent measured today: the compaction engine own gauge arrives in the chat as `Kind:agent_status Detail:bh X...`.
- The home for the project own extensions is already decided by `pi-kernel-and-own-extension-set` design.md:27: "A `pi-extensions/` directory holds the project pi extensions as TypeScript modules, loaded through jiti with no compilation step", each declared as a local source. The directory does not exist in this repo yet (measured: the repo root has no `pi-extensions/`).
- `goal-as-core-concept` tasks.md:3-4 gates its rows: "Implementation is gated on `layered-module-architecture` being archived: these rows name state that lives in packages that change is still moving." That change carries 16 open rows and 79 closed rows.

## Goals / Non-Goals

**Goals:**
- The criterion of a long task lives outside the transcript, so a second or a third compaction inside one task does not force the agent to re-derive what it is doing.
- An open goal is continued by the system under a limit, and the reader sees the continuation.
- Closure is refused without evidence, so a long task cannot end because the agent asserts it finished.
- Goal state survives a compaction and a daemon restart.

**Non-Goals:**
- No goal state in a centre package. `pi` exposes no goal facade, so under the Master rule of 2026-11-05 the goal stays in the package of whoever needs it: the extension. `goal-as-core-concept` rows 2.1, 2.2 and 2.3 stay open and stay gated.
- No new ReportKind in `internal/contract`, and no new rendering branch. The notice rides the existing agent-notice path.
- No edit to a package `layered-module-architecture` still moves (`internal/pi`, `internal/bot`, `internal/format`). That is why this change is not gated by it.
- No compaction tuning, and no removal from the installed package set.

## Decisions

### D1 The goal lives in the extension own package

The Master rewrote the project rule on 2026-11-05: the kernel decides, the kernel is `pi`, and a concept `pi` has no facade for stays in the package of whoever needs it, "however natural its name would look in the core". `pi` has no goal facade (measured above), so no goal name joins `internal/contract` or the centre vocabulary, and no facade name is named outside `internal/agent/pi`.

Alternative considered: the centre goal state of `goal-as-core-concept` row 2.1. It is gated on a package move, and it is not what the Master chose for the completion criterion. Rejected, and the reason is written here instead of left to memory.

### D2 The continuation is a pair measured in this host: the block delivered as a follow-up message, then the request

`turn_end` and `agent_before_settle` are the boundary `pi` documents for one more provider request at that boundary (`docs/extensions.md`:741-750, :663-695). Measured on 2026-11-05 in the RPC mode this daemon drives, the bare request does not work: the host answers `extension_error` with `extensionPath "<boundary>"`, `event "turn_end"` and the text `turn_end requested continuation without runnable model context` (10:06:24.452), and starts no second provider request. The rule sits in `dist/core/agent-session.js:634-660` - `canContinue` holds only when the last projected role is not assistant with non-system context present, or a pending custom message exists, or a message is queued - and `agent-session.js:1597-1601` applies the same test at the settle boundary and reports the refusal there.

The accepted route is a pair, measured working in this host: `pi.sendUserMessage(block, { deliverAs: "followUp" })` and then `{ continue: true }` at `turn_end` produced `turn_start=2` and `turn_end idx=1` 5.76 s later with `extension_error=0` (10:06:26.101 to 10:06:31.865). The same pair at `agent_before_settle` started a second low-level run (`agent_start=2`). It is also the shape `pi` own example shows: `pi.sendMessage(..., { deliverAs: "followUp" })` at plan-mode:329.

The third case was measured later on the same day and it corrects this design. With the block delivered as a follow-up message and the request withheld - `agent_before_settle` returned nothing - the run still continued: `agent_end` at 31.42 s and `agent_start` at the same 31.42 s, `extension_error=0` (10:54:46, goal `g5105448269-1`). A queued message is itself "more work" under `canContinue`, so the delivery alone is sufficient and only the request-alone half is refused. The extension keeps the pair for one reason: the pair is a single act that counts the continuation, states the notice and presents the block, and the budget guard placed on that act is what bounds the loop. Three measured windows (10:36-10:43, the 10:47 budget window, the 10:54 block-only window) each produced exactly one extra provider request per settle boundary and never two.

The pair carries two requirements in one act, and that is why it is the design rather than a workaround: the text the extension delivers as the follow-up message IS the goal block, so the act that makes a continuation admissible is the act that presents the goal state in the continued turn. Row 4.1 (the block) and row 6.1 (the continuation) land on one handle.

Two consequences, both measured. First, the follow-up message re-enters the extension own `input` handler with `source "extension"`, so the extension must recognise its own block and never read it as a reader act, a focus change or progress (row 6.4). Second, a settle-boundary continuation starts a new low-level run while the reader prompt is still open: `agent_start` fires twice for one reader message, and `agent_end` is not a final-idle signal (`docs/extensions.md`:336, measured order 10:06:24.452 then 10:06:24.453). Row 7.1 and the run-ending classification are written against that fact rather than against a single-run assumption.

### D3 State authority is the extension own file, and session entries are the audit trail

`pi.appendEntry` is the documented persistence handle (`docs/extensions.md`:17, :1681), and plan-mode shows the restore pattern at :344-363. The authority is a state file the extension owns: mode 0600, under this project state directory, with an append-only event history and a revision compare-and-set that refuses a stale write. A fresh `pi` process for the same conversation must restore the same goal without re-reading a transcript the compaction already shortened. Session entries carry the visible audit.

Alternative considered: session entries alone. Rejected, because recovery would need a transcript re-scan of a conversation that compaction already shortened.

### D4 Reader-side goal acts travel as ordinary chat text, handled inside the extension

`pi` documents an `input` event handler with the actions continue, transform and handled, checked before expansion (`docs/extensions.md`:1115-1154), and extension commands of the form `/name` (:315). The reader types into Telegram, so a goal command arrives as a prompt. Handling it inside the extension keeps this change out of the bridge command path, which is a package `layered-module-architecture` plans to delete. Row 1.2 measures the boundary before row 5.1 is written.

Alternative considered: a `/goal` command in the bridge. Rejected for that reason.

### D5 The notice the reader sees rides the existing agent-notice path

`ReportAgentNotice` and `ReportAgentStatus` already carry what the agent side asks a host to show, with the agent own text unchanged (`internal/contract/content.go`:54-56), and the compaction engine already uses that path today (measured gauge line). No new ReportKind and no new rendering branch, so this change edits no centre package. The delta in `specs/agent-stream-reports/spec.md` names continuation among the mid-run reports the reader receives. It does not invent a transport.

### D6 One place owns the live goal

The extension state is the authority. The compaction engine deterministic summary already carries its own session goal section (measured: vendor README.md:156 and :172), and `pi` own compaction format carries a Goal section (`docs/compaction.md`:241). Both are transcript text: they describe the goal, and they never decide it. This is the one-place rule applied to a concept two texts already name.

### D7 Limits are named by this project own numbers, borrowed in shape from the reference implementations

A turn budget, a wall-clock budget, a waits-for-the-person pause, an aborted pause, and a no-progress guard whose test is a state change in the goal: a step closed, evidence recorded, or the revision moved. The concrete numbers come from a measurement taken during row 6.1, not from a guess in the plan.

The numbers are measured and written in row 6.2: continuation limit 4, wall budget 900 s, no-progress limit 2 continuations in a row with no recorded state change. All three are overridable through `PIBOT_GOAL_CONTINUATION_LIMIT`, `PIBOT_GOAL_WALL_SECONDS_LIMIT` and `PIBOT_GOAL_NO_PROGRESS_LIMIT`, which is what lets a 130 s harness window prove a limit that 900 s cannot. Both guards fired live: no-progress at 10:39:26, and budget-spent at 10:47 with the limits set to 1 continuation and 120 s.

Two shapes the plan first stated loosely, and the measurement fixed. (1) A pause the reader performs is not a wait. `paused-by-the-reader` names the person act; `waits-for-the-person` names only a wait act (`/goal wait ...` or the `GOAL-WAIT-FOR:` marker). The first version reported `waits-for-the-person` for a bare `/goal pause`, which stated a wait that never existed. (2) The resume rule is a word-name match and states its own weakness: the recorded wait drops a leading "for", every significant recorded word (three characters or more, not a stop word) has to appear in the message, and prefix matching lets another inflection count - "pick" names "picks". It reads the words a person wrote, never the meaning of the answer, so an answer that repeats the words without answering can clear a wait. Measured 11:08:43 to 11:12:33 in goal `g5110815096-1`: the run at 8.5 s to 13.98 s settled with no continuation while the goal waited; the message "the master picks route A" resumed it; a plain pause in a second window settled at 10.89 s with no continuation.

### D8 What the reference implementations said, measured on 2026-11-05

The project rule requires the reading even though `pi` now decides.

| Implementation | What it does with a goal | Where it was read |
| --- | --- | --- |
| opencode goal plugin (`prevalentWare/opencode-goal-plugin`, and the `willytop8` and `william-ricchiuti` variants) | A `/goal` command, persistent goal state, completion evidence, idle continuation and a terminal UI goal indicator; a goal runs "until it is complete, blocked, or cleared". The auto-continue loop watches for idle states and triggers further assistant turns "until the goal is achieved, a terminal marker is detected, or a safety budget is exhausted". Each continuation prompt carries the remaining budget and a completion audit while the original goal stays in conversation history. Closure: goals "can only be closed as complete with verified evidence or as unmet with a concrete blocker", auto-continue governed by token budgets, time limits and no-progress safeguards, and goals created from the plan agent stay paused. | github.com/prevalentWare/opencode-goal-plugin; deepwiki.com/prevalentWare/opencode-goal-plugin/4-auto-continuation-system; deepwiki.com/willytop8/OpenCode-goal-plugin/2.3-the-auto-continue-loop; hysenlabs.com/projects/willytop8-opencode-goal-plugin; followagents.com/en/agents/opencode-goal-plu- [A bare continuation request is refused in this host, measured] -> the continuation is built as the pair of design D2 and never as a bare request. Consequence if a kernel change breaks the pair: the host names it with `extension_error`, the goal stays open, and no continuation is claimed.
- [The extension reads its own follow-up message as a reader act and re-arms itself] -> measured once as a loop through a probe flaw: two extra low-level runs between 10:06:33 and 10:06:43. Row 6.4 states the rule, the budget guard is the backstop, and the harness test names both directions. Consequence if it fails: model requests spent on a single-slot engine with no reader input.installed `@deepseek-ai/dsh` lib for goal, auto-continue, autoContinue, continueLoop, idleContinue, maxTurns and turnBudget returned no hits. | `~/.local/lib/node_modules/@deepseek-ai/dsh` |
| `pi` | No goal facade and no goal tool. A goal appears only as a section of the compaction summary format. The continuation act, however, is a real facade: `turn_end` and `agent_before_settle` carry `continue`. | `docs/compaction.md`:236, :241; `docs/extensions.md`:336, :422, :663-695, :741-750 |
| `npm:pi-blackhole`, installed here | A deterministic summary that carries its own session goal, files, commits, outstanding blockers and preferences, plus the `recall` tool that recovers exact text from the raw session file with a 48 000 character cap per response. | vendor README.md:156, :172; `docs/CONFIG.md`; `~/.pi/agent/pi-blackhole/pi-blackhole-config.json` |

What the reading carries into the design: the closure guard, the four pause reasons and the budget shape of `goal-as-core-concept` are the shape four independent implementations landed on. That is evidence the plan is sound. It is no longer the reason we build it: `pi` is the reason, because the continuation handle already exists in the kernel and no outside package owns it.

### D10 An apply act opens the goal, and the task file owns the budget and the progress signal

The Master decided on 2026-11-05, through the bridge, that only the apply act opens a goal automatically. Three other shapes were offered and not taken: a size floor on the apply, every OpenSpec act, and plain-text apply requests.

The hook is measured, not assumed. The processing order in `pi` is: extension commands first, then the `input` event on the raw text, then skill commands, then prompt templates (`docs/extensions.md`:1114-1119), and `event.text` is the raw input before any expansion (`docs/extensions.md`:1123). The OpenSpec apply act in this project is the prompt template `/opsx-apply` (`.pi/prompts/opsx-apply.md`, and the skill `openspec-apply-change` names the same words). So the goal extension sees `/opsx-apply <change>` in its own `input` handler before the template can expand, and it lets the message through unchanged with `{ action: "continue" }`.

Two things were checked before this hook was chosen. The `openspec` CLI has no apply command and no hook, event or watch facility (`openspec --help`, read 11:16 UTC: the command list carries `instructions`, `status`, `archive`, `validate`, `show`, `context`, `schemas`, and no `apply`), so the act cannot be hooked at the CLI. And `openspec instructions apply --json` does carry machine-readable task state (`progress`, `tasks[]` with a `done` flag, `taskTrackingConfigured`), which is the alternative source. The file itself is used instead: the extension reads `<cwd>/openspec/changes/<change>/tasks.md` and counts `^- [ ]` and `^- [x]` lines. That is the same criterion this project already uses to close a run (`AGENTS.md`, "A run closes only when the change closes"), it needs no child process, and it works when the engine is busy.

The budget is taken from the open-row count rather than from a constant, and the tiers are stated: 1 to 3 open rows give 2 continuations, 4 to 9 give 4, and 10 or more give 8 continuations with a 2400 s wall budget. The environment overrides still win, so a measurement window can force a smaller number. The open-row count is refreshed at every turn boundary, a drop is recorded as goal evidence, and that refresh is also what the no-progress guard reads as progress. Consequence the reader has to know: an apply act that names a change now starts a budgeted self-continuation without a separate request, and the way to stop it is `/goal pause` or `/goal close`.

Not taken, and stated as a limit: the extension does not close a goal when the count reaches zero. The closure guard needs a claim, and an automatic claim is the exact shape the spec refuses (row 6.3). The file-derived evidence makes the honest close one act: `/goal close achieved <the measured row count and time>`. That is a decision for the Master, not for the extension.
### D9 The extension home

`pi-extensions/goal/` in this repo: TypeScript source loaded through jiti with no compilation step, declared as a local source in the pi instance package list. That is the home `pi-kernel-and-own-extension-set` already decided (design.md:27). This change creates the directory and reports the fact to that change as a pointer row, so the two plans do not each claim a different home.

## Risks / Trade-offs

- [The settle-boundary continuation may not fire in the RPC mode this daemon drives] -> row 1.1 measures it before goal code exists, and the follow-up route is the named fallback. Consequence if both fail: no automatic continuation, and the goal simply stays open.
- [A continuation loop spends the single-slot local model the Master named on 2026-11-05] -> budgets and the no-progress guard are built in the same step as the continuation, never after it. A limit that is not testable is not shipped.
- [A goal block every turn costs context] -> the block is a fixed compact shape with a token ceiling measured by a test, not a growing text.
- [An aborted run drops a requested continuation (`docs/extensions.md`:695)] -> the goal stays active with its budget unchanged, no closure is claimed, and the next reader message or the idle path re-arms it.
- [Two texts name the goal: the engine summary and the extension block] -> D6. A reader who reads only the summary can be told an old goal, and the row that names this keeps the conflict visible instead of hiding it.
- [Two `pi` processes for one conversation write the same state file] -> one writer: the extension writes only from the process that holds the conversation, mode 0600, a stale revision is refused, and the history is append-only.
- [A goal keeps asking for continuation across a daemon restart] -> the drain rule of the daemon is untouched (measured: `PIBOT_DRAIN_WINDOW_SECONDS=240`, `TimeoutStopSec=300`). After a restart the restored goal is open, and continuation resumes from the restored budget rather than a fresh one.
- [The completion criterion now sits outside the centre, so the guard is the extension own guard] -> the Master decision of 2026-11-05 states that the extension owns the completion criterion. The centre owns nothing about goals, and that is stated rather than hidden.

## Migration Plan

1. Land the probe rows first (1.1, 1.2). They change no behaviour and answer the two questions the design turns on.
2. Create `pi-extensions/goal/` and declare it as a local source in the pi instance package list. Measure the agent tool inventory before and after the declaration.
3. Land state, presentation, reader acts, continuation and limits in that order, each red-first.
4. Rollback: remove the local-source declaration. The extension stops loading, the goal state file stays unread, and no centre package was edited, so nothing in the tree needs a revert.

## Open Questions

- Closed by measurement (row 6.2): continuation limit 4, wall budget 900 s, no-progress 2.
- Whether the goal indicator reaches the status line through the existing status-setting handle or through a widget. Row 7.2 measures both and picks.
- Whether one conversation should hold two goals with a focus, or refuse a second goal outright. The spec keeps the focus rule; a refusal is a later decision and changes no requirement.
- Open, and written as row 5.3: a question the agent put to the reader through the dialog bridge is invisible to the goal extension. `pi` has no facade for a question one extension asked, and the bridge state lives on the pibot side, so today only the no-progress guard catches that shape - after 2 wasted continuations, measured firing at 10:39:26. Either the extension is told that a question waits, or this stays a limit of the design and the explicit wait act is the only honest route.
