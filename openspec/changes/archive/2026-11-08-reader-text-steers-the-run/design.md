# Design

## D1 - pi's own steering command carries the reader's words

`steer` is documented for this use («Queue the message while the agent is running. It is delivered after the
current assistant turn finishes executing its tool calls, before the next LLM call»,
`docs/rpc-commands.md:20-27,46-66`, release 1.5.0). `prompt` with `streamingBehavior: "steer"` reaches the same
queue through the prompt command. This change uses the dedicated `steer` command, because it refuses extension
commands by contract («Skill commands and prompt templates are expanded. Extension commands are not allowed
(use `prompt` instead)», `docs/rpc-commands.md:48`), and a bridge control that entered the loop as prose would
be read as content rather than acted on as a control.

## D2 - the park stays, demoted to the fallback it already is

`Manager.SendPrompt` parks on three facts today: the session is running, the send failed, or the response says
not success. This change keeps all three as fallbacks and adds one step before the first: while the session is
running, ask the session to steer. The park is taken when steering is refused, when the steer send failed, and
when the session is not running. Nothing about `prompt-steering`'s "never drop a prompt" is relaxed: a steer
that pi answered `success: false` to is parked, not lost, and the row that measures pi's refusals decides
whether a refusal is expected at all.

**Measured 2026-11-07 (row 1.1), and the measurement moved the branch.** pi does not refuse a `steer` sent to an
idle session: it queues it and answers `disposition: "queued"`, and nothing starts a turn for it - the text sits
in the steering queue until some later run picks it up. So "the session is running" is not a courtesy check in
front of the steer, it is the whole condition: steering an idle session is a queue nobody started, and the
bridge starts a run there instead. And `success: true` is not the fact the interface is owed: an `input`
handler - one of the three packages this machine has installed, not only code of ours - can answer
`{action: "handled"}`, and then the reader's text is consumed by an extension, the send succeeds, and nothing
reaches the model. The park therefore takes the prompt back on a third fact the design did not know before the
row was taken: a steer the kernel reported as `handled`.

## D3 - the centre decides that text joins the run; the adapter says it in pi's words

The decision «a reader message during a run belongs to that run» is a lifecycle decision and lives with the
centre; `internal/agent/pi` gets one more command builder beside `PromptCommand`, and no package above the
adapter names `steer`. The session state keeps the one fact it already owns (`running`), and gains the answer
it must give back to the interface: joined, or waiting.

## D4 - controls get a lane, and overtaking is the point

`internal/bot/bot.go:1267-1285` runs two workers: the prompt lane and the answers lane. A control typed as a
message travels on the prompt lane, so it is worked behind a reader message that is mid-handover. The change
adds a third lane for the controls the bridge answers itself. Consequence stated rather than hidden: a control
may overtake a reader message fetched earlier from the same chat. That is the requirement («`/stop` должна
обрывать ран»), not an accident of scheduling, and it costs the one property the present split was built for -
two taps of one chat worked in arrival order - only where the two taps are of different kinds.

## D5 - the reader is told once, in the run's own line

A steered message and a parked message read the same from Telegram today. The statusline footer of the run
grows the word for what happened to the reader's last message ("joined the run" / "waits for the run"). No new
message is sent for it: the reader's own message is already on screen, and a reply to every message is the
noise the same Master complained about.

## D6 - what pi does with a steer it cannot take is measured before the code is written

Whether `steer` answered `success: false` when the agent is idle, whether it consumes an `input` handler, and
what `set_steering_mode` (`docs/rpc-commands.md` set_steering_mode) defaults to in this deployment, are all
answers the kernel owes this design before row 2 is taken. Row 1.1 takes them from one isolated
`pi --mode rpc` process and records them in the row, and D2's fallback is written to match what the answer was.

**D6 is taken; four readings moved the design** (quoted in row 1.1, `pi 1.5.0`, this machine's model):

- An idle `steer` is accepted and queued, never refused - so the running check in D2 is what picks the command,
  and a `queued` answer about an idle session is not a delivery.
- The disposition carries the outcome, not `success`: `queued` means the kernel took it into the steering queue,
  `handled` means an `input` handler consumed it and the model will never see it.
- Delivery is at the **turn** boundary, measured at 16.5 s after the steer while the model enumerated 40
  numbers. The reader's words no longer wait for a 22-minute run; they still wait for the turn that is streaming
  or parked in a tool call, so the interface word for it is "joined the run" (D5), never "the agent has it".
- `set_steering_mode` validates nothing and writes the mode into `~/.pi/agent/settings.json` - global, read by
  the next process, and the probe proved it poisons with `"bogus"` before it was cleaned. The bridge does not
  touch it, and no row of this change may ask it to.

## D7 - a steered message is reader contact, and this change is the only place that says so

A steering message is the person's word arriving during the run. The rule this design keeps: one idea of "the reader
spoke", carried by the words reaching the kernel as the reader's own message.

**Re-measured 2026-11-06.** This row used to carry a second owner for that fact - a goal that waits for the person
stops waiting only on the person's word, and the goal extension's `input` handler recorded the contact the same way a
prompt that starts a run does. That owner is gone: the goal pair was withdrawn on 2026-11-06 (`2283700`), the
`agent-goals` capability it specified was never synced into `openspec/specs/`, this repository's own
`pi-extensions/goal/` was deleted by `67bd09c`, and `pi-goal-x` is out of `~/.pi/agent`. So no goal bookkeeping
exists in this project, and no dependency is stated here: the steering path stands on its own. What survives is the
constraint - should a goal concept be proposed again, it reads reader contact from this path rather than defining a
second one.
