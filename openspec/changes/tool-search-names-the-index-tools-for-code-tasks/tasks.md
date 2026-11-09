# Tasks

## 1. The losing queries, first as a test

- [ ] 1.1 A guard test asks pi's own ranker the queries measured on 2026-11-10 and quotes it red: it imports
      `Bm25Ranker` and `createToolSearchDocument` from the installed pi bundle (skips, named, when that file is
      not on the machine), ranks the shipped `repo_read`/`repo_edit` documents against fixture documents for
      `read`, `edit`, `write`, `bash`, and asserts that for each of the losing queries - `rename a function and
      update every call site`, `understand a large codebase orientation`, `which file defines this type`,
      `blast radius of a change`, `cheaper than grep for code`, `grep` - an index tool is ranked ahead of
      `read`, `edit` and `write`.
  - Verify: the test's file and case named, the red output quoting the rank each index tool held before the change
    (from the table in the proposal), and the fixture's capture date.
- [ ] 1.2 The searchable words. `repo_read` and `repo_edit` descriptions carry the task's vocabulary and the
      boundary in one clause; the parameter descriptions name what each argument is for in the same words. No seconds,
      no bytes, no keyword dump - one sentence of kind, one clause of boundary.
  - Verify: the same test green; the two descriptions quoted in full; `covered` and rank quoted for the six queries
    before and after, from the test's own output.

## 2. What the words cost, and where the mechanism is recorded

- [ ] 2.1 The prompt cost of the change is measured, not assumed: bytes of the two declarations before and after, and
      what the session's fixed prompt costs with them, in the two rules `tools/measure/agent-prompt-cost.py` prints.
  - Verify: the byte counts before and after per tool and the delta, plus the two rules' figures for the session that
    ran the measurement.
- [ ] 2.2 `NOTES.md` records what pi actually indexes, with file and lines of the installed implementation: the
      description plus schema descriptions and property names; not `promptGuidelines`, not `promptSnippet`, no tags
      field; sorting by distinct terms matched before score; `NAME_WEIGHT 3`, `k1 1.2`, `b 0.75`; exact-name
      first. And the measured rule that follows: a routing word that must be findable belongs in the description.
  - Verify: `grep -n` names the dated line, and the line carries the field list and the three constants as pi spells
    them.

## 3. Green, installed, and found by an agent that searches

- [ ] 3.1 Suites and install: `node --test tools/agent-extensions/` totals before and after, the repo-index tests by
      name green, `install.sh --extension=repo-index --force` output, and `cmp` of both installed files.
  - Verify: the totals, the two test names, the installer's lines and the `cmp` verdicts quoted.
- [ ] 3.2 A run that has the index tools inactive asks `tool_search` the six losing queries, and the answer it gets
      names the index tools; quoted from the live process, together with the process's start time.
  - Verify: the six queries with the order each answer returned, quoted from the live process, and what the process
    loaded after.
