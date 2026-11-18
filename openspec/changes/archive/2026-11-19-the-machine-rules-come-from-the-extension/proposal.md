# Proposal: the machine rules come from the extension

## Why
The standing rules every pi process of this machine reads are a file: `tools/agent-rules/AGENTS.md` is copied by
`tools/agent-environment/agent-env.sh` to the agent directory, where the installer then owns it - it reports
`installed`, `differs`, and `unowned`, and refuses to overwrite a file somebody else wrote. That is a copy of a copy:
the text has to be installed before it reaches a session, a machine that edits it locally shows up as drift until
someone re-runs the installer, and the reader's own rules file at the same path is a thing this repository has to
work around rather than a thing he owns.

The text is also the largest thing a session reads. Measured 2026-11-18 on this checkout: 13 742 characters,
2 406 words, 76 sentences, of which 46 (61 percent) run past 25 words, the longest at 71. Two paragraphs of it, 2 185
characters, describe the tool surface of this machine, and the extension now reports that surface itself at the start
of a run - the mode, the tools it registers, and the counts of the process (row 3.1 of
the-rules-name-the-way-to-a-tool-not-the-tools). So a fifth of the standing text is a hand-written copy of something
the process answers live and current by construction.

## What Changes
- The standing machine rules stop being a file the installer writes and own. The workbench extension composes them as
  a custom prompt section at the start of a run, and pi diffs prompt sections and patches only the ones that changed
  (docs/extensions.md, systemPromptOptions.sections; buildSystemPromptSections, dist/core/system-prompt.js).
- The surface and mode paragraphs leave the standing text: the run-start notice carries the mode, the tool names and
  the counts; the standing text keeps one sentence naming the way to a tool the session was not shown and the order
  that puts asking it before a shell.
- The standing rules are edited, not merely moved: a bound on their size lives in a test, and the prose instrument
  `tools/measure/prose-shape.mjs` is run over the composed text so the share of long sentences is a number the next
  review re-measures rather than a feeling.
- The environment installer drops the rules file from its parts table: no install, no check line, no ownership
  record. Its drift tests move to a part the installer still owns.
- **BREAKING** `~/.pi/agent/AGENTS.md` is no longer installed and the copy on this machine is deleted. A file at that
  path becomes the reader's own; nothing this repository ships writes it.
- **BREAKING** the checks that read the rules file read the composed section instead: the way assertion in
  `tools/agent-extensions/tool-surface-budget.test.mjs` and the installer's own tests.

## Capabilities
### New Capabilities
None.

### Modified Capabilities
- `agent-tool-review`: added requirements about where the standing machine rules come from - composed by the
  extension as a prompt section whose size and prose shape are measured - and about what the installer no longer
  writes at the agent directory.

## Impact
- `tools/agent-extensions/workbench.ts`: the standing text as data in the extension's source, and a run-start
  handler that writes it into the run's prompt sections.
- `tools/agent-environment/agent-env.sh`: the AGENTS.md entry leaves the parts table; `./install.sh --check` stops
  naming a rules file. `tools/agent-environment/installer.test.mjs` and `tools/agent-environment/test/drift.sh`
  retarget their probes.
- `tools/agent-rules/AGENTS.md` is withdrawn from the repository; the text moves into the extension's source where a
  person reads and edits it.
- `~/.pi/agent/AGENTS.md`: deleted on this machine, and left to the reader from now on.
- No Go code, no bridge behaviour, no wire format changes.
