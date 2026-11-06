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

## D7 - a steered message is reader contact

A goal that waits for the person stops waiting only on the person's word (`agent-goals` spec, the
waits-for-the-person pause). A steering message is the person's word arriving during the run, so the goal
extension sees it through its `input` handler and records contact exactly as it does for a message that starts
a run. `goal-rides-the-agent-loop` owns that bookkeeping; this change states the dependency so the two do not
invent two different ideas of "the reader spoke".
