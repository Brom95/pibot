# Proposal

## Why

`tools/agent-measure/session-scan.mjs` is the reading this machine's session analyses run. In a codemode-only session its planning-pair section prints, for the session being analysed: `window (the last 100 calls): 0 door calls, 0 shell readings of planning files` and `session (692 calls): 0 door calls, 0 shell readings of planning files`. Those two zeros are read as a fact about the agent's behaviour, and they are not: in that mode every call the model makes is one wrapper call, and the doors it reached for live inside the script text.

The reading that can see inside is already in the same directory: `tools/agent-measure/wrapper-call-scan.py`, whose own doc string opens - "In codemode-only mode the model is shown one tool: the wrapper script. The doors it really called ... live inside the script text, so a reading that counts the outer calls prints one bucket and concludes that the project's doors were never touched." Run against the session quoted above it answers: 701 tool calls, all of them the wrapper; 1290 door calls read out of the wrapper scripts, named by door (bash 669, edit 164, read 111, openspec_work 65, openspec_query 61, openspec_write 41, openspec_row_close 34, ast_grep_search 11); 63 of 701 scripts died, 9.0%, each shape of failure named with its count. Two numbers from the same session therefore sit ten metres apart, and the analysis quoted the wrong one.

The script's usage line is also stale: it says `tools/measure/wrapper-call-scan.py`, and the directory has been `tools/agent-measure` since the readings moved (commit ada0c43 names that move). A reading whose own usage line sends the next reader to a path that does not exist is a reading that will not be re-run.

## What Changes

- The session reading stops answering the door-and-shell question with a bare zero in a wrapper-only session: it either reports the counts read out of the wrapper scripts, or states that the outer counts cannot see doors and names the reading that can.
- The inside reading is reachable from the outside one: one line, one path, no re-discovery needed by whoever writes the next analysis.
- The inside reading's usage line names where the script actually lives.
- The specification says which reading produces a door count, so a claim about tool choice names the reader that measured it and the number can be re-run by the same command.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-tool-review`: the requirement that a claim about a tool carries where its number can be re-run gains the reading the number came from, because the same session answers 0 and 1290 depending on which of the two readings is asked.

## Impact

- `tools/agent-measure/session-scan.mjs` - the planning-pair section and what it prints when the mode is wrapper-only.
- `tools/agent-measure/session-scan.test.mjs` - the fixture that holds the claim, quoted from the live record it was seen in.
- `tools/agent-measure/wrapper-call-scan.py` - its usage line, and nothing else about what it already answers.
- `openspec/specs/agent-tool-review/spec.md` - the requirement about re-runnable numbers.