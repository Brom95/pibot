# Tasks

> WITHDRAWN 2026-11-06. This direction is cancelled, not implemented: pi stays the kernel and stays external, which it already was; what is cancelled is the second half - a checkout of pi inside this repository and an extension set carried under our own name. The reader ruled it the
> same day (Master: "не надо goal и вообще не надо плагинов, удали их все и отмени связанные с ними changes";
> "тащить pi прям в проект тоже больше не нужды, можем работать с глобальным"). The direction now lives in
> pibot-wraps-the-global-pi; the one extension the reader asked for lives in user-ask-asks-the-reader. Its task rows below are left exactly as they were written - open, unticked, not to be
> implemented. The change is kept in the archive because the measurements inside it cannot be redone.

## 1. Inventory before anything moves

- [ ] 1.1 Measure what the daemon's agent actually uses from each outside package over a live window (journal tool calls and the command inventory), and record the numbers in this file: which tool comes from which package, and how often it is called.
  - Verify: the recorded counts, taken from the daemon's own journal with the window named, replace every guess about what is depended on.
- [ ] 1.2 Write the parity list the removals will be judged against: each capability the agent uses, the tool that provides it today, the own extension meant to carry it, and the test that will prove parity.
  - Verify: the list covers every tool named by 1.1, and no removal row in this file can pass without a line from it.
- [ ] 1.3 Compare the four agent implementations this project's rule names (opencode, qwen-code, dsh, pi) for each concept this change puts in the core vocabulary - the question an agent asks, a background task, the pipeline as an agent tool, the kernel against an adapter - and write down what each one called the thing and whether the shapes agree.
  - Verify: the row names the four sources and what each said; a concept is generalized only where the shapes agree, and a shape only one of them carries stays in the project's own package.

## 2. pibot's own pi home

- [ ] 2.1 Write the red test first: the configuration resolves the daemon's state file, temporary directory and run records under `~/.pibot/bot`, not under the person's agent home, and the migration names the location it moved out of. Confirm it fails against the current tree before any code changes.
  - Verify: red on the tree at HEAD, then green in `go test ./internal/config`.
- [ ] 2.2 Add the home fields to the configuration (`~/.pibot/pi` for the agent kernel, `~/.pibot/bot` for the application), with defaults, the existing unusable-path guard kept, and the state paths derived from them.
  - Verify: `go test ./internal/config` covers a fresh default, an explicit override, and a recorded path that cannot be run.
- [ ] 2.3 Make the adapter spawn its agent child with the project's home in the environment (the pi configuration home, the session directory, the temporary directory) and prove it never points at the person's agent home.
  - Verify: an adapter test asserts the child environment carries the project's home, and a test asserts a missing home is named rather than defaulted to the person's.
- [ ] 2.4 Grow `install.sh` to provision both directories: create its own settings and package directory on a fresh install, and on this machine copy the existing agent configuration (settings, credentials at mode 0600, model configuration) and the daemon's state into `~/.pibot`, recording each copied file name and the permissions it set.
  - Verify: run it on this machine and record the resulting tree; `systemctl --user is-active pibot.service` answers `active` after the restart, and the daemon's startup names the home it is using.
- [ ] 2.5 Provision the agent kernel pibot runs: a pinned version the deployment installs into pibot's own prefix, the recorded executable path, and a startup record of the version and path actually running.
  - Verify: the startup line names the kernel version and path; a test covers the recorded-path-cannot-be-run case falling back to the deployment default with the refusal named in the log.
- [ ] 2.6 Prove coexistence: the person's pi keeps its own version, settings and packages, and nothing in pibot's deployment reads or writes the person's agent home.
  - Verify: a before-and-after fingerprint of the person's agent home (file list and hashes) recorded in this file, unchanged by the deployment, plus the two kernel versions the machine now holds.

