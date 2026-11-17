# Tasks

## 1. The journal tool answers each question once

- [ ] 1.1 The anchored reading becomes the default and the around shape becomes a parameter of find, with the raw reading kept under a name the caller gives
  Verify: node --test over tools/agent-extensions/journal-core.test.mjs and journal.wiring.test.mjs, red first: a test asserting that ONE call names both the count that matched and the lines dropped as payload, where the session of 2026-11-17 needed five calls for that one question; the named raw escape still answers the older reading; the suite's pass counts before and after quoted from the run.
- [ ] 1.2 The state answer carries the artifact revision and the agent-side pair, so the deploy question is answered by one call
  Verify: node --test red first: a test that the state answer names the artifact stamped revision and modified flag, the installed copy of the agent surface, and the start stamp of the answering process; then the live reading: the same question answered in one call where tonight 14:24:38, 14:25:20 and 14:26:24 each asked it as two.

## 2. The surface carries a measured budget for its own descriptions
- [ ] 2.1 A test in the extension measures the descriptions the surface sends with every request and refuses when the budget is crossed
  Verify: node --test on the new budget test, red first at today's baseline of 21607 characters across 65 description strings in tools/agent-extensions/workbench.ts (about 5401 tokens at the harness estimate): it stays red until the trims bring the total, and every single description, under the bound it states; the per-tool figures quoted from the run.

## 3. The installed surface says where its source is

- [ ] 3.1 The installed surface names the repository its files come from and the map from each installed file to its source
  Verify: node --test red first: an answer reachable from the surface naming the source checkout of this surface and the installed-to-source map for the extension, the skills and the rules file, and answering absent when the checkout is not on the machine; then the live reading in a project that is not this repository, quoting the answer and stating that no filesystem search was needed to get there.