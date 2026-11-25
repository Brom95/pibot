---
name: review-agent-tools
description: Review or write a tool that a repository adds to an agent's own session - a wrapper over a CLI, a
  question or dialog tool, a script the agent is meant to call - against what makes a tool easy for an agent to
  use, and record the measurement the next review can re-run. Use when adding or changing such a tool, when the
  reader asks what to improve about the agent's tools, or when a review of the tool surface is being written up.
license: MIT
compatibility: Any project whose agent works through tools of its own. Nothing here needs a particular harness.
metadata:
  author: brom
  version: "1.2.0"
---

# Reviewing a tool the agent uses

A tool is not a function with a docstring. It is a contract with a non-deterministic reader: the agent may call
it, answer from memory instead, fill a parameter wrongly, or reach for the shell. So a tool is judged by the
share of moments in which the agent ends up doing the right thing with it - and the cheapest place to win that
is the description and the parameter names, not the implementation.

**Before reviewing, read what was already measured.** A repository that takes this seriously keeps dated
research notes next to the change that made the claim (commonly `research-*` files inside a change directory).
Read the newest one that touches tools. Re-measure its numbers if you intend to disagree with them; do not
re-argue a number that is still reproducible.

## The checklist

Before this checklist reaches for anything new, it takes stock of what the session already used: for every tool,
skill or rule the session actually reached for, say whether it is kept, reworked, narrowed, widened or retired,
and what would change in it. The cheapest remedy in a session is usually a change to a tool already in it - two
call shapes that should have been one, a hazard the tool could absorb instead of leaving to a note - and a review
that lists only new candidates has skipped it. The items below then judge what is proposed, new or existing, on
the same grounds.

1. **Does the description name the call it replaces?** The single highest-value line a wrapper's description can
   carry: "this answers what `git log --stat` would answer; reaching for the shell here is what this tool is
   for". Name the shell commands in words. A tool whose description never mentions the alternative it is
   replacing leaves the agent to discover the door by wasting a call - and if the harness then refuses the
   wasted call, the refusal is doing the description's job at the worst possible moment, after the mistake.
2. **Is it shaped like a workflow, not like an API?** One call that does what the agent would otherwise do in
   three - fetch, filter, format - beats three passthrough calls. Count the calls a realistic task needs: that
   number is the tool's weakness.
3. **Would more tools be worse?** A tool that only mirrors an existing command or endpoint rarely earns the
   context its description costs every request. Adding a verb-shaped tool is usually the wrong answer to "the
   agent picked the wrong tool".
4. **Are the parameter names unambiguous, and the same word used for one thing across the machine?** `path` that
   means a directory here and a file there is a defect the agent will find eventually. Name what the value is
   (`change`, `project_dir`, `row`), and check what the other tools of this machine already call it.
5. **Do the names say what the tool is about?** A name that reads as something else - "the state of the tool" for
   a check of an installation - costs the agent a wrong call before the description is ever read.
6. **Does the response carry signal, not plumbing?** Human-readable names over opaque identifiers; the fields the
   next step needs, and no more. If the caller sometimes needs identifiers for a follow-up call, offer a
   verbosity knob (`concise` / `detailed`) rather than always returning both.
