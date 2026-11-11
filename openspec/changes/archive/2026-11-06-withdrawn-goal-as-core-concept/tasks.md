# Tasks

> WITHDRAWN 2026-11-06. This direction is cancelled, not implemented: goal never became a core concept of this project, and the continuation prompt it planned to issue through the prompt queue is the mechanism that kept a stopped chat running. The reader ruled it the
> same day (Master: "не надо goal и вообще не надо плагинов, удали их все и отмени связанные с ними changes";
> "тащить pi прям в проект тоже больше не нужды, можем работать с глобальным"). The direction now lives in
> pibot-wraps-the-global-pi. Its task rows below are left exactly as they were written - open, unticked, not to be
> implemented. The change is kept in the archive because the measurements inside it cannot be redone.

Implementation is gated on `layered-module-architecture` being archived: these rows name state that lives in
packages that change is still moving.

## 1. Vocabulary

- [ ] 1.1 Add the goal concept names to the shared vocabulary the guard checks: goal, objective, goal status,
  pause reason, evidence, blocker, budget, focus, goal directive, goal step.
  - Verify: the vocabulary test accepts the new names and still refuses a foreign plugin name; the OpenSpec
    task concept and a goal step stay separately named.

## 2. Goal state in the centre

- [ ] 2.1 Hold goal state as centre state: objective, status, revision, focus, budgets, evidence, blocker.
  - Verify: red test first — creating a goal from a conversation request produces state with objective, active
    status and revision, and exactly one focused goal when two exist.
- [ ] 2.2 Guard closure: achieved requires recorded evidence, unmet requires a named blocker, and a refusal
  names the missing piece.
  - Verify: red test first for each of the three outcomes, including that a refused closure leaves the goal
    open and a closed goal cannot be resumed.
- [ ] 2.3 Implement pause reasons: waits-for-the-person, no-progress, budget-spent, aborted.
  - Verify: an unrelated message does not resume a waits-for-the-person goal; an answer that clears the named
    wait does; a pause stops continuation.

## 3. Continuation

- [x] 3.1 ANNULLED 2026-11-06 (row closed as annulled, not implemented). Issue one continuation prompt through the
  existing prompt queue when the agent goes idle and the
  focused goal is active, and say in the chat that the system is continuing on its own.
  - Verify: red test first against the idle signal the bus already carries; the conversation records the
    continuation as its own report block.
  - ANNULLED 2026-11-06 by `goal-rides-the-agent-loop`, at the Master's instruction («goal надо переделать с внешнего
    надзора, на замещение/расширение встроенного agent loop»). A prompt the centre issues for a goal is external
    supervision under another name, and the message it leaves in the queue survives the reader's stop, so a stopped
    goal comes back. The continuation is asked at the kernel's own settle boundary by the extension that extends the
    loop, and the report block the reader is told with stays. What this row still owns is that report block.
- [ ] 3.2 Add the no-progress guard and the budget wrap-up.
  - Verify: repeated continuation without substantive work pauses the goal; a spent budget produces a wrap-up
    naming what remains, then closes or pauses.

## 4. Persistence and turn presentation

- [ ] 4.1 Write state and an append-only event history under this project's state directory, owner-only, with
  trigger records that carry no objective, step, contract, budget or policy text.
  - Verify: restart restores the same goal, status, revision and focus; history names every state change.
- [ ] 4.2 Present the goal block to the agent at the start of each turn.
  - Verify: a compacted conversation still receives the goal state; the block is not remembered only inside
    the transcript.
  - Shape changed 2026-11-06 by `goal-rides-the-agent-loop`: the block reaches the turn as an entry of the run, not
    displayed to the chat (the Master the same morning: «слать goal не явным, чтобы для пользователя задачи просто
    работали столько, сколько надо»). What this row owns is unchanged and still owed: a compacted conversation and a
    restarted one both still get the goal state, and the state is not remembered only inside the transcript.

## 5. Adapter recognition

- [ ] 5.1 Carry the intent-keyed goal dictionary in the pi adapter and classify foreign interactions by the
  goal slot they would change; report what cannot be classified as unmapped.
  - Verify: two differently named interactions for the same slot produce the same core action; an unplaceable
    interaction changes nothing and is named as unmapped in the log.
- [ ] 5.2 Deliver a guard refusal back to the agent as a named refusal.
  - Verify: an agent-side closure claim without evidence comes back named, and the chat is not told the goal
    was achieved.
- [ ] 5.3 Prove goal behaviour works with no harness goal facility present.
  - Verify: with the adapter's goal dictionary empty, conversation commands still create, hold, pause, resume
    and close a goal.

## 6. Visibility

- [ ] 6.1 Carry the goal indicator on agent messages while a goal is open, on the existing statusline
  mechanism, and show nothing when no goal is open.
  - Verify: red test first; the agent's own text is unchanged by the indicator.
