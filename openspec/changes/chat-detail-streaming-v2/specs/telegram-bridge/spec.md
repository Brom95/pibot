# Spec Delta

## Purpose

The intermediate and final agent output is now delivered as a single consolidated
live message owned by the `agent-message-streaming` capability, so the old
per-run rich-draft requirement is superseded.

## REMOVED Requirements

### Requirement: Stream rich message drafts

This requirement is removed; the behaviour now lives in the
`agent-message-streaming` capability, which streams the whole run (thinking, tool
actions, and the final answer) as one live draft and finalises it with the final
answer.
