# Research: what a cut does to a run, measured on pi 1.5.0

Written for row 1 of this change (the pass `AGENTS.md` requires before implementation) and for row 12.1.
Everything under "measured" was run on this machine on 2026-11-06 against the pi the machine carries
(`~/.local/bin/pi --version` → `1.5.0`), in this repository, started the way the bridge starts a session
(`pi --mode rpc`, cwd = the project, session kept, child in its own process group via `setpgrp`, which is
what `piCommand` does at `internal/agent/pi/client.go:91`). The model was the project default
`qwen3.8-flash-next-unsloth-ud-iq3_xxs`. Driver scripts and the full frame streams are under `tmp/`
(`pi_abort_probe.py`, `pi_abort_probe2.py`, `pi_abort_probe3.py`, `pi-abort*.frames.jsonl`); `tmp/` is
gitignored, so the frames that matter are quoted here instead of being left behind as a file path.

## What the docs say, and what pi 1.5.0 does

The docs are version-matched: `~/.pi/agent/install/releases/1.5.0/node_modules/@earendil-works/pi-coding-agent/docs`.

- `docs/rpc-commands.md:94-105` — `abort`: "Abort the current operation **and wait for the session to
  become idle before responding**." No mention of a tool call that is not finished.
- `docs/rpc-commands.md:511-520` — `abort_bash`: "Abort a running bash command." Nothing about the run.
- `docs/rpc-extension-ui.md:7` — dialog methods (`select`, `confirm`, `input`, `editor`) "emit an
  `extension_ui_request` on stdout and **block until the client sends back an `extension_ui_response` on
  stdin with the matching `id`**." Expected response for `select` (`:46`): `value` or `cancelled: true`.
- `docs/json.md:50-60` — `agent_end` closes one low-level run; `agent_settled` with `aborted` is the
  "no more automatic work" marker the client should wait for.
- `docs/rpc.md:58-71` — a `prompt` response only means the prompt was accepted (`data.disposition`), and
  "wait for `agent_settled` when the client needs to know Pi will not continue automatically".

Measured, four shapes, all of them the shapes a pibot run actually sits in:

| # | the run is sitting in | `abort` alone | what pi emitted |
|---|---|---|---|
| A | the built-in **bash** tool, `sleep 90`, 5 s in | **lands in 10 ms** | tool ended `isError: true` 3 ms later, `agent_settled aborted: true`, then the `abort` response |
| B | the same, but `abort_bash` **then** `abort` | **lands in 7 ms** | `abort_bash` response in 1 ms, tool ended 2 ms later, `abort` response 7 ms after it was sent |
| C | the **codemode** sandbox, a 90 s busy loop | **lands in 4 ms** | `success: true`, `isStreaming: false` 3 s later |
| E | **`ask_user_question`**, waiting for a reader who will not answer | **never lands** | nothing at all: no response frame, and `isStreaming: true` 93 s after the cut was asked |

A, B, C are one finding: pi 1.5.0's `abort` cuts a run that is inside a tool, whatever the tool's shape
(a signalled child, a sandbox loop), and it ends the tool call on the way — case A needed no
`abort_bash`: bash ended with `isError: true` and the text `Command aborted`. So the answer to what row 12.1
asked — which command the bridge has to send first — is **none: `abort` alone is enough, and `abort_bash`
before it is dead weight** for a bash call. The bash tool ends with the same two frames in both orders:

```
{"type":"tool_execution_end","toolCallId":"...","toolName":"bash","result":{"content":[{"type":"text","text":"Command aborted"}]},"isError":true,"durationMs":5001}
{"type":"message_end","message":{"role":"assistant","content":[],"stopReason":"error",...}}
{"type":"turn_end",...}
{"type":"agent_end","willRetry":false,...}
{"type":"agent_settled","aborted":true}
{"id":"a1","type":"response","command":"abort","success":true}
```

The order of the last two lines is not decoration. `abort` really does answer only after the session is
idle, as its doc says — which means **a client that waits for the `abort` response is waiting on the cut
having worked**, and a cut that pi cannot perform never answers. `rpcTimeout` is what the bridge notices
instead, and `rpcTimeout` is a timeout, not a reason.

## E is the live wedge of 2026-11-06 07:09-07:13

The frames the probe recorded after the cut frame went in, in full — there are exactly two of them, and
the second is the probe's own `get_state`:

```
  15.822 in   {"id":"a1","type":"abort"}
 108.860 in   {"id":"s1","type":"get_state"}
 108.861 out  {"id":"s1","type":"response","command":"get_state","success":true,"data":{... "isStreaming":true, "pendingMessageCount":0 ...}}
```

185 frames in the whole session, two after the cut. `ask_user_question` started at 9.794 and never ended.
Ninety-three seconds after `abort` the session was still streaming. That is the shape of the 4 min 18.7 s
the journal recorded on the live service, and it explains the parts the drain measurement could not:
`/stop` was answered five times because each answer arrived while the run was, from the daemon's side,
still in flight; the drain asked the adapter to end the turn; the adapter asked pi; pi, sitting in a
dialog blocked on stdin, had nothing to interrupt and said nothing. systemd closed it at the end of the
stop job.

A run parked in an ask is the state a pibot run spends the most time in — this is the bridge that carries
`ask-the-master` — so this is not an exotic shape. It is the common one.

## The cut that lands: cancel the dialog, and the pending abort lands with it (F)

