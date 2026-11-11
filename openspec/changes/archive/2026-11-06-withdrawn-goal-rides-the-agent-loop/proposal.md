# Goal rides the agent loop it belongs to

> WITHDRAWN 2026-11-06. This direction is cancelled, not implemented: the rework was sound as an analysis of why the old shape failed, and it was still a goal extension, which the reader cancelled that same day. The reader ruled it the
> same day (Master: "не надо goal и вообще не надо плагинов, удали их все и отмени связанные с ними changes";
> "тащить pi прям в проект тоже больше не нужды, можем работать с глобальным"). The direction now lives in
> pibot-wraps-the-global-pi; the settle-boundary reading in its design.md is kept as the record of why a follow-up message must not keep a run alive. Its task rows below are left exactly as they were written - open, unticked, not to be
> implemented. The change is kept in the archive because the measurements inside it cannot be redone.

## Why

The Master's instruction of 2026-11-06: «я думаю, что goal надо переделать с внешнего надзора, на
замещение/расширение встроенного agent loop». The journal of that morning shows what the supervised shape costs
when the thing being supervised is the daemon the supervision runs inside.

- A goal that never stops. At 07:08:29 the live status line of the stuck chat read
  `goal g5131412575-1 paused/aborted | implement the 18 open rows of blackhole-config-t... | continuations 12
  used, no limit`. The goal belongs to the config-tuner change the Master cancelled (`344a2c1 tune: remove the
  config tuner the Master cancelled`); it survived a restart, re-appeared in every run of the session for a day,
  and its counter had no bound because `goal-extension-carries-long-runs` 6.5 took the automatic limits out by
  the Master's decision of 2026-11-05.
- The continuation is two acts, and one of them is a survivor. `pi-extensions/goal/extensions/goal.ts:593-635`
  sends the goal block as a user-role follow-up message (`pi.sendUserMessage(..., { deliverAs: "followUp" })`,
  line 633) and then returns `{ continue: true }`. The extension's own change recorded why the pair exists
  (`goal-extension-carries-long-runs` 6.4): «Carry the continuation as the pair the kernel accepts: deliver the
  goal block as a follow-up message, then request the continuation», with the measured half-failures - «the
  request alone is refused (`turn_end requested continuation without runnable model context` at 10:06:24.452)»
  and «the delivery alone continues the run. This is ... because a queued message is itself more work». A queued
  message is exactly the thing a stop does not remove: pi delivers a follow-up «only when the agent stops»
  (`docs/rpc-commands.md:70-84`), so a survivor left by a cut starts the next run by itself.
- That is what `/stop` was fighting. Five `/stop` updates were answered at 07:08:29 while the run kept going, and
  the restart found no idle moment: `drain: waiting up to 4m0s for 1 run(s) in flight`, then
  `drain: giving up on chat 123456789 after 4m18.7s`. A goal whose continuation lives in a queue is a goal that
  restarts itself after every cut, and a daemon that restarts its own chats cannot drain.
- The supervision script is delivered to the reader. `before_agent_start` returns the goal block with
  `display: true` (`goal.ts:421-434`), so every run sends the reader a block of goal state, and the extension
  then deletes the older copies of that block out of the model request (`goal.ts:438-449`). The state is loud for
  the person who cannot use it and edited away from the model that can.

What the kernel offers instead, read off `docs/extensions.md:307-360,655-690` (pi 1.5.0): the run's settle
boundary is the actionable one - `agent_before_settle` «can append session entries and request one
continuation», and the documented shape is to return `{ entries: [...event.entries, { type: "custom_message",
... }], continue: true }`. `agent_end` «fires when the loop has ended but pi may still retry or continue», and
`agent_settled` is «final and notification-only». An aborted run skips `agent_before_settle` and goes from
`agent_end` to `agent_settled` - which is the property the supervised shape lacks: a goal that asks for its next
run at the kernel's own boundary cannot outlive a cut, because the boundary where the question is asked never
arrives.