- [ ] 2.7 Provision the prompt file with the home it lives in. Two facts about it were measured in pi’s own docs: `<agent-dir>/APPEND_SYSTEM.md` adds instructions to pi’s system prompt (`docs/configuration.md:20`), while a project `.pi/APPEND_SYSTEM.md` replaces the agent-directory file rather than combining with it - `docs/configuration.md:39-40` says plainly that files with the same name are not combined - so a project-level file silently discards the deployed one. Rows 2.2-2.6 move the kernel home to `~/.pibot/pi` and none of them carries this file, which means the move as currently written would leave the daemon speaking pi’s default prompt.
  - The prompt file lives in the agent home only, outside version control. The Master decided that on 2026-11-05, and the copy this repository held was removed from the tree and from the history of the repository.
  - Verify: the kernel home that rows 2.2-2.6 name holds a prompt file, no `.pi/APPEND_SYSTEM.md` exists in the project tree (the reason is the second measured fact), and `go test ./...` stays green.

## 3. The settings the removals depend on

- [ ] 3.1 Write the settings file the deployment creates for pibot's home: codemode in `only` mode, the tool selection carrying codemode and tool search, the package list holding the project's own extensions and only the declared external exceptions.
  - Verify: a test asserts the written settings parse and carry those keys, and a test asserts an undeclared package in pibot's home is reported as not part of the project's set.
- [x] 3.2 Remove the codemode toggle package from pibot's installed set and verify the capability it toggled is reachable through the settings instead.
  - Verify: the agent's tool inventory measured after the removal still contains codemode and tool search, with the inventory recorded here.
  - **Closed 2026-11-04, inventory measured in the daemon's own agent rather than asserted.** The toggle left the package list: `~/.pi/agent/settings.json` no longer names `npm:pi-codemode-toggle` among `packages`, and the only package left with a changelog entry is `pi-blackhole`. The capability it toggled is carried by the settings instead, written at `~/.pi/agent/settings.json:25` as `"defaultTools": ["+codemode", "+tool_search"]` - the `+` form changes the inherited selection rather than replacing it (`docs/settings.md:48`), and the two names have to be named at all because the built-in extensions register them inactive (`docs/settings.md:46`). The inventory was then measured live in this daemon's own agent after `/reload`, which is the path `docs/settings.md:58` documents for newly added tools: `codemode` ran a script and returned `Script completed` carrying shell output (`0a8a70a`, `VET_DONE`); `tool_search` answered a query over unloaded tools with `No matching tools found`, which is an answer from the tool rather than an absent tool; and the four built-ins came back as declared tools in the same run - `read` on `AGENTS.md`, `bash` on `git status` and `systemctl`, `edit` on the settings file itself, `bash` again for the settings parse check. So the removal left both `codemode` and `tool_search` reachable, which is what this row asked for.
  - **A deviation from 3.1, written down instead of left implied.** `codemode.mode` was left at its documented default `on` rather than set to `only`. The reason is measured, not stylistic: `only` hides active built-in and extension tools from the model and lists them in the `codemode` description instead (`docs/settings.md:43`), and that hiding is what left a run with no shell at all in the window where the toggle was gone and no settings carried the selection - the run could not run `go test`, `git commit` or `systemctl`, and rows 10.1 and 10.2 of `layered-module-architecture` are built on exactly those. 3.1 stays open and is not claimed here: it asks for the settings file the deployment writes for pibot's own home, and that home does not exist on this machine yet (`ls -a ~/.pibot` returned nothing), so the `only` question is still 3.1's to answer with its own test.

## 4. The pipeline gate

- [ ] 4.1 Write the red tests for the gate before writing it: an edit to project code while no change is open is refused with a reason naming the target and the pipeline step; an edit inside an open change's scope proceeds; a measurement, a read or an answer is never refused; the pipeline's own verbs are never gated, including creating the first change.
  - Verify: the tests run against the extension module and fail on the current tree, where no gate exists.
- [ ] 4.2 Implement the gate as a tool-call guard in the project's own extension, with the refusal carrying the tool, the target and the step that opens it.
  - Verify: the 4.1 tests pass, and the repeated attempt on the same target is refused again with the same reason rather than quietly allowed.
