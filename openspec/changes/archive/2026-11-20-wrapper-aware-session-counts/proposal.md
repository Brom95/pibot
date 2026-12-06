# Proposal

## Why

`tools/agent-measure/session-scan.mjs` is the reading this machine's session analyses run. In a codemode-only session its planning-pair section prints, for the session being analysed: `window (the last 100 calls): 0 door calls, 0 shell readings of planning files` and `session (692 calls): 0 door calls, 0 shell readings of planning files`. Those two zeros are read as a fact about the agent's behaviour, and they are not: in that mode every call the model makes is one wrapper call, and the doors it reached for live inside the script text.

The reading that can see inside is already in the same directory: `tools/agent-measure/wrapper-call-scan.py`, whose own doc string opens - "In codemode-only mode the model is shown one tool: the wrapper script. The doors it really called ... live inside the script text, so a reading that counts the outer calls prints one bucket and concludes that the project's doors were never touched." Run against the session quoted above it answers: 701 tool calls, all of them the wrapper; 1290 door calls read out of the wrapper scripts, named by door (bash 669, edit 164, read 111, openspec_work 65, openspec_query 61, openspec_write 41, openspec_row_close 34, ast_grep_search 11); 63 of 701 scripts died, 9.0%, each shape of failure named with its count. Two numbers from the same session therefore sit ten metres apart, and the analysis quoted the wrong one.

The script's usage line is stale, and the reason is not a vanished directory - the first draft of this proposal said that, and it was wrong. `tools/measure` stands with 12 readings in it (`shell-versus-tool.mjs`, `tool-choice-probe.mjs`, `sendback-probe.mjs`, `steer-boundary-wait.py` and eight others) and `tools/agent-measure` stands beside it with 5, this script among them. The usage block prints `tools/measure/wrapper-call-scan.py SESSION.jsonl [--top 12] [--show-failures]`, a path where nothing of that name sits. Two directories carrying the same kind of tool, with nothing written down saying which kind of reading belongs in which, is why the pointer went stale and why a reader following it lands on `No such file or directory`.

## What Changes

- The session reading stops answering the door-and-shell question with a bare zero in a wrapper-only session: it either reports the counts read out of the wrapper scripts, or states that the outer counts cannot see doors and names the reading that can.
- The inside reading is reachable from the outside one: one line, one path, no re-discovery needed by whoever writes the next analysis.
- The inside reading's usage line names where the script actually lives.
- The two measure directories are either one, or the split between them is stated where a reader meets it, so the stale pointer cannot be reproduced by the next reading that is written.
- The door list the readings count from names the doors this repository registers, rather than the subset one hand wrote down.
- The specification says which reading produces a door count, so a claim about tool choice names the reader that measured it and the number can be re-run by the same command.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-tool-review`: the requirement that a claim about a tool carries where its number can be re-run gains the reading the number came from, because the same session answers 0 and 1290 depending on which of the two readings is asked.

## Impact

- `tools/agent-measure/session-scan.mjs` - the planning-pair section, what it prints when the mode is wrapper-only, and the door list it counts from.
- `tools/agent-measure/session-scan.test.mjs` - the fixtures that hold the claims, quoted from the live records they were seen in.
- `tools/agent-measure/wrapper-call-scan.py` - its usage line names the directory the script sits in.
- `tools/measure/` and `tools/agent-measure/` - 12 readings and 5 readings, split with nothing stating the rule; the split is closed or stated.
- `tools/agent-extensions/workbench.ts` - the registry the door list is drawn from.
- `openspec/specs/agent-tool-review/spec.md` - the requirement about re-runnable numbers.