# Design

## Decisions

### 1. The declaration lives in the command text, not in a new tool argument

`bash` has one field a caller fills with its own words: `command`. A second field invented for this repository
would be a second place where the same fact is written, and the two could disagree about what the caller meant -
and the guard reads the command anyway. The line is matched only on text a shell would also treat as a comment, so
no command is executed differently because of it: `# pibot-ignore: read - the file is a single minified line`.

The name in angle brackets is refused: the morning the reading was first run, a sentence *about* the rule, quoted
inside a commit message, declared a pass on a tool called `<tool>`. A declaration whose tool name is a template is
a template, not a caller.

### 2. A declaration runs the call and records; it is not a licence to be quiet

The pass is counted at the row and its reason is printed in the report, with an empty reason printed as an empty
reason. A tax paid without an answer is data: it tells the next review which rows the caller is paying without
explanation, which is a different complaint from "this tool does not answer here" and needs a different answer.

### 3. Origin, not tool name, is the number the loop moves

A list of tool names is a fact about a machine that changes when an extension is added; a *count* of names becomes
a lie without a test. So the tallies are grouped by where a tool comes from - pi's own, pibot's own extensions,
what the installer brings - and a name none of the three lists stays `unclaimed` and is printed as such, so adding
an extension moves a number rather than quietly landing in a bucket that means something else.

### 4. The ledger keeps shares, and the delta says which way is better

Counts compare badly across windows of different size, and a reading without its two timestamps is an opinion about
habits. Each row carries the window, the totals, and the two rows the routing table exists to move; the delta prints
`better` or `worse` because a report that cannot say `worse` is not a measurement. The first pair on this machine
says both words: the shell's share moved from 58% to 56% (better) while the installed surface's moved from 9% to 4%
(worse), in one pair of readings.

### 5. The review phase is a skill plus an instrument, and its authority is the reader's word

The judgement of what to change belongs to a model; the facts belong to a script; the permission belongs to the
reader. So the phase is a short skill - loaded when the reader asks, not resident in every prompt - and everything
it measures comes from one instrument that runs outside the model. The skill's rule that a change is written as a
prediction with a number in it is what makes the next reading able to refuse it.

### 6. A rehearsal may not touch the machine it is run on

`--rehearse` used to mean "pretend", while writing into the real HOME, the real unit file and the real extensions
directory. The fix is not a warning: the flag asks for the scratch root and then owns the environment - HOME, the
XDG directories, the Go caches - before a single path is computed. A rehearsal that borrows this machine's module
cache is a clean machine with a hidden appendage, so the caches move too, and the gopls it builds is a build that
really has to happen.

### 7. Where the record of the checkout goes is a fact with a secret next to it

The first draft wrote `${AGENT_DIR}/pibot.json`. That file is this product's configuration: it holds the Telegram
token and the reader's user id, and `internal/config/config.go` reads it. The ownership rule refused the write and
the token survived. The record moved to `${AGENT_DIR}/pibot/install.json`, and a test plants a fake secret at the
old path and fails if the record ever touches it again, because a safety rule that held once because of a check is
not yet a rule.