- [ ] 6.2 Deliver goal state changes as their own report blocks, and make goal controls answerable while a run
  is standing, with a late answer naming that the goal it aimed at no longer stands.
  - Verify: red test first for the standing-run case and for the late answer; a goal report never displaces an
    open question's controls or a run's answer.

## 7. Finish

- [ ] 7.1 Rebuild and restart the daemon directly (`go build -o ~/.local/bin/pibot .`, `systemctl --user restart pibot.service`, journal read afterwards) and verify the live behaviour end to end: a goal created from the conversation
  survives a restart, shows its indicator, pauses on an unanswered question, continues on idle with the
  continuation named in the chat, and closes only with evidence.
  - Verify: recorded evidence in this file — journal lines with timestamps, the installed binary named, and the
    test that covers each claim.
- [ ] 7.2 Run `go build ./...`, `go vet ./...` and `go test ./...` plus `openspec validate --strict` on the
  final tree and record the pass counts against the baseline.
- [x] 7.3 Record what the goal plugin is still used for, if anything, and that no requirement here depends on
  it.
  - **Recorded, because the question stopped being hypothetical.** On 2026-11-04 the Master ordered the plugin
    out («Удали плагин goal»), and `pi remove npm:pi-goal-x` answered `Removed npm:pi-goal-x`. What it had been
    used for on this machine: the goal tools the agent could call, a persistent goal widget in the terminal
    (`goal-state.ts:694`, `:725`, placement `aboveEditor`) and 16 of the 50 agent commands the daemon cached for
    this chat - measured `cached 50 agent command(s)` at `07:09:49` against `cached 34 agent command(s)` at
    `08:15:09`, curated hold-out 33 to 17, while the Telegram list stayed `total=29 bot=12 agent=17`, so no
    command the reader could tap went away.
  - **And the part that matters for this change: nothing here depended on it.** Every goal-named test in this
    repository builds its own fixture (`internal/pi/warm_commands_test.go`, `internal/bot/menu_declared_test.go`,
    `internal/telegram/commands_test.go`, `internal/agent/pi/showonly_test.go`), and `go test ./...` stayed green
    over 13 packages with the extension gone. 5.3 asked for proof of goal behaviour with no harness goal
    facility present - the machine now is that state, which is the environment 5.3 wanted and 7.1 has to verify
    in.

## 8. Reconciliation with `pi-kernel-and-own-extension-set` (written 2026-11-04)

- [x] 8.1 ANNULLED 2026-11-06 (row closed as annulled, not implemented). The Master's decision of 2026-11-04,
  recorded where it was asked: goal lives in the centre, in the shape these rows already plan, and not as a pi
  extension. The external goal package stays removed and must not return as a package.
  - Verify, as it stood before the annulment: 1.1's names land in the Go shared vocabulary, and the extension set
    `pi-kernel-and-own-extension-set` 3.1 writes into pibot's settings carries no goal package. The second half is
    still true and still checked by that row.
  - ANNULLED 2026-11-06 by `goal-rides-the-agent-loop`, at the Master's instruction: «Меняем правило, мы теперь
    ориентируемся на pi» (AGENTS.md, 2026-11-05) and «goal надо переделать с внешнего надзора, на замещение/расширение
    встроенного agent loop» (2026-11-06). pi is the kernel, the agent loop it runs is the owner of the continuation,
    and the goal lives in the extension that extends that loop. What 8.1 forbade stays forbidden: goal does not come
    back as somebody else's package - it is this repository's own extension at
    `pi-extensions/goal/extensions/goal.ts`, listed in `~/.pi/agent/settings.json` under the project path.
- [ ] 8.2 Row 1.1 places goal names in the shared vocabulary. `pi-kernel-and-own-extension-set` 1.3 is the row that compares the four implementations for the concepts this round of work places.
  - Verify: 1.1 cites that comparison instead of repeating it, and the comparison names opencode, qwen-code, dsh and pi with what each called the thing.
- [ ] 8.3 Row 4.1 writes goal state and an append-only event history under "this project's state directory", owner-only. `pi-kernel-and-own-extension-set` 2.2 moves that directory under `~/.pibot/bot`.
  - Verify: 4.1's test asserts the goal state and its history resolve there, with the owner-only permission it promises today.
- [ ] 8.4 Row 7.1 verifies the live behaviour after a reinstall, and row 5.3 needs a machine with no harness goal facility - which is what this machine is since the package was removed.
  - Verify: 7.1's record names the home it ran in, the kernel version it ran, the binary revision, and the absence of any goal facility in that home.


## Pointers from later changes

- `carry-agent-questions-to-the-interface` re-uses the recognition shape this change writes for a goal interaction (its design D3: classify by the slot the interaction changes). It applies that shape to a question interaction, in its own mapping and under its own names: neither change recognises the other concept. The Master stated the kernel-level meaning of the goal concept on 2026-11-05 — the system knows a goal exists and can operate on it between the layers. Written 2026-11-05. Written as prose rows so the checkbox count of this change is not changed by a pointer.

