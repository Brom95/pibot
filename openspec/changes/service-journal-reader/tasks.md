# Tasks: service_journal reads the journal and the running artifact

## 1. What the running process actually is

- [ ] 1.1 `state` says whether the unit rebuilds anything and whether the process carries the artifact on disk.
  Verify: `journal-core.test.mjs` - "state says the restart rebuilds nothing and the disk artifact is newer than
  the running process" feeds a `systemctl show` record with no `ExecStart`-built helper and an artifact written
  after `ActiveEnterTimestamp`, and asserts both derived lines appear; red first, the same fixture before the code
  answers no such line.
- [ ] 1.2 `state` on a unit that is not loaded names the scope it read and offers the units that do match.
  Verify: "state on an unknown unit names the scope and the near matches" asserts the refusal line, the scope and
  at least one near match, with nothing else in the answer.
- [ ] 1.3 `units` lists units with their state, capped, and says how many it read.
  Verify: "units reports the failed unit and states read versus shown" asserts the failed unit appears, and that
  the answer carries both counts.
- [ ] 1.4 The tool reaches the surface a session builds, and an unknown action is refused.
  Verify: `journal.wiring.test.mjs` - "the surface a session builds carries service_journal and answers through
  the core" asserts the tool appears in the built surface, that its description names every action and says a
  count is measured rather than implied by a shown list, and that execute reaches the core through the injected
  runner; the same file asserts an unknown action is refused and names the actions it does answer.

## 2. The number is the number, and the repetition does not arrive

- [ ] 2.1 `count` counts over the whole window, and a ceiling is stated as a floor.
  Verify: "count answers an exact N over the window and says at least when the ceiling was reached" asserts an
  exact count for a fixture below the ceiling and the "at least" wording for one at it.
- [ ] 2.2 `find` shows at most the cap and says "showing K of N".
  Verify: "find prints showing K of N and never more than the cap" asserts the phrase, the two numbers and the
  line count actually returned.
- [ ] 2.3 A line longer than the bound arrives cut, with its full length stated.
  Verify: "a long line arrives cut with its length named" feeds a 4 KB `MESSAGE` and asserts the marker and the
  length in the answer.
- [ ] 2.4 `fold` collapses look-alike lines into one counted group.
  Verify: "fifty look-alike lines fold into one group counted fifty" asserts the count, the first and last times,
  one example line and the normalization that was used.
- [ ] 2.5 An anchored reading drops the payload match and says how many lines it dropped.
  Verify: "the anchored reading drops the line whose payload quotes the phrase" reproduces the 12:22 false
  positive: a plain reading counts 1, an anchored reading counts 0 and reports one line dropped as a payload match.
- [ ] 2.6 `around` returns the lines either side and names the window they came from.
  Verify: "around returns the neighbourhood of a match with its window named" asserts both sides and the window.
- [ ] 2.7 A machine with no journal reader is answered with one sentence and nothing else.
  Verify: "no journal on the machine answers a refusal and no sections" asserts the answer is a single refusal
  naming whether the reader is absent or the scope unreachable.

## 3. The change closes itself out

- [ ] 3.1 The extension suite runs green and the change validates strictly.
  Verify: `node --test tools/agent-extensions/` prints its pass and fail counts with fail at 0, and
  `openspec validate service-journal-reader --strict` exits clean - both quoted from their own output.
- [ ] 3.2 The installed copy is the one a session reaches, and one real answer comes from this machine's journal.
  Verify: `install.sh --check` reports `same` for the workbench files; the installed copy driven against this
  machine answers `state` for `pibot.service` with the artifact line and its build time, and answers `fold` for the
  last hour with at least one counted group; and the question this session answered with 23 `journalctl` shell
  calls is answered by at most 3 calls of this tool - quoted from that run, with the call count stated.

## 4. The analysis is not allowed to stay narrow

- [ ] 4.1 The machine's rules file says a session analysis must name the shape that transfers.
  Verify: the rule line is quoted from `tools/agent-rules/AGENTS.md`, `install.sh` for the agent environment
  reports the installed copy the same, and the measured failure that motivated it is quoted from this session: the
  analysis first offered two tools bound to this repository and the reader answered "Это все слишком узко и не
  поможет в работе над другими проектами".

## Workflow follow-up

- Archive the change once every row is closed and the reader has given its named word for the archive.
- Verify the archived result: the two new capabilities appear in `openspec/specs/` with their Purpose text carried
  over, and no `TBD` placeholder was left behind.
