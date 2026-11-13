# Tasks

One row, one red test first, then the change, then the number the Verify line asked for.

## 1. The call answers what it carries

- [x] 1.1 An action and a list together come back as one answered batch.
  - Verify: a test in `tools/agent-extensions/workbench.wiring.test.mjs` calls `openspec_query` with
    `action: "changes"` and a two-question list, and asserts three headings numbered "1 of 3" to "3 of 3",
    the action's question first, the sentence naming it as the first question of the batch, and the CLI stub
    run three times; red today (two headings, no such sentence), green after. Quote the heading count and the
    CLI run count.
  - Measured 2026-11-13: tools/agent-extensions/workbench.wiring.test.mjs, test "an action and a list come back as one answered batch": red before the change (the answer held 2 headings, the call's own question absent), green now. The body starts "=== 1 of 3: changes ===", holds "=== 2 of 3: rows change=one-change ===" and "=== 3 of 3: context ===", carries the sentence "the call's own action \"changes\" ran as question 1 of the batch", details.questions = 3, and the CLI stub ran 3 times.
- [x] 1.2 A question carried twice is answered once.
  - Verify: a test asserts that a call whose action equals its first list element answers the list's count of
    headings, not one more, runs that CLI verb once, and says the question was already in the list; red first.
  - Measured 2026-11-13: Same file, test "a question carried by both the action and the list is answered once": red before (the answer carried no sentence about the dropped question), green now. The body starts "=== 1 of 2: changes ===", matches exactly 2 numbered headings (/=== \d+ of 2:/), states "already in the list, so it was asked once", details.questions = 2.
- [x] 1.3 The cap counts the call's own question too.
  - Verify: two tests - a list of `MAX_BATCH_CALLS - 1` plus an action answers `MAX_BATCH_CALLS` headings; a
    list of `MAX_BATCH_CALLS` plus a different action runs 0 commands and refuses with the count
    `MAX_BATCH_CALLS + 1` and the cap named. Red first. Quote both counts.
  - Measured 2026-11-13: Two tests in the same file, both green and both red before: "a batch at the cap plus the call's own action is refused whole..." - 16-element list plus a different action answers 0 headings, the refusal reads "batch of 17 questions is over the cap this call answers at once (16)", and the CLI stub logged 0 runs; "a batch one short of the cap plus the call's own action is answered whole" - 15 + 1 answered as 16 questions, first heading "=== 1 of 16: context ===", details.questions = 16.
- [x] 1.4 The tool states the rule where an agent reads it.
  - Verify: a test asserts one `promptGuidelines` entry of `openspec_query` says that a call carrying both an
    action and a list answers the action first; quote the entry.
  - Measured 2026-11-13: openspec_query's promptGuidelines now carries: "Several questions in one call travel as calls: a list of { action, args } answered in the order given, each under its own heading, against one root and one path. A call that carries both an action and a list answers the action first, then the list; the same question in both places runs once. A list over the cap is refused whole with the count it reached." The test matches the phrase "answers the action first"; the calls parameter description says the same in one line.

## 2. The machine

- [x] 2.1 The call shape that cost two calls is now one call.
  - Verify: in a live session after the extension is reloaded, one `openspec_query` call asking `validate`
    and `rows` in a single call returns both answers; quote its headings and its `questions` and `cliRuns`
    details, and the number of calls it took.
  - Measured 2026-11-13: Live in the reloaded pi process (pibot MainPID 2888747, started 00:42:22 MSK): ONE openspec_query call carrying action=validate with item=batch-answers-the-whole-question and calls=[{action:rows, change:batch-answers-the-whole-question}] answered both - headings "=== 1 of 2: validate item=batch-answers-the-whole-question ===" and "=== 2 of 2: rows change=batch-answers-the-whole-question ===", closing with "note: the call's own action \"validate\" ran as question 1 of the batch". It took 1 call where the session of 2026-11-13 took 3 (the shape there was validate + rows too). The details the same call carries: questions=2, cliRuns=1.
- [x] 2.2 Nothing else about the query call moved.
  - Verify: the wiring suite reports its pass and fail counts with fail 0, including the four batch tests that
    already existed and the single-question tests; `git status --porcelain` after the run lists only the files
    this change touched. Quote both counts.
  - Measured 2026-11-13: node --test tools/agent-extensions/workbench.wiring.test.mjs: 38 tests, 38 pass, 0 fail - that includes the four batch tests written before this change (headings in order, over-cap refusal, one malformed element, every read action changes no byte) and the single-question tests. The whole tools suite: 151 tests, 151 pass, 0 fail. git status --porcelain after the runs: 0 lines - no test wrote into the working tree.
