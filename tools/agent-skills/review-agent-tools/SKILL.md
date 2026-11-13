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
  version: "1.1.0"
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
   where each number came from, so the agent can quote the answer instead of quoting its memory.
8. **Is the refusal a lesson?** An error must name the wrong thing, the thing wanted, and the exact call or
   argument that supplies it. An error code, a stack trace, or a bare "invalid input" teaches nothing and buys a
   second wasted call.
9. **Where the agent's judgement is at risk, put the boundary in the text.** Which actions need the human's word,
   what must never be a side effect of another failure, what the tool will not do on its own initiative. These
   sentences look like prose and behave like guardrails.
10. **Name the wrong move, not only the right one.** "A flag is not how you pass this - it is an argument of the
    call" prevents a class of mistakes a positive instruction does not.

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
