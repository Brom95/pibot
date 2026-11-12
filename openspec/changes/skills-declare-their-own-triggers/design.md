# Design

## 1. The trigger lives in the skill, under the field the spec already has

A skill declares `metadata.pibot-trigger: <list>` in its frontmatter. The Agent Skills spec defines `metadata` as
additional key-value metadata and pi loads a skill regardless of what it holds; unknown top-level fields are at the
mercy of the next implementation, and the skill files here are shared with ripwire's and pi-lens's installers. So the
declaration travels inside the field that exists for exactly this, and `skills-declare-their-own-triggers` costs
nothing in other tools.

Rejected: a new top-level `triggers:` key. Portable nowhere, and a file pi refuses to load over a field it does not
recognise is a silent loss of the whole skill.

## 2. The machine's file says it for the skills that cannot speak, and is read fresh every time

`<agent-dir>/skill-triggers.json`, installed from `tools/agent-rules/skill-triggers.json`, attaches triggers to
installed skills the repository does not own, sets each rule's mode, its character budget and its order. The
dispatcher stats it before each decision and re-reads it when the bytes changed. That is the hot control the reader
asked for - «влиять на работу без старта новой сессии» - and it costs one stat call per decision.

Rejected: `ctx.reload()`. It reloads every extension and rebuilds the session's tool state to change one rule, which
is a bigger hammer than the rule needs and loses the guard counters mid-window.

## 3. Three modes, and the cost of each is stated where the rule is written

`hint` names the skill, says why it fired and gives the path: the model reads it itself, which is what pi designed
skills for, and costs a line. `inject` puts the skill's text into the session, for the moments where reading it would
be too late. `remind` keeps a few hundred characters in the window until the answer is composed, for prose and tool
habits, which are not decisions but dispositions. Each rule carries `maxChars`, and the run budgets: at most three
reminds, two hints and one inject per run unless the rule says otherwise.

Rejected: one mode for everything. Injecting the prose skill on every answer costs the reader's tokens for a habit
that a held line fixes; hinting at the tool-usage skill at the moment of the catch costs nothing and teaches nothing
if the model does not open the file, which is what the journal is for.

## 4. One trigger per documented boundary, no polling

`session-start` and `phrase:<regex>` at `before_agent_start`; `direct-call`, `row:<bucket>` and `path:<glob>` at
`tool_call`; `every-turn` at `context`, which pi runs before each provider request; `before-answer` at `turn_end` for
a turn that carried no tool call. Nothing is asked of the run on a timer, and nothing is measured by a hook pi does
not document.

## 5. `direct-call` is decided by route-guard's own core

The dispatcher calls `decide()` from `route-guard-core.js` with a throwaway counts map and the `note` stance, and
reads the bucket and the owning tool out of the answer. The census, the guard and the dispatcher then cannot disagree
about whether a call sat at a row another tool owns, because there is one classifier and it is the one the report
already counts by.

Rejected: a second pattern list in the dispatcher. Two classifiers of the same table drift, and the day they part the
journal's share and the guard's refusals describe different days.

## 6. The map of skills and tools is generated, not written

`tools/measure/skill-map.mjs` builds it from the three lists `tools/measure/tool-surface.mjs` already owns (pi's own,
what the installer brings, pibot's own) and from the skills the installer installed, with each skill's trigger next to
it. A woken run gets this instead of a guess about its own surface, and `install.sh --check` keeps the generated file
honest.

## 7. Observe before steer

`skill-map.mjs --replay` runs the rules over the transcripts already on the machine and prints what would have fired,
per session, with the character cost - before a single rule is switched on. The dispatcher writes one line per
decision to `~/.pibot/journal/dispatch.jsonl`: the trigger, the skill, the mode, the characters, whether it was a
duplicate, and whether the rule came from the skill's own frontmatter or the machine's file.

The reason is the reader's own complaint: «выставляешь им предупреждения, но результата я не вижу». A rule that was
never replayed is a guess about his patience.

## 8. `APPEND_SYSTEM.md` is moved out in the open, and removing it is the reader's word

Its always-on rules become the skill `machine-rules`, held in the window by an `every-turn` rule with its own budget.
The dispatcher runs beside the file for a window; the journal shows whether the behaviour held while both were there.
Deleting the file is a separate row, opened and closed on the reader's named word, because the file is his, it is not
installed from this repository yet, and a mechanism that ate his rules without his word is the thing he has been
objecting to all day.

## 9. The dispatcher adds text and nothing else

It never blocks a call, never writes a file, never edits a row. Blocking stays with the guards that already refuse,
each of which was argued with the reader and has its own rows. A component that both nudges and refuses cannot be
tuned: the reader turns off the whole thing to be rid of one part of it.
