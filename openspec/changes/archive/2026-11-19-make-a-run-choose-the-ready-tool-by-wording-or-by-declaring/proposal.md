# Proposal

## Why

Runs redo in the shell work a ready-made tool answers: measured 2026-11-19 by tools/measure/shell-versus-tool.mjs over 67 session files, grep stands in 1 628 of 4 065 script runs and sed in 907, while the catalog line that takes over searching the source collected 12 calls. The reader's direction of 2026-11-19 rules out blocking: "Мы не хотим блокировать работу, наша задача, сделать так чтобы модель ВЫБИРАЛА использовать готовые инструменты", and names the two levers to compare - the wording the session is given, and the harness setting that decides which tools are declared to the model.

## What Changes

- A reading is added that prices both levers on this machine rather than estimating them: how many characters the always-delivered text grows when the mode message is given one more instruction, and how much a tool that is declared to the model costs per request (pi lists declared tools inline in the script-mode description, with a per-declaration token estimate - codemode.inlineBudget in docs/codemode.md).
- The two levers are run side by side on a scratch project: pi started with `--print --thinking off` (the reader's direction of 2026-11-19 for cheap probe runs) with a task that can only be done by finding code, and the first tool the run reaches for is read from the session file that run writes. Baseline: the machine as it stands today, where the code-navigation tools are registered and hidden.
- The machine installs the variant that wins on both counts - cheaper per request and seen to change the choice - and the one it drops is recorded with its number, not deleted quietly.
- No call is refused, blocked or rewritten anywhere in this change: the mechanism is text and configuration only. Nothing changes about what a tool does when it is called.

## Capabilities

### Modified Capabilities

- agent-tool-review: the way a run is pointed at the ready-made tools of a script-only session - wording, or declaring the tools to the model - is chosen by a reading that states what each costs every request and what each changed in the runs, and the installed form is the one the reading shows to be effective at the lower cost.

## Impact

- tools/agent-extensions/workbench.ts - modeNoticeText composes the text a script-only session is handed; it already carries a 12-line catalog (2 031 characters measured by tools/measure/tool-surface.mjs). Wording variants are edits here.
- tools/measure/ - the readings. shell-versus-tool.mjs already counts the behaviour; a new reading prices the levers.
- The machine's settings, if the declaring variant wins: the same place that already declares the model-side finding call (defaultTools in the agent settings, and the extension's setDeclaredTools at run start). pi's --tools and defaultTools semantics are in docs/cli.md near line 122, including the +name / -name form that changes the default selection without replacing it.
- Probe runs: pi --print --thinking off in a scratch project, with an experimental extension variant loaded by -e (docs/cli.md:196). The live machine keeps its installed extension; the experiment runs beside it.
- The reading that decides: tools/measure/shell-versus-tool.mjs for the behaviour over real sessions, and the new reading for the price.