## Pointer from a later change

- `carry-agent-questions-to-the-interface` row 1.1 read a second implementation that carries a goal between its
  layers, measured 2026-11-05 from `QwenLM/qwen-code` at `main` (`docs/users/features/goals.md`): "A Goal
  keeps Qwen Code working across turns until a stated condition is met", set with `/goal <condition>`, and
  "when the model proposes that the objective is complete or blocked, an independent verifier judges that
  proposal from the most recent part of the Goal's transcript"; the session stops when the verifier accepts, or
  when the Goal is paused, cleared, or stopped by a limit; `/goal-draft` writes the objective first and
  `model.goalTokenBudget` bounds what it may spend. Written 2026-11-05 as a pointer row, not a checkbox, so the
  count of this change is not changed by it.

## Pointer rows from goal-extension-carries-long-runs (2026-11-05, no row of this change is ticked by them)

- The completion criterion of a long task now lives in the pibot-owned pi extension at 'pi-extensions/goal/', on the Master decision of 2026-11-05 that the extension owns it fully. The gate at the head of this file (lines 3-4, implementation gated on 'layered-module-architecture') no longer binds that half of this plan: no goal state of that extension sits in a package that change is moving, and 'goal-extension-carries-long-runs' edits no Go source at all.
- Rows 2.1, 2.2 and 2.3 of this change stay open and stay gated exactly as they were written. What they still own is unchanged: the goal concept in centre vocabulary, its guard row and the centre state. The extension owns the live goal, its state file, its budgets and its closure guard.
- Rows 3.1, 3.2 and 4.2 name behaviour the extension now implements: the goal block presented to the agent, the continuation of an open goal, and the closure guard. Each of those rows still owns the centre-side shape it names, and none of them is closed by the extension landing first. What each one now has to answer changes: the question is no longer whether the behaviour exists, it is whether the centre names it or the extension does, on the pi facade rule of 2026-11-05. pi exposes no goal facade, and a search of pi own docs found a goal only as a section of its compaction summary format ('goal-extension-carries-long-runs' design.md, Context and D1).
- The reference reading that places the concept is recorded in 'goal-extension-carries-long-runs' design.md section D8 (opencode goal plugin, DraconDev/opencode-auto-continue, dsh with "no goal concept found", pi, npm:pi-blackhole), and its measured landing is in that change own tasks.md section 10.
- **The automatic limits are out of the goal concept, by the Master decision of 2026-11-05, and the spec delta of this change was amended for it.** The Master wrote «Надо убрать лимиты и дать возможность агенту запускать цель самостоятельно» (reader message 12:09 UTC). `goal-extension-carries-long-runs` row 6.5 carries the decision and its measurements, and design.md D7 of that change states it. What changed in this change own artifact: `specs/goal-lifecycle/spec.md` requirement "Continue an active goal when the agent goes idle" no longer states that repeating continuation without progress MUST pause a goal, and no longer states a budget that MUST be spent; it now states that no automatic progress limit or turn limit stops a goal, and that only a reader act, a closure act, an aborted run or a limit a person set stops one. The two scenarios are renamed "No automatic limit stops an active goal" and "A limit a person set runs out". Rows 5 (budget) and 6 (no-progress) of section 4 of this change, if they are ever applied, inherit that shape: they build the doors a person can close, not an automatic ceiling.

- **The agent can open a goal itself, and that is a concept this change has to map.** `goal-extension-carries-long-runs` row 5.6 landed the route (an objective named in the agent own answer, read at the turn boundary, opening one goal only while none is open) and its design D11 records the route not taken - an agent-callable goal tool - together with the reading of four opencode goal plugins, all of which take the objective from a person typed `/goal`. No implementation found there lets the agent set the objective. Row 4 of this change (the concept the centre maps) has to carry "who opened the goal" as a value it can hold, because a goal the agent opened and a goal the reader opened are not the same thing to show.
- **A question the agent put to the reader is a wait a goal can name by itself, and the handle is a `pi` own facade.** `goal-extension-carries-long-runs` row 5.3 landed it, and design D12 of that change names the handle: in this host a question is a registered tool (`ask_user_question`, registered by `@juicesharp/rpiv-ask-user-question` at `ask-user-question.ts`:476, name constant at `:86`), and `pi` gives every extension the `tool_call` and `tool_result` events. The centre holds nothing about that tool and no Go source changed. What row 4 of this change has to carry: the wait a goal names can arrive through three routes - a reader act, a marker the agent wrote, or a question the agent asked - and `waitSource` is the value that tells them apart. The Master ruled on 2026-11-05, through the bridge, on the finding this pointer first reported: "Keep the goal paused" - a refusal is not an answer, so a question that ends with no answer holds the pause (row 5.7 of `goal-extension-carries-long-runs`, measured both ways at 12:37 UTC, and the scenario "The person refuses the question" now sits in `specs/goal-lifecycle/spec.md` of this change).
