# Proposal

## Why

The session of 2026-11-17 re-read the machine's journal in five calls for one question, and asked the same "is the
code I built the code that runs?" question three times in fifteen minutes (14:24:38, 14:25:20, 14:26:24), each time
as two calls. Both costs are the shape of the tool this repository installs, not the work: the journal tool offers
six call shapes where three questions exist, and its payload guard is opt-in, so a count that reads my own quoted
words as signal is the default. The same session also measured, for the first time, what the installed surface
costs every request: 65 description strings in `tools/agent-extensions/workbench.ts`, 21 607 characters, roughly
5 401 tokens, in every project on this machine, with one tool's own description at 2 502 characters and a
one-action tool at 1 838. And the session worked in this repository, where the sources of that surface are
reachable; a session in another project has no checkout of it and no door that names where the installed files come
from, so a defect found there can die there.

## What Changes

- The journal tool answers a repeated question once: the anchor reading (line's own text, payload matches reported
  as dropped) becomes the default for the count and find shapes, with an explicit escape for the older raw reading,
  and the `around` shape becomes a parameter of `find` rather than a separate action. Both numbers - matched and
  dropped - stay in the answer, so a default does not hide what it removed.
- The `state` answer of the journal tool carries the artifact's own revision (`vcs.revision`, `vcs.modified` from
  `go version -m`) and the agent-side counterpart the deploy question needs: the installed extension copy and the
  start stamp of the host process, so "what runs, and is it what I built" is one call instead of the pair the
  session paid three times.
- The tool surface carries a measured budget, in a test in the extension: a bound on the total characters of the
  descriptions the surface sends with every request and on any single description, with today's figures as the
  baseline (21 607 chars / 65 strings / ~5 401 tokens; per tool: `openspec_query` own 2 502, `restart_own_host` own
  1 838, `service_journal` own 103 with 14 parameter descriptions as the shape to aim at). A trim that deletes a
  sentence carrying a measurement is not a saving: several of these descriptions exist because a measured refusal
  happened when the sentence was absent, and the budget is spent on those traps rather than on prose.
- The installed surface names where it comes from: an answer reachable from any project states the repository that
  is the source of the installed files, and the map from installed file to source for the three machine-wide
  surfaces this repository installs (the extension, the skills, the rules file). Where the checkout is absent, the
  answer says so rather than inventing a path.

## Capabilities

### New Capabilities

None. All three findings sit under capabilities this project already holds.

### Modified Capabilities

- `machine-journal-reading`: the requirement that folds repetition and refuses to count a payload match as signal
  makes the anchored reading the default rather than an offer, and the requirement that reports what artifact a
  unit runs and whether the process carries it gains the artifact's revision and the agent-side copy the deploy
  question is asked against.
- `agent-tool-review`: the checklist requirement gains the duty to state what the surface costs every request and
  to carry a re-measurable budget, and one requirement is added: a review of the installed surface names the
  repository its files come from, so a session in any project can record the source rather than lose the finding.

## Impact

- `tools/agent-extensions/workbench.ts` and `tools/agent-extensions/journal-core.js` (the journal tool's shapes and
  its state answer), with their tests under `tools/agent-extensions/`.
- A new test in the extension that measures the description surface of `workbench.ts` and fails when the budget is
  exceeded - tonight's extraction is the method, and the trap it fell into twice is recorded in the work record:
  descriptions defined in separate parameter-building functions are missed by a per-tool span method, so the whole
  file is what must be measured.
- `install.sh` and the extension's own startup answer: the map installed-file to source, machine-wide, with an
  honest unknown when the checkout is not on the machine.
- No Go changes in the bridge. The seam that the `harness-boundary` capability guards is untouched: the extension
  is the reader's environment installed by his own run of the installer, and this change only makes it state where
  it came from.
