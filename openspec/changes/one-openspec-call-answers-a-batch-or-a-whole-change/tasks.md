# Tasks

## 1. The batch

- [ ] 1.1 `openspec_query` takes `calls`: an array of `{ action, args }`, answered in order against one root, each
      answer under its own heading and clipped as a single answer is.
  - Verify: the core test asserts the composition and the cap constant; the wiring test answers a three-question list
    against scratch fixtures and quotes the headings and the counts inside them.
- [ ] 1.2 A malformed element answers as it would alone, and an over-long list is refused whole with its length and 0 CLI
      runs.
  - Verify: the wiring test asserts both, counting the CLI: the refusal makes 0 calls, and a list with one bad element
    comes back with one refusal and the rest answered.
- [ ] 1.3 A batch writes nothing.
  - Verify: the wiring test hashes the fixture files before and after a batch that asks every read action the tool has,
    and asserts the hashes are equal.

## 2. The whole-change answer

- [ ] 2.1 `linked` returns the parts: identity, artifact states in the CLI's words, open rows with their Verify lines,
      the capabilities named under `specs/` of the change, validation, and the counts - each stamped with its source.
  - Verify: the wiring test asserts each part's heading and its stamped source against scratch fixtures, and asserts a
    change without a delta directory says so as a part while the rest answer.
- [ ] 2.2 The installed copy carries the batch and the composed answer, and a fresh process answers them.
  - Verify: `install.sh` output, `cmp` of installed against repository source, the suite totals, and one live
    `openspec_query` with `calls` over this repository plus one live `linked` of a real change - both answers
    quoted, with the process's MainPID and start time.

## 3. Where the two promises meet

- [ ] 3.1 The narrower `One call returns what is linked to a change` (added unarchived by
      `openspec-commands-as-agent-tools`) and this change's whole-change requirement are reconciled so the spec keeps
      one of them, not two that say different amounts.
  - Verify: decision D5 in this change's `design.md` names which text survives and what the archive order does about
    it, and when either change archives, the surviving requirement text is quoted in that archive's evidence.