- [ ] 4.3 Prove the gate live: one gated attempt refused, one edit inside an open change allowed, one measurement ungated.
  - Verify: the three journal lines quoted here, with timestamps, and the refused target proven unmodified.
- [ ] 4.4 Record the rule in the project's own instructions so a session reads it before it hits the gate, and name what the gate does not cover (simple tasks that change no substance).
  - Verify: the project's instruction file states the rule and the exemption, and a fresh session's first gated attempt is refused with the reason naming the instruction.

## 5. The project's own question tool

- [ ] 5.1 Write the contract tests first, mirroring what the dialog bridge already guarantees: one dialog per question, one control per option, a tap resolved by position, the answer the centre stored rather than the label displayed, the reader's refusal control carrying a named refusal, and the closing-ask machinery unchanged.
  - Verify: the tests fail against the current tree for the project's own extension (it does not exist yet) and pass unchanged for the bridge's existing behaviour.
- [ ] 5.2 Implement the question extension in `pi-extensions/` with that contract and install it into pibot's home as a local source.
  - Verify: 5.1 passes, and the deployed package list names the extension.
- [ ] 5.3 Run one live question through the daemon with the third-party question tool absent from pibot's home, and record the round trip.
  - Verify: the journal lines for the question, the tap and the stored answer, quoted with the message id, and the installed package list showing no third-party question tool.

## 6. The project's own background work

- [ ] 6.1 Scope the extension from the 1.2 parity list, and name which fan-out tools the inventory shows the project actually uses, with their measured call rates.
  - Verify: the scope here names each tool kept or dropped, with the measurement behind each drop.
- [ ] 6.2 Implement the long-running work tools - start, status, bounded output read, stop, and the retrieval of a background worker's answer - with the terminal state delivered as a durable notification, and prove a restart drains rather than silently kills.
  - Verify: tests cover each tool and the drain case, and a live window shows a task outliving the call that started it with its terminal state named.
- [ ] 6.3 Prove parity per kept tool with tests that mirror the current package's observable behaviour, and record which measurement closed each line of the parity list.
  - Verify: every kept tool in the 1.2 list has a named test, and no line of the list is marked closed without one.
- [ ] 6.4 Remove the outside background-tasks package from pibot's installed set only after 6.3 closed every kept line.
  - Verify: the removal recorded with the parity measurements that allowed it, the agent command inventory measured before and after, and the terminal-chrome refusal rate for that package's timer measured as gone.

## 7. The project's pipeline as agent tools

- [ ] 7.1 Register the pipeline's read side as agent tools with deferred exposure and a small set of direct verbs, matching how ripwire is exposed today.
  - Verify: the tool inventory the daemon's agent reports contains them, and a planning task completes reading a change's tasks and status through them without a shell call.
- [ ] 7.2 Register the pipeline's write side - creating a change, archiving a finished change, syncing specs - through the same extension, with the pipeline's own rules kept where the workflow enforces them.
  - Verify: one real proposal and one real archive completed through the tools, recorded with the change names.
- [ ] 7.3 Validate through the exposed tool and show the failure named, not only an exit code.
  - Verify: a deliberately invalid artifact produces a validation failure the agent receives as text naming what is wrong.

## 8. The borrowed web capability, with its end recorded

- [ ] 8.1 Record the exception now: the package, the capability it supplies (search and fetch), the project rule that requires research before implementation, and the row that ends it.
  - Verify: the record here and an open row that cannot be closed until the project's own tools pass the parity tests.
- [ ] 8.2 Implement the project's own search and fetch after researching how the public web behaves for an agent (rate limits, robots rules, rendering, redirect and error shapes), with tests mirroring what the borrowed tools provide.
  - Verify: the parity tests pass against real fetches recorded in this file, and the borrowed tool is still installed at that point.
