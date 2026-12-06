# Design

## Decisions

**1. The anchored reading becomes the default; the raw reading keeps a name the caller gives.**
The session of 2026-11-17 14:27-14:28 asked one question in five calls, and only the fifth (`count` with
`anchor:true`) answered it: "3 matched, 3 dropped as quoted payload". Four of those calls were the tool's default
telling me my own words were signal. A default is the right place for a guard that only costs the caller who wants
the raw bytes, so `anchor` moves from an opt-in to the default, and the escape keeps a name rather than becoming a
second action. The risk: existing tests assert the raw counts, so each of them must state which reading it wants
instead of being adjusted to the new number.

**2. `around` becomes a parameter of `find`, not a sixth action.**
Six actions answer three questions (what happened, how many, what artifact runs). The lines around a match are the
same reading with a wider window; a parameter says so in the call the caller already makes. The invariant the
description already carries survives: an answer that showed a capped list is not the count, and a ceiling reached
says "at least".

**3. The deploy question moves into the `state` answer of the same tool.**
Tonight the pair was read three times in fifteen minutes, twice over: `service_journal state` and then a shell call
for `go version -m` and the host's start stamp. The tool already resolves the artifact path from the unit and
already reads its bytes for the marker question, so the artifact's stamped revision (`vcs.revision`, `vcs.modified`)
is one more reading of the same file, and the agent-side half (the installed extension copy's md5 and the answering
process's start) is already computed in this extension's own reboot notice. Keeping the two halves in one answer is
what makes the next agent say the pair without being told. Where the modified flag is honest - an uncommitted
documentation tree - the answer names it rather than reporting a clean build.

**4. The description budget lives in a test, and the test reads the tool objects the extension builds.**
The first extraction walked per-tool spans of the file and undercounted twice: descriptions built in separate
functions fell outside the span, so three tools came back as zero. The test now imports `buildTools` and measures
the objects as they ship, which is also the only way to measure a door whose text moves. The bound is a total and a
per-description cap; the trims are made against it. What must not be trimmed is the trap: several of these
descriptions exist because a measured refusal happened when the sentence was absent (`openspec_query`'s synonym
note: 2 of 14 refused calls were the same question asked twice, 127 731 and 25 508 characters; `restart_own_host`:
a whole tool for one action, with one measured no-op where the guard was a rule rather than code). The budget is
spent on those, and the failure message names the largest description so a trim goes for prose first. Measured by
that test at commit 40ad6a6: 36 721 characters for ten doors (about 9 180 tokens) sent with every request to every
project on this machine, and four descriptions over the 1 800-character cap: `openspec_query` 3 069,
`service_journal` 2 608, `openspec_work` 2 217, `restart_own_host` 1 838.

**5. The provenance map is the installer's, and the extension only reads it out.**
The installer already compares installed and source files byte for byte and says `differs`, `same`, `absent`, and
which paths it installed. A second copy of that map would drift, so the extension answers from what the installer
records (its own checkout path stamped at install, plus the three machine-wide surfaces: the extension, the skills,
the rules file). When the stamped checkout is absent, the answer says the source is absent from this machine; an
invented path is worse than none, because a session would edit the wrong tree.

**6. The doors this machine never calls move behind the harness's own discovery; the visible surface becomes what
a request pays for.**
Measured over the last 30 days of this machine's own session transcripts (48 files, 12 projects, 14 732 tool calls):
`openspec_project`, `openspec_install_update` and `openspec_install_state` were called **zero** times, and those
three doors carry 4 362 of the 36 721 characters the extension sends with every request. The harness already ships
the mechanism, and this machine already runs it: `exposure: "deferred"` keeps a door registered and callable while
leaving it undeclared, and the built-in `tool_search` ranks the undeclared doors and declares a match for the next
call; `namespace { name, aliases, description, instructions }` lists a class under one heading with one short
description, and keeps the longer guidance off the request, readable by name with `describeNamespace`. Both are
documented by pi itself in `docs/extensions.md`, sections "Tool Exposure" and "Dynamic Tool Loading", release
1.5.2, read on 2026-11-18 - this repository did not measure that API and says so. Whether an agent walks a
discovery path is a measurement, not a hope, and the two paths split cleanly: `tool_search` was called 119 times in
the same 30 days and found the non-declared MCP doors that were then called over two hundred times, while a
hand-made activation meta-tool - pi-lens's `pi_lens_activate_tools` - was called **0** times. So this change adds no
meta-tool. Discovery runs through the two entries the agent already reaches for: `tool_search` (119 calls) and
`codemode` (2 224 calls, and a `deferred` door is callable from a codemode script the moment it is registered). The
risk is a session where neither is active: pi warns once and the deferred doors are then unreachable to the model.
The guard is prose plus a test - every visible door that can be answered by a hidden one names that door by its
exact call, and a test requires each hidden door to be named by at least one visible description or by the
machine-wide rules file. The bound from decision 4 then measures the declared set, which is what every request pays
for, and the deferred text becomes a second figure labelled as paid on demand.

**7. Two description bounds, because the naming text lives inside the description, and the alternative is named
rather than taken.**
The budget test ran red against a single 1 800-character cap after every trim that left meaning intact, and the
reason is structural: each of the three OpenSpec doors ends its `description` with the naming text
`core.doorNote(name)` - measured at 566 characters for `openspec_query`, 641 for `openspec_work` and 680 for
`openspec_write` - and pi shows that text as part of the same string. Six wiring guards (`4.1`, `7.3`, `2.1`,
`2.3`, `1.2`, `11`) quote whole sentences out of those three descriptions and print the sentence they demanded in
the refusal; the shortest prose that leaves all of them standing is 1 814 characters for `openspec_query` alone. So
the cap is stated twice: 1 800 for a door whose description carries prose only, 2 400 for a door that also carries
the generated note, and the test's own comment records these figures so the next review re-measures them instead of
arguing them. The alternative is named in the same place and not taken here: pi's documentation (release 1.5.2,
"Custom Tools") states that a custom tool reaches the prompt as a one-line `promptSnippet` in `<tools>` plus
`promptGuidelines` bullets in `<rules>` while the tool is active, and that Pi diffs the prompt sections and appends
a patch rather than resending the whole prompt. Moving the naming note into `promptGuidelines` would cost the same
tokens and bring every description back under 1 800; it is a change of where the text sits, and it would move the
guard that reads the naming text out of the description and into the guidelines with it. That is the reader's word
to take, not this change's.

## Consequences

- The journal tool's own tests and the live reading script must state which reading each of them asks for; the
  default change is not a number tweak.
- The extension grows its first measurement of itself: a test whose only job is to fail when the surface gets
  bigger than the figure a dated note recorded, and which prints both figures - declared and deferred - every run.
- Hiding three doors took 4 362 characters off the surface every request pays without cutting one sentence of
  prose, and it left the trims decision 4 asks for standing where they belong: on the four descriptions that are
  declared and read. `service_journal` came down 2 608 to 1 475 by cutting only what its own guidelines and its own
  answers already say.
- A session working in another repository gains a way to point a finding at this repository's sources, which is how
  a fix found elsewhere reaches the sources of this surface instead of dying in that project's checklist.
