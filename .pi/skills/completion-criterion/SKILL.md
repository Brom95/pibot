---
name: completion-criterion
description: Turn the Master's request into one verifiable completion criterion for the run, keep the run going until that criterion is met, and stop only when a question or an action only the Master can take is genuinely required. Use at the start of any run that asks for work (code, a fix, an investigation, a multi-step task), after a reboot or a compaction, and before writing any closing report.
license: MIT
compatibility: Assumes a shell and the pibot daemon; the loop-breaking question half needs the ask-the-master skill (.pi/skills/ask-the-master/SKILL.md) and the Telegram dialog bridge.
metadata:
  author: brom
  version: "1.0.0"
---

# Completion criterion

A run ends when a fact about the tree or about the Master's chat is true - not when I have written something.
This skill turns the request into that fact, then holds the run to it.

## 1. Write the criterion before the first edit

Take the Master's own words and reduce them to ONE condition that something outside my intention can
settle. Write three lines into `~/.local/state/pibot/runs/<date>-<slug>.md` (outside the working tree, so a
report never dirties the repo) and keep them short enough to re-read after a reboot:

```text
DONE WHEN   <one observable fact: a test line, a command result, a file state, a message the chat received>
CHECK       <the exact command, or where to read the fact, and what its output must say>
NOT DONE IF <the two or three ways this run usually pretends to be finished>
```

A criterion is a fact about the world, not about my activity. «I ran the tests» is not one; «`go test
./internal/bot` prints `ok` and the row in `openspec/changes/<change>/tasks.md` is `[x]`» is one. One
condition, not a list of wishes: if two facts must hold, one of them is the criterion and the other is a step.

## 2. Hold the run to it

Before ending any turn, run `CHECK` and quote what it printed. Then:

- **Criterion met** - report it, leading with the quoted evidence, and close.
- **Criterion unmet** - do not write a closing report. A report that ends a run whose criterion is unmet is
  how a run pretends to be finished. Name the one blocking fact in a line, then take the next concrete step
  in the same run.
- **Criterion unmet and the next step is mine** - take it. «I stopped to keep the tree safe» is not a reason
  to stop when the safe next step exists and belongs to me.

## 3. The only two ways to break the loop

1. **A question only the Master can answer.** Load the `ask-the-master` skill first and ask through the
   bridge - never in prose, never an inline question. Say which answer changes which next step.
2. **An action only the Master can perform** - a tap in his Telegram, a reboot he issues on his server, a
   credential or a secret he holds. Name the action and what I will do the moment it happens.

Anything else is not a break, and these in particular never are:

- a reboot, a bridge restart, a compaction, or a context I ran out of: re-read the criterion file and
  continue the same run from it. The interruption is not the end of the work;
- a partial move («the row is half closed»): the criterion is either met or unmet. Record it unmet, name the
  residue, and keep working - never rename a half-done thing to done, and never mark a row closed because it
  advanced;
- my own caution about scope. If the criterion cannot be met without splitting something the tree must keep
  whole, that is a question for the Master (rule 1), not a stopping point.

## 4. Keep the criterion honest

- Re-read the criterion file at the start of every resumed run before touching a file, and again before any
  report. A criterion nobody can re-read is a mood, not a criterion.
- If the Master answers or acts, re-check the criterion before continuing: his answer may have changed what
  DONE WHEN says, and then the file is what carries the change.
- A criterion I invented instead of deriving from his input is a guess about what he wanted. Derive it from
  his words, and if his words will not carry one observable fact, ask (rule 1) instead of choosing silently.