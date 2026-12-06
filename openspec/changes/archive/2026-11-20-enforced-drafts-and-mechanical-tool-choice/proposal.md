# Proposal

## Why

Three instructions to the agent now live only as text the model is asked to honour: draft the prose before sending it, prefer a code-pattern tool over shell text search, and treat context loss as recoverable. Measured in one session of this repository (416 tool calls, all through the script runner): the shell's text search was reached for repeatedly, the code-pattern tool of the installed lens extension was called 0 times, and the reader had to point out prose that read as gibberish. A rule the model has to remember is a rule that fails on the day the model is tired, compressed, or in a hurry. The fix for each of these is a mechanism in the harness the repository already ships: the workbench extension sees the assistant's prose, the tool calls, and the session events, and it can act on them without being asked.

## What Changes

- The workbench extension registers a draft gate: an assistant turn whose text is prose above a declared length and not in English is only accepted when that turn has a draft record written by the prose-measuring script the repository already ships; without one, the extension appends an entry naming what is missing and asks the run to continue, so the answer is redone rather than delivered.
- The workbench extension makes the tool choice mechanical in two places. At session start it puts the code-pattern search tools in the active set when the lens extension offers them, so the model is never asked whether to activate them. And a shell call that text-searches source files is blocked with a reason naming the tool that fits, while the same call over logs, config or work records runs as it always did.
- The workbench extension writes the recovery pointer itself: when the session compacts, it appends one entry that names the recall door and the arguments that make it travel (session identity, the work tree, the instruments under tools/agent-measure), so a compacted session reads the pointer from its own record instead of the model recalling that recall exists.
- Thresholds, the code-file patterns and the language test are declared once, as arguments the extension reads; no rule carries a project's own file names.

## Capabilities

- prose-draft-gate: an answer in the reader's own language, above the declared length, cannot reach him until the draft it was made from is on record and measured.
- mechanical-tool-choice: the tools a coding session needs are active without the model deciding, and a text search aimed at source code is refused with the name of the tool that fits the shape.
- context-recovery-pointer: after compaction the session holds, in its own record, the way back to what it measured earlier.

## Impact

Affected: tools/agent-extensions/workbench.ts (the extension this repository ships), its wiring tests, tools/agent-measure (the instruments the gate points at), install.sh (the installed copy of the extension is what the reader's machine runs). Not affected: the bridge binary, its Go code, and the chat's file transfer - the change files-travel-between-the-chat-and-the-project stays separate and its rollout stays the reader's restart.

Risks: a gate that demands too much prose stops answers the reader wants at once (the length threshold and the language test are the knob, and the gate must name what it asked for so a wrong demand is visible); a tool-call guard that misreads a search as source code stops a legitimate reading of a log (the guard names the pattern it matched, and logs, config and work records are read by the same call as before).