- [ ] 8.3 Remove the borrowed web package from pibot's installed set once 8.2 closed, and record the measurement that allowed it.
  - Verify: the installed set names only the project's own extensions and the declared external exception that remains, with each exception carrying its own end row.

## 9. The collision and the documents

- [ ] 9.1 Write the Master's decision into the rows it re-scopes. Half of it is done: on 2026-11-04 a re-scope paragraph naming the decision, its date and this change was written at the head of section 14 of `layered-module-architecture`, and that change's new section 15 carries the rows the decision moves. What remains is the per-row pointer on 14.1-14.7 themselves and a re-read of each of those seven rows against the paragraph, so a row that the decision empties is closed or rewritten rather than left measured and open.
  - Verify: `openspec validate --strict` passes for both changes, and a grep over that file shows no requirement contradicting the kernel decision without a pointer on the row that states it.
- [ ] 9.2 Update the project's standing instructions and architecture document to the new routine: the kernel the core builds on, the two-home layout, how the daemon is rebuilt and restarted now, and which capabilities are the project's own.
  - Verify: the instruction file's commands run as written, and the documentation drift check reports no stale file or symbol reference in the files this change touched.

- [x] 9.3 Make the run close on the change, not on my own sense of having finished. The Master asked how he can hold a run to a change (2026-11-04) and picked the standing-instruction route over the two stronger levers, so what landed is: `AGENTS.md` gained the section «A run closes only when the change closes» carrying `grep -c "^- \[ \]" openspec/changes/<change>/tasks.md` as the check and the two exits (the Master says stop; a row held by something only the Master can do), and `.pi/skills/completion-criterion/SKILL.md` gained rule 1a with the same check (version 1.1.0) - which the Master then removed by name on 2026-11-04: «удали скилл, который отвечает за долгие задачи. Ты все равно его игнорируешь». The skill directory is deleted in the commit that records this row, and what remains carrying the rule is the instruction file and this change’s `agent-working-rules` delta. What the removal proves is worth keeping as a finding: a rule that only a loaded skill carries is not a rule at all - the routing decision (pi advertises the skill’s name and description and the model decides whether to read it) is exactly where such a rule is lost. This change’s `agent-working-rules` delta gained the matching requirement with three scenarios.
  - The alternatives are named so their absence is a decision and not an oversight: the bridge already sends a run-end follow-up (`internal/agent/pi/protocol.go:387` `ClosingAsk`, delivered through the follow-up queue at `internal/agent/pi/client.go:508`), so a second follow-up carrying the open-row count is available as a stronger guard later; and pi can request a continuation at a settle boundary (`docs/extensions.md:371`, `:422`), which would belong to rows 4.x and 5.x of this change rather than here.
  - No collision with `emergency-stop-for-runs` row 9, which row 11.4 lists as an editor of the same instruction file: that row edits the rebuild section, this one adds a section of its own.
  - Verify: the instruction file names the command and the two exits on its own (`AGENTS.md` line 96), `openspec validate --strict` passes for this change, and the count the check prints for this change after the row is ticked is quoted in the commit note.
## 10. Integration checks

- [ ] 10.1 Run the full gates on the final tree (`go build ./...`, `go vet ./...`, `go test ./...`, the race run over the adapter and the orchestration centre) and record the pass counts against the current baseline.
  - Verify: the counts recorded here, with no failure and no data race.
- [ ] 10.2 Run one full live cycle on the provisioned home: a code task through the pipeline (propose, apply, archive), one question, one background task, one gated refusal, one restart with the drain - and record each with its journal timestamps.
  - Verify: five journal excerpts quoted here, and the daemon's agent reported inventory matching the project's own extension set.

- [ ] 10.3 Split the two main specs that fail `openspec validate --all --strict` today, so this change's own gate can read green. Measured 2026-11-04: `spec/statusline-element-placement` (one requirement over 500 characters) and `spec/telegram-bridge` (four of them) are the only two failing items of eighteen, and both fail for the same reason - requirement text carrying examples and edge cases that belong in scenarios.
  - Verify: `openspec validate --all --strict` reports 0 failed items, and the split keeps every requirement's scenarios and every reference to them intact.

