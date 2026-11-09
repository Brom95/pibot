---
name: tool-choice-audit
description: Read a finished run's history, count where the agent reached for bash, and name the tool or action that would have answered faster. Use after a long run before claiming the tool set is enough, whenever someone asks why an installed tool goes unused, and always before adding a new action to an extension.
---

# Why the agent reached for bash, and what should have answered

A tool that exists and loses to `bash` is not a taste question. One run's history answers it, and the answer
is always one of three causes, each with a different remedy. Do the counts first, then read the calls.

## 1. Count what actually ran

The daemon journal counts the calls, including those made from inside a `codemode` script:

```bash
journalctl --user -u pibot.service --no-pager --since "-14 hours" -o short-iso \
  | grep -oE "kind=tool_call len=[0-9]+ first=.[a-zA-Z_]+" | sed -E "s/.*first=.//" \
  | sort | uniq -c | sort -rn | head -16
```

Run it twice, over a wide window and a narrow one (`--since "-3 hours"`): a tool that stopped being used
three hours ago and a tool that was never used are different findings.

The session transcripts say what the model itself called:

```bash
ls -t ~/.pi/agent/sessions/<cwd-slug>/*.jsonl | head -1   # cwd is a path with / replaced by -
grep -o "\"toolName\":\"[a-zA-Z_]*\"" <file> | sort | uniq -c | sort -rn | head
```

**The two sources do not agree, and both are right** (measured 2026-11-09): the journal showed 331 `bash`
calls, the session file showed 388 `"toolName":"codemode"` and no `bash` at all. Under `codemode.mode:
only`, `toolName` records the outer tool; the inner calls live inside the script text. Count from the
journal for what ran; use the transcript to read *why*.

## 2. Read the bash calls and give every one a cause

Pull the commands themselves out of the transcript (or from the journal lines around the call). For each,
one cause only, and a number for each cause in the report:

- **Habit.** An action already existed and would have answered. Nothing blocked the agent but habit. The
  remedy is not a document: put the rule where the choice is made - the tool's own `description`, its
  `promptGuidelines`, or the skill that fires at that moment.
- **Defect.** The tool answered wrongly: a refusal for the wrong reason, a malformed argv, a call the tool
  could not build. This is a bug - a red test first, then the fix (the repository rule).
- **Gap.** No action covered the question, so the shell was correct. The remedy is a row in the active
  change, and the extension, not another skill telling the agent to suffer.

An honest pass also finds the third way to be wrong: the agent inventing a flag or an action name that
never existed. That is a habit-shaped defect - the refusal lists what does exist, and reading it is cheap.

## 3. Price the winner, in this run, warm and cold

The reason `bash` wins is usually a number nobody wrote down. Measure it now, with the same question asked
both ways, and never from memory: a stale number carries no sign of being stale.

Measured on this repository on 2026-11-09: the same index question answered in **19 375 ms** on a cold
cache, **391 ms** minutes later on a warm one, while `grep -rIl` over the tree took **210 ms**. That single
pair explained months of apparent indifference to the index - not laziness.

If a price cannot be measured in one call, the row that makes it measurable is the work.

## 4. Where the findings go

- `NOTES.md`: one dated line, and a table mapping each hand-run command to the action that covers it now.
- The active change: rows whose Verify names a test, closed by `openspec_row_close` with the measured
  numbers as evidence.
- The extension: a new action is added in the shape of the table it joins, with its refusals tested before
  any spawn.

## Two traps of this method

Script traps - the pipe closed early by `head -c`, the tool call written as text, the quoting of a heredoc
built inside a script string - live in the `codemode-inpractice` skill and are not copied here. These two
belong to auditing:

- A running process keeps the tools it started with. A tool counts as "used" only once a **fresh** process
  lists it; installing a file proves nothing about the live one.
- A tool answers in whatever shape its owner chose: parts in an array, or a bare string. Read the shape in
  the same expression that made the call (`openspec_*` answers as a plain string, measured 2026-11-09), or
  the answer arrives as nothing and the run declares a working tool broken.

## Self-check before reporting

Three questions: does each of the three causes carry its own count; is at least one price pair measured
warm and cold in this run; is any bash call left unexplained. If any answer is no, keep working.
