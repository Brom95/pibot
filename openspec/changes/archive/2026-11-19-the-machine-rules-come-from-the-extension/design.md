# Design

## Context

See proposal.md for motivation. What is measured today (2026-11-18, this checkout):

- `tools/agent-rules/AGENTS.md`: 13 742 characters, 2 406 words, 76 sentences; 46 of them (61 percent) run past 25
  words, the longest at 71. Six numbered rules and one installer marker.
- Rule 1 carries two paragraphs about this machine's tool surface, 2 185 characters in all: the deferral paragraph
  (1 595) and the installed-copies paragraph (585).
- `tools/agent-environment/agent-env.sh` keeps a parts table of four parts; the first is
  `file|AGENTS.md|tools/agent-rules/AGENTS.md|${AGENT_DIR}/AGENTS.md`. Its installer tests and
  `tools/agent-environment/test/drift.sh` probe exactly that part for installed, differs, missing and foreign-file
  states.
- The extension already reports the surface live: row 3.1 of the-rules-name-the-way-to-a-tool-not-the-tools injects a
  run-start message naming the mode, the eleven tool names and the counts of the process (measured live in a fresh
  process: registered 11, declared 0, hidden 11).
- pi's own machinery for a standing text an extension owns: `event.systemPromptOptions.sections` in
  `before_agent_start`; custom sections render as `<name>\ncontent\n</name>` and pi diffs the sections the model
  already has against the desired ones, appending a patch for the parts that changed
  (dist/core/system-prompt.js near lines 114-136; docs/extensions.md, "before_agent_start").

## Goals / Non-Goals

**Goals:**

- The standing rules reach a session from the code that runs the session, with no install step in between.
- The text is measured as it ships: a size bound, a sentence-shape bound, and the existing way assertion, now read
  out of the composed text.
- The agent directory stops being a place this repository owns, so the reader's own file at that path is his.

**Non-Goals:**

- Moving the OpenSpec, journal or skills parts of the installer: only the rules entry leaves the parts table.
- Changing what the rules say as machine policy. This change moves and edits their shape; a policy change is its own
  change.
- Making a bare pi without extensions read these rules. That is a real consequence and it is listed under Risks.

## Decisions

**1. The vehicle is a named prompt section written by the extension, not a file and not an injected message.**
pi renders custom sections as a tag-wrapped part of the structured prompt, diffs them against what the model already
has, and patches only what changed - so a standing text that grows or is corrected mid-session costs one patch, not a
replayed prompt. Alternatives considered:

- Keep the installed file. Rejected: the ownership dance (`installed` / `differs` / `unowned`, the marker line the
  installer compares, the drift tests that exist to keep a foreign file intact) is the cost the reader is asking to
  stop paying, and a copy of a copy can be stale by design.
- `promptGuidelines` on the doors of this extension. Rejected on a measurement, not a hunch: those bullets are
  included only while the tool is active (docs/extensions.md, "promptGuidelines"), and every door this extension
  registers is deferred - a fresh process answers `declared to this session 0`. The text would never be sent.
- One injected message per session, as the mode notice does. Rejected for the standing rules: a message is history,
  so it cannot be re-shown or replaced when the text changes, and the rules would then be a note the session saw once
  at an arbitrary point. The mode notice is the right shape for what it carries: facts about the process, current by
  construction.
- `--append-system-prompt`. Rejected: it is a per-invocation CLI flag, so the bridge would carry machine policy in
  its own arguments, and the text it appends is not one of the diff-able parts.

**2. The text lives in the extension's source as data, and the tests measure it built rather than scanned.**
The surface-budget test already chose this method and recorded why: a literal scan of the source undercounted
repeatedly, while the built surface measured as it ships found the numbers. The same applies to a standing text that
the extension composes. The repository copy at `tools/agent-rules/AGENTS.md` is withdrawn so there is exactly one
source; a run reading a checkout path at run time is the failure mode the harness-install measurement already names
(a run wrote the same remembered path twice and both were wrong).

**3. What leaves the standing text: the 2 185 characters of surface prose.** The deferral paragraph and the
installed-copies paragraph restate what the run-start message reports live. The standing text keeps one sentence with
the way to a tool the session was not shown and the order before the shell, because that is policy (ask before you
rebuild the work in a shell), not a fact about the process. The measured figures that make the deferral a deliberate
choice move to the tests that print them (the budget line already prints declared 0 over 0 doors and 37 432 deferred
characters) and to the change that withdrew the prose.

**4. The compaction is a measured edit, not a taste.** `tools/measure/prose-shape.mjs` already answers sentence
count, longest sentence in words, share over 25 words, and tell families with the lines they matched. The check runs
it over the composed standing text, and the bound guards the share: today 46 of 76 sentences (61 percent) run past 25
words. Every measurement a rule rests on stays either in the standing text or in a test that prints it, which is the
rule this repository already keeps for tool descriptions.

## Risks / Trade-offs

- A pi run without this extension (`--no-extensions`, another machine, a bare console pi) reads no machine rules.
  Mitigated by naming it plainly: the text is one exported constant in this checkout, and a person who wants rules at
  a path may write his own there - which is the point of the change.
- Rules become code, so a machine that wants a local variant edits the extension copy instead of a text file. That is
  already how the extension and skills behave, and `agent_surface` reports the installed-to-source map for them:
  `same`, `differs` (edited after install), `source gone`. A local edit is visible as `differs` rather than hidden in
  a copy the next install replaces.
- A changed section costs one cache miss for the prompt, once per change (pi's own statement about patches). Before,
  an install did not reach a running process at all, so the change cost nothing and appeared only at the next process.
- The installer loses its most-tested part. Its drift tests are the guard that a foreign file is left alone; they
  move to a part that remains owned, and the row that moves them has to keep the four states the tests probe
  (installed, differs, missing, foreign).
