# Design

## Context

See proposal.md - Why. The code the decision has to fit:

- `surfaceReading` (`tools/agent-extensions/workbench.ts`) splits what the harness reports into this
  repository's own doors and `foreign` - registered, not sourced `builtin:...`, not ours, and *not in the
  declared list*. `modeNoticeText` hands `toolCatalog` the hidden doors plus `foreign`, so a door the harness
  declares is a name the catalog never sees. On this machine that is 16 foreign doors reported, 11 of them
  declared and active (the live tool table of 2026-11-25).
- `toolCatalog` already refuses to swallow a name: a reported door no group carries arrives as
  `no tag covers: ...`, and `mode-notice-catalog.test.mjs` fails for such a name. Feeding more names to it
  therefore cannot quietly hide anything.
- The message has a tracked price: `tools/agent-measure/tool-surface.mjs` prints the composed figure (2830
  characters over the 12 doors this extension registers, 2026-11-25), and one case of
  `mode-notice-catalog.test.mjs` refuses a mode message over 2900 characters.

## Goals / Non-Goals

**Goals:**

- Make the catalog's own promise - built from what the process reports - hold for the doors the harness
  declares, which is 11 names on this machine today.
- Give the web doors a line, so a run the standing rules send to the internet is also handed the door.
- Keep the message one line per kind of work rather than one line per door, and quote its price on both sides.

**Non-Goals:**

- Declaring anything to the model with `setActiveTools`. That lever has its own requirement ("The way a run is
  pointed at ready tools is chosen by a reading") and its own reading; this change does not move it.
- Naming the harness's own builtins (`read`, `bash`, `edit`, `write`, `grep`, `find`, `ls`, `powershell`,
  `codemode`, `tool_search`): the message already names the shell they are the shell of.
- Saying anything about a door's quality - its description, its cost per call, whether it is worth calling.

## Decisions

1. **The catalog is fed every reported door that is not a harness builtin, declared or not.** The builtin test
   stays the source the harness reports (`builtin:...`), not a name list kept here.
   Rejected: a web-only sentence written into `modeNoticeText` - it would name 2 of the 11 active foreign doors
   this machine reports and leave the identical hole for the other 9 and for whatever an extension installs
   next.
   Rejected: declaring those doors at run start - the wording candidate costs one catalog line per kind of work,
   a declaration costs the door's whole description on every request (this repository's own 12 deferred doors
   measured at 34 576 characters of door text by `tools/agent-measure/tool-surface.mjs`, 2026-11-25), and the
   requirement above asks both candidates to be priced before either is installed.
2. **The web doors are a kind of work of their own**, in one group with `web_search` and `web_fetch`, tagged
   with what they take over in the shell (a URL pulled with `curl` or `wget`, a search engine swept by hand).
   The alternative - folding them into the existing source-search group - was rejected: reading the web is not
   reading the checkout, and a run that searches for a fact the repository does not hold is a different thought
   from a run that greps its own tree.
3. **Shapes come from what the machine answers**, read from `describeTool` on this machine rather than written
   from memory: `web_search { query, maxResults, timeoutMs }`, `web_fetch { url, maxChars, timeoutMs }`,
   `lens_diagnostics { source, scope, paths, mode }`, `pi_lens_activate_tools { tools }`.
   `lens_diagnostics` joins the existing group for settings and type readings; `pi_lens_activate_tools` gets a
   group of its own, because what it replaces is not shell work at all - it is the call that makes another
   extension's situational doors callable.
4. **The price is measured in the same fixture on both sides.** The 2900-character bound keeps its place for
   the message composed over this repository's own doors (it is unchanged by this work); the new case, built on
   the door set this machine reports, prints its own figure and carries its own bound, so the growth is a
   quoted number and not an impression.

## Risks / Trade-offs

- A run is told about a door it cannot call as a tool of its own -> the message's preamble states the way a
  script calls a reported door (`tools.<name>({ ... })`), and the shapes printed in the catalog are the
  script-side shapes the same process answers.
- The message grows on every request of every script-only session -> the growth is one line per kind of work,
  the figures are quoted before and after, and the bound case refuses a surprise in the composition.
- Another extension renames a door -> a name the process does not report is not named (that is already a
  scenario of the requirement), so a rename costs a tag line rather than inventing a door.

## Open Questions

- Whether `lens_diagnostics` belongs in the settings-and-types line or deserves a line of its own is a wording
  choice the next surface review can take from the line lengths; this change places it in the existing group.
