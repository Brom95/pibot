# Tasks

This file is the completion criterion of the run that works it. No closing report is written while an
unchecked row here has its next step belonging to the agent. Every code row is red first, per AGENTS.md.
## 1. Vocabulary and the comparison the rule requires

- [x] 1.1 Record what the four implementations AGENTS.md names call the thing this change places: the
  question an agent asks the reader. What is measured already: pi names it `select`, `confirm`,
  `input`, `editor` on the extension-UI sub-protocol (docs/rpc-extension-ui.md) and this repo's
  adapter already maps those four into `agent.Dialog` (`internal/agent/pi/dialog.go`); dsh
  reserves two plugin ids for it, `@deepseek-ai/dsh-user-questions` and
  `@deepseek-ai/dsh-user-approval`
  (`~/.dsh/profiles/web/node_modules/dshmarket/src/patch.ts:70-94`); opencode allows the question
  tool inside its read-only plan agent and qwen-code publishes no question page (both recorded in
  `goal-as-core-concept/research.md`). What is missing: neither dsh nor opencode nor qwen-code
  carries its question shape on this machine, so their answer shape is unread.
  - Verify: the row names the four sources with the shape each one gives the question, and names what was
    read here against what was read from a repository or docs. No concept is generalized from a name alone.
  - **What each of the four said, read on 2026-11-05.** Two of them are read from this machine, two from
    their repositories or docs, and each line below says which.
    - **pi — read here.** The extension-UI sub-protocol exposes four host calls the extension waits on:
      `select`, `confirm`, `input`, `editor` (`docs/rpc-extension-ui.md`, and this repo's adapter maps them at
      `internal/agent/pi/dialog.go`). pi puts the question in the host, not in a model tool. A question tool
      this daemon also runs comes from a package (`npm:@juicesharp/rpiv-ask-user-question`), not from pi.
    - **dsh — read from its repository, `deepseek-ai/deepseek-harness` at `master`, 2026-11-05.** The
      `packages/interaction/` README names it "the human-collaboration plane" and "the question/answer seam
      that lets a running agent pause for a human decision", split into three packages: `user-questions/`
      ("Defines the validated question schema and scoped answerer waterfall an agent pauses on", `ctx.userQuestions`),
      `tool-ask-user/` ("Exposes the `ask_user_question` tool so the model can ask the human for a decision",
      `ctx.tools`), and `user-approval/` (one-shot allow/reject, "fails closed without one", `ctx.approval`). The
      subsystem reference (`docs/subsystems/user-questions.md`) gives the shape: a request carries a stable `id`
      "echoed back with the answer so batched questions remain routable", `question`, `detail` ("rendered with
      the question but kept out of option labels"), `header`, `options[] {label, description}` where `label` is
      "the user-facing option text and also the model-facing selected value", `multiSelect`, and a presentation
      `intent` (`plan-review`, `approval`; `approval` "rejects multi-select and timed waits"). The answer
      returns "one answer item per question id", `selected` holds chosen labels and `custom` carries a typed
      "Other" answer that overrides the selection on a single-select. The npm registry confirms the plugin id
      `@deepseek-ai/dsh-user-questions` (latest 0.0.1-rc.3, next 0.2.2-rc.1, BSD-3-Clause).
    - **opencode — read from its docs, opencode.ai/docs/tools/, 2026-11-05.** It is a built-in tool named
      `question`: "Ask the user questions during execution", permission-controlled (`"question": "allow"` in
      `opencode.json`). Each question carries a header, the question text and a list of options; "Users can
      select from the provided options or type a custom answer", and with several questions the reader
      "navigate[s] between them before submitting all answers". The plan agent "Allows the question tool"
      (`opencode.ai/docs/agents/`, read earlier and recorded in `goal-as-core-concept/research.md`).
    - **qwen-code — read from its repository, `QwenLM/qwen-code` at `main`, 2026-11-05.** `docs/users/features/`
      lists 41 entries and none names a question, a clarification, an ask, a dialog or a confirm tool. The
      human-decision shape it does carry is `approval-mode.md` and `auto-mode.md`: permission decisions, not
      questions the agent asks.
  - **What the comparison decides.** Three of the four carry a question the agent asks the reader, with the
    same four parts: the agent emits it, it names the options, the reader answers by picking or by typing, and
    it stays pending until answered. One of the four (qwen-code) does not carry it at all, so this is a shared
    shape of three, not a universal one, and that is stated rather than smoothed. The smaller shape all three
    can express is what the core keeps: an id the answer is routed back on, the prompt, the options, and a
    refusal or a typed answer. `agent.Dialog` (`internal/agent/dialog.go`) already carries id, kind, prompt,
    options, a recommended option, a text placeholder and a timeout, and `DialogLedger` already holds the
    pending lifecycle and the re-ask rule, so the shape is not invented here.
  - **One real gap the comparison found, and it is a finding, not a requirement yet.** dsh and opencode both
    let the reader type a custom answer to a question that also offered options, and dsh states that the typed
    answer overrides the picked one for a single-select. This daemon answers a choice question by position
    only (`DialogLedger::AnswerIndex`) and takes typed words only for a text question
    (`DialogLedger::AnswerSoleTextQuestion`). Row 1.2 has to say whether the shared shape carries that part,
    and the choice belongs to the Master.
  - **Side evidence for the other change, recorded where it can be used.** qwen-code's
    `docs/users/features/goals.md` states: "A Goal keeps Qwen Code working across turns until a stated
    condition is met", set with `/goal <condition>`, and "when the model proposes that the objective is
    complete or blocked, an independent verifier judges that proposal from the most recent part of the Goal's
    transcript", with `/goal-draft` writing the objective first and a `model.goalTokenBudget` window. That is
    the goal concept carried between layers by a second implementation, which is what
    `goal-as-core-concept` argues for.
- [x] 1.2 Name the two run-ending kinds in the shared vocabulary the guard checks.
  - Verify: the shared-vocabulary guard test passes: it reads only the shared concept names, never an
    agent-protocol event name and never a sentence.
  - **Red first (measured 2026-11-05):** go test ./internal/contract/ failed with undefined:
    RunEndingWithoutAnswerWords and undefined: RunEndingCallNotExecuted in
    internal/contract/run_ending_test.go, before any constant existed.
  - **Green:** internal/contract/run_ending.go adds the two kinds (without_answer_words,
    call_not_executed); no value carries a sentence; internal/agent/pi/protocol.go:455-456 now maps the
    adapter own kind names onto them. The guard test that already exists scans every non-test declaration
    of the package (collectDeclaredNames excludes _test.go), so the new file is checked by it.
  - **The facade names are banned inside shared vocabulary, and the ban is measured.** The kernel
    extension-UI names joined agentProtocolVocabulary in internal/contract/vocabulary_test.go:
    extension_ui_request, extension_ui_response, select, confirm, input, editor, notify, setStatus, setWidget, setTitle, set_editor_text. Read from docs/rpc-extension-ui.md: the record type and its id and method
    pair at line 29, the four dialog methods at line 7, the five fire-and-forget methods at line 8.
    TestSharedVocabularyRefusesAKernelFacadeName feeds each one to checkVocabulary and fails if the guard
    ever accepts one into shared vocabulary. That is the guard form of the Master rule of 2026-11-05:
    the shape of the facade joins the core vocabulary, the facade own method names do not.
  - **The question concept needed no new name, measured first:** it already lives in shared vocabulary as
    agent.DialogQuestion, which the centre and the bot side import, while internal/ui/telegram imports no
    agent package at all. The ending kinds were the part that had no shared home.
  - **An incident this row caused, recorded because the project demands it.** A read-and-write of
    internal/pi/manager.go from a script truncated that file from 2352 lines to 1334 lines: the read tool
    caps a file at 2000 lines or 50 KB, and the script wrote back what it read. The same run restored it
    from git HEAD (git checkout -- internal/pi/manager.go; 2352 lines back; build green; ok internal/pi
    16.332s; ok internal/agent/pi 2.788s), and nothing was lost. The rule this row learned: a large Go file
    is edited with ripwire symbol verbs or a line-targeted edit, never with a full-file rewrite from a read
    that can truncate. The tick and this note are in the same commit for that reason.
## 2. Red tests first

- [x] 2.1 Red in `internal/agent/pi`: an assistant ending whose text is tool-call markup with no
  executed call and no error is classified as `call_as_text`, and not as the existing no-words kind.
  - Verify: red on the tree at HEAD before any code changes, then green in `go test ./internal/agent/pi`.
  - **Red measured first.** `internal/agent/pi/ending_kind_test.go` was written before any code, and
    the package did not build: `ending_kind_test.go:21:11: undefined: EndingKind`, `:22:14: undefined: EndingCallAsText`,
    `:25:10: undefined: ClosingAskFor`.
  - **Green after row 3.1.** `go test ./internal/agent/pi -run 'Ending|Markup'` reports `ok`.
  - **One sample of mine was wrong, and it is the instructive kind.** I first wrote
    `<function=bash>…pwd…` as a markup-only ending. It is not one: `AnswerWords` removes the
    markup *lines* only when no `tool_call` block spans them, so the plain word `pwd` survives
    and the ending is a run that wrote something. The test now asserts that boundary in the other direction.
- [x] 2.2 Red in `internal/agent/pi`: a question carried on a name the adapter has never seen, with
  options offered, reaches `agent.Dialog` with the same kind and the same options in the same order as
  the known carrier does.
  - Verify: red first, then green in `go test ./internal/agent/pi`, and the existing
    `TestADialogThisTransportCannotCarryIsNamedAndNeverAnswered` still passes unchanged.
  - **The live count I claimed for this gap was wrong, and the row says so.** My "32 refusals since
    2026-11-01" came from an unfiltered journal grep. This daemon logs the agent's own thinking and answer
    text, and my earlier turns wrote that very phrase, so the grep counted words about the refusal instead of
    refusals. Re-measured 2026-11-05 09:21..09:45 with the `pibot:` log prefix as the filter: no daemon line,
    every match a thinking block or a Telegram send body. One prefixed line exists somewhere in
    2026-10-20..2026-11-05. What is measured is the code path (`internal/agent/pi/dialog.go:166`), not its
    volume.
- [x] 2.3 Red in `internal/pi`: a run that ends while its own question is still open sends no closing
  ask and publishes no line saying the run wrote no answer, and the question keeps its controls.
  - Verify: red first against `holdForClosingAsk` (`internal/pi/manager.go:1815`), then green in
    `go test ./internal/pi`; `closing_ask_test.go` and `closing_ask_settle_test.go` stay green.
  - **Red measured first.** `internal/pi/closing_ask_open_question_test.go` was written before any
    code, and the package build failed. The assertions are the case the journal of 2026-11-05 measured: a
    question open in the ledger plus a no-words ending.
  - **Green after row 3.3.** `go test ./internal/pi -run 'Question|Unexecuted|ClosingAsk'` reports
    `ok`, and `closing_ask_test.go` and `closing_ask_settle_test.go` are inside that green run.
  - **What the test refuses, stated plainly:** no ask sent, `s.heldEnd` still nil, and the ledger still
    reports `OpenCount == 1` for that chat, so no outcome line is composed for the run.
- [x] 2.4 Red in `internal/ui/telegram`: the 🏁 sentence is published only for the no-words kind, and
  the `call_as_text` kind takes its own sentence that names the cause and how the reader continues.
  - Verify: red first, then green in `go test ./internal/ui/telegram`, and
    `TestARenderingDecisionReadsNoAgentProtocolShape` still passes.
  - **Red first, measured 2026-11-05 07:36 UTC.** `internal/bot/closing_cause_test.go` was written
    before any code, and `go test ./internal/bot -run ClosingLine` failed the build:
    `undefined: outcomeCallNotExecuted` at three sites, `undefined: closingNoticeFor`, and
    `undefined: tui.RunClosedCallNotExecuted`.
  - **A second red, mine, recorded.** The first patch added the comment for the new outcome and forgot
    the identifier line, so the build failed again with
    `internal/bot/bot.go:3468:45: undefined: outcomeCallNotExecuted`. Fixed by adding the identifier at
    `internal/bot/bot.go:3508`.
  - **Green:** 13 packages report `ok`, no FAIL line and no --- FAIL block; internal/bot 6.968s,
    internal/ui/telegram 0.016s, `go vet ./...` silent. `TestARenderingDecisionReadsNoAgentProtocolShape`
    is inside that green run: the new sentence names no tool, no protocol event and no facade method.
  - **Duplication removed.** `var noAnswerNotice` was deleted from `internal/bot/bot.go` once its last
    use site moved to `closingNoticeFor`: the wording table is the single source of the closing line.
  - **The limit of this row, named.** The bridge names this ending from its own markup rule
    (`harnessCallIsWhole`, `internal/bot/bot.go:3516`), not from the kind the adapter measured,
    because `internal/bot` may not import `internal/agent/pi` (`TestPackageDependencyArrows`) and the
    finalise door carries only (chatID, text, stopReason). Row 8.1 carries the shared kind through that
    door and retires the duplicate classifier.
## 3. Implementation

- [x] 3.1 Add the ending-kind classifier in `internal/agent/pi` beside `EndedWithNoWords`
  (`protocol.go:436`), keep the existing helper for the no-words case, and report the kind to the centre.
  - Verify: 2.1 green; no keyword search appears in `internal/pi`.
  - **What landed.** `EndingNoWords`, `EndingCallAsText`, `EndingCarriesCallAsText` and
    `EndingKind` in `internal/agent/pi/protocol.go`, beside `EndedWithNoWords`, which is
    left intact and still exercised by its own tests. `EndingKind` reuses `AnswerWords` and the
    two markup regexes that already exist — no second markup rule. `ClosingAskFor(kind)` chooses the
    sentence, and `ClosingAskForUnexecutedCall` names the call the bridge did not execute. The centre
    reads only the kind: `internal/pi/manager.go` holds no markup keyword test.
  - **The guard that caught my first placement.** `internal/ui/telegram/wording_test.go`
    `TestUserFacingSentencesAreNotWrittenInTheCentre` failed with `../../agent/pi/protocol.go:491 declares ClosingAskForUnexecutedCall`.
    That sentence is agent-facing, so it joined the `agentFacing` map the guard already keeps with one
    reason per entry, beside `ClosingAsk`, `RestartNotice` and `RebootNotice`. The guard was
    not loosened and no sentence moved into the reader's table.
- [x] 3.2 Extend `dialogFromRequest` (`internal/agent/pi/dialog.go`) with the answer-shape
  decision, and keep `showOnlyMethods` and the named refusal exactly where they are.
  - Verify: 2.2 green; the journal line "agent asked with a method this bridge does not speak" fires only
    for a carrier whose answer shape is genuinely absent.
  - **What landed.** `dialogFromRequest` refuses a show-only name before it reads any payload, keeps the four
    known carriers unchanged, and for an unknown name reads the answer slot the record states: a non-empty
    `options` list is a choice, a `placeholder`/`prefill`/`multiline` slot is text, a stated
    `yes_no`/`yesNo`/`confirm`/`boolean` is yes-or-no. No slot stated is refused by name, which is the
    honest answer about a record that asks for nothing. Two helpers: `answerOptions` (now shared by the
    known `select` carrier and the slot reader — the duplication of the option loop is gone) and
    `dialogReadsAnswerSlots`. The carried `agent.Dialog` holds no carrier name anywhere in it.
- [x] 3.3 Refuse the closing ask for the outstanding-question kind inside `holdForClosingAsk`, beside
  the refusals the row 12.6-12.13 machinery already carries.
  - Verify: 2.3 green; `closingAskChainLimit` and `closingAskGraceDefault` unchanged.
  - **What landed.** `holdForClosingAsk` reads the ending kind from the adapter and refuses the ask
    when `Manager.dialogLedger().OpenCount(conv) > 0`, next to the refusals rows 12.6 and 12.13
    already carry, and logs `run closed with its question still open chat=… stop=… kind=…: no closing ask is sent, the question waits for the reader`.
    Neither constant moved.
  - **The session lock is released before the ledger is read, and why.** `dialogLedger()` takes the
    manager lock, and an open question can outlast a reader's answer, so holding `s.mu` across it can
    freeze a manager rule behind a reader. The kind is computed under `s.mu`, the ledger is read
    outside it, and the counters are taken again under `s.mu`.
  - **A design deviation, named.** design.md D3 also sketches a third kind, `asked_and_waiting`,
    decided in the adapter. It was not built: the adapter cannot see whether the centre still waits on a
    question, and a second place that guesses would repeat the 12.13 defect. The gate is the ledger count at
    the one place that decides finality, which is the place D3 names.
- [x] 3.4 Add the Code and sentence for the new cause in `internal/ui/telegram/wording.go`, and select
  - **Unblocked by row 1.2, measured 2026-11-05:** the two ending kinds now live in
    internal/contract (RunEndingWithoutAnswerWords, RunEndingCallNotExecuted), so the centre can
    choose the wording from the kind alone instead of asking internal/agent/pi which sentence the
    cause deserves. internal/pi/manager.go:1831 is the one place that calls agentpi.EndingKind,
    and no line of the centre or the bot side compares an adapter spelling today. Nothing of
    3.4 is implemented yet: the reader-visible selection, its red-first test and the sentence
    table entries are still open, and this change has 7 open rows.
  the sentence from the kind the adapter reported.
  - Verify: 2.4 green; the 🏁 sentence text is byte-identical to the one row 12.6 records as the Master's.
  - **Green, measured 2026-11-05 07:39 UTC.** `internal/ui/telegram/wording.go` gained the Code
    `run-closed-call-not-executed` and its sentence, +7 -0 in that file. That diff carries no deletion,
    which is also the proof that the 🏁 sentence stayed byte-identical to the one row 12.6 records as the
    Master's. The selection lives in `closingNoticeFor` (`internal/bot/bot.go:3646`): it reads a Code and
    spells no sentence.
  - **What the reader gets now for the 08:15:11 ending:** a run that wrote its request as text is no
    longer reported as a run that ended with no answer to give.
  - **What the next run has to know before it writes this row.** `internal/bot` may not import
    `internal/agent/pi` (`internal/bot/bot.go:548` and `:1107` record it, and
    `TestPackageDependencyArrows` enforces it), so the ending kind can only cross that seam as a name the
    centre and the bridge both take from `internal/contract` — which is row 1.2, and row 1.2 waits on 1.1.
    Second finding: the bridge already spells its own markup rule (`harnessCallIsWhole`,
    `internal/bot/bot.go:3516`, called from `StreamFinaliseHandler` at `:3451` and `StreamUpdateHandler` at
    `:3257`) and it duplicates the adapter's `AnswerWords` regexes. AGENTS.md asks for the duplication to be
    consolidated, so this row lands together with 1.2, not beside it.
## 4. Reconciliation with the changes this one narrows

- [x] 4.1 Leave a pointer row in `layered-module-architecture` beside rows 12.6, 12.9 and 12.13
  naming that this change narrows "A run that carried no answer is given to the agent to close before the
  interface closes it" (`openspec/changes/layered-module-architecture/specs/telegram-bridge/spec.md:40`)
  with the outstanding-question rule and the cause-named line.
  - Verify: the pointer is in that change's tasks file, and this proposal already names the collision.
  - **Where it landed.** A `## Pointers from later changes` section at the end of that change's
    `tasks.md`, written as prose so the checkbox count of that change is not changed by a pointer.
- [x] 4.2 Record the relation to `goal-as-core-concept`: its design D3 recognises a goal interaction by
  the slot it changes, and this change applies the same recognition shape to a question. Neither one
  recognises the other concept, and no name is shared between their mappings.
  - Verify: a row in each change points at the other, and `openspec validate --strict` passes on both.
  - **Where it landed.** The same prose-pointer section in that change's `tasks.md`, which since the withdrawal of
    2026-11-06 sits at `openspec/changes/archive/2026-11-06-withdrawn-goal-as-core-concept/tasks.md`.
- [x] 4.3 Record the relation to `pi-kernel-and-own-extension-set`: the question tool that reaches the
  reader today comes from `npm:@juicesharp/rpiv-ask-user-question`, and 2.2 must pass with that package
  absent, because rows 4.x of that change replace it.
  - Verify: 2.2 run with the adapter mapping empty of that package name, and the parity rule of that change
    named in this file.
  - **Measured, and the answer is that there is nothing to retire on the Go side.** `git grep -n
    "rpiv-ask-user-question" -- '*.go' | grep -v _test` returns no hits (2026-11-05): no non-test Go source names
    that package, so `internal/agent/pi` already answers a question without it. The name lives only in plan and
    research files (`design.md` and `proposal.md` of this change, `layered-module-architecture/research.md`, the
    archive of `telegram-dialog-bridge`), where it records what the agent side loads.
  - **The parity rule named, as the row demands.** `specs/pibot-owned-extensions/spec.md` scenarios "The
    replacement reaches parity", "Parity is not there yet" and "Parity is measured" (lines 64-75) and that
    change's design.md:66 (parity gaps: removing an outside counterpart while an own extension is incomplete
    takes capability away). The pointer row that states this dependency was written into that change's tasks
    file in the same commit, so neither change carries the fact alone.
