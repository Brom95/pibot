# Design

## The ending in one sentence

The harness takes a call when the model names a tool that the run declared. Name one it does not, and the
model's markup comes back as ordinary assistant text: `pi` records no `toolCall`, no `toolResult`, and the
turn closes with `stopReason: stop`. Measured 2026-11-08 in three sessions and quoted in `proposal.md`.

## What the code already holds

| Piece | Where | What it does today |
|---|---|---|
| markup regexes | `internal/agent/pi/protocol.go` (`answerToolCallBlocks`, `answerToolCallFragments`) | recognise the markup to strip it |
| the ending | same file, `EndingCarriesCallAsText`, `EndingKind` | reports `EndingCallAsText` |
| the ask the agent gets | same file, `ClosingAskForUnexecutedCall`, `ClosingAskFor; | asks to re-issue the call |
| the bound | `internal/pi/manager.go` `closingAskChainLimit = 2` | at most two runs in a row are asked |
| the reader's line | `internal/ui/telegram/wording.go` `RunClosedCallNotExecuted`, chosen in `internal/bot/bot.go` `closingNoticeFor` | says a request was written as text |
| the journal | `internal/pi/manager.go` `run closed with no answer chat=... kind=...` | names the kind, not the tool |

The name is inside text all three of these already have in hand. So the change is one extractor and three
call sites; nothing new travels between layers.

## Decisions

**D1 - the extractor is one regex and lives beside the ones that already match the markup.** Shapes measured
on 2026-11-08: `<function=read>`, `<function=tools.write>`, `<function=code>`, `<function=codecode_mode>`, and
one call that carried `<parameter=arguments>` with a JSON body instead of named parameters. The extractor
returns the first `<function=NAME>` it finds and the empty string when there is none. A name it cannot read is
reported as no name; it never guesses.

**D2 - the reader's line names the tool, and says the harness declares no tool of that name.** The current
line already tells the reader to send the message again, which is what he does, and what reproduces the same
ending. Naming the tool is the difference between "send again" and "send again, or stop reaching for
`read`". When the extractor returns the empty string, the line stays as it is worded now: a name is never
invented.

**D3 - the ask says which name is not declared, and stops asking the agent to fix the form.** Today the ask
says "re-issue the call in the form this harness takes calls". In every measured case the form was readable
and the name was the failure, so the ask invited the run to repeat exactly that: 17 consecutive messages
reaching for `code` in one session. The new ask keeps the sentence about the run not being finished and adds
the name and the fact.

**D4 - the journal carries the name.** `diagnostic-journal` is the capability whose whole point is that a
reader can diagnose from the log; a line that drops the only new fact in this change keeps him guessing.

## Rejected

- **Scrubbing the agent's markup out of the transcript.** It is the poison that keeps the model imitating its
  own text (see `proposal.md`), and pi 1.5.0 gives the bridge no way to it: no rewind, no delete, no edit in
  the RPC command list. A fork would discard the reader's own later messages along with it.
- **Publishing the declared tool names in the ask.** The bridge does not read the declared list from the
  harness today, and an ask that lists names it did not measure is how a bridge starts lying to its agent.
- **Turning `codemode.mode` from `only` to `on`.** That setting declares `read`, `bash`, `edit` and `write`
  again, and it is the strongest lever against this failure the measurements show. It is also the reader's
  choice about what his agent may reach for, not a code defect, so the change reports it and does not touch it.
