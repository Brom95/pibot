# Proposal

## Why

The session that closed `every-menu-redrawn-in-its-message` paid twice for questions these tools exist to answer.
Its log holds 36 calls of these tools and 33 bash calls that name an OpenSpec path, and 15 of those 33 read live
specs under `openspec/specs/` - wording and requirement checks of exactly the kind the tools answer; none of them
ran an `openspec` verb by hand, because the shell refusal that names the tool was read and obeyed. The tool door
was the narrow one: the `spec` action runs a form the installed CLI refuses, `openspec show --spec telegram-bridge
--json` answering `too many arguments for 'show'. Expected 1 argument but got 2` on openspec 1.16.1; a big spec's
answer came back cut at the bound of 24,000 characters, carrying 88 of the 122 requirement names of
`telegram-bridge` with the requirement that change had just archived inside the cut part; and four calls came
back as refusals over an argument name, two of them `validate` given `change`, the name every other action of the
same tool uses. Those refusals are the behaviour the spec asks for - each named the arguments its action reads -
and each still cost a call and a retyped question, because the description does not say which argument which
action reads.

## What Changes

- The `spec` action asks the question the installed CLI declares - `show <item> --type spec --json`. The invented
  `--spec` flag goes away, and with it the deprecated `openspec spec show` verb the tool pointer offers today.
- A spec answer too big for the answer's bound comes back narrowed by the CLI's own narrowing options, and the
  answer says what it did: the requirement count, every requirement's name with the number that reads it, and no
  raw JSON cut mid-sentence.
- A new argument reads one requirement: `requirement: <number>`, which runs the CLI's `-r <n>` - measured at
  1,148 characters for one requirement of this repository's biggest spec.
- An action that names a change accepts either name the CLI uses for that value (`change` and `item`). Additive:
  no call that works today breaks.
- The descriptions of the tools this project adds to a session carry four parts each: what the tool answers, the
  call or shell command it stands in for, which argument each action reads, and where the tool is the wrong door.
  Written against the two outside guides the research note names.
- The `review-agent-tools` skill gains the description check taken from those guides - a section in the skill that
  already carries the tool checklist, not a second skill.
- The answer that lists a project's active changes says what each change **is about**, in that change's own words:
  the one-line note `openspec new change --description` writes into its `README.md`, or where the change keeps no
  such note, the first paragraph of its `proposal.md`, cut at whole words with the length it cut from named. One
  call answers "which changes are open, how far has each got, and what is each about"; today that is the list call
  plus a shell read of every change's proposal - which is what this session did on 2026-11-14.

Nothing here is breaking: every action, argument and refusal that works today keeps working.

## Capabilities

### New Capabilities

None. The behaviour belongs to two capabilities this project already has.

### Modified Capabilities

- `openspec-workflow-access`: the wrapper answers a spec that overflows the bound in the CLI's own narrowed shape
  and names the narrowing; one requirement is readable by number; an argument naming a change is accepted under
  either name the CLI uses; the list of active changes says what each change is about in the change's own words;
  a tool description carries the arguments each action reads and where the tool is the wrong door.
- `agent-tool-review`: the checklist the machine installs covers the four parts a description must carry, and
  names the outside source a part of it came from.

## Impact

- `tools/agent-extensions/openspec-core.js` - the action table's argv for `show`/`spec`, the argument aliasing,
  and the reader of a change's own words about what it is about (its `README.md` note, else the first paragraph of
  its `proposal.md`), bounded at whole words.
- `tools/agent-extensions/workbench.ts` - the projection of an over-large spec answer, the per-requirement read,
  the tool descriptions and their parameter descriptions.
- `tools/agent-skills/review-agent-tools/SKILL.md` - the new section and its version.
- Their tests: `openspec-core.test.js`, `workbench.wiring.test.mjs`, `installer.test.mjs` for the skills.
- The installed copies refresh through `tools/agent-extensions/install.sh` and `tools/agent-skills/install.sh`. A
  running bridge keeps the code it loaded: the live re-measurement happens in the process after a restart, which
  stays the reader's word.