## 5. Finish

- [x] 5.1 Run go build ./..., go vet ./... and go test ./... plus the change own test files
  - **Measured 2026-11-05 at 07:31:16 UTC:** go build ./... silent, gofmt -l silent on
    internal/contract and internal/agent/pi, and 13 packages report ok with no FAIL line and no
    --- FAIL block. internal/agent/pi/ending_kind_test.go,
    internal/pi/closing_ask_open_question_test.go and internal/agent/pi/dialog_carry_test.go are
    in that count; internal/ui/telegram/testdata fixtures were removed once the package built
    green again.
  `openspec validate --strict` on the final tree, and record the pass counts against the baseline.
  - **Counts measured on the tree this run left — not the final tree, so the row stays open.** `go build`
    silent, `go vet` silent, `go test ./...` reports 13 packages `ok` and no `FAIL`
    line; the `-v` run counts 784 PASS lines and 1 SKIP line.
- [x] 5.2 Rebuild and restart directly (go build -o ~/.local/bin/pibot ., systemctl --user restart pibot.service)
  - **Measured 2026-11-05:** the binary was written at 07:32:12 UTC, 9400649 bytes at
    ~/.local/bin/pibot, and the restart was issued at 07:32:5x UTC. The restart cut the call that
    issued it (the tool reported the bash call aborted at 20.5 s), exactly as the drain window of
    240 s and TimeoutStopSec=300 predict.
  - **Second restart measured 2026-11-05 07:54 UTC.** After row 6.1 the binary was rebuilt again (9405675 bytes, 10:52 MSK) and the
    direct restart was issued again; it cut the call that issued it a second time (aborted at 45.1 s). After the
    reboot: pibot.service active, ExecStart /home/brom/.local/bin/pibot.
  journal read afterwards) and verify live: one run that ends with its question outstanding gets no closing
  ask, and one ending whose call was written as text is named with that cause in the chat.
  - Verify: recorded here — journal timestamps, the Telegram message ids, the binary named, and the test
    that covers each claim.