## What changes

- The continuation is asked at the settle boundary and nowhere else, in the kernel's own form: the goal block as
  an entry of the continuing run plus the continuation request. The extension sends no user message and no
  follow-up to keep a goal alive. The pair row 6.4 of `goal-extension-carries-long-runs` established is retired,
  and the measurement that made it (tasks 1.1) is taken again, because that row measured «request alone» against
  «block delivered as a message» and never measured «request with the block appended as an entry».
- The goal block is implicit. The Master's requirement of the same morning: «возможно стоит слать goal не явным,
  чтобы для пользователя задачи просто работали столько, сколько надо». The block is an act addressed to a model;
  a reader who receives the supervision script as a message of their own is reading the machinery. What the reader
  keeps is the status line that names the live goal and the report block each continuation closes with: the work
  stays visible and cuttable, and it stops being loud.
- A cut ends the chain. A run the reader stopped or a drain ended is not followed by a goal run: the goal is left
  paused and named, and only a reader act makes it run again. This annuls the armed-carry rows of
  `goal-close-act-and-abort-recovery` 3.1-3.6 rather than letting them land a queue survivor next to it.
- A restored goal keeps the state it was written with. Nothing in the load path turns a pause into a run, so the
  day-old `paused/aborted` goal of a cancelled change prints no block and asks for no run; the status line names
  it, and closing it stays the reader's act.
- The supervision that stays in the extension stops pretending to be a driver. The hooks that read - `input`,
  `turn_end`, `tool_call`, `tool_result`, `agent_end` - go on recording evidence, blockers, waits and no-progress.
  What goes is anything that starts a model on the reader's behalf from outside the loop, in this extension or in
  this repository's Go side: the centre and the bridge prompt for goals never.
- Out of scope, stated so it is not drifted into: the markers the agent writes in its own answer (`GOAL-OPEN:`,
  evidence, blocker) stay as measured; the reader's one-word close act stays in
  `goal-close-act-and-abort-recovery`; every limit value stays where the Master set it, including "no limit" -
  twelve continuations with no bound is that rule working as written, and the runaway this change removes is the
  survivor message, not the counter.

## Impact

One extension file (`pi-extensions/goal/extensions/goal.ts`) and its tests; the goal rows of
`internal/pi/manager.go` and `internal/manager`, if measurement shows any of them re-prompting for a goal; rows
in three open changes amended so they no longer prescribe the shape this change retires. No new capability, no
new command, no new store: the goal state the extension keeps stays where it keeps it.

## Relationships

- Retires, and says which rows: `goal-extension-carries-long-runs` 6.4 (the block-as-follow-up pair) and its spec
  requirement `An open goal is continued` as written (amended in this change's tasks 1.2 to name the boundary and
  forbid the survivor); `goal-as-core-concept` 3.1 («Issue one continuation prompt through the existing prompt
  queue when the agent goes idle and the focused goal is active») and 4.2 («Present the goal block to the agent at
  the start of each turn») - a centre that prompts for a goal is external supervision under another name, and the
  Master's decision of 2026-11-04 recorded there as row 8.1 ("goal lives in the centre ... and not as a pi
  extension") is amended by the decision of 2026-11-06 recorded here: pi is the kernel, the loop is the owner, the
  extension extends that loop.
- `goal-close-act-and-abort-recovery` 3.1-3.6 (the armed carry across an abort) are annulled here. Its close act,
  its idling rule and its dialog question stay.
- `emergency-stop-for-runs` 12.3 measures the re-arm live; this change is where it is removed. The stop bound and
  the daemon valve stay there - a goal rule is not a substitute for a working stop.
- `reader-text-steers-the-run` delivers the reader's words into the run that is going; a goal that waits for the
  person is resumed by those words arriving in the live run, which is what contact means now.
- `carry-agent-questions-to-the-interface` owns the path a goal question travels on. Nothing here changes it.
