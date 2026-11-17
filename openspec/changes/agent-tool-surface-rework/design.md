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

**4. The description budget lives in a test, and the test reads the whole file.**
Today's figures (21 607 characters, 65 strings, roughly 5 401 tokens for `tools/agent-extensions/workbench.ts`)
come from an extraction that undercounted twice when it walked per-tool spans: descriptions defined in separate
parameter-building functions fell outside them, so `openspec_work`, `service_journal` and `openspec_row_close`
came back as zero. The test measures the file, not the tool objects it can see. The bound is a total and a
per-description cap; the trims are made against it. What must not be trimmed is the trap: several of these
descriptions exist because a measured refusal happened when the sentence was absent (`openspec_query`'s synonym
note: 2 of 14 refused calls were the same question asked twice, 127 731 and 25 508 characters; `restart_own_host`:
a whole tool for one action, with one measured no-op where the guard was a rule rather than code). The budget is
spent on those, and the test's failure message names the largest description so a trim goes for prose first.

**5. The provenance map is the installer's, and the extension only reads it out.**
The installer already compares installed and source files byte for byte and says `differs`, `same`, `absent`, and
which paths it installed. A second copy of that map would drift, so the extension answers from what the installer
records (its own checkout path stamped at install, plus the three machine-wide surfaces: the extension, the skills,
the rules file). When the stamped checkout is absent, the answer says the source is absent from this machine; an
invented path is worse than none, because a session would edit the wrong tree.

## Consequences

- The journal tool's own tests and the live reading script must state which reading each of them asks for; the
  default change is not a number tweak.
- The extension grows its first measurement of itself: a test whose only job is to fail when the surface gets
  bigger than the figure a dated note recorded.
- A session working in another repository gains a way to point a finding at this repository's sources, which is how
  a fix found elsewhere reaches the sources of this surface instead of dying in that project's checklist.