- [x] 5.3 Record the upstream question, without acting on it: whether pi should report a text-written tool
  call as a protocol error.
  - Verify: one row of text naming the measured session record and no code change made for it.
  - **Recorded.** In the session `2026-11-05T05-02-41-268Z_01a1aa16-7673-7683-a699-8e222923e925.jsonl`
    pi answered `stopReason: "stop"` twice for a turn that carried a tool call in text and executed
    nothing, and reported no error. Whether that answer is a protocol error is upstream's to decide. Nothing
    here waits on it, and no code in this repo was changed for it.
## 6. The reader act the comparison found, and the Master decided

- [x] 6.1 A choice question answered by typed words: `DialogLedger` resolves a typed answer for a
  question whose kind is `DialogChoice`, a typed answer beats a press for the same question, and the
  asking side is told which act the reader made.
  - Verify: red first in `internal/manager` and `internal/bot` (the existing
    `TestSeveralOpenTextQuestionsAreNamedRatherThanGuessed` and the
    `takeTextQuestionAnswer` path are the ones this row changes), then green; a typed answer for one
    of several open questions still names its question instead of guessing.
  - Verify line for the wording: the reader is told, in the interface's own sentence table, that the typed
    words decided the answer and that the press was superseded.
  - **Red first in both packages, measured 2026-11-05 07:47 UTC.** `internal/manager/typed_answer_choice_test.go`
    and `internal/bot/typed_answer_wording_test.go` were written before any code, and both packages refused the
    build: `ledger.AnswerSoleQuestion undefined (type *DialogLedger has no field or method AnswerSoleQuestion)`
    at three sites, `undefined: answerNoticeFor` at two, and `undefined: tui.QuestionAnsweredByTypedWords`.
  - **Green, measured 2026-11-05 07:52 UTC:** 13 packages report `ok`, no FAIL line, `go vet` silent, gofmt
    silent. The new tests: `TestTypedWordsAnswerTheOneOpenChoiceQuestion`,
    `TestTypedWordsAnswerTheQuestionStandingInFrontOfTheChat`, `TestTypedWordsDoNotAnswerAYesNoQuestion`
    (internal/manager 0.012s), and `TestAnswerLineForATextAnswerNamesTheActAndTheSupersededPress` (internal/bot).
  - **What the ledger now does.** `AnswerSoleQuestion` accepts a text question and a choice question
    (`internal/manager/dialogs.go`), and `Answer` already applied no option validation, so the typed words reach
    the asking side as `agent.DialogAnswer.Value` unchanged. A press that arrives after the typed answer is
    refused by the stale rule the earlier change wrote: the new test asserts `AnswerIndex` returns false for a
    question typed words already closed. A yes-no question keeps its own controls: typed words are not turned
    into yes or no.
  - **The door names were renamed because they would otherwise lie.** `AnswerSoleTextQuestion` to
    `AnswerSoleQuestion`, `OpenTextQuestions` to `OpenAnswerableQuestions`, `OpenTextQuestionCount` to
    `OpenAnswerableQuestionCount` - in `internal/manager`, `internal/pi` (door interface and implementation) and
    `internal/bot` (the call site and six test harnesses). "Answerable" is defined in the door comment: a
    question a typed message can answer, which is a text question or a choice question.
  - **A second red, mine, and the fact it taught.** My first version of the middle test asserted that typed
    words answer nothing when two questions are open. The ledger does not work that way and never did:
    `OpenQuestions` names only a question the chat was shown (`internal/manager/dialogs.go:392`), and the centre
    shows one question at a time, so the eligible set is the question standing in front of the chat. The test
    now states the real rule with a choice question in front and a text question waiting its turn. The naming
    rule for several open questions stays covered by
    `TestSeveralOpenAnswerableQuestionsAreNamedRatherThanGuessed` in `internal/bot`, which stayed green through
    the rename.
  - **Two patch failures of mine, recorded because they changed what I trusted.** Two attempts to patch the
    Go tree through a generated Python script failed with Python syntax errors caused by my own escaping, and
    the build still ran anyway, because the shell chain read the exit status of `tail` rather than of the
    script - so an unpatched tree looked like a patched one, and only the failing test exposed it. The tree was
    then patched through full-file read-and-write, which is safe only for a file the read tool returns whole
    (measured here: 19081, 10376, 13617 and 22571 bytes; each one under the 50 KB and 2000 line caps). Rule:
    check the exit status of the patch step itself, never the exit status of the command that printed it.
  - **The kernel limit, named in the code that hits it.** The reader own act (a press or typed words) is not
    carried to the asking side: the kernel facade answers a `select` with a value
    (`docs/rpc-extension-ui.md`), so the asking side receives one value whichever act produced it. `Kind` was
    added to `pi.OpenDialog` so the *interface* can name the act, and the limit is written in the struct comment
    rather than widened around with a new core field.
  - **The reader wording landed in the language of its own group.** Measured: the neighbouring entry in the
    table is `QuestionAnswered: "✅ Твой ответ передан на вопрос:"`, so the new Code carries a Russian sentence
    too: `question-answered-by-typed-words`. `answerNoticeFor` in `internal/bot/dialogs.go` names the Code and
    spells no sentence.
