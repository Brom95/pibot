# Design

## D1. One skill, not six, and it owns only what a tool cannot

A tool answers questions. Three things in the pipeline are not questions: the boundary (propose writes artifacts, and
implements only on a new request), the quality bar for an artifact (what a Verify line must be able to measure), and what
belongs to the reader's word (archive, a secret, a tap). Those, and only those, are the one skill's content - with every
step it mentions already available as a tool action or an `instructions` answer. Measured against that bar: the six
skills in full carry 110 command mentions; the one skill must carry zero.

## D2. Deleting the generated surface, not patching it

`openspec update` refreshes what it finds configured. In a scratch project this evening: six skills and six prompts
after `init --tools pi`; after `rm` of all twelve and `update --force`, the CLI answers `No configured tools
found. Run "openspec init" to set up tools.` and writes nothing back. That is the durable form, and it keeps yesterday's
rule alive: this project does not carry a hand edit to a generated file.

## D3. `init` through the tool always says `--tools none`

The tool's `init` exists for one reason: a project without a root, found by a question rather than guessed. It runs
`init <path> --tools none`, because the point of the tool surface is that no agent reaches this project through
generated instruction files again. Confirmation is the absolute project path repeated exactly, the same discipline the
archive asks for; a missing confirm is a refusal with 0 spawns.

## D4. `store` is an argument, never a copied flag

Twelve commands in the skills' prose carry `--store <id>`, and an agent that forgets it asks a different root. The
core table already refuses an unknown argument, so the store rides the same rail: declared per action where
`openspec <verb> --help` shows the flag (ten actions), refused where it does not (`store list`, `templates`,
`init`), and appended last so the CLI's own parsing is untouched.

## D5. What yesterday's requirement becomes

`The generated skills stay the CLI's own files` forbade a local edit to a generated skill. It keeps meaning exactly
that, and gains the case this change is: retiring the generated surface means removing it entire, quoting the generator's
own answer that nothing is configured, and keeping one owned skill in its place. A half-retirement - deleting one of six,
patching another - is what the requirement is there to prevent.
