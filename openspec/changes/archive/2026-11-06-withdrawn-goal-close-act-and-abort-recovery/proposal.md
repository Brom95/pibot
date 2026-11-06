# Goal close act and abort recovery

> WITHDRAWN 2026-11-06. This direction is cancelled, not implemented: the close act and the carry after an aborted end both presuppose a goal to close, and the carry after an abort is what the reader stop was meant to end. The reader ruled it the
> same day (Master: "не надо goal и вообще не надо плагинов, удали их все и отмени связанные с ними changes";
> "тащить pi прям в проект тоже больше не нужды, можем работать с глобальным"). The direction now lives in
> pibot-wraps-the-global-pi. Its task rows below are left exactly as they were written - open, unticked, not to be
> implemented. The change is kept in the archive because the measurements inside it cannot be redone.

## Why

A goal today is closed only by a marker the agent writes in its own answer, or by the full line
`/goal close achieved <evidence>` typed in a terminal the reader does not use: from Telegram the
reader has no close act at all, because the goal extension own commands are held out of the
Telegram offer (measured 2026-11-05 on the live `get_commands` answer: 19 agent commands, every
one of them reporting `origin: "package"`, and `offerableAgentCommands` at 'internal/bot/bot.go':410
holds back every one of them, logged as "17 agent command(s) ... held out"). The reader asked for a
single word instead (Master 2026-11-05: «сейчас закрытие неудобное, лучше что-то вроде /goal-close»).

The same evening measured why the close attempt looked like a deadlock: at 18:49:14.547Z the agent
turn ended with an aborted stop reason, the extension recorded `act: "pause", reason: "aborted",
revision: 21` for goal `g5131412575-1`, and the conversation then carried no record at all until
the reader typed "продолжай" at 19:48:31Z - 59 minutes 17 seconds of nothing. A paused goal is never
continued, and an abort is not a wait a person chose, so the pause parked a goal that had every
right to be carried on (goal session file
`2026-11-05T05-02-41-268Z_01a1aa16-7673-7683-a699-8e222923e925.jsonl`).

## What Changes

- The goal extension registers a one-word close act, `/goal-close`. With a verdict in its argument it
  closes directly; with no verdict it asks which one through the question act this host already
  renders as Telegram controls, and asks for the missing evidence or blocker line the same way. The
  closure rules do not change: achieved still needs evidence, unmet still needs a blocker.
- The close act reaches the reader. The sessions screen already offers one control per command the
  selected agent exposes, so the new act appears there unchanged. The Telegram command list changes:
  it holds back commands carried by a package the reader installed from a registry, and offers the
  commands this project own code ships.
- An aborted run no longer parks the goal. The goal keeps its state and is carried again by a bounded
  automatic resume, and the limit of that bound names the wait instead of falling silent.
- No change to what a continuation is, to the budget rules, or to the closure rules. No Go change to
  the agent protocol.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `agent-goals` - the capability the in-flight change `goal-extension-carries-long-runs` defines and
  which no archive has synced to `openspec/specs/` yet. This change adds to the same capability: the
  reader close act, and the rule that carries an aborted goal again.
- `telegram-bridge` - `Present agent commands in Telegram`: which of the agent own commands the command
  menu offers and which it holds back.

## Impact

- `pi-extensions/goal/extensions/goal.ts` (command registration, the abort path in `agent_end`, the
  bounded resume), `pi-extensions/goal/src/goal.ts` (the close act parsing, the abort counters),
  `pi-extensions/goal/test/goal.test.ts` (the tests that drive them).
- `internal/bot/bot.go` `offerableAgentCommands` (the hold-back rule) and its test.
- The extension is loaded by the reader own pi environment ('~/.pi/agent/settings.json' `packages`
  path entry), so a landed change needs the `pibot.service` restart to reach a live agent process.
- Out of scope, named here so it is not lost: the tool call that started the aborted turn was recorded
  with an empty argument object (`CALL codemode {}`) and got no result record at all. Which side owes
  that result - the codemode bridge, pi, or this host - is a separate defect with its own change.