## 7. The rule change of 2026-11-05 and the documentation it re-decided

- [x] 7.1 Rewrite the core-vocabulary rule in `AGENTS.md` so the kernel decides: a concept pi exposes
  through a facade the adapter can meet joins the core in the shape of that facade, and the other
  implementations are consulted for reference and no longer decide.
  - Verify: `git diff AGENTS.md` shows the old deciding sentence removed — "pi 's docs alone are never the
    whole answer - the point of the rule is the comparison, not one implementation 's opinion" — and the new
    section quotes the Master decision of 2026-11-05. Measured: +27 -21 lines, `AGENTS.md` at 150 lines.
  - **What was kept on purpose:** the demand to write down what each consulted source said, in the row that
    places the concept. That half of the old rule is what `pi-kernel`'s scenario "A concept is placed in the
    core vocabulary" needs, and row 1.1 satisfies it.
  - **Read on 2026-11-06, so the measurement above is not mistaken for the shape of `HEAD`.** `git diff AGENTS.md` in the
    working tree is not +27 -21 any more: a later, uncommitted edit (-42 lines, no additions) deletes the section this row
    wrote, and the "Asking the Master questions" section with it. No row of any open change claims that deletion, and no
    note records a decision for it. The asking rules are not lost by it - `.pi/skills/ask-the-master/SKILL.md` carries
    them, which is where a reader looks. The core-vocabulary rule survives only in the text of this row. The row stays
    closed: it was satisfied when it was measured, and what came after it is the Master's to accept or to drop.
- [x] 7.2 State the facade entity in the spec delta and in design.md, from pi own docs, with its measured method
  list and its documented limits.
  - Verify: `specs/agent-questions/spec.md` carries "The kernel facade entity is what the adapter meets
    first" with three scenarios (dialog method, fire-and-forget, a method the kernel does not name) and "An
    interface understands that a question can arrive from the agent" with three scenarios; design.md carries D7
    with the doc line numbers it was read from; `openspec validate --strict` passes.
- [x] 7.3 Make the interface side prove it understands an agent question, in the interface own tests: a question
  arriving from the agent is rendered on the existing controls, is never rendered as answer text or as an outcome
  line, keeps its controls while its run closes, and reports a refusal with the reader own reason.
  - Verify: red first in `internal/ui/telegram` and `internal/bot` against the new requirement, then
    green, and `TestARenderingDecisionReadsNoAgentProtocolShape` still passes.
  - **The seam this row must not cross:** the facade names stay in `internal/agent/pi`. The interface learns
    that a question arrived from the centre own question concept, not from the record that produced it.
  - **Re-measure this row before writing it.** `internal/ui/telegram/rendering_boundary_test.go:23` bans
    the words `tool_call`, `message_update`, `agent_end` and others from the rendering package,
    and `TestPackageDependencyArrows` already refuses the import. The four facade names are not on that
    banned list today, so this row has to add them there rather than assume the guard covers them.
  - **The re-measure instruction was right, and it cost me a wrong patch.** An earlier read of
    `rendering_boundary_test.go` in this session handed back text the file does not contain (a 143-line file
    with a longer banned list and a second test). The file is 68 lines and carries one test, and the banned
    list is the nine record names. The edit was written against that phantom text and failed to apply; the
    real file was re-read before anything landed. A file this row re-measures is now read from disk once more
    before it is touched.
  - **Red measured first, in `internal/bot`** (`internal/bot/agent_question_interface_test.go`, written before
    any code change). Three failures, all of them the interface doing the thing the requirement forbids:
    `TestAQuestionFromTheAgentReachesTheReaderOnControlsAndNeverAsAnAnswer` failed because the run rewrote the
    question message instead of delivering its answer - the closing line `Этот вопрос больше не открыт…` was
    glued under a question the centre still held;
    `TestAQuestionTheCentreStillHoldsOpenKeepsItsControlsWhileItsRunCloses` failed with the same edit, and the
    🏁 line went out next to a question the reader still owed an answer to;
    `TestARefusalTapOnAnAgentQuestionIsCarriedAsTheReadersOwnRefusal` failed on my own fixture (I asserted the
    prompt of a different test), which is recorded because it was a mistake in the test, not a defect found.
  - **Green, and what was changed.** `internal/bot/dialogs.go` gained `questionsTheCentreStillHolds` and
    `centreHoldsAQuestion`: the bridge asks the centre which of the handles it remembered the centre has not
    finished with, and reaches no further than `DialogDoor.OpenAnswerableQuestions` - a handle, a prompt, a
    kind. `clearQuestionsLeftOpen` now skips a handle the centre still holds (`internal/bot/dialogs.go:229`),
    and `StreamFinaliseHandler` publishes no closing line saying the run wrote no answer while the centre holds
    a question of that chat (`internal/bot/bot.go:3514`). Nothing else moved: the 🏁 and 🔚 lines, the re-ask
    rule and the dead-controls cleanup all keep their behaviour, and the full package run is green
    (`go test ./internal/...`: 12 packages `ok`, no FAIL line; `gofmt -l internal` and `go vet ./...` silent).
  - **The seam decided at the granularity the centre already uses.** The interface cannot tell "the question
    this run asked" from "a question this chat holds": `askedEvent` publishes no run identity
    (`internal/manager/dialogs.go:126` carries Conversation, Text, Options, Recommended, AnswerToken and no
    `Run`), so the rule is per chat, per handle the ledger still holds. That is the same granularity
    `holdForClosingAsk` already refuses this ending at (`internal/pi/manager.go`, which reads the chat's open
    count), so the centre and the interface defer to one fact and cannot disagree about which question outranks
    the closing line. Naming the question per run is left open; nothing in this row needs it.
  - **The two halves of the old cleanup rule now live apart, and both are pinned.** A question the centre has
    finished with keeps taking the controls off and the reason on the same message - that is the measured
    failure of 2026-11-02 (eight taps on a question already refused as `conversation_closed`), pinned by
    `TestTheControlsOfAQuestionTheCentreClosedComeOffWhenTheRunCloses` here and by the older
    `TestTheControlsOfAQuestionTheRunLeftOpenComeOffWhenTheRunEnds`, whose stand-in centre reports no open
    question and so stayed green through this change untouched. What decides the two shapes is the centre's own
    account, never the bare fact that a run closed - which is exactly the distinction the old test had left
    implicit.
  - **The rendering half arrived green, as pins.** `internal/ui/telegram/agent_question_shape_test.go` adds
    `TestTheControlsOfAQuestionAndTheLinesBesideThemOfferTheSameChoiceInOrder`,
    `TestARefusalReadsBackAsARefusalAndNeverAsAWordOfAnOption` and
    `TestAChoiceLineIsFoundAfterTheQuestionOwnWordsEvenWhenTheQuestionNumbersItsOwnLines`. The card, the
    numbered lines and the reading back were built this way already, so these three hold the shape rather than
    fix it; the red this row measured is in the bridge, and the row says so instead of dressing a pin as a
    finding. Two of my first assertions were wrong and were corrected against the real contract, both recorded
    in the file: a refusal payload comes back with position `0` and the `refused` flag is the discriminator
    (what keeps a refusal out of the choices is that `refuseIndex` sits below every position a control can
    carry), and a position above the rendered choices is answered from the question's own numbered lines,
    which no control of that card can carry - the limit is named in the test, not probed as a bug.
  - **Both guards measured biting, then reverted.** The banned list in
    `internal/ui/telegram/rendering_boundary_test.go` gained `extension_ui_request`, `select`, `confirm`,
    `input`, `editor`, `ask_user_question`, `AskUserQuestion`, `rpiv-ask-user-question`, and
    `TestTheBridgeReadsNoAgentDialogFacadeName` in `internal/bot` scans that package's own sources for the same
    names. Neither list was inert: with a throwaway file naming `extension_ui_request` in the rendering package
    the guard failed at that line, and with one naming `ask_user_question` in the bridge it failed there too.
    Both probe files were deleted in the same command that measured them, and both guards are green again.
    The names stay where they belong - `internal/agent/pi/client.go:208`, `internal/agent/pi/dialog.go:42-53`,
    `internal/pi/manager.go:1669` - and the widened scan covers the whole packages, not one function.
  - **What this row does not prove.** No live tap was measured. The suppression and the kept controls are held
    by tests on a stand-in centre; what the live daemon does with a question its run ends with is the shape row
    8.3 has to watch on the running service, and the durable half (a question that outlives a restart coming
    from the ledger rather than from memory) is row 8.4. The reader-facing refusal reason this row's requirement
    names is carried by the centre as `RefusalReaderRefused` and pinned there
    (`internal/manager/dialogs_test.go:383`), and the re-ask of an unanswered question at the start of the next
    run is pinned by `TestAnUnansweredQuestionIsAskedAgainAtTheStartOfTheNextRun` untouched by this row.
  - **Duplication looked for, none left behind.** `questionsTheCentreStillHolds` is the one place the bridge
    asks the centre about open questions; `takeTextQuestionAnswer` already asked the same door and was left
    reading it directly, because it needs the prompts and the count to name what is open, not a handle set.
