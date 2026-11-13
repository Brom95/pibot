# A woken agent reads where it stood before it touches anything

> WITHDRAWN 2026-11-13, on the Master's word, after it was done. Every row of this change closed on 2026-11-13: a woken
> run asked `tools/measure/where-i-stood.mjs` for its commits, its open rows and its last dispatch before touching
> anything. The script and the skill that told a run to ask for it are deleted with the rest of the layer the same day,
> so the direction has no mechanism left; a woken run reads itself back through `vcc_recall` and git, which are the
> harness's own tools. The rows stay ticked exactly as they closed.


## Why, measured

This run was rebooted twice by my own deploy and once more by the bridge. Each time I came back guessing: which
of the work had landed, which rows were closed, which deploy moment the book had recorded. Nothing in the
machine told me where to look, so I re-derived it from memory - and re-did part of the work. The gap is not
pi's, and it is not the compaction's. It is ours, and it is countable:

| what a woken agent needs | where it lives | is it named anywhere it would be read |
| --- | --- | --- |
| the run's own earlier turns, including the compacted ones | pi keeps them, and `vcc_recall` reads them | **0** mentions in `tools/agent-rules/AGENTS.md`, **0** in the installed `~/.pi/agent/AGENTS.md`, **0** in any skill |
| what landed, with the number and the why | git log | the routing table hands `git` to the shell and says nothing about reading it back |
| what is finished and by what proof | openspec rows and their notes | the pipeline skill says how to write them, never how to pick a change back up cold |
| which change became live and when | `~/.pibot/journal/effectiveness.jsonl` | the reviewer skill reads it for windows; a woken agent is not pointed there |

So the knowledge is stored and unaddressed. The honest framing of the memory problem, in the reader's words:
"the question with memory can be solved by right use of pi-vcc and git", and what is missing is "to give the
agent the information about how to use them, so as not to lose knowledge, memories and progress". That is a
reading rule and one tool, not a store and not a summariser.

## What changes

- **One reading, one call.** New `tools/measure/where-i-stood.mjs`: the last commits and what is uncommitted,
  the open rows of every active change counted from the files, the last deploy row of the effect book and the
  last asks of the settle account, and the newest session's name. Each number carries the file or the command it
  came from. It does not summarise, does not judge, and does not pretend to read what only the harness can read:
  for the turns it prints the `vcc_recall` call to make instead.
- **The rule goes where the machine reads it.** `tools/agent-rules/AGENTS.md` - the file installed to
  `~/.pi/agent/AGENTS.md` - gains the reading order for a run that woke up: the one call, then `vcc_recall`
  over the touched files, then work. And what not to do: a step whose commit and closed row prove it is not
  repeated, and a compaction is a folded page, not an amnesia.
- **The number that is not a budget.** The same section names the trap I fell into this run: a pi-lens advisory
  printed `outside the reference window: 262k tokens (ref 200k)` - the diagnostics reference, not the
  conversation - and I read it as my own end and started shortening the work. The rule says plainly whose
  measure that is.

## Capabilities

- **Modified**: `agent-working-rules` - one requirement added: a run that wakes up reads where it stood before
  it touches anything, with the scenarios that fail when the tool counts from prose instead of from files, when
  a missing journal is reported as zero, when the reading leaks a transcript's text it was told not to read, and
  when the rule's source and the machine's copy have parted.

## Out of scope

- **A store, an embedding index, a "context notification" extension.** pi already stores the run and compacts
  it; `vcc_recall` already reads it back. This change puts the address in front of the agent, not a second
  memory beside the one that exists.
- **Teaching the agent to commit.** What a finished step must leave behind (the commit, the row's evidence, the
  journal line) is already decided by `check-the-run-before-it-settles` and the pipeline skill; the reading
  half is what was missing, and a rule about committing on a habit the rules already carry is noise.
- **Anything the harness does at compaction.** No hook on compaction, no injection into a starting run: the
  reading is a call the agent makes, and its cost is one script.