## 11. Contracts the other open changes hold here (written 2026-11-04, while reconciling the open changes)

- [ ] 11.1 Row 5.1's contract list has to carry what `stale-question-controls-and-late-callback-answers` already guarantees, because that change's open row 4.4 re-asks an unanswered question at the start of the next run. A contract narrower than what row 4.4 proved would let the project's own question tool pass tests this project already retired.
  - Verify: the contract tests name all four: position-resolved taps carried by data the reader sends, the question held in the centre rather than in the harness, the reader's own refusal control closing a held question with its answer lost, and the re-ask at the start of the next run.
- [ ] 11.2 Row 6.2 emits the handle `background-work-visibility` rows 1.4 and 2.4 match a result to, and that handle has to survive a restart, because those rows report an unfinished unit as unknown rather than inventing its end.
  - Verify: the contract recorded in 6.2 names the handle's fields and where the centre stores it, and states that the handle the project's own tool emits is the one those tests read.
- [ ] 11.3 Rows 6.2 and 7.x produce tool results the reader reads, and `readable-codemode-tool-output` rows 1a-1c are the path that carries `tool_execution_end` content into the reader's messages.
  - Verify: one rendered result from each of the project's own tools quoted in the journal, or a named row in that change holding the gap open with what is missing.
- [ ] 11.4 Row 9.2 and `emergency-stop-for-runs` row 9 edit the same instruction file, the latter for the rebuild routine and the restart rows.
  - Verify: after both land the file carries one rebuild routine and one restart routine, and the row that landed second records what it kept from the other.
- [ ] 11.5 Rows 2.2 and 2.4 land before `layered-module-architecture` row 7.1 wires the composition root that owns data paths, or the paths get wired twice and 7.1 has to be reopened.
  - Verify: the order stated in both files, and 7.1's record showing it reads the paths from the configuration that carries the two homes.
- [ ] 11.6 Row 1.3 is the one place this round compares the four implementations for the concepts it moves; `goal-as-core-concept` row 1.1 cites that comparison instead of repeating it.
  - Verify: the comparison written with opencode, qwen-code, dsh and pi named with what each called the thing, and a pointer recorded in the goal change's own reconciliation section.

## Workflow follow-up

- Archive this change only after every row above is closed and the exceptions that remain (the borrowed web capability, any kept external package) each carry an open end row.
- After archiving, verify the four new capabilities landed in the main specs and that `agent-working-rules` gained the gate requirements.

## Pointers from later changes (continued)

- `carry-agent-questions-to-the-interface` carries the Master decision of 2026-11-05 that re-scopes the
  scenario "A concept is placed in the core vocabulary" in this change's `specs/pi-kernel/spec.md`: the
  kernel (pi) decides what joins the core vocabulary, by the facade entity the adapter can meet, and the other
  implementations are consulted for reference rather than being the deciding comparison. The reading of those
  implementations is still required and is still written in the row that places the concept (that change carries
  it at its row 1.1, measured 2026-11-05). The sentence "pi 's docs alone are never the whole answer - the point
  of the rule is the comparison, not one implementation 's opinion" was removed from AGENTS.md by that change,
  so this scenario is no longer satisfied by the comparison alone. Written 2026-11-05 as a pointer row, not a
  checkbox, so the count of this change is not changed by it.

- `carry-agent-questions-to-the-interface` records the dependency this change must retire: the question tool that
  reaches the reader today is `npm:@juicesharp/rpiv-ask-user-question`, and no non-test Go source in this repo
  names it (measured 2026-11-05 with `git grep -n "rpiv-ask-user-question" -- '*.go' | grep -v _test`: no hits;
  the name appears only in plan and research files, in this change, in `layered-module-architecture/research.md`
  and in the archive of `telegram-dialog-bridge`). The Go adapter therefore keeps no mapping to retire: what the
  parity rule of `specs/pibot-owned-extensions/spec.md` scenarios "The replacement reaches parity", "Parity is
  not there yet" and "Parity is measured" (lines 64-75) and design.md:66 judges is the extension side, and the
  question half is already carried without that package name. Written 2026-11-05 as a pointer row, not a
  checkbox, so the open-row count of this change is not changed by it.

