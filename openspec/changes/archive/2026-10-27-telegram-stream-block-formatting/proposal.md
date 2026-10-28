# Proposal

## Why

The Telegram delivery chain now finalises every agent run, but the
user-facing block structure is too flat for the owner to follow how the agent
actually works:

- the agent's thinking is emitted without an explicit heading and the content
  is not presented as a distinct "Thinking" block with a body;
- tool actions are folded into the single streamed draft instead of being
  delivered as separate messages, so the owner cannot attribute an action to a
  concrete step;
- delivery granularity is coarse, so the owner cannot watch the run as it
  happens.

The owner wants: thinking with a `Thinking` heading and the thinking text in the
body, frequent interim messages from the bot so the agent work can be observed,
and each tool call in its own message.

## What Changes

- Render the agent's thinking as a message block with a `Thinking` heading and
  the thinking text as the block body.
- Deliver each tool action the agent performs as its own message (its own
  finalised block), instead of merging it into the single streamed draft.
- Emit interim run messages during the run so the owner sees the agent work as
  it happens.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `agent-message-streaming`: the thinking rendering requirement changes from
  a bare block quotation to a block with a `Thinking` heading and body, the tool
  action rendering requirement changes from folding into one streamed draft to
  one message per tool action, and the block-style distinction requirement is
  updated accordingly.

## Impact

- `internal/pi/manager.go`: thinking block emission in the stream and the
  thinking fallback in `finish`.
- `internal/pi/vocabulary.go`: block kinds and stream tag mapping for thinking
  and tool actions.
- `internal/pi/trace.go`: block vocabulary helpers.
- `internal/bot/bot.go`: stream update/finalise handlers, draft state handling.
- `openspec/specs/agent-message-streaming/spec.md`: delta for the modified
  capability.
