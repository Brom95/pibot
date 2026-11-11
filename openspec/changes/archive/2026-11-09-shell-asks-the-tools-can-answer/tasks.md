# Tasks

## 1. The notice names the form when the name has the nested shape

- [x] 1.1 `ClosingAskWithToolName` recognises the nested shape and adds the sentence about the script form, for a
      name like `tools_write`; a name without the shape (`read`, `code`) keeps the current sentence, and the empty
      name keeps the form-only sentence. Verify: `go test ./internal/agent/pi/ -run TestClosingAsk -count=1` is green,
      and the test states all three cases.
  Measured 2026-11-09: go test ./internal/agent/pi/ -run TestClosingAsk -count=1 -v: TestClosingAskNamesTheScriptFormForANestedToolName PASS (ok 0.002s). It states the three cases: tools_write must carry "inside a codemode script" and "tools.write(", tools_bash must carry "tools.bash(", and read / code / code_mode_note / tools_ must keep today's sentence with no script hint. Commit f86bd5c, renamed in 96aaf0c.
- [x] 1.3 A query argument given at the top level instead of under `args` is refused with the place named, and
      no CLI runs. Measured 2026-11-09: `item` at the top level was ignored and the call validated the whole
      tree as if it had been asked. Verify: a wiring test in `tools/agent-extensions/openspec.wiring.test.mjs`
      passes `item` at the top level, gets a refusal naming `args`, and counts 0 CLI runs;
      `node --test tools/agent-extensions/` is green.
  Measured 2026-11-09: node --test tools/agent-extensions/: 124 tests, 124 pass, 0 fail. The new wiring test 'openspec_query refuses an argument that arrived at the top level' ran (counted in the run output: 1): a top-level item is refused naming args, and f.calls.cli stays 0 so no wrong answer is reachable; the same question with args.item runs validate on one item and --all appears nowhere in argv. Commit f86bd5c.
- [x] 1.2 The reader's line stays the one line it is. Verify:
      `go test ./internal/ui/telegram/ -run TestCallNotExecutedNotice -count=1` is green unchanged.
  Measured 2026-11-09: go test ./internal/ui/telegram/ -run TestCallNotExecutedNotice -count=1: PASS (ok 0.002s), both TestCallNotExecutedNoticeNamesTheToolTheRunReachedFor and TestCallNotExecutedNoticeInventsNoTool green, file untouched by this change - the new branch lives only in ClosingAskForUnexecutedCallNamed on the agent's side. Commit f86bd5c.

## 2. The closing count comes from the tool that owns the rows

- [x] 2.1 `AGENTS.md` "A run closes only when the change closes" asks `openspec_query` for the count (action
      `changes` for all changes, `rows` for one) and no longer names `grep -c`. Verify: `grep -n "grep -c" AGENTS.md`
      returns nothing, `grep -n "openspec_query" AGENTS.md` names that action, and the sentences of the rule that
      quote a measured number stay word for word.
  Measured 2026-11-09: grep -c "grep -c" AGENTS.md -> 0; grep -c "openspec_query" AGENTS.md -> 2. The paragraph now reads: take the count from openspec_query, action changes for every active change, action rows with args.change naming one, and the number in its answer is what the report quotes. The rest of the rule, including 'quote the number instead of remembering it', is unchanged. Commit f86bd5c.
- [x] 2.2 Both spec deltas validate. Verify: `openspec_query` action `validate` with `args.item` naming
      this change returns one item, valid, quoting its own output.
  Measured 2026-11-09: openspec_query action validate with args.item "shell-asks-the-tools-can-answer": items 1, valid true, issues [], summary totals passed 1 failed 0. The first run of the same call failed with one WARNING - the run-interruption requirement was over 500 characters - and was shortened into scenarios before this measurement.

## 3. The gate

- [x] 3.1 The Go gate is green and the service carries the new text. Verify: `go test ./... -timeout 90s` green,
      `go build -o ~/.local/bin/pibot .`, `systemctl --user restart pibot.service`, `systemctl --user is-active
      pibot.service` prints `active`, and the journal line of the new start is quoted.
  Measured 2026-11-09: go test ./... -timeout 90s: 0 FAIL lines across 13 packages that carry tests. go build -o ~/.local/bin/pibot . produced the binary at 14:07:02 (9 570 079 bytes). systemctl --user restart pibot.service: is-active prints active, MainPID=2249196, ActiveEnterTimestamp Mon 2026-11-09 14:07:33 MSK. Journal of that start: '14:07:33 pibot: drain: finished, the answer being written was delivered', 'systemd[1387]: Stopped pibot.service', 'systemd[1387]: Started pibot.service'. The new tool text is live in this process: a query with item at the top level answers 'openspec_query: "item" arrived at the top level of the call; an action's own arguments belong under args, as { action: "validate", args: { item: ... } }. No command ran.'