- `carry-agent-questions-to-the-interface` records two Master decisions of 2026-11-05 about the outside package
  `npm:pi-blackhole` (version 0.5.16 in `~/.pi/agent/settings.json`), which this change judges for removal under
  the parity rule of `specs/pibot-owned-extensions/spec.md`:
  - **Observational memory is switched on**: `~/.pi/agent/pi-blackhole/pi-blackhole-config.json` now carries
    `"memory": true` (was `false`; 38 keys preserved, read back and compared; backup
    `pi-blackhole-config.json.bak-20261105T0816`). Measured meaning: "OM workers run (observer, reflector,
    dropper). OM content injected into compaction summaries" (vendor `docs/CONFIG.md:370-377`).
  - **The three stages stay on the session model, on purpose.** No `observerModel`, `reflectorModel` or
    `dropperModel` key is written. Candidate order in the vendor source is stage model, then stage fallbacks,
    then `config.model`, and the session model only as the last resort inside `resolveModel`
    (`src/om/runtime.ts:538-547`); `sessionFallback` stays `true`. So the workers run on
    `strata/qwen3.8-flash-next-iq3_xxs` at `http://127.0.0.1:8080/v1`, the same local server that serves the
    main run, and the vendor comments state that a session-model stage has no fallback candidate to cool down
    to. Worker triggers are `agent_start` and every `turn_end`. Budgets in force: `agentMaxTokens 8192`,
    `agentMaxTurns 8`, `observeAfterTokens 59000`, `reflectAfterTokens 100000`, pool caps 60000 and 8000.
  - **When it takes effect, measured.** No daemon restart was issued: the live child `pi` pid 3297670 is older
    than the edit and holds the old config, and the centre releases an unused session after
    `DefaultIdleWindow = 10 * time.Minute` (`internal/manager/idle.go:10`), after which the next message starts
    a fresh `pi --mode rpc` process (`internal/agent/pi/client.go:73-94`) that reads the new config. `/new` in
    the chat forces the same path.
  - **What this adds to the parity work of this change:** the OM layer (observations, reflections, the dropper
    and the `recall` tool that reads the raw session file) is now a capability the agent uses on this machine.
    Rows 1.2 and 6.x must judge an own-extension replacement against it too, not only against the question tool
    and the compaction summary. Written 2026-11-05 as a pointer row, not a checkbox: the open-row count of this
    change is unchanged by it.

  **Correction to the row above, written later the same day (2026-11-05).** The budgets it names as in force
  (`agentMaxTokens 8192`, `agentMaxTurns 8`, `observeAfterTokens 59000`, `observerChunkMaxTokens 60000`,
  `observationsPoolMaxTokens 60000`, `providerIdleTimeoutMs 0`, `workerAttemptTimeoutMs 0`) were superseded the same
  day. Read the two rows below before acting on those numbers.

