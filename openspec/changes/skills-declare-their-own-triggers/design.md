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

## 8. `APPEND_SYSTEM.md` is gone, and its rules are split by the moment they bite

The plan was one skill named `machine-rules` beside the file for a window, and the file's removal on the reader's
named word. What the reader said instead, twice, beat that: «оригинальный APPEND_SYSTEM.md уже удален», and
«по хорошему эти правила надо бы разобрать на скиллы и пайплайны поменьше и поставить на них соответствующие
триггеры». One standing skill holding every always-on rule is the file again in a different coat - one long text, on
every request, whatever the request was about. So the file's rules were split by the moment they bite, and no skill
repeats another:

| what the file said | the skill that carries it now | the moment |
| --- | --- | --- |
| work on your own, no fear of context or steps or tokens, decisions that hold, tests with a mockup instead of a live measurement, what a session may change about itself | `how-to-work` | `every-turn` - a standing reminder of 334 characters, 480 its price |
| explore, research, judge applicability, ask the reader to choose, write it into openspec, work to the end | `plan-before-code` | `path:internal/**`, `path:cmd/**` - the first reach for product source |
| a draft first, then a pass over the draft, and the fixed pass goes out | `answer-shape` | `every-turn` - 377 characters, 420 its price |
| a question from a row of the table is asked to the tool that owns the row | `own-the-tool` | `direct-call`, `row:unrouted` |
| the words of the sentence, when the sentence is what the reader will read | `plain-russian-prose` | `before-answer`, watched |

Two consequences the mechanism had to absorb. A skill that declares a moment can now declare its own price
(`pibot-max-chars`) - a number written in a file and read by nobody is a lie waiting to be believed - and the merge of
the machine's file with a declaration went from per skill to per moment, so a file that names one moment no longer
silences the rest. `machine-rules` was deleted for the same reason the split exists: a standing rule that repeats
every other standing rule is a second copy of a thing said once, and the second copy is the one that drifts.

The machine's rule file now holds no rule at all, and says so in words where the map prints it. It is the place for
the skills this repository does not install and cannot edit, and the test refuses a rule that would copy a moment our
own skill declares. `install.sh --check` has nothing to own in a home directory, which was the point.

## 9. A standing rule is asked for again on every request, and its first append is written down

The wiring handed the run's `seen` map to the gate that decides standing reminders. The gate is built to refuse the
same rule twice in a run - that is what keeps a hint from arriving on every third call - and a reminder asked for a
second time was therefore refused as a duplicate of the first. A standing rule that stands for one request is not a
disposition; it is a note that arrived at the wrong moment and never came back. The live journal said so before any
reader did: 30 lines, two map deliveries, one hint and 27 refusals of that hint, and nothing at all for the rule the
reader asked to have held in front of the run.

The reminder's gate now gets the request's own `seen` and the run's own ceiling counter - repetition is what the mode
is for, and the ceiling of appends is what bounds it. And the first append of a run writes `remind-held` to the
journal, one line per rule per run, with the running bill arriving at `agent_end` as `remind-window`: the reading of
the journal can then show a rule holding the window, which is the proof row 5.2 asks for, and not the memory of the
agent whose window it was. That memory was wrong once already in this change (row 5.1's first note said the reminder
was visible in every turn of the run; the journal had no such line), which is the whole argument for writing it down.

## 10. The dispatcher adds text and nothing else

It never blocks a call, never writes a file, never edits a row. Blocking stays with the guards that already refuse,
each of which was argued with the reader and has its own rows. A component that both nudges and refuses cannot be
tuned: the reader turns off the whole thing to be rid of one part of it.