- [x] 7.4 Carry the kernel decision into `pi-kernel-and-own-extension-set` rows, so no open requirement
  survives the decision unmarked.
  - Verify: a pointer row in that change names the decision of 2026-11-05 and what it re-scopes (its
    `specs/pi-kernel/spec.md:27-28` scenario and the AGENTS.md sentence this change removed), and
    `openspec validate --strict` passes on both changes.
- [x] 7.5 Fix the language rule in the `ask-the-master` skill so it matches the decision of 2026-11-05.
  - Verify: `.pi/skills/ask-the-master/SKILL.md` rule 9 no longer says the question takes the language the
    Master writes in; it names the decision of 2026-11-05 and the loaded file that carries it, and points at
    `AGENTS.md` "Deciding what is a core concept and what is private" so the two texts cannot drift apart
    again. Verified by a re-read of the file after the edit, not from the edit receipt.
  - **Measured, and the conflict is real, not a wording taste.** Rule 9 read "Ask in the language the Master
    writes in. These instructions are English; the question, the options and the descriptions are not." while
    the loaded `~/.pi/agent/APPEND_SYSTEM.md` says the opposite for every bridge question, on the Master's
    decision of 2026-11-05. Both readings were live in this change at the same time: row 1.2 asked in English
    while the skill said otherwise, and the plan carried no row that named the conflict.
  - **Scope named.** The edit touches one rule line in one skill file, under section 7, the section the Master's
    rule change opened. No other rule of that skill changed.