- **Pointer: the blackhole config was re-tuned against the measured limits of the local inference engine
  (2026-11-05, first edit of the day).** Written 2026-11-05 as a pointer row, not a checkbox: the open-row count of
  this change is unchanged by it.
  - **Engine facts measured on this machine.** One engine process (`strata-vision`, pid 3272303) behind one front
    process on port 8080, `--max-context 262144`, `--kv int8`, `--kv-resident 32768`, `--spec 4`, vision in a separate
    process with `max_tokens: 300`; `/health` answers `max_context: 262144` and `/v1/models` answers `n_ctx: 262144`
    (`/home/brom/.local/state/strata/launch/iq3_xxs-256k.json`). pi is told `contextWindow 250000`, so pi declares
    12 144 tokens less than the engine serves (`~/.pi/agent/models.json`:28). The bridge allows `maxSessions: 8`
    (`~/.pi/agent/pibot.json`), so up to eight sessions can queue on that one slot.
  - **Keys changed, and the measured reason for each.** `providerIdleTimeoutMs` 0 to 60000 (`0` means no wrapper at
    all, `docs/CONFIG.md`:518-524); `workerAttemptTimeoutMs` 0 to 300000 (hard deadline for one worker loop,
    `docs/CONFIG.md`:534-539); `agentMaxTokens` 8192 to 3000 (vendor default); `agentMaxTurns` 8 to 4 (vendor default
    is 16); `observerChunkMaxTokens` 60000 to 40000; `reflectorInputMaxTokens` 40000 to 24000;
    `dropperInputMaxTokens` 40000 to 20000; `observationsPoolMaxTokens` 60000 to 20000, so the observation lines
    injected into a summary cost 11 % of the ~177 250-token working budget instead of 34 %;
    `observationsPoolTargetTokens` 30000 to 10000 (the key is a documented no-op and the loader resets it to
    `floor(max/2)`, `docs/CONFIG.md`:434-440); `showWorkerNotifications` true to false, because the bridge renders an
    agent-side notice as its own chat message (`internal/contract/content.go`:54-56) and routine worker toasts would
    multiply messages in a long run. 38 keys before, 38 after, same key set (read back and compared); backup
    `pi-blackhole-config.json.bak-20261105T0903`.
  - **A defect my own edit created, and its fix, measured.** After the first change the smoke test
    `pi --mode rpc` carried a blackhole warning: "observeAfterTokens (59000) exceeds observerChunkMaxTokens (24000);
    the observer cannot see a full trigger's worth of content in one batch, so each observation pass runs in multiple
    batches." `observeAfterTokens` was set to 40000 to match `observerChunkMaxTokens` 40000, and the re-run reported 0
    warning lines. Compaction settings were left alone: `compaction: "auto"`, `compactionEngine: "blackhole"`,
    `midRunCompaction: "resume"`, `compactAfterPreset: "default"`, `reflectAfterTokens 100000`,
    `retainedToolOutputMaxTokens 20000`, `recallResponseMaxChars 48000`.
  - **Restart measured.** `systemctl --user restart pibot.service` at 12:10:04 MSK: drain requested, 12:10:32
    "waiting up to 4m0s for 1 run(s) in flight", 12:10:47 "asking the agent adapter to end their turns", 12:11:17
    "giving up on chat 123456789 after 1m13.462355211s", interrupted notice sent, `Stopped` and `Started` at 12:11:18,
    new daemon pid 3320368, state `active`. No Go source changed, so no rebuild was run.