7. **Is the answer bounded, and is the bound honest?** Truncate with a reason and a next step ("showed 20 of 134;
   narrow with X"). Never print a floor and call it a total: a count is the number the tool counted. State
   where each number came from, so the agent can quote the answer instead of quoting its memory. When the answer
   is too big for its bound, ask the narrower question yourself - the program behind the tool usually has a
   filter for exactly this - and print what you narrowed and what remains, with the argument that reads the rest.
   A stopped document teaches the agent to go and read the file, which is the round trip the tool existed to avoid.
8. **Is the refusal a lesson?** An error must name the wrong thing, the thing wanted, and the exact call or
   argument that supplies it. An error code, a stack trace, or a bare "invalid input" teaches nothing and buys a
   second wasted call.
9. **Where the agent's judgement is at risk, put the boundary in the text.** Which actions need the human's word,
   what must never be a side effect of another failure, what the tool will not do on its own initiative. These
   sentences look like prose and behave like guardrails.
10. **Name the wrong move, not only the right one.** "A flag is not how you pass this - it is an argument of the
    call" prevents a class of mistakes a positive instruction does not.
11. **Does the description carry the four parts, in words an agent can act on?** Work it through the section
    "Reading a description as text" below: what the tool answers, the call it stands in for, which argument each
    action reads and what that argument changes in the answer, and what the tool does not answer and where that
    belongs instead.

## Reading a description as text

A tool's description is the only part of it the model reads before deciding, so it is read as an instrument, not
as documentation. The standard here is not this project's invention: it comes from Anthropic's *Writing effective
tools for AI agents* (2025-09-11), read by this repository on 2026-11-13 and again on 2026-11-14, and from the
Claude Platform guide to defining tools ("Best practices for tool definitions", read 2026-11-14). The numbers
this section is paired with are ours, and they live in the dated research notes beside the change that measured
them.

Ask four questions of the text, and treat a missing part as the defect:

1. **What does it answer?** Not the implementation - the question. "Which rows of one change are open, and what do
   their Verify lines demand" is a question; "wraps the instructions command" is not.
2. **Which call does it stand in for?** The shell command, named in words, so the agent learns the door before it
   wastes a call on the other side of it.
3. **Which argument does each action read, and what does it change in the answer?** A tool with several actions
   names the arguments per action, not one shared blob: an agent that has to discover by refusal that one action
   calls the value `item` while another calls it `change` has paid for a lesson the text could have given. Where
   the program behind the tool uses two words for one value, accept either and say so; where two names arrive with
   two different values, refuse and name both.
4. **What does it not answer, and where does that belong?** A write that lives behind a confirmation, a search this
   tool cannot do, a question that belongs to a human: naming the wrong door is what stops the call that would have
   been refused anyway. The description should carry at least three or four sentences, and every optional argument
   whose shape is not obvious needs an example of a well-formed call - a worked call beats a paragraph about it.

Check the arguments the same way: one name means one thing across the machine; every parameter says what it does
to the answer rather than that it exists; and a value the CLI would only misread (`0`, `-3`, `abc` where an ordinal
is asked for) is refused before anything runs, with the shape of a good one in the sentence.

Put the examples where the harness can carry them. Some harnesses have a field for worked inputs; pi does not -
measured against pi 1.5.2, `pi.registerTool` takes `name`, `label`, `description`, `parameters`, `promptSnippet`
and `promptGuidelines`. So a worked call goes inside the description, and a rule the model must follow goes in
`promptGuidelines` with the tool's own name spelled out, because those bullets arrive flat in the rules section.

Charge the text for what it costs. A longer description rides in every request that has the tool, so the review
prints the length of each description (a test that prints `description.length` for every registered tool is the
whole instrument) and weighs it against the calls the added sentences save. A description that grew with no
number beside it is a preference, and says so.

## What not to do

- Do not build a routing table, a dispatcher, or a standing measurement apparatus to compensate for weak
  descriptions. A table costs a session's attention forever; one line in the right description costs it once.
  If such an apparatus is removed, its knowledge moves into the descriptions, not into a smaller table.
- Do not split a capable tool into one tool per verb of the program it wraps.
- Do not trust the agent's own account of why it chose a tool. Read the transcript and the counts; an agent
  omits more than it reports.

## How to measure

**Offer the analysis after the reader's run, and draw conclusions from that run alone.** The moment a tool
review is worth doing is the moment his run has just ended: its history holds the calls the tools actually
received. Older journals are not evidence about this surface - a session that ran before a description existed
cannot say what the description changed, and stitching one in makes the number mean two machines at once. Say
plainly when the current run cannot show a gain, instead of borrowing one.

Pick realistic tasks taken from how the tools were actually used - not toy prompts - and for each record four
numbers: tool calls made, calls that were wasted (a refused call that was not the point of the task, a retry
after a wrong parameter, a shell run that the tool existed to replace, a shell read of a file a tool exists to
count), refusals that were expected, and tokens the answers carried. Where the change landed inside the run, split
the run at that point and quote both halves; where it did not, quote the one half and say what it can and cannot
show. A claim about a tool that has no number beside it is a preference, and says so.

**Read the history, do not rebuild the harness.** The session already wrote everything: pi keeps one JSONL per
session (`$PI_SESSION_FILE`, or the newest under `~/.pi/agent/sessions/*/*.jsonl`), one entry per message, with
assistant `toolCall` blocks (`name`, `arguments`) and `toolResult` entries (`toolName`, `isError`, text), and
`usage` on each assistant message. A program of a hundred lines that walks those entries, splits the session at
every message the reader sent, prints the four numbers per window and a histogram of the last 50-100 calls with
the wasted ones spelled out - is the whole instrument. Keep it a hand tool: no package declaration, no install
step, no hook, no rules line, and it writes nothing, so `git status --porcelain` is byte-identical after a run.

**Settle a reachability claim with a probe, and quote what it cost.** A claim that a door the model is not shown
is still reachable is settled by starting one session of the harness with the tools that read the filesystem
withheld, asking that door by its exact call, and quoting three things: the project the probe ran in, the tools it
was denied, and the number of calls it took. Measured 2026-11-17 in another project's checkout, run with
`--exclude-tools read,edit,write,bash,ls,grep,find`: the hidden door was reached in **one call**, and asked twice
of its own surface counts the probe printed **7 of 11 doors declared before any search and 11 after one
`tool_search`** - that is the price of a search as a number rather than a feeling. Two traps in the shape of the
probe itself: on this machine the run is wrapped in `timeout <n>`, so a counter anchored on a bare harness name
misses it; and a probe started from inside a script leaves no tool call of its own in the parent transcript, so a
nested-run count taken from shell calls alone is a floor and must be reported as one. A reachability claim with no
probe behind it is a reading of the harness's documentation, and is labelled as that.

**A quick statistical look is enough, and the recommendation comes from reading, not from a verdict.** Read the
wasted lines. Each one says which sentence of which description failed, and that is the finding. A script may
decide whether a task's outcome holds; it does not decide what to improve.

Two ways this goes wrong, both sighted. A classifier that matches a program's name anywhere in a command counts
`openspec/changes/` and prose quoting `openspec list` as shell runs - match the verb that follows the program.
A classifier that matches the word "refused" in any tool's output counts an editor's own error text as a tool
refusal - refusals are the contract of the tools that give one, so scope the match to them. When the first run
prints a number far out of line with the calls you remember making, the classifier is the bug.

Where a claim can only be seen on the installed machine (what a running process loaded, what its log said), read
what the machine already printed. Do not drive a live service to produce evidence.

**A skill edit is measured on both sides, the same way a tool edit is.** A skill is a tool whose interface is
prose, so the same gate applies: take the standing measure's row for the skill - characters, the share of
sentences longer than 140 characters, and whether the three parts are present (when the skill applies, what
following it consists of, where it ends) - with the old text and with the new, and quote both rows in the row that
closes the edit. An edit that names only the shape after itself says what it likes and nothing about what it cost
or what it fixed. Measured 2026-11-25 in skills-carry-their-end-and-a-measured-edit-gate, with
`node tools/agent-measure/skill-structure-scan.mjs --skills-dir=tools/agent-skills`: four skills moved from
`parts missing: 5` to `parts missing: 0`, and each row carried its pair of rows.

## Where this skill ends

It ends when every finding names either the change to open or the measurement that would show the finding, and
the record line says what the next review re-runs. A review that stops at adjectives ends nowhere. After that
the skill stops applying: a session building the tool it just reviewed follows the change it opened, not this
file.
