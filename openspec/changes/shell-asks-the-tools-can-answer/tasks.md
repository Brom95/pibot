# Tasks

## 1. The notice names the form when the name has the nested shape

- [ ] 1.1 `ClosingAskWithToolName` recognises the nested shape and adds the sentence about the script form, for a
      name like `tools_write`; a name without the shape (`read`, `code`) keeps the current sentence, and the empty
      name keeps the form-only sentence. Verify: `go test ./internal/agent/pi/ -run TestClosingAsk -count=1` is green,
      and the test states all three cases.
- [ ] 1.3 A query argument given at the top level instead of under `args` is refused with the place named, and
      no CLI runs. Measured 2026-11-09: `item` at the top level was ignored and the call validated the whole
      tree as if it had been asked. Verify: a wiring test in `tools/agent-extensions/openspec.wiring.test.mjs`
      passes `item` at the top level, gets a refusal naming `args`, and counts 0 CLI runs;
      `node --test tools/agent-extensions/` is green.
- [ ] 1.2 The reader's line stays the one line it is. Verify:
      `go test ./internal/ui/telegram/ -run TestCallNotExecutedNotice -count=1` is green unchanged.

## 2. The closing count comes from the tool that owns the rows

- [ ] 2.1 `AGENTS.md` "A run closes only when the change closes" asks `openspec_query` for the count (action
      `changes` for all changes, `rows` for one) and no longer names `grep -c`. Verify: `grep -n "grep -c" AGENTS.md`
      returns nothing, `grep -n "openspec_query" AGENTS.md` names that action, and the sentences of the rule that
      quote a measured number stay word for word.
- [ ] 2.2 Both spec deltas validate. Verify: `openspec_query` action `validate` with `args.item` naming
      this change returns one item, valid, quoting its own output.

## 3. The gate

- [ ] 3.1 The Go gate is green and the service carries the new text. Verify: `go test ./... -timeout 90s` green,
      `go build -o ~/.local/bin/pibot .`, `systemctl --user restart pibot.service`, `systemctl --user is-active
      pibot.service` prints `active`, and the journal line of the new start is quoted.
