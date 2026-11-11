# Proposal

> WITHDRAWN 2026-11-06. This direction is cancelled, not implemented: the long run this extension supervised restarted itself after the reader stopped it: 12 continuations used, drain giving up on chat 123456789 after 4m18.7s, measured 2026-11-06. The reader ruled it the
> same day (Master: "не надо goal и вообще не надо плагинов, удали их все и отмени связанные с ними changes";
> "тащить pi прям в проект тоже больше не нужды, можем работать с глобальным"). The direction now lives in
> pibot-wraps-the-global-pi. Its task rows below are left exactly as they were written - open, unticked, not to be
> implemented. The change is kept in the archive because the measurements inside it cannot be redone.

## Why

A long task in pibot does not die from the context window. Measured on 2026-11-05: runs of 22 min 14 s, 25 min 09 s, 25 min 17 s and 23 min 45 s existed, and a run crossed a threshold compaction and kept going (compaction report block inside the live run at 08:58:36, 10:24:55 and 11:00:00; the run that compacted at 11:00:00 reached its own `run_end` at 11:00:57). Nothing in pibot bounds the length of a run.

What kills a long task is that the task's criterion is remembered only inside the transcript. After a compaction the agent no longer holds what the task is, which step is next, what its Verify line demands, or which decision of the Master is already settled. Measured in this session: the row count had to be re-measured twice, one number was re-derived wrongly (the pi compaction reserve was quoted instead of the compaction engine that actually owns the trigger), and two runs were ended by the agent itself before their work was done. Exact text is recoverable (`recall`, one response capped at 48 000 characters); the criterion is not.

## What Changes

- A pibot-owned pi extension holds the goal as durable state: objective, status, revision, focus, budgets, evidence, blocker.
- The extension presents a compact goal block to the agent at the start of every turn, so a compacted conversation receives the goal state instead of remembering it only inside the transcript.
- The extension continues a goal that is still open: at the settle boundary it requests one continuation while the goal is active and a budget remains, and the reader is told in the chat that the system continues on its own.
- Closure is guarded in the extension: `achieved` requires recorded evidence, `unmet` requires a named blocker, a refused closure names the missing piece and leaves the goal open, and a closed goal cannot be resumed.
- Pause reasons are implemented: waits-for-the-person, no-progress, budget-spent, aborted. A paused goal is not continued.
- Limits stop the loop: a turn budget, a wall-clock budget and a no-progress guard. A spent budget produces a wrap-up that names what remains, then closes or pauses the goal.
- Goal state survives a compaction and a daemon restart: durable session entries plus a state file the extension restores when the session starts.
- The reader sees that a goal is open, on the existing status line, with the goal name, its status and the remaining budget.
- New report kind: an automatic continuation is delivered to the reader as its own collapsed, silent report block, like a compaction report.
- Reconciliation, stated not invented: `goal-as-core-concept` holds the same concept as centre state and is gated on `layered-module-architecture` being archived (its tasks.md lines 3-4). This change moves the completion criterion into the extension, because the Master decided on 2026-11-05 that the extension owns it fully, so the gate no longer binds the criterion half. The centre-state rows of that change stay open and stay gated, and both facts are written as pointer rows in that change's tasks file.
- Nothing is removed from the installed package set. `npm:pi-blackhole` keeps its deterministic summary, which already carries its own "session goal" section (measured: vendor README.md:156 and :172). This change names one place that owns the live goal - the extension - and treats the summary section as transcript text.

## Capabilities

### New Capabilities
- `agent-goals`: the goal a conversation holds while the agent works on a long task: its state, its presentation to the agent at each turn, the continuation of an open goal, the limits that stop a continuation, the closure guard, and what the reader sees while a goal is open.

### Modified Capabilities
- `agent-stream-reports`: an automatic continuation becomes one more mid-run report the reader receives as its own silent, collapsed block, next to compaction, retry and summarization.

## Impact

- New source home: `pi-extensions/` at the repo root, the directory `pi-kernel-and-own-extension-set` already plans (measured: that change's design.md:27 - TypeScript modules loaded through jiti with no compilation step, each declared as a local source). The directory does not exist yet (measured: the repo root has no `pi-extensions/`).
- The pi instance loads one more extension through a local source declaration; the agent tool inventory is measured before and after.
- New state: a goal state file and an append-only event history under this project's state directory, owner-only (0600), plus durable session entries the extension writes.
- Adapter and interface side: a new mid-run report kind in `internal/contract`, its recognition in `internal/agent/pi`, and its sentence in the wording table of `internal/ui/telegram`. The goal indicator uses the existing status-line parts.
- No centre package that `layered-module-architecture` still moves is edited by this change, which is why the gate does not bind it.
