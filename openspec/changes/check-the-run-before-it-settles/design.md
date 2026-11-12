# Design

## 1. The boundary is `agent_before_settle`, and it is the only one we take

pi exposes three places near the end of a run: `turn_end` (actionable, but it fires after **every** turn, so a
question there is a question per turn), `agent_before_settle` ("Fired before final settlement. May append
entries and ensure one next provider request", `BoundaryResult { entries?, continue? }` — installed pi 1.5.2,
`dist/core/extensions/types.d.ts:799-825, 1106, 1252`), and `agent_settled`, which the docs call "final and
notification-only". The one place where "the run is about to settle" is said out loud and an extension can
still answer is the middle one, so that is the only subscription this extension adds.

Rejected: owning turns or a run of our own. pi runs one model request per turn and owns retry, compaction and
the queue; an extension that drives those would fight the harness on every one of them, and nothing in the
reader's ask required it.

## 2. A run is asked once, and the same reason is asked at most twice per process

pi warns in the same section that `continue: true` is re-evaluated after the next response: "an unconditional
`continue: true` is evaluated again after the next response and can create an endless loop". So the extension
carries two bounds, both checked before any evidence is read:

- **one ask per run** — the counter is reset by `agent_start`, which is the boundary pi defines as the start of
  a low-level run;
- **two asks per reason per process** — a reason is identified by a small signature (the change name and its
  row numbers, or the test command and the files left unwritten), and a signature that has been asked twice is
  never asked again. This is what stops a run that ignores the ask from being asked forever.

An aborted or errored settle (`outcome: "aborted" | "error"`) is never asked: pi suppresses the continuation
there anyway, and the reader stopped that run on purpose.

## 3. The evidence is only what the run itself produced

Two things are checked, and both are read from what the run did in front of us — no guessing, no judgment:

- **Rows left open in a change this run touched.** The run's own tool calls say which
  `openspec/changes/<name>/` it worked in. Only those changes are looked at; at the boundary one small file
  (`tasks.md`) is read through an injected reader, and the open rows are counted from `- [ ]` lines with their
  numbers. A change nobody touched is invisible, which is what keeps the guard from nagging about somebody
  else's change.
- **Files written after the run's own last test run.** The command the run itself ran (`node --test …`,
  `go test …`, `pytest …`, `npm test …`) is remembered; a write, edit or `repo_edit` after it makes the
  evidence stale, and the ask names the command the run was already using. A run that never ran a suite is not
  asked for one — otherwise every session in a repository without tests would be nagged, and the number of
  those sessions is not small.

Rejected: running anything at the boundary. A build or a test suite at `agent_before_settle` would hang every
settle behind itself, and the ask is the cheap half of the job: the run still runs the command it is named.
Also rejected: judging whether the work is *good*, guessing which change "the session is really about", and
reading `openspec` through a subprocess — the row counts come from one file read, and the file is named by the
run's own calls.

## 4. Silence is not ours: run-guard keeps it

`run-guard` already owns the ending where the last assistant text carries no answer, and it has its own bound of
two attempts and its own words (`run-guard-core.js`). Two guards speaking at one ending is one ask too many, so
`finish-guard` declines when the last assistant text is silent — the same three reasons run-guard uses (empty,
the pi harness sentence, a tool call written out as text) — and says so in its own journal line. The division is
by the defect, not by the hook: **a run that stopped short is asked, a run that said nothing is answered for.**

## 5. The ask names what is open and offers the two answers the rule already allows

The entry is a `custom_message` with `customType: "pibot-finish-check"`, `display: false`, extension-authored —
pi's own note in that section says such an entry contributes a user-role model message and runs no hooks,
commands, skills or templates, which is exactly right: the ask is a machine message and the reader's chat
transcript should stay his. Its text carries the count, the row numbers, and the two answers the pipeline skill
already allows: close the rows with measured evidence, or say in the final message why they stay open. Never a
command to do more work than that.

`continue: true` is returned **only together with the entry**. When the decision is "nothing is open", the
handler returns nothing at all, and the settle goes through untouched — which is the common case and costs
nothing.

## 6. Every decision is written down, asked or not

`~/.pibot/journal/settles.jsonl`, one line per settle this extension saw: `{at, asked, reasons, changes,
open_rows, test_command, stale_after_write, outcome, signature, asked_this_run, asked_for_reason}`. Separate
from the effects journal on purpose: that one is about deploys and their windows (the `install.sh` row), this
one is about endings. Without the lines for the runs that were *not* asked, the next review would have only the
asks to look at, and could not tell a useful ask from an annoying one.
