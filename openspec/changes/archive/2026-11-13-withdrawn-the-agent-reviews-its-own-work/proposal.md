# Proposal

> WITHDRAWN 2026-11-13, on the Master's word, one row short of done. What it built - the census, the review skill, the
> ledger of what a run spent - is removed with the layer it measured. What replaces it is rule three of the new
> machine-wide rules: at the end of a run the agent offers the reader a session analysis, and from that analysis
> proposes a tool or a skill with a stated, checkable purpose. The apparatus is gone; the offer is a rule. The rows
> stay as they were written, including the one still open.


## Why

The repository has spent two days learning what the agent asks and what the prompt costs, and it can print both
numbers - 4 924 shell calls in thirty days, 56% of everything asked; the installed surface answering **13 of 334**
calls in the session that wrote the instrument, 4% (the reading of 2026-11-12, `var/measurement/readings.jsonl`).
What it cannot yet do is act on the difference without the reader standing over it. Every improvement so far was
proposed by a session that had just been told what to look at, applied by hand, and never re-measured against the
claim that justified it. Three things are missing for that loop to close, and none of them is the loop's judgement:
that stays with the reader and with the model.

1. **A pass over a tool is invisible.** The guard refuses a call at a row it can name, and once the row's ceiling is
   spent the same call runs with a sentence appended - after which the machine knows the shell was used and knows
   nothing about why the tool was not. Measured the morning of 2026-11-12: 187 direct shell calls in a window, 0
   declared passes, so the inventory of "what this user is short of" was empty and the next change had to be chosen
   by guessing.
2. **A change cannot be judged.** There is no place where a reading of the machine is kept beside the reading that
   follows it, so "it got better" has never meant anything except "the agent said so".
3. **The review cannot find its own instrument.** The measurement scripts live in this repository; the review runs
   after work in somebody else's project. A path written into a skill is a fact that stops being true on the second
   machine, which is the failure the environment layer exists to prevent.

## What Changes

- A shell call that passes on the tool the routing table names says so in its own text, in one line the refusal
  hands the caller: `# pibot-ignore: <tool> - <why that tool does not answer here>`. The call runs untouched - not
  blocked, not rewritten, not annotated - and the reason becomes a line in the log and a count in the report. This
  is the reader's own word on the matter from 2026-11-12: bash stays, but a session that ignores a tool names what
  it is ignoring.
- The census gains the two tallies the loop needs: **who answered, by where the tool comes from** - pi's own,
  pibot's own extensions, what the installer brings, and a named `unclaimed` remainder - and **the passes the
  callers declared**, quoted in their own words.
- A reading can be kept: `--ledger=<path>` writes one row per reading and prints the previous one beside it with
  `better` / `worse` on each line. The first two rows of this machine are in the repository at
  `var/measurement/readings.jsonl`.
- `self-record.sh` writes `${AGENT_DIR}/pibot/install.json` - the path and commit of the checkout whose
  measurement scripts a review runs - and a test keeps that record off the path the daemon reads its own
  configuration from, which is the path the first draft of the step chose.
- `tools/agent-skills/self-review/` states the phase: measure, read the complaint the sessions wrote, propose
  changes only as predictions, apply on the reader's word, judge every prediction at the next reading and revert
  what did not work.
- `install.sh --rehearse` refuses to run without `PIBOT_REHEARSE_HOME=<dir>`, and with it moves HOME, the XDG
  directories and Go's caches inside that root. Measured the morning of 2026-11-12: the flag as it stood built the
  binary, rewrote the live systemd unit and re-copied every extension into this machine's agent directory, then
  printed "OK: pibot rehearsed into /home/brom/.pi/agent".

Nothing here forks or patches the harness. The reader's word on 2026-11-12 is the constraint the whole change is
built inside: pi is extended through its extension seams, not edited.

## Capabilities

### New Capabilities

- `self-review`: the phase that measures finished work, reads what the sessions said was missing, proposes changes
  as predictions, and is judged by the next reading.

### Modified Capabilities

- `agent-working-rules`: a call that passes on the tool the table names declares the pass, and the machine records
  it instead of merely tolerating it.
- `agent-environment-setup`: the machine records where pibot lives, and a rehearsal of a second machine cannot
  write into the first one.

## Impact

- `tools/agent-extensions/route-guard-core.js`, `route-guard.ts`, both test files: the declaration line, the
  classifier that reads it, the refusal that hands it over.
- `tools/agent-rules/AGENTS.md`: the line, in the table every session is given.
- `tools/measure/tool-surface.mjs` (new), `tools/measure/bash-census.mjs` + tests: origins, declared passes, the
  ledger row and the delta.
- `tools/agent-environment/self-record.sh` (new), `agent-env.sh`, `installer.test.mjs`: the record and the
  collision test.
- `tools/agent-skills/self-review/` (new): the phase; `tools/agent-skills/installer.test.mjs`: the installed tree
  is derived from the source, so a fourth skill does not fail a test that was holding a count of three.
- `install.sh`: the rehearsal's scratch root.
- `var/measurement/readings.jsonl`: tracked; the baseline every later claim is measured against.
- No change to the daemon's behaviour, the centre, or the adapters. `pibot.service` is restarted only by the
  reader's install, and only a process that starts afterwards carries the new surface.
