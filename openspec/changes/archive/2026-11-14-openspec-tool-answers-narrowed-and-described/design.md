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

**D7. What a change is about comes from the change's own files, not from the CLI.** The `changes` answer gains one
line per active change. Measured on this machine 2026-11-14, the CLI has no such answer to give: `openspec list
--json` carries `name`, `completedTasks`, `totalTasks`, `lastModified` and `status` and no description of any
change; the installed 1.16.1 binary's own text for the option that stores one reads `--description <text>` -
"Description to add to README.md", so the note lives in the change's `README.md`; and the change document itself
is too big for the question - `openspec show the-agent-restarts-its-own-host --json` answers 21,171 characters for
one change, against the 24,000 this tool keeps for a whole answer, so three changes cannot be described that way
even two at a time. So the wrapper reads the note itself: `README.md` first, and where it holds nothing, the first
paragraph under `## Why` in `proposal.md`. Alternatives considered: a CLI answer for the note (rejected - there is
none to ask for, measured above); the `Why` section as a whole (rejected - measured here, its first paragraph runs
410 to 1,242 characters and the section 1,065 to 2,658, which is this tool's whole answer bound spent on the
question that exists to save a call); reading nothing and leaving the file read to the agent (rejected - that is
what this session did, a shell loop over three proposals, and it is the round trip the tool exists to remove).

**D8. `changes` widens; no tool is added.** An agent that wants "what is open, how far, and what about" asks one
question, and `changes` is the action it already asks; measured 2026-11-14 in this very session, the missing note
is the only reason a second call - a shell loop over `proposal.md` - was made at all. Alternatives considered: an
eighth tool or a second action asking almost the same question (rejected by the review checklist's own item 3 - a
verb-shaped tool that mirrors what a capable tool already answers does not pay for the description it adds to
every request, and the seven this extension registers already carry the character count section 4.4 prints).

**D9. The bound is per change, whole words, and says what it cut.** One change's words are kept to 220 characters,
cut at the last whole word, with the characters left out counted; when neither a note nor a proposal exists, the
line says so in words instead of printing a blank. A note is bounded the same way as a fallback, so the answer's
shape does not depend on which door the words came from. Alternative: no bound per change (rejected - the answer's
own bound is what keeps one reply from eating the session, and an unbounded fallback would hit it first).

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
- The fallback quotes a proposal, which is written before the work and can name a plan the change later dropped →
  the line says in words that the quote came from the proposal and not from the change's own note, so the caller
  reads it as the plan's opening rather than as the change's summary; the note, where it exists, is the change's
  own sentence about itself and needs no such warning.

## Migration Plan

Change the action table and the description text, run the extension's own tests, then
`tools/agent-extensions/install.sh` and `tools/agent-skills/install.sh` so the machine holds the new copy. The
running bridge keeps what it loaded; the live reading belongs to the process after a restart, which the reader
asks for. Roll back by re-installing the previous copy - nothing here writes to a project's state.

## Open Questions

None that would change the specs, the approach or the task list. Whether the reader restarts the bridge now or
later changes only when the live reading can be taken.
