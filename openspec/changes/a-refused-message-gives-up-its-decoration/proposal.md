# Proposal

## Why

The refusal that the previous change made legible happened again, half an hour after the new binary went live, and
the journal named the shapes this time. Measured 2026-11-10 15:16:10 and 15:16:11, chat 123456789, under PID
3314784: two `sendRichMessage` calls, both answered `400 … RICH_MESSAGE_BLOCK_UNSUPPORTED`, and the loss record
naming the payload's block kinds as `paragraph, divider, thinking, details, footer`. The run's content is
`paragraph`, `thinking`, `details`. What the final-message method does not take is the decoration the bridge lays
over every message of its own accord: `divider` and `footer`. The reader loses the run's content because of a line
he could read in any other message of the run.

## What Changes

- A rich message the transport refuses is offered again **with the statusline structure taken off** - the header
  run up to and including its `divider`, and every `footer` block - and the run's content in it stays whole. The
  second offer is the same content, undecorated. This applies wherever a message of the run's content is sent:
  the block boundary, the buffer window, the batch, the run's answer.
- The live streamed draft is untouched by this: while the bridge is pushing a draft, the decoration is there, as
  the statusline requirement says. Only a message the transport refused sheds it.
- The journal says which shape the transport took, and names the shapes that were taken off - so the block type
  the final-message method refuses stops being a guess, and the answer is one line rather than an experiment.
- A payload with nothing to take off is offered as it was built: the second knock costs one call, and the loss
  rule the previous change wrote is unchanged in that case.
- If both shapes are refused, the reader is told what he did not get, exactly as the archived rule states, and the
  kinds named there are the kinds of what was last offered - the content, not the decoration the reader has
  elsewhere.

## Capabilities

### New Capabilities

None. This is the same delivery door and the same statusline, with one more thing they are willing to give up.

### Modified Capabilities

- `agent-message-streaming`: "A delivery the transport refuses is retried and then named" - the retry offers the
  same content without the bridge's own decoration, and a payload with no decoration is offered unchanged.
- `message-footer-statusline`: "Render a footer statusline on every agent message" - the decoration is rendered on
  every message, and a message the transport refused for its shape is sent without it; the streamed draft keeps it.
- `diagnostic-journal`: "The journal states what happened, not what was intended" - the record of a refusal names
  the shapes the bridge took off for the second offer and says which shape the transport took.

## Impact

- `internal/bot/bot.go` - the one place that turns blocks into a rich message gains the second shape; the doors
  that send run content (`deliverDraftBlocks`, `emitBufferMessages`, `sendBufferIfActive`, `flushBatch`,
  `sendAnswerBlocks`) inherit it without carrying the rule themselves.
- `internal/ui/telegram/statusline_parts.go` - `StripStatusLine` already removes exactly this structure; it is
  reused, not re-described.
- No config, no new setting, no new sentence in the interface table: what changes is the shape of what is sent and
  what the daemon's journal says about it.