`extension_ui_response` with `cancelled: true` for the id the `extension_ui_request` carried, sent while
the `abort` is already outstanding:

```
  26.675 in   {"id":"a1","type":"abort"}
  29.676 in   {"type":"extension_ui_response","id":"5787a8a9-...","cancelled":true}
  29.677 out  {"type":"tool_execution_end","toolCallId":"...","toolName":"ask_user_question","result":{"content":[{"type":"text","text":"User declined to ans..."}]},"isError":false,...}
  29.677 out  {"type":"message_start","message":{"role":"toolResult",...}}
  29.677 out  {"type":"message_end","message":{"role":"toolResult",...}}
  29.677 out  {"type":"turn_end",...}
  29.679 out  {"type":"turn_start"}
  29.680 out  {"type":"message_end","message":{"role":"assistant","content":[],"stopReason":"error",...}}
  29.680 out  {"type":"turn_end",...}
  29.681 out  {"type":"agent_end","willRetry":false,...}
  29.681 out  {"type":"agent_settled","aborted":true}
  29.681 out  {"id":"a1","type":"response","command":"abort","success":true}
```

Total from the cancel to the settle: **6 ms**. `get_state` afterwards: `isStreaming: false`. The ending
pi recorded is the same shape case A recorded — an assistant message with no content and
`stopReason: "error"` — which matters beyond this change: `turnEndingOf` in `internal/agent/pi/sessions.go`
reads exactly that tail and calls it nothing-owed, so a cut answered this way does not arm a closing ask
and does not arm the boot re-ask row 8.5 of `carry-agent-questions-to-the-interface` just built.

## G is the trap: cancelling an ask on its own is not a cut, it is a fake answer

The same cancel without a pending `abort` (cancel, then 3 s later `abort`):

```
  45.561 in   {"type":"extension_ui_response","id":"49b7eb6f-...","cancelled":true}
  45.562 out  {"type":"tool_execution_end","toolName":"ask_user_question","result":{... "User decli..."},"isError":false,...}
  45.562 out  {"type":"message_end","message":{"role":"toolResult",...}}
  45.566 out  {"type":"turn_start"}
  45.862 out  ...thinking_delta... "\"User answered"
  46.344 out  ...thinking_delta... " where answered.\" "
  46.377 out  {"type":"message_end","message":{"role":"assistant","content":[{"type":"thinking",...}],"stopReason":"stop",...}}
  46.378 out  {"type":"agent_end",...}
  46.378 out  {"type":"agent_settled","aborted":false}
  48.561 in   {"id":"a1","type":"abort"}
  48.562 out  {"id":"a1","type":"response","command":"abort","success":true}
```

The tool returned, the run continued, and the model **read the cancellation as an answer**: its thinking
was literally *"'User answered your questions' means the questions where answered"*. It then wrote a turn
with a thinking block and **no text at all**, and settled `aborted: false` — a completed run that owes the
reader a report. Had a `abort` come later, or not at all, that ending would have looked to the bridge like
`without_answer_words`: a closing ask driven for a run the reader stopped, and, after row 8.5, a boot that
re-drives the same ask from the record. A run that ends like this also *teaches the agent* that stopping
the ask means answering it.

So the cancel is not a cut. It is a part of a cut, and it is safe only in the company of an `abort` that
is already outstanding. Ordered the other way it manufactures the very false positive the last change was
written to avoid.

## The Telegram side of row 1

- `Update.update_id` "increase sequentially" and the API expects a client may have to "restore the correct
  update sequence, should they get out of order" (`core.telegram.org/bots/api/types/update`, read
  2026-11-06). `getUpdates` notes only say to recalculate `offset` after each response to avoid duplicates
  (`core.telegram.org/bots/api/methods/getupdates`, same date). **Nothing in the Bot API documents an
  ordering relation between an inbound command and an outbound edit the bot already started.** They are
  independent HTTP calls: a `/stop` message can be polled while a draft edit for the same chat is still
  outstanding, and the edit's outcome cannot be assumed to precede the command being handled. So a stop
  cannot be recognised from "the state the draft loop will leave behind"; it has to be recognised from the
  update itself. That is row 4, and it is a Telegram-shaped requirement, not a preference.
- Rate shape the FAQ states (`core.telegram.org/bots/faq`, same date): keep under one message per second in
  a single chat, 20 messages per minute in a group, otherwise 429. A cut that answers with several lines
  (outcome line, abandon notice, restart notice) sits inside that one-per-second shape or gets a 429, which
  is why the outcome has to be one line, as rows 5 and 8 already say.

## What this changes in this change

1. Row 12.2's own bound for a cut is still owed, but it is now known **not** to be the mechanism: the
   silence has a cause (a dialog blocked on stdin), and a deadline on a cut that cannot land only converts
   a 4-minute freeze into a reported 4-minute freeze. Both are wanted; the cancel is what ends the freeze.
2. Row 12.4's premise now has a named shape. "A run the kernel will not end" is, on pi 1.5.0, a run parked
   in a dialog. Before the valve is built, the cheap thing to try is the thing F measured.
3. Row 12.5's drain numbers should be written with the F number in them: a cut that lands costs 6-10 ms,
   so the grace that matters is the one given to a run that is really still answering, not the one given to
   a cut that was never going to land.
4. New row 12.10 carries the implementation of the cancel, including the two things the measurements force:
   the pending dialog id has to be remembered by the side that reads pi, and the cancel must never be sent
   on its own.
