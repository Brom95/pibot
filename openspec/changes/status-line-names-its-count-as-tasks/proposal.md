# Status line names its count as tasks

## Why

The reader's status line and his `/status` answer count a checklist out loud, and they count it as
«rows»: «12/28 rows», «12 of 28 rows closed (43%)». The file that holds that checklist is `tasks.md`, the
workflow the reader reads every day calls its entries tasks, and the word «row» describes the shape of the
file rather than the thing it holds. The reader asked for this on 2026-11-16: in the status, they are to be
called tasks.

## What Changes

- The progress element of a status line reads as a share of tasks: `12/40 tasks`.
- The `/status` answer about a project's work says `12 of 40 tasks closed (30%)`, and a change whose
  checklist is not written yet says so about tasks.
- The line that names what a paused or blocked goal waits on names a task, not a row.
- The code that holds those sentences is named by what the sentence says, so the identifier no longer
  contradicts the wording it carries.
- The count line the agent is handed about a change counts tasks too, so the agent never repeats a word
  the reader has corrected.

Nothing about what is counted changes: the same closed and open figures, the same share, the same place in
the footer.

## Capabilities

- `statusline-element-placement`: the change element and the progress element, and what the progress
  element says it counts.
- `message-footer-statusline`: the statusline text a delivered message carries, including the share of the
  change's tasks closed.

## Impact

- `internal/ui/telegram/wording.go`: the sentences `StatusLineRowsProgress`, `StatusWorkRowsLine`,
  `StatusWorkNoChecklistLine`, `StatusGoalRowLine`, and the codes of the two that carry a share.
- `internal/openspec/workstate.go`: the share text spoken when a checklist holds nothing.
- `tools/agent-extensions/openspec-core.js` and `tools/agent-extensions/workbench.ts`: the count lines the
  agent's status entry and the change answers are built from.
- Pinned wording moves with it: `internal/ui/telegram/statusline_work_render_test.go`,
  `internal/ui/telegram/bot_test.go`, and the wiring assertions in
  `tools/agent-extensions/workbench.wiring.test.mjs`.
- A checklist entry stays a **row** inside the code and inside the artifacts, where a line of `tasks.md` is
  what is meant; only what the reader and the agent are told about it is called a task.