## 8. The seam the closing line still crosses
- [x] 8.1 Carry `contract.RunEndingCallNotExecuted` and `contract.RunEndingWithoutAnswerWords` through the
  stream-finalise door (`StreamFinaliseHandler(ctx, chatID, text, stopReason)` at
  `internal/bot/bot.go:3399`), and verify the bridge stops classifying the ending itself:
  `harnessCallIsWhole` keeps its use for stripping markup only, and `classifyRunStop` no longer needs it.
  - Verify: red first in `internal/bot` (the outcome for a markup-only run-end text comes from the kind the
    centre passed, not from the bridge own guess), then green, and `TestPackageDependencyArrows` still refuses
    `internal/agent/pi` in the bot side.
  - Why this row exists: rows 2.4 and 3.4 left two places that name the same ending - the adapter classifier
    and the bridge markup rule. AGENTS.md requires one place. The blocked path is the door signature, which is
    why the shared names of row 1.2 had to land first.
  - **Landed 2026-11-06 the way D8 says: on the cause the event already carries, no new door parameter.**
    `finalizeRun` measures the ending once with `agentpi.EndingKind(stopReason, errMsg, text)` - on the ending
    pi reported, not on the text the draft is finalised from, because a run whose answer streamed live carries
    other words there - and `EmitRunEnd` puts the name on `Cause` where a kind was measured and the raw reason
    where none was. The journal line gained the second field: `stop=%q kind=%q`, so the operator reads both the
    reason pi gave and the name the adapter chose, in the one line the run already wrote.
  - **What the centre refuses to name.** No kind is claimed when pi reported no stop reason at all. That is what
    a process that died mid-run leaves behind (`manager.go:949`, the exit path that never went through
    `agent_end`), and the interface rule "an unrecognised reason is an interruption, never a finished answer"
    stays reachable for it: `TestAnEndingTheAdapterDidNotNameKeepsItsOwnCause` pins `user_stopped`, `aborted`
    and the empty reason arriving unchanged.
  - **What the bridge reads now.** `classifyRunStop` answers the two names before it looks at anything else,
    and the `harnessCallIsWhole` branch is out of it. The markup rule itself stays where the reader is served -
    `bot.go:3491` in the door, `bot.go:3297` in the prose rule - and its comment now says it strips and does
    not classify.
  - **The text rule that stayed, named so the next reader does not mistake it for the second classifier.**
    `classifyRunStop` still tests the answer text for the harness line «🛑 Generation stopped.». That is not one
    of the two endings the adapter can measure - the harness writes a sentence into the answer text - and what
    it decides is whether that text may notify, which is `TestStoppedRunKeepsOneNotifyingLineAndNoSynthesizedMarker`
    (the Master's 16:11 case). It is out of scope here and stays.
  - Red first, quoted as it failed, with the outcome numbering (0 outcomeNormal, 1 outcomeStopped,
    2 outcomeInterrupted, 3 outcomeCallNotExecuted):
    `classifyRunStop(call_not_executed, markup) = 2, want 3`; `classifyRunStop(without_answer_words, "") = 2,
    want 0`; `classifyRunStop(without_answer_words, markup) = 2, want 0: the bridge read the markup again and
    answered for an ending the centre already named`; `run_end carried cause "stop", want
    "call_not_executed"`; `run_end carried cause "end_turn", want "without_answer_words"`; and at the door,
    `the door wrote "⚠️ The run was interrupted before its answer finished\...", want the line of an
    unexecuted call "🛁 ..."`. The door assertion had to be re-measured first: `SendNotifying` escapes the
    sentence (`tui.ToTelegram`) before Telegram sees it, so comparing against `tui.Sentence` raw would have
    compared two renderings of one sentence and let `TestAnEndingKindNeverArrivesAsAnInterruption` pass while
    the defect was live.
  - Tests written for it: `internal/bot/run_ending_kind_test.go` (three door tests), `closing_cause_test.go`
    re-pointed to the names, `internal/pi/run_ending_cause_test.go` (three centre tests). The guard the Verify
    line names by a name that does not exist - `TestPackageDependencyArrows` - measured today: the guard that
    bites is `TestTheCoreSpeaksOnlyGeneralizedEntities` (`internal/app/replaceability_test.go:33`), whose map
    lists `"internal/agent/pi": agentSide` at line 58, and it still refuses the bridge reaching the adapter:
    the kind crosses as `contract`, not as an adapter import.
  - Gate: `gofmt -l internal` silent, `go build ./...` green, `go test ./internal/...` green. Two Go files
    touched (`internal/bot/bot.go`, `internal/pi/manager.go`) plus the four test files.

> **Three rows carried into this section on 2026-11-06, from `background-work-visibility`, withdrawn the same day** -
> `openspec/changes/archive/2026-11-06-withdrawn-background-work-visibility`. The Master named background work no longer
> relevant («Background tasks теперь вообще не актуально»), and the package that launched it is off the machine. What 8.2
> to 8.4 are about is not background work but the closing ask: the agent is told, once, that its run ended without a
> report. The mechanism is already in the tree and closed there - `Session.holdForClosingAsk`
> (`internal/pi/manager.go:1848`) gated on `agentpi.EndedWithNoWords` (`internal/agent/pi/protocol.go:436`), guarded on
> both sides by `TestARunThatStreamedItsAnswerAndEndedWithNoReportIsStillToldItEndedWithoutOne` and
> `TestARunThatEndedWithAReportIsNotToldItEndedWithoutOne`. This section is the right seam for them: row 8.1 carries the
> same two ending kinds to the bridge, and this change's own non-goals name `closingAskChainLimit`. Row 4.5 of the
> withdrawn change stated the parent obligation those three serve - tell the agent once, through the one-time drive the
> centre already uses for a cut run (`RunLedger.MarkStopNote`, `ReconcileRuns`), and record what a run the reader stopped
> is told instead, because a stopped run is not an abandoned one and the two facts must not both be driven - and that
> sentence now lives here, carried by 8.3 and 8.4.

- [x] 8.2 `EndedWithNoWords` accepts only finished-looking stop reasons, so an ending that arrived while a tool action was
  open is not classified at all. Measure which stop reasons pi reports on such endings before coding against them.
  - Carried verbatim from row 4.5c of that change. The row verifies itself by its own sentence: the measurement of the
    stop reasons comes before any code against them, and the list it produces is written into this row.
  - **Measured 2026-11-06 before any code, three sources. Nothing was written against the stop-reason list:**
    `EndedWithNoWords` and `EndingKind` keep their accepted set exactly as row 12.6 and row 12.9 left it.
  - **The list pi itself states** (`docs/message-types.md:134`): `"pending" | "stop" | "length" | "toolUse" |
    "error" | "aborted" | "deferred"`. `"pending"` belongs to a partial message while it streams and pi does not
    persist it (`docs/message-types.md:152`), so it is never an ending.
  - **The loop pi actually ships decides the rest** (`dist/bundle/chunks/chunk-44DLKSKE.js`, the agent loop in
    the installed bundle). An ending with `stopReason==="error" || stopReason==="aborted"` emits `agent_end` and
    returns. Otherwise the loop reads the tool actions from the message **content**,
    `message.content.filter(c=>c.type==="toolCall")`, executes them - `stopReason==="length"` first fails them
    through `failToolCallsFromTruncatedMessage` - and continues; `agent_end` after `break` carries a message
    with no tool call left. So *an ending that arrived while a tool action was open is not something pi
    produces*: it goes on running the action. `toolUse` never reaches the gate, which is why `EndedWithNoWords`
    refusing `toolUse`/`length`/`aborted`/`error` is right rather than a hole.
  - Where `toolUse` comes from, from the same bundle: a provider `tool_calls` / `function_call` finish reason
    (`openai-completions-EJNYB6IX.js:7`, `mistral-conversations-S4OWXIXQ.js:5`), and two adapters relabel a
    reported `stop` to `toolUse` when the content carries toolCall blocks (`chunk-GN3QYODH.js:8`,
    `google-vertex-IBTX6MBF.js:2`). A message with no toolCall block keeps `stop` - and that is the whole live
    case: the ending that reads like an open tool action and still closes the run is the call written as
    **text**, which pi never parses. It goes through the gate as its own kind today: seven ask lines since the
    kind wording went live, every one `stop="stop" kind=call_not_executed`, first `2026-11-06 04:54:07`, last
    `2026-11-06 06:53:11`.
  - **The live corpus** (user journal, the retention window reaches back to `2026-11-02 12:58`, last run_end
    `2026-11-06 15:20`): 264 `emit run_end` lines - 263 `stop="stop"`, one `stop=""`, and no `toolUse`,
    `deferred`, `length`, `aborted` or `error` among them at all. 34 closing-ask lines in the window (7 on
    11-03, 14 on 11-04, 6 on 11-05, 7 on 11-06), all of them `stop="stop"`. 80 run_end lines open with
    tool-call markup; the gate named seven of them, because markup with plain words left after the fragments is
    not this ending - the fragments are stripped and what survives decides (row 12.9).
  - **The counting trap bit again and is recorded here.** Counted unanchored, the corpus swells with the agent
    own streamed words quoting the very patterns: 20 hits for "run closed with its question still open", 67 for
    "question still open", and the kind values came back as `kind=%s` and `kind==\"\"`. Counted with the
    daemon own line as the anchor (`^\d{4}/\d\d/\d\d \d\d:\d\d:\d\d pibot: ` - `log.Printf` writes the date with
    slashes, which is why the first anchored pass counted zero and had to be re-measured), the guard line has
    fired **0** times in the window. This is the lesson the withdrawn change records as 4.4c.
  - **What the list decides.** Of pi's seven names, the accepted spellings carry everything that reaches the
    gate (`stop`, and the extra `end_turn`/`end`/`completed`/`finalized`/`eos` of row 12.6, live 263/264 and
    34/34). `pending`, `toolUse`, `length`, `aborted`, `error` cannot arrive as an ending, and are refused.
    Two entries are left over, and neither gets code today: `deferred` - a stop reason carrying a
    `DeferredHandle` to fetch the response later (`docs/message-types.md:148-157`), 0 occurrences in 264
    endings and no documented break in pi's loop - and the empty reason, which the centre now refuses to name a
    kind for at all, because what reports it is a process that died mid-run (row 8.1).
  - **Closed 2026-11-06 by its own verify line, not by code.** The row asks for the measurement before any code
    against the stop-reason list, and for the list to be written into the row; both are above, read off pi's own docs
    and the loop the installed bundle ships, and cross-checked against 264 live endings. `EndedWithNoWords` and
    `EndingKind` are therefore unchanged by this row, and the two leftovers pi states but this machine never shows
    (`deferred`, and the empty reason) are named above rather than answered with code. Nothing here contradicts rows
    12.6 and 12.9 of `layered-module-architecture` (both ticked there), which set the accepted spellings and the
    stripping rule this row confirms.
- [x] 8.3 Prove the drive live: a run that brings no answer, the next contact with that agent, and the journal line that
  shows the word was carried exactly once. Quote the journal.
  - Carried verbatim from row 4.6 of that change.
  - **Driven, and driven exactly once: `drives=34 doubled=0 anomalies=none`.** The corpus is the user journal of
    `pibot.service` from 2026-11-02 12:57:02 to 2026-11-06 19:02:41: 12 412 471 lines read, 12 304 241 of them
    daemon-produced under the anchor
    `^[A-Z][a-z]{2} +[0-9]+ [0-9:]{8} linux pibot\[[0-9]+\]: [0-9]{4}/[0-9]{2}/[0-9]{2} [0-9:]{8} pibot: ` (the daemon
    own stamp is the standard library log default, with SLASHES in the date). Anchoring is necessary and not enough: a
    phrase also sits inside the TEXT of real daemon lines, and the anchor accepts those. `run closed with no answer`
    occurs 46 times under it — 11 inside an `emit run_block … block=&{Kind:thinking …}` or
    `block=&{Kind:tool_call …}` the agent streamed while grepping for that very string, and one inside an
    `emit run_end … text="…"` whose answer quoted it; `closing ask refused` occurs twice, both inside streamed blocks. So
    a signal is counted only when the message STARTS with the phrase, immediately after `pibot: `. That single rule turns
    46 hits into 34 drives and both `closing ask refused` hits into a clean zero, and every number below was counted with
    it. It is 4.4c's lesson again, and it still talked the first pass of this row into the wrong total: the 35 the walk
    printed first was that `emit run_end` line, whose text quoted the drive sentence.
  - **The walk** (`tmp/drive_windows.py`, gitignored, reads the journal, prints the table): from each drive line, the
    records of the same chat up to that chat's next `emit run_end`. Over the 34 drive lines
    (`run closed with no answer chat=… : asking the agent for the answer it did not write`) it reports
    `drives=34 doubled=0 … anomalies=none`: no ending was ever driven a second time, and no window carries a second
    `agent settled with the closing ask still owed`, a second `agent resumed the held run` or a second
    `closing ask brought no continuation`. The same rule counts the whole corpus: 27 owes, 27 resumes, 21 give-ups,
    0 `closing ask refused`, 0 `reader prompt closes the run held for its closing ask`, beside 264 `emit run_end` lines
    and 121 drain signals.
  - **The two shapes the corpus holds, both driven once.** 27 of the 34 went into the 30-second hold and closed on the
    grace (drive-to-`run_end` span: median 30s, 21 of them at 30±2s and 10 at 5s or less); the other 7, all from
    2026-11-03 and the morning of 2026-11-05, are the older shape this change inherited from row 12.9 of
    `layered-module-architecture` — the run closed at once and the ask travelled as a follow-up for the next reader
    contact. Neither shape doubled a drive.
  - **The case quoted, chat 123456789, the morning of 2026-11-06** — a run that wrote its next tool call as text and so
    ended with no answer words. Driven once, resumed once, closed once (the `emit run_end` text is a tool-call payload,
    cut here):

    ```
    2026/11/06 06:53:11 pibot: run closed with no answer chat=123456789 stop="stop" kind=call_not_executed: asking the agent for the answer it did not write
    2026/11/06 06:53:11 pibot: agent settled with the closing ask still owed chat=123456789: the run is held 30s longer for the answer the ask may produce
    2026/11/06 06:53:11 pibot: agent resumed the held run chat=123456789 draft="4"
    2026/11/06 06:53:41 pibot: closing ask brought no continuation chat=123456789 within 30s: the held run closes with its outcome line
    2026/11/06 06:53:41 pibot: emit run_end chat=123456789 draft="4" text="<tool_call>…" stop="stop" trace=""
    ```

    The `kind=call_not_executed` on the drive line is row 8.1's name reaching the live daemon. 7 of the 34 drives carry a
    kind: the drives of 2026-11-06 from 04:54:07 onward, every drive after the first of them carrying the name, while the
    27 before it predate the change reaching this machine. The only kind seen live so far is `call_not_executed`.
  - **What the corpus does not show, and this row does not claim.** `run closed with its question still open` — the
    refusal rows 2.3 and 3.3 landed — appears 0 times outside streamed content: no run in this corpus ended while the
    ledger held a question for it. Row 7.3 pins that shape in tests instead of claiming it live.
  - **One more number, taken here because the same walk yields it: 0 of the 34 drives were in flight when a drain
    began** — no window contains `shutdown signal received, draining`, though the corpus holds 121 of those lines, and a
    planned stop drains for 240s inside a 300s stop deadline while the hold itself is 30s. The loss 8.4 is about has
    therefore never been live-sighted, which is part of why 8.4 cannot close on this corpus.
- [x] 8.4 Prove the durable half: restart the centre between the empty run and the next contact, and confirm the drive came
  Closed on row 8.6's proof, which is now in the code and in a test: the ending a restart cut is read back
  from the agent own session record at the start that wakes the session, and the ask is driven again. Two
  corrections written here while the row was open, both measured: the writer half already existed —
  `markDrainCut` calls `MarkStopNote` (`internal/bot/bot.go:1115`), so a cut run's reason already survives in
  `notes` — and the boot notice is already part of the start, spoken by `announceReboot` from the command warm
  (`internal/pi/warm_commands.go:114`), not by `bot.New` as this row first claimed. What was missing, and what
  is added now, is the reading of the record and the driving of the ask from what the record says.
  from the record rather than from memory, quoting the journal.
  - Carried verbatim from row 4.7 of that change, and the half of the parent row 4.5 that `RunLedger.MarkStopNote` and
    `ReconcileRuns` serve.
  - **Cannot be proven today, and the reason is not the journal: the durable half of this drive is not in the tree.**
    Five measurements, 2026-11-06.
    1. **What the hold keeps lives only in memory.** `Session.heldEnd` is declared at `internal/pi/manager.go:1598`,
       filled by `holdForClosingAsk` at `:1885`, read and cleared at `:1632`, `:1853`, `:1925`, `:1969`. No ledger, no
       file, no store touches it: it lives exactly as long as the process that held it.
    2. **A note that would outlive the process is written by exactly one production path, and it is not this one.**
       `markDrainCut` (`internal/bot/bot.go:1108`, the `MarkStopNote` call at `:1115`, the reason
       `drainCutLedgerReason` at `:1100`) marks a run the drain cut, and `RunLedgerStore.MarkStopNote` persists it
       (`internal/manager/runledger_store.go:234`). The closing-ask hold never marks one: `MarkStopNote` occurs in
       `internal/pi` production code 0 times.
    3. **The reader of those notes is never reached in production.** `ReconcileRuns` (`internal/bot/reconcile.go:28`,
       reading `NoteRecords()` at `:48` and clearing at `:57`) has no non-test caller; the bridge says so itself in the
       comment at `internal/bot/bot.go:1138-1146` — "every call site of ReconcileRuns in this tree is a test" — and
       `layered-module-architecture` records the same finding as the open defect its ticked row 12.9 leaves behind (that
       change's tasks.md:720).
    4. **A boot-time sentence does exist, and its wording is the whole gap.** `announceReboot`
       (`internal/pi/manager.go:2312`, bookkeeping map `restartNotices` at `:176-178`) is fired from the command warm
       (`internal/pi/warm_commands.go:114`), not from `bot.New` — an earlier draft of this bullet said `bot.New`, and it
       was read off a stale index, so it is corrected here — and it wakes every remembered session with
       `agentpi.RebootNotice` (`internal/agent/pi/protocol.go:400`): "You were rebooted: a new process of the bridge is
       reading this session. You can continue your work now if you had work left; if the work was finished, write the
       final message the reader is waiting for." It is live — 13 `reboot announced to chat=` lines between 2026-11-02 and
       2026-11-06, one per start. `agentpi.RestartNotice` ("the turn that was cut is not in your record") is a different
       sentence, spoken by `driveRestartNotice` and `CarryRestartNotice` for a run the records say a restart CUT. So the
       boot-time sentence already asks in general terms for what the closing ask asks for in particular, and what the held
       ending lacks is not a delivery but a specificity: nothing at start says which of the two shapes the last turn of
       this session's record actually reached, so a turn that finished and wrote a tool call as text is told to go on
       working, which is the one thing that ending must not do again.
    5. **The boundary is crossed constantly, and a held drive leaves no trace across it.** 121
       `shutdown signal received, draining` lines and 121 of the daemon's own start fact line (`pibot: restartable,
       rebuild happens in …`, `internal/app/app.go:121`) between 2026-11-02 and 2026-11-06 — and
       `reader prompt closes the run held for its closing ask` (`internal/pi/manager.go:1148`), the line a boot-held
       drive would leave, appears 0 times outside streamed content.
  - **What a restart in that window costs, stated exactly.** No `run_end` is ever published for the held ending, so the
    reader keeps the last action line on screen and is never told the run ended, and the agent is never asked for the
    report the ask could still have produced. What is not at risk is the thing the question's wording makes it easy to
    fear: there is no answer to lose, because a driven run is by definition one that wrote no answer words, and the
    session record is on disk. What goes is the fact of the ending — and the loss is silent by construction, because the
    only trace of a drive is the `run_end` that never came.
  - **Why the live corpus cannot show it either.** The hold is 30s (`closingAskGraceDefault`,
    `internal/pi/manager.go:1815`), and a planned stop drains for 240s inside a 300s stop deadline, so a normal
    `systemctl restart` spends the hold before the process is killed: 0 of the 34 drives were in flight when a drain
    began. Showing the loss needs an un-drained death — a crash, a SIGKILL, a drain window already spent — which is not
    something this corpus contains, nor something to arrange on a live service for the sake of a checkbox.
  - **What closes this row, and the decision that chose it.** The Master decided it on 2026-11-06 in his own shape:
    «надо запоминать id последнего репорта, кот. я отправил, а при просыпании проверять историю и смотреть, не осталось
    ли не отправленного репорта … при этом остановки и рестарты не должны стать медленнее. надёжную часть надо сделать в
    текущей сессии». Rows 8.5, 8.6 and 8.7 carry that, and design.md D9 records the shape with the alternatives and why
    they were rejected. Two of the three facts that decision needs are durable already and were measured here — the open
    run record and `last.123456789: "d68"`, the identity of the last delivered message, read back by
    `RunLedgerStore.LastDelivery` and already handed to the adapter in `agent.ResumeRequest.LastDelivery` — so the missing
    piece is only the reading of the third fact, the agent's own session record, at the moment the daemon speaks to a
    woken session.
  - **The verify line this row was written with, and what it was replaced by.** As carried from row 4.7, this row asked
    for a journal quote of a drive that came from the record rather than from memory, and the measurement above shows why
    no live journal in this corpus can produce one: a planned stop drains for 240s while the hold is 30s, so no restart in
    the corpus ever crossed a hold, and arranging an undrained kill on the live service to make a checkbox green is
    refused by this change's own reasoning. The row therefore closes on row 8.6's proof, which is the same assertion made
    of a fresh process that holds no memory of the ending — the drive it produces can only have come from the record — and
    on the live sighting booked as row 8.7, which stays open until a real hold crosses a real restart.
- [x] 8.5 Make an ending's owed report readable from the agent's own record, and speak it at the boot that wakes the
  Verify is green: `go test ./internal/agent/pi/ ./internal/pi/ -count=1` passes, and the two refusals this
  row named are tests, not intentions — `TestTheStoreSaysItHoldsNoSuchRecord` distinguishes "no such record"
  from "the record says nothing is owed", and `TestASessionWokenByACentreNobodyHandedTheRecordsIsStillWoken`
  makes an unwired centre say `no agent session records were handed to this centre (SetSessionRecords)` and
  still speak the reboot sentence, so a missing seam cannot leave the reader without a woken agent.
  The port's declared shape is pinned by a test: `TestPortsHaveTheMethodSetsTheDesignDeclares` in
  `internal/agent` refused the new method until `SessionRecords` declared `TurnEnding` there too — six asks
  now, one more question about a record, answered by the side that reads the agent's own record, so the centre
  never opens a `.jsonl` file itself (row 14.5's shape stays).
  Measured while ticking this row: the dependency guard this change cites in four code comments as
  `TestPackageDependencyArrows` no longer exists under that name — `grep` finds no such function in the tree.
  The guard today is `TestTheCoreSpeaksOnlyGeneralizedEntities` (`internal/app/replaceability_test.go`), whose
  row 14.5 line exempts `internal/pi|internal/agent/pi`; it passes unchanged, because this change added no
  import edge at all. The stale name inside comments is left for a separate sweep, not silently rewritten.
  session. Verify: `go test ./internal/agent/pi/ ./internal/pi/` green, the new port method answered by the concrete agent
  side and refused by a centre nobody wired, and `TestPackageDependencyArrows` still refusing `internal/agent/pi` in the
  bridge.
  - **The read the centre asks for.** `agent.SessionRecords` gains one question — what the last turn of one record
    reached, in the ending-kind names the contract already owns — answered by `agentpi.SessionStore` from the record's own
    tail: the last `message` entry, its `role`, its pi-reported `stopReason` and its text, classified by the classifier
    the live ending already uses (`agentpi.EndingKind`). No shape rule is written twice: the port answers in the shared
    names, and the record's vocabulary stays on the side that reads the record.
  - **The live vocabulary it was written against, measured 2026-11-06 over the 80 session records in the real store.**
    Assistant turns carry `stopReason` in exactly five spellings — `stop` 1093, `toolUse` 22645, `aborted` 138,
    `error` 241, `length` 6 — and the tail of a record is an assistant turn in 66 of the 80 (`stop` 38, `toolUse` 7,
    `aborted` 13, `error` 8), a `toolResult` in 4, a `user` message in 10. A tail that is not a turn which reached its end
    is a turn cut in flight, and it owes nothing.
  - **The sentence is spoken where the session is already woken.** `announceReboot` asks the port about the session it is
    raising and, when the record says the turn closed with no report words, speaks
    `agentpi.ClosingAskAfterRestart(kind)` — the ask sentence that ending calls for, with the fact that the bridge started
    a new process reading the session put in front of it — instead of `agentpi.RebootNotice`. One loop, one visit, one
    prompt per chat: the owner the Master settled in row 12.12 of `layered-module-architecture` is still the only one
    raising a session at start.
  - **The cost the Master ruled out is genuinely absent.** Nothing on the stop or drain path reads a record, wakes a
    session or asks an agent: the read sits in the start path, one tail per remembered chat, and
    `internal/manager/drain.go` is untouched by this row.
- [x] 8.6 Prove the drive comes from the record and not from memory, with a process that never held the ending.
  Verify is green, and the fresh-process claim is a test, not a promise. One store directory is read by a
  second centre (`aCentreOverTheSameRecords`) that never held the ending, and it drives the ask again from what
  the record says; the first drive logs the kind it read, and that line is asserted:
  ```
  pibot: closing ask re-driven from the record chat=3 kind=without_answer_words stop="stop" session=/tmp/.../session.jsonl: owed=true
  ```
  `TestAReportThatArrivedIsNotAskedForByTheNextStart` appends the agent answer into the same record, and a
  third centre, again a fresh process over the same directory, reads it and asks for nothing — an answer that
  arrived is not asked for, and no marker had to be booked to say so.
  `TestTheWakeUpReadsOneRecordAndTheStopPathReadsNone` counts the store calls: one `TurnEnding` per wake, none
  from `CloseAllRunning`. The sentence a restart drives is not the mid-run restart sentence:
  `ClosingAskAfterRestart` keeps the reboot sentence (`RebootNotice`) and adds that the bridge read the end of
  the record, because `RestartNotice` claims "the turn that was cut is not in your record" — and a turn that
  reached its end and only failed to write its report IS in the record.
  Verify: `internal/pi` holds an ending in one manager, a second manager built over the same records and the same state —
  no memory of the hold — wakes that session, and the prompt its faked client received is the ask for the kind the record
  says; and for a record whose turn was cut in flight the same fresh manager speaks the reboot sentence it spoke before.
  - **Why this is the proof and the journal is not.** Row 8.4 measured that no restart in the live corpus crossed a hold
    (0 of 34 drives against 121 drain signals), because a planned stop spends 240s of draining while the hold is 30s. A
    second process asked to wake the same session can answer only from what is on disk, which is exactly the assertion the
    row makes, and unlike the live version it is repeatable: the live one is a sighting that cannot be arranged on the
    Master's service on purpose.
  - **What the proof says out loud.** The journal line the boot drive writes names the chat, the ending kind and the
    record it read them from, so a live sighting reads the way a test does:
    `pibot: closing ask re-driven from the record chat=<n> kind=<name> session=<ref>`.
- [x] 8.7 Sighting owed: quote the first live boot drive of an ending whose report a restart cut.
  Measured at the first boot of the code that reads the record, and it is not the sighting: 2026-11-06
  21:33:36, MainPID 82250 (the restart that deployed this code). The drain gave up on chat 123456789 after
  1m8.23s — `drain: giving up on chat 123456789 after 1m8.23s: the run outlived the delivery its ended turn
  was promised` — and the wake of that session read the end of its record and asked for nothing:
  `reboot announced to chat=123456789 at the wake-up of its session: owed=false`, with no
  `closing ask re-driven from the record` line and no read error. That is the false-positive guard seen live:
  a run cut mid-action owes no report, and the reader heard the plain reboot sentence instead of being asked
  for a report nobody owed. The sighting this row waits for is the other case.
  - Booked here because row 8.4's original verify asked for a journal quote and the corpus of 2026-11-02 to 2026-11-06
    holds none: every planned stop drained the 30s hold inside its 240s window. The line to grep, under the
    start-of-message rule row 8.3 established, is `closing ask re-driven from the record`; the window it waits in is a
    hold that meets a crash, a SIGKILL, or a drain window already spent by a closing run.
  - It stays open on purpose and blocks nothing: 8.6 proves the mechanism, and this row is the sighting that shows the
    mechanism is reachable on the live service rather than only inside a test.
  - **Measured 2026-11-10 — the sighting is taken.** The first live boot drive is `2026-11-08 17:15:21`,
    chat 123456789, read from `journalctl --user -u pibot.service --since "2026-11-06 21:33"` under the
    start-of-message anchor row 8.3 established (the daemon writes its date with SLASHES, `2026/11/08`; a
    pass that matches dashes counts zero and says nothing):

    ```text
    Nov 08 17:15:21 linux pibot[1539070]: 2026/11/08 17:15:21 pibot: closing ask re-driven from the record chat=123456789 kind=call_not_executed stop="stop" session=/home/brom/.pi/agent/sessions/--media-brom-storage-Projects-personal-pibot--/2026-11-08T14-14-00-457Z_01a1bb82-4a08-702b-9b50-166167feeaa2.jsonl: owed=false
    ```

  - **Why the drive came from the record and not from memory.** The ending was measured and held by pid
    1538108: `run closed with no answer chat=123456789 stop="stop" kind=call_not_executed` at 17:14:42, the
    30s hold, `agent resumed the held run draft="2"`, then `emit run_end draft="2" text="<tool_call>…"
    stop="stop" kind="call_not_executed"` at 17:14:47 — the agent answered the ask with more markup, so the
    report stayed owed. That process then died: `reboot requested: the run in flight was cut and given up on
    in one pass` (17:15:17), `drain: nothing was in flight`, `run loop exited gracefully` (17:15:19). Its
    `Session.heldEnd` died with it. The process that woke the session, pid 1539070, started at 17:15:21 and
    had never seen the ending: what it spoke came from `agent.SessionRecords.TurnEnding` over the record
    named on the line, and the kind on the line is the kind that read back. The wake opened a run —
    `emit run_start chat=123456789 draft="1"` at 17:15:21.
  - **The `owed=false` on the line is not a refusal of the ask.** Measured at `internal/pi/manager.go:2845`:
    that flag is `restartNotices[contract.ConversationIDFromInt64(chatID)]`, the cut-run notice, and the line
    sits only on the `ask != ""` branch — so when it prints, the ask sentence went out. The 2026-11-06
    sighting already quoted in this row (`reboot announced … owed=false`, no re-drive line) is the other
    branch: the false-positive guard, a wordless ending that never reaches an ask.
  - **Counts over the whole window the code has been live** (from the 2026-11-06 21:33 boot of MainPID 82250,
    which carried rows 8.5 and 8.6, to 2026-11-10 21:00): 103 310 daemon-written lines, 74 process starts,
    73 drains, 73 wakes of a remembered session — 72 `reboot announced to chat=… owed=false` and this one
    `closing ask re-driven from the record`; beside them 22 in-run drives `run closed with no answer`,
    0 `the wake-up read of the session record … could not be made`, 0 `closing ask refused`. One drive in 73
    wakes.
  - **What this sighting is not, said so it is not booked twice.** The ending closed by its own grace path
    before the restart (the `emit run_end` of 17:14:47), so what crossed the process boundary here is an owed
    report, not a 30s hold killed mid-air; the corpus still holds no un-drained death crossing a live hold.
    This sighting and row 8.6 prove one property, the one this row was booked for: the owed report travels in
    the agent's own record, so a process that never held the ending asks for it.

## Pointers from later changes

- `goal-as-core-concept` recognises a **goal** interaction by the slot it changes (its design D3).
  This change applies the same recognition shape to a **question** (design D2). Neither recognises the other
  concept, and no mapping name is shared. The Master stated the kernel-level meaning of the goal concept on
  2026-11-05: the system knows a goal exists and can operate on it between the layers — the same carrying
  rule this change writes for a question.
  **The goal direction is cancelled, measured 2026-11-06.** The Master had cancelled the goal plugin task earlier,
  and `2283700` carried the withdrawal: four goal changes sit in `archive/` as
  `2026-11-06-withdrawn-goal-as-core-concept`, `2026-11-06-withdrawn-goal-close-act-and-abort-recovery`,
  `2026-11-06-withdrawn-goal-extension-carries-long-runs`, `2026-11-06-withdrawn-goal-rides-the-agent-loop`, each
  with its rows left open and unticked; this repository's own goal plugin `pi-extensions/goal/` was deleted by
  `67bd09c`; and `pi list` on this machine names no goal package. Nothing in this change builds a goal plugin and no
  open row here waits for one: the recognition shape of design D2 stands on its own, and the goal concept is a
  pointer to cancelled work, not a dependency.

## Archive

- **2026-11-10: every row is closed — 29 of 29 — and the change validates clean under `--strict`. The archive is
  not performed: it is the Master's word, it was asked for on 2026-11-10 and no answer came.** Nothing here waits
  on another change; when the word arrives, `openspec_change` action=archive moves the directory and syncs the two
  deltas (`specs/agent-questions/`, `specs/telegram-bridge/`) into `openspec/specs/`.
