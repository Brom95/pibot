# A measurement states its anchors

## Why

Two kinds of waste in one run (2026-11-16) came from the same place: a measurement did not say what text it was
about to change, and the text it was changing was not where it had been left.

The first was a mutation check - break a behaviour in `journal-core.js`, run the test that should go red, restore
the file. Six runs of it did nothing, because the snippets it was going to replace were held in my memory of the
file rather than read from it: the file on disk had been rewritten in the meantime (string concatenation became
template literals, helpers were named differently), so every anchor lookup failed inside the harness, and the
harness reported only "the test did not go red" - which reads like a result and is not one. Six runs, one false
conclusion, and no signal that the measurement never happened.

The second was text. Long text - an evidence note, a commit message, a quoted log line - was folded into a script
as a string literal, and the quoting inside it ended the string early: two calls died on a syntax error and one on
two edits resolving to the same span. Three refused calls, all of them mine, and the machine's own rules file
already names this hazard and its measurement.

What both need is stated in one shape: a measurement says which text it takes, and takes it from the thing it is
measuring. A file anchor is read from the file, and when it is not there the measurement refuses and names what
it looked for. Text meant for another program is passed as a value of its own, never as text folded into the
script around it.

## What Changes

- The workbench carries a mutation harness that reads its anchor from the file, refuses when the anchor is
  absent, and prints the anchor it used when it is present.
- The machine's rules file says that a long text travels as one argument of its own, with the count of refused
  calls this run measured.

## Capabilities

- `agent-tool-review`: a new requirement about a measurement that changes code - it names its anchors, and a
  missing anchor is a refusal rather than a result.

## Impact

- `tools/agent-extensions/mutate.mjs` and `tools/agent-extensions/mutate.test.mjs` - new.
- `tools/agent-rules/AGENTS.md` - rule 6 gains the sentence; the installed copy under `~/.pi/agent/AGENTS.md` is
  rewritten by `tools/agent-environment/agent-env.sh install`, which is the check the row runs.
- Nothing in the application changes: the reader sees the difference only as fewer wasted calls and as a
  measurement that says when it did not happen.
