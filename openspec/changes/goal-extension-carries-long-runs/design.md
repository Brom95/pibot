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

### D7 The automatic limits are out of the design, and the environment is the only way to put one back



Two shapes the plan first stated loosely, and the measurement fixed. (1) A pause the reader performs is not a wait. `paused-by-the-reader` names the person act; `waits-for-the-person` names only a wait act (`/goal wait ...` or the `GOAL-WAIT-FOR:` marker). The first version reported `waits-for-the-person` for a bare `/goal pause`, which stated a wait that never existed. (2) The resume rule is a word-name match and states its own weakness: the recorded wait drops a leading "for", every significant recorded word (three characters or more, not a stop word) has to appear in the message, and prefix matching lets another inflection count - "pick" names "picks". It reads the words a person wrote, never the meaning of the answer, so an answer that repeats the words without answering can clear a wait. Measured 11:08:43 to 11:12:33 in goal `g5110815096-1`: the run at 8.5 s to 13.98 s settled with no continuation while the goal waited; the message "the master picks route A" resumed it; a plain pause in a second window settled at 10.89 s with no continuation.

### D8 What the reference implementations said, measured on 2026-11-05

The project rule requires the reading even though `pi` now decides.

| Implementation | What it does with a goal | Where it was read |
| --- | --- | --- |
| opencode goal plugin (`prevalentWare/opencode-goal-plugin`, and the `willytop8` and `william-ricchiuti` variants) | A `/goal` command, persistent goal state, completion evidence, idle continuation and a terminal UI goal indicator; a goal runs "until it is complete, blocked, or cleared". The auto-continue loop watches for idle states and triggers further assistant turns "until the goal is achieved, a terminal marker is detected, or a safety budget is exhausted". Each continuation prompt carries the remaining budget and a completion audit while the original goal stays in conversation history. Closure: goals "can only be closed as complete with verified evidence or as unmet with a concrete blocker", auto-continue governed by token budgets, time limits and no-progress safeguards, and goals created from the plan agent stay paused. | github.com/prevalentWare/opencode-goal-plugin; deepwiki.com/prevalentWare/opencode-goal-plugin/4-auto-continuation-system; deepwiki.com/willytop8/OpenCode-goal-plugin/2.3-the-auto-continue-loop; hysenlabs.com/projects/willytop8-opencode-goal-plugin; followagents.com/en/agents/opencode-goal-plu- [A bare continuation request is refused in this host, measured] -> the continuation is built as the pair of design D2 and never as a bare request. Consequence if a kernel change breaks the pair: the host names it with `extension_error`, the goal stays open, and no continuation is claimed.
- [The extension reads its own follow-up message as a reader act and re-arms itself] -> measured once as a loop through a probe flaw: two extra low-level runs between 10:06:33 and 10:06:43. Row 6.4 states the rule, the budget guard is the backstop, and the harness test names both directions. Consequence if it fails: model requests spent on a single-slot engine with no reader input.installed `@deepseek-ai/dsh` lib for goal, auto-continue, autoContinue, continueLoop, idleContinue, maxTurns and turnBudget returned no hits. | `~/.local/lib/node_modules/@deepseek-ai/dsh` |
| `pi` | No goal facade and no goal tool. A goal appears only as a section of the compaction summary format. The continuation act, however, is a real facade: `turn_end` and `agent_before_settle` carry `continue`. | `docs/compaction.md`:236, :241; `docs/extensions.md`:336, :422, :663-695, :741-750 |
| `npm:pi-blackhole`, installed here | A deterministic summary that carries its own session goal, files, commits, outstanding blockers and preferences, plus the `recall` tool that recovers exact text from the raw session file with a 48 000 character cap per response. | vendor README.md:156, :172; `docs/CONFIG.md`; `~/.pi/agent/pi-blackhole/pi-blackhole-config.json` |

