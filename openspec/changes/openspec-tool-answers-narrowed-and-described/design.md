# Design

## Context

See `proposal.md` - Why, which holds the four readings this change answers. The shape of the two defects is in
`research-tool-answers-2026-11-14.md`: one action builds an argv the installed CLI refuses, and one answer is cut
by a bound the tool keeps without offering a narrower question with it.

Two constraints beyond those readings. The CLI's own verbs change between releases: `openspec spec show` still
works on 1.16.1 but answers with `Warning: The "openspec spec ..." commands are deprecated. Prefer verb-first
commands`, so a wrapper written against the old verb carries its own expiry date. And the tools here are one call
with an `action` table (`core.ACTIONS` in `openspec-core.js`), which is the shape the outside guides recommend -
so the work is not to split tools but to make the actions, their arguments and their answers mean what the
descriptions say.

## Goals / Non-Goals

**Goals:**

- The same question that cost four calls this session costs one, measured in the test that asks it.
- A bound that is honest twice over: the answer says what it left out, and the tool offers the narrower question
  in the same answer rather than sending the agent to a file.
- One value asked by one name, whichever of the CLI's two names the caller already knows.

**Non-Goals:**

- No new tools and no split of the existing ones; the action table stays.
- No routing table, dispatcher or standing measuring apparatus - the knowledge goes into the descriptions and the
  answers, per the checklist the `review-agent-tools` skill carries.
- No raise of the answer bound as the fix for the truncated spec; the bound stays, the question narrows.
- No live re-measurement on the running bridge: it holds the code it loaded, and the restart is the reader's word.

## Decisions

**D1. `spec` runs the verb the CLI declares today.** `core.ACTIONS.spec.argv` becomes
`["show", item, "--type", "spec", "--json"]`. Alternative considered: keep `["show", "--spec", item, "--json"]`
and special-case the error - rejected, the CLI has no `--spec` option on `show` (its help lists `--json`,
`--type`, `--requirements`, `-r`, `--store`), so no error handling makes the form valid. Also considered:
`openspec spec show <spec-id> --json`, which works but prints the deprecation warning quoted above - rejected, it
would put a warning about a deprecated verb into every answer, and the pointer the shell refusal gives would keep
naming that verb.

**D2. The narrowed shape is a second question, not a truncation.** For a spec question, the tool runs the CLI once
with the whole answer; when that exceeds `maxAnswerChars`, it runs the same item with `--requirements` and prints
the requirement titles as a numbered list, the numbers being the CLI's own 1-based `-r` ids. Alternatives: raise
the bound (rejected - a 122-requirement JSON is 153,515 characters on this repository, and the bound is what keeps
one answer from eating the session); tell the agent to read the file (rejected - that is what happens today, and it
is what the session log counted as 13 shell reads over `openspec/specs/`).

**D3. One requirement per call, by the number the list printed.** `args.requirement: <n>` adds `-r <n>` to the
same question. Measured on this repository: one requirement answers in 1,148 characters against 153,515 for the
whole spec. Alternative: return the whole `--requirements` JSON (49,743 characters here, still over the bound) and
cut it - rejected, that is the defect restated.

**D4. Aliasing, not renaming.** `validate`, `show` and `spec` accept `change` for the value they read as `item`;
`rows`, `status`, `linked` and `instructions` accept `item` for the value they read as `change`. The table lives in
`openspec-core.js` next to the actions, so a test names it. Alternative: rename one side - rejected, calls written
from the current descriptions would break, and the guides' point is that the agent must not have to guess, which
aliasing settles without breaking a working call.

**D5. The description carries four parts.** What the tool answers; the call or shell command it replaces; the
arguments each action reads with what that action answers; what the tool does not answer and where that belongs.
`promptGuidelines` keeps only the few imperative rules that are not description content. Alternative: leave the
descriptions and add a routing note - rejected by the skill's own rule that a table costs a session's attention
forever while a line in the right description costs it once.

**D6. The outside standard is cited where it is used.** The skill's new section names both sources and the date
they were read, beside this project's own measured numbers, so a later review can re-read the standard rather than
take it on faith.

## Risks / Trade-offs

- The title list drops scenario text that the full answer carried → the list names the count and the number that
  reads any one requirement, and the scenarios of a requirement the agent actually needs are one call away.
- A caller may act on a number from a list another call printed, after the spec changed → the answer prints the
  count it read in the same breath as the numbers, and a number above the count is refused with that count named.
- Aliasing widens what a call may say → an argument that reaches neither accepted name still meets the refusal that
  names the action's own arguments, which is the requirement that already holds.
- Descriptions grow, and every description costs context in every request → the growth is measured, not assumed:
  the character count of each tool's description is printed by the test, and the four-part shape is what buys the
  saved calls.

## Migration Plan

Change the action table and the description text, run the extension's own tests, then
`tools/agent-extensions/install.sh` and `tools/agent-skills/install.sh` so the machine holds the new copy. The
running bridge keeps what it loaded; the live reading belongs to the process after a restart, which the reader
asks for. Roll back by re-installing the previous copy - nothing here writes to a project's state.

## Open Questions

None that would change the specs, the approach or the task list. Whether the reader restarts the bridge now or
later changes only when the live reading can be taken.
