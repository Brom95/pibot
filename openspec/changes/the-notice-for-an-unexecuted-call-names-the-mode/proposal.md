# Proposal

## Why

A run that takes its tool calls inside a `codemode` script still ends with a tool request written as text when the
model reaches for a harness tool by its bare name: `read`, `write`. The ask the bridge sends back says the session
declares no tool of that name, so the model writes the same name again, and the chat is left with no answer for that
turn. Measured in one session on 2026-11-18: 4 such endings, 2 of them among the last 60 calls, each costing a turn
of the run and a wait for the reader.

## What Changes

- The ask for that ending names the mode that lacks the tool: when the run's calls are taken inside a `codemode`
  script, it says so in those words and gives the form that reaches the tool, `tools.<name>({ ... })`.
- The line the chat reads for that ending carries the same fact in the reader's words, and what the run had already
  written before the request reaches the chat instead of dying with the run.
- No change to what counts as this ending, to the name quoted in it, or to how many times in a row the bridge asks.

## Capabilities

### Modified Capabilities

- `telegram-bridge`: the requirement 'The ask the bridge sends for an unexecuted call says what failed' gains the
  mode and the script form; the requirement 'A run that wrote a tool request as text is told which name it wrote'
  gains the scenario where the request follows prose the chat has not been shown yet.

## Impact

- `internal/agent/pi/protocol.go`: `closingAskUnexecutedHead`, `ClosingAskForUnexecutedCall`,
  `ClosingAskForUnexecutedCallNamed`, `nestedToolScriptName` (the ask is composed at lines 688-724).
- The delivery path in `internal/ui/telegram` that decides what a run whose ending is this one sends to the chat.
- Tests in both packages, and the vocabulary check in `internal/contract` if the ask gains a word the check reads.
- Nothing in the harness itself: the ask is text this repository composes, and the reader's own `pi` is untouched.