- **Pointer: the observational-memory stages now run on the session model with thinking off, measured against the
  local engine (2026-11-05, second edit).** Written 2026-11-05 as a pointer row, not a checkbox: the open-row count
  of this change is unchanged by it.
  - **What was written.** `~/.pi/agent/pi-blackhole/pi-blackhole-config.json` now carries `observerModel`,
    `reflectorModel` and `dropperModel`, each `{ "thinking": "off" }` with no `provider` and no `id`: 41 keys, the
    other 38 unchanged (read back and compared), backup `pi-blackhole-config.json.bak-20261105T0918`. Smoke test
    `pi --mode rpc` after the write: 0 warning lines.
  - **Why the shape is legal, read from the vendor source.** `OmModelConfig.thinking` accepts `off`, `minimal`, `low`,
    `medium`, `high`, `xhigh`, `max` and defaults to `low` when unset (`docs/CONFIG.md`:574-576). A thinking-only entry
    "is never tried as a model candidate - it only supplies the stage thinking level while the worker tracks the
    session model via `sessionFallback` (default `true`)" (`docs/CONFIG.md`:580, `src/om/runtime.ts`:544-545). Stage
    precedence: candidate thinking, then stage entry thinking, then `config.model.thinking`, then `low`
    (`src/om/consolidation.ts`:517-531). Reading that corrects my own report of the same day: with no model key at all
    the workers already ran at thinking `low`, not at the session level.
  - **How `off` reaches this engine.** `~/.pi/agent/models.json`:30-36 maps thinking levels for
    `qwen3.8-flash-next-iq3_xxs` with `"off": "none"`, so pi sends `reasoning_effort: "none"` to
    `http://127.0.0.1:8080/v1` (`api: "openai-completions"`, `~/.pi/agent/models.json`:20).
  - **Engine acceptance, measured by direct requests to that server.** Tiny request (`max_tokens 64`): default 2.1 s
    with `reasoning_content` of 153 characters and 40 completion tokens; `reasoning_effort: "none"` 0.3 s, no
    `reasoning_content` key at all, 2 completion tokens; `reasoning_effort: "low"` 0.9 s with 117 reasoning characters;
    `chat_template_kwargs {"thinking": false}` 0.6 s and still 126 reasoning characters, so that route does not switch
    thinking off on this engine.
  - **Worker-shaped comparison, 6 requests, order alternated, a distinct prompt per repetition, `max_tokens 300`**
    (`none`: 10.2 s, 12.0 s, 1.3 s, mean 7.8 s, 0 reasoning characters, mean 30 completion tokens; `low`: 199.4 s,
    71.3 s, 3.4 s, mean 91.4 s, mean 438 reasoning characters, mean 162 completion tokens). The direction held in all
    three pairs. The spread is wide, and the test did not separate the wait behind the main run on the single slot, so
    the means name a direction and not a budget.
  - **The workers ran, measured.**
    `~/.pi/agent/pi-blackhole/01a1aa16-7673-7683-a699-8e222923e925-pending.json`, written 12:27 MSK: observer
    `recorded`, reflector `recorded`, dropper `empty`. The 12:11 MSK copy in `...pending.stale.json` read observer
    `not_due`, reflector `skipped`, dropper `skipped`. Three `custom` session entries carried into this session at
    09:20:09, 09:22:19 and 09:27:01 UTC.
  - **What is not isolated yet.** Whether the running `pi` process re-read the thinking level after 12:18 or kept the
    value it read at its 12:11 start: not measured. What closes it: the `## Observations` and `## Reflections` blocks of
    the next deterministic compaction summary, and a run span read from the journal against today's spans (22 min 14 s,
    25 min 09 s, 25 min 17 s, 23 min 45 s). No restart was issued for this edit, and `/new` forces the fresh-process
    path if certainty is wanted now.
  - **What the switch trades.** In the same test shape, thinking off produced 0 reasoning characters and 30 completion
    tokens where thinking `low` produced 438 reasoning characters and 162 completion tokens. A shorter reflection is a
    shorter record. No measurement of the quality of that record exists yet, and this row states it as an open cost
    rather than as a win.

## Pointer row from goal-extension-carries-long-runs (2026-11-05, a pointer row, not a tick)

- This change created 'pi-extensions/', the home this change own design.md:27 decided ("A 'pi-extensions/' directory holds the project pi extensions as TypeScript modules, loaded through jiti with no compilation step"), and it declared the first local source there: 'pi-extensions/goal/'. Measured loaded set before: 'npm:pi-blackhole', 'npm:pi-background-tasks@latest', 'npm:pi-unsloth-webtools', 'npm:@juicesharp/rpiv-ask-user-question' plus the throwaway probe that row 1.1 used and row 1.2 removed. Measured loaded set after: the same four npm sources plus 'pibot/pi-extensions/goal'. Nothing was removed from the set that existed before. Measured tool inventory: unchanged - the extension registers no tool, only the '/goal' command and event handlers. Rows 2.1-2.7 of this change (the home move) own the path this source lives in, and the goal extension resolves its own state home through 'PI_CODING_AGENT_DIR' so that move needs one function change in 'pi-extensions/goal/src/state.ts', not a new decision.