A second reading, taken on 2026-11-05 for the two decisions row 6.5 carries: opencode ships its own `/goal` as of v2.2.1 (2026-10-29, PR #59437) as a slash command a person types; the plugin variants carry "configurable turn, time, token and cost limits" and one of them exposes "seven tools" to the agent; no implementation found in this search lets the agent set the objective itself. Sources are named in D11.

What the reading carries into the design: the closure guard, the four pause reasons and the budget shape of `goal-as-core-concept` are the shape four independent implementations landed on. That is evidence the plan is sound. It is no longer the reason we build it: `pi` is the reason, because the continuation handle already exists in the kernel and no outside package owns it.

### D10 An apply act opens the goal, and the task file owns the progress signal

The Master decided on 2026-11-05, through the bridge, that only the apply act opens a goal automatically. Three other shapes were offered and not taken: a size floor on the apply, every OpenSpec act, and plain-text apply requests.

The hook is measured, not assumed. The processing order in `pi` is: extension commands first, then the `input` event on the raw text, then skill commands, then prompt templates (`docs/extensions.md`:1114-1119), and `event.text` is the raw input before any expansion (`docs/extensions.md`:1123). The OpenSpec apply act in this project is the prompt template `/opsx-apply` (`.pi/prompts/opsx-apply.md`, and the skill `openspec-apply-change` names the same words). So the goal extension sees `/opsx-apply <change>` in its own `input` handler before the template can expand, and it lets the message through unchanged with `{ action: "continue" }`.

Two things were checked before this hook was chosen. The `openspec` CLI has no apply command and no hook, event or watch facility (`openspec --help`, read 11:16 UTC: the command list carries `instructions`, `status`, `archive`, `validate`, `show`, `context`, `schemas`, and no `apply`), so the act cannot be hooked at the CLI. And `openspec instructions apply --json` does carry machine-readable task state (`progress`, `tasks[]` with a `done` flag, `taskTrackingConfigured`), which is the alternative source. The file itself is used instead: the extension reads `<cwd>/openspec/changes/<change>/tasks.md` and counts `^- [ ]` and `^- [x]` lines. That is the same criterion this project already uses to close a run (`AGENTS.md`, "A run closes only when the change closes"), it needs no child process, and it works when the engine is busy.

The open-row count is what the task file gives the goal. It is refreshed at every turn boundary, a drop is recorded as goal evidence, and it is named in the open notice. It no longer sets a budget: the Master decision of 2026-11-05 (row 6.5) took the automatic limits out, so a goal an apply act opens carries no continuation limit and no wall budget. An earlier version of this row stated tiers (1 to 3 open rows gave 2 continuations, 4 to 9 gave 4, 10 or more gave 8 over 2400 s); row 5.5 carries that measurement as history, and the tier code was removed with the decision.

Consequence the reader has to know: an apply act that names a change now starts a self-continuation with no ceiling, and the ways to stop it are `/goal pause`, `/goal close`, an abort, or `PIBOT_GOAL_CONTINUATION_LIMIT` in the environment of the agent process.

Not taken, and stated as a limit: the extension does not close a goal when the count reaches zero. The closure guard needs a claim, and an automatic claim is the exact shape the spec refuses (row 6.3). The file-derived evidence makes the honest close one act: `/goal close achieved <the measured row count and time>`. That is a decision for the Master, not for the extension.
### D9 The extension home

`pi-extensions/goal/` in this repo: TypeScript source loaded through jiti with no compilation step, declared as a local source in the pi instance package list. That is the home `pi-kernel-and-own-extension-set` already decided (design.md:27). This change creates the directory and reports the fact to that change as a pointer row, so the two plans do not each claim a different home.

### D11 The agent opens its own goal with a marker in its own answer, at the turn boundary

The Master decision of 2026-11-05 (row 6.5) has a second half: «дать возможность агенту запускать цель самостоятельно». The route chosen is the marker the extension already reads: `GOAL-OPEN: <objective>` in the assistant answer, read at `turn_end`. It opens one goal only while the conversation holds no open or paused goal, so an agent that echoes the block own marker legend cannot stack goals. The open notice names the agent as the one who opened it and names the limit in force.

Two facts made the marker the route, and both are measured. (1) Agent text already moves goal state in this extension: `GOAL-WAIT-FOR:` pauses a goal, and a `GOAL-CLAIM-ACHIEVED` with recorded evidence closed goal `g5120122007-1` at 46.59 s. The marker pipeline is not a new permission. (2) A goal the agent opens is the first goal the conversation has, so the marker has to be read before any focused-goal check. That ordering was a defect in the first version: `turn_end` returned early when no goal existed, and the marker was never seen - measured as run P (11:57 UTC: no `agent-open` act, no notice, one run of 7.5 s), fixed in the same leg.

The route not taken, recorded because a precedent exists: `deepcode-ai-sys/opencode-goal-mode-deepcode` exposes "seven tools + nine slash commands" to the agent, so an agent-callable goal tool is what others do. It was not taken because `pi` puts the tool schema of every registered tool in front of the model on every request, and that per-request cost was not measured here; the extension currently adds no tool at all (measured in row 2.2: "The agent tool inventory did not change"). A reader who needs the agent-side route with an immediate answer can ask for the tool as a later row.

What the reference implementations said about who opens a goal, read on 2026-11-05 for this decision: opencode ships its own `/goal` as of v2.2.1 (2026-10-29, PR #59437), and the plugin variants (`prevalentWare/opencode-goal-plugin`, `william-ricchiuti/OpenCode-goal-plugin`, `heimoshuiyu/opencode-goal-plugin`, `deepcode-ai-sys/opencode-goal-mode-deepcode`) all take the objective from a `/goal` slash command a person types. None of them found in this search lets the agent set the objective itself, and each carries its own turn, time, token or cost limits. The design therefore differs from all of them on two points by the Master decision, not by accident: the agent may open the goal, and no automatic limit exists.

Measured with the marker route: goal `g5115720538-1` opened by the agent at 3.93 s in run R ("opened by the agent: keep this goal open until a person pauses it (no limits)"), and goal `g5120122007-1` opened by the agent at 6.88 s in run S with the objective the agent itself wrote ("name one new fact about the working directory each turn" restated as "the harness declares the working directory as `/tmp/goal-workdir`..."). The agent chose the objective words in both windows; the extension only took the text after the marker.
### D12 A question the agent asked names the wait, because in this host a question is a tool call

The gap row 5.3 was written for is closed, and it was closed by a facade `pi` already gives: `pi.on("tool_call")` and `pi.on("tool_result")` carry `toolName`, `input` and `isError` (`docs/extensions.md`:991-1000, :1055-1060). The question act this project uses is a registered tool - `@juicesharp/rpiv-ask-user-question` calls `pi.registerTool` at `ask-user-question.ts`:476 with `ASK_USER_QUESTION_TOOL_NAME = "ask_user_question"` (`ask-user-question.ts`:86). The goal extension sees a question as a tool call of a known name, and sees its answer as the tool result of the same call. No bridge name is imported and no Go source changed.

The two acts are one pair. `tool_call` pauses an active focused goal as `waits-for-the-person` with the question text as the blocker (`questionPause`), and `tool_result` makes it active again (`questionResume`) with the reason named in the resume notice. A pause taken this way is resumed by this route only: a wait a reader or a marker named keeps the word-name rule of D7.

Measured 12:22 UTC (goal `g5122221971-1`): the agent asked at 19.0 s, the host emitted the dialog request (`method "select"` with its option list - the same request class pibot answers through the Telegram bridge, and the one `ShowOnlyReader` refuses for other chrome), the pause notice and the `question-wait` history act landed in the same second, the answer produced `question-answered`, and no continuation notice appears anywhere in the window. The goal closed as achieved on recorded evidence at 148.2 s.

What the refusal means, settled by the Master. The first version keyed the resume on `isError`, and that key was wrong: measured 12:28 UTC (goal `g5122620064-1`), a dialog request answered with `cancelled: true` - the shape the Master own refusal control produces - ended with `isError` false, so the goal resumed as if it had been answered. The Master ruled through the bridge on 2026-11-05: "Keep the goal paused" - a refusal is not an answer. The discriminator is now the text the question act itself spells, read in the installed package (`tool/response-envelope.ts`:9-11): `DECLINE_MESSAGE "User declined to answer questions"` and `ENVELOPE_PREFIX "User has answered your questions:"`, and that source states that a cancelled result and a result with no answers both fall to the decline text. Only the answered envelope clears the wait; a decline, an error result, or anything the reading does not recognise holds the pause and names that the wait is not cleared.

Measured after the ruling, 12:37 UTC, two windows of one script: goal `g5123727774-1` - question at 18.6 s, answered with an option label, `question-answered`, "resumed: the reader answered the question the goal was waiting for". Goal `g5123747207-1` - question at 10.1 s, answered with `cancelled: true`, `question-refused`, "stays paused (waits-for-the-person): the reader refused the question, so the wait is not cleared", and the goal status stayed `paused`. Consequence for a reader: a held pause keeps the continuation off until he answers or writes `/goal resume`, so an agent that keeps asking cannot spend model requests quietly - each cycle shows two notices and then stops asking on its own only if it gets an answer.

The limit of the handle, stated rather than hidden: the route recognises one tool name read from an installed extension own constant (`ask-user-question.ts`:86). If that extension is not in the loaded set, no question is recognised and only the explicit wait act exists. A rename there breaks this route, and the test that names the string is what catches it.

### D13 Where the limits went, and what stops a goal now

D7 carries the decision; this row carries the shape it left behind. `continuationLimit` and `wallSecondsLimit` are `number | null`, and `null` means no limit. The block line, the status line, the continuation notice and the wrap-up each name the absence in words - "1 used, no limit", "budget: none - no limit, the goal runs until a person, a closure or an abort stops it" - instead of printing a null value; the first version printed "1 of null continuations used", and the measurement caught it at 3.9 s. `budgetFromOpenRows` and its tiers are gone. What still stops a goal: a reader act (`/goal pause`, `/goal close`), a closure the guard accepts, an aborted run, a question the agent asked that no one has answered (D12), and a number a person puts back through `PIBOT_GOAL_CONTINUATION_LIMIT`, `PIBOT_GOAL_WALL_SECONDS_LIMIT` or `PIBOT_GOAL_NO_PROGRESS_LIMIT`.
## Risks / Trade-offs

- [The settle-boundary continuation may not fire in the RPC mode this daemon drives] -> row 1.1 measures it before goal code exists, and the follow-up route is the named fallback. Consequence if both fail: no automatic continuation, and the goal simply stays open.
- [With the automatic limits out (row 6.5), a goal that cannot progress keeps asking for model requests on the single-slot local engine the Master named on 2026-11-05] -> the stop routes are the reader acts and the environment value: `/goal pause` or `/goal close` in the chat, `{"type":"abort"}` on the RPC transport, or `PIBOT_GOAL_CONTINUATION_LIMIT` to put a cap back on one goal. Measured cost of one continuation: a real provider request - 4.59 s to 35.12 s per turn in the window of 12:01 UTC, and the engine serialises concurrent requests (measured 4 tiny requests in 1.27 s wall against 2 serial requests in 0.30 s). Consequence if the reader does not act: model requests and chat notices keep arriving until a closure or a pause lands.
- [The agent can open a goal (row 5.6), and the agent can also pause one] -> `GOAL-WAIT-FOR:` in the answer pauses the goal. Measured at 18.31 s in run R: an agent that had just opened a goal wrote a wait marker for it on the first continued turn, so the goal paused itself 14 s after it opened.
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

- Closed by measurement (row 6.2), then superseded by the Master decision of 2026-11-05 (row 6.5): continuation limit 4, wall budget 900 s and no-progress 2 are the numbers that window produced, and no automatic limit ships with the extension any more.
- Open: whether a goal an apply act opened should close itself when the open-row count reaches zero. The closure guard refuses an automatic claim (spec requirement "Closure needs evidence or a blocker"), so today one reader act - `/goal close achieved <the evidence you measured>` - ends it. The Master has not ruled on it.
- Whether the goal indicator reaches the status line through the existing status-setting handle or through a widget. Row 7.2 measures both and picks.
- Whether one conversation should hold two goals with a focus, or refuse a second goal outright. The spec keeps the focus rule; a refusal is a later decision and changes no requirement.
- Closed by row 5.3 and row 5.7 (12:22, 12:28 and 12:37 UTC): a question the agent put to the reader is visible to the goal extension because in this host a question is a tool call (D12), and the Master ruled on 2026-11-05 that a refused question holds the pause (row 5.7, measured both ways at 12:37 UTC).
