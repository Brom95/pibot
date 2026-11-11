# Design

## D1. The skills stay, because the measurement does not pay for their loss

Row 5.2 asked whether the tool makes the skills redundant. In the window the tool answered 130 questions and the shell
answered 6 the tool could answer: 4.4%. The rest of each skill (1 357 lines across the six, counted in the parent
change) is workflow judgement - what belongs in a proposal, when to stop, what to ask the reader - and no tool answers
any of it. Deleting them trades a 4.4% saving for the planning boundary the project rules hold them to.

## D2. The skills cannot be edited, so the pointer goes where the repository reaches

All six carry `generatedBy: "1.15.0"` and `openspec update` regenerates them; the installed CLI is 1.16.1.
A local edit is a diff a later run erases, and tomorrow's agent reads the shell recipe again. The extension is owned
here (`tools/agent-extensions/`, installed by its `install.sh`), so the correction goes there.

## D3. A block that answers, a repeat that is allowed

pi documents `tool_call` as the step that `can block or mutate input`, and says a blocked call skips execution and
`tool_result` but still gets `tool_execution_end` with an error result (docs/extensions.md, the tool pipeline).
The handler:

1. Looks at `event.toolName === "bash"` and takes the command text.
2. Calls `core.shellLeak(command)`. Nothing returned means the question is not the tool's - no opinion, no block.
3. First attempt of that command in the process: return a block whose reason is the call to make instead. The CLI never
   spawns.
4. The same command again: it runs, and one journal line records that the pointer was read and passed.

Remembered state is keyed by the command text and lives in the process only, so a restart does not hand out a pass.

## D4. Covered means the table the tool already has

`shellLeak` matches an `openspec` verb sitting at a command position - start of line, after `&&`, `;`, `|`, a
newline or `$(` - and not inside a quoted pattern, not inside a here-document body, and not when the run only
wants the CLI's own help or version. Both look-alikes cost false runs in the first pass of this measurement: 9 hits came
from a grep pattern quoting the skills text, and every line of a here-document body appended to a test file looked like a
run. The Python mirror in `tools/measure/openspec_shell_leakage.py` carries the same exclusions. Covered verbs are exactly the ones `ACTIONS` in
`openspec-core.js` answers: `status`, `list`, `show`, `spec`, `context`,
`instructions`, `schemas`, `doctor`, `validate`, `archive`, and the two-word `new change`.
The classifier is a pure function in the core file and its tests spawn nothing.

## D5. The findings about the skills go where the next reader looks

Five mentions name verbs CLI 1.16.1 does not have, and the generator stamp is one release behind. Both are written into
`NOTES.md` with the date, next to the leakage number and the script that produced it, so a later run repeats the
measurement instead of re-deriving it.
