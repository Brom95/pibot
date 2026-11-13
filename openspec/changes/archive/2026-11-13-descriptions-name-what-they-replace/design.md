# Design

## 1. The knowledge goes into descriptions, not back into a table

The routing advisory this machine ran until 2026-11-13 knew exactly what row 2.1 is about: which intent belongs to
which tool, and it said so at the moment of the call - the shell run answered with "this call answers
`list-what-is-there`, which the machine's table puts in `project_report`". That apparatus is withdrawn, on the
reader's word and by his own hand's measurement, and it is not to be regrown in a smaller shape.

**Chosen:** the same information stated once, in the description of the tool it is about. A description is read
before the agent chooses; a table is read after it has already chosen wrong, and costs code, a session's
attention, and an instrument to keep it honest.
**Rejected:** a second, lighter routing table (the same cost, smaller); the call-time advisory again (its cost was
what the cleanup removed); a per-request rules-file paragraph (the rules file carries four rules and the reader
named that scope).

## 2. Refuse-and-teach, not a strict schema

`openspec_query.args` is an open object because fourteen actions with fourteen argument shapes, spelled out in the
schema, are paid for in every request whether or not the request uses them - the article's own token-efficiency
argument cuts against the strict union here, and the harness renders the schema to the model every turn.

**Chosen:** keep the bag, and make the correction cheap: a wrong or missing argument answers with the argument
names *of that action* and nothing else, so the second call is a replacement rather than a guess.
**Rejected:** a discriminated union per action (paid in every request); a repair-the-call mode that rewrites the
agent's arguments behind its back (the agent then never learns which argument it omitted).
**Accepted risk:** the mistake still costs one call before it teaches. Row 5.3 counts those refusals; if they are
numerous, the schema is reconsidered with that number in hand.

## 3. Both renames, and the one that is not yet backed by a sighting

`openspec_tool_state` / `openspec_tool_update` name the tool as their subject; they are about the OpenSpec
installation. Renaming them to `openspec_install_state` / `openspec_install_update` is cheap: no shipped
requirement carries the old names, and the grep of row 3.1 is the proof.

The `path` rename is different in kind. `path` names a project directory in our tools and a file in pi-lens's
tools; no mixed-up call was sighted, and the research note says so rather than implying a measurement. It is
nonetheless the article's rule - one word, one thing, on one machine - and the reader's word carried the decision.

**Chosen:** both renames, with row 3.3 recording whether the collision ever produced a wrong call. If it never
does, the note says the rename was made on the principle and not on a sighting, and the next review may spend its
tokens elsewhere.
**Rejected:** keeping `path` and warning about it in the description (a warning the agent reads only after the
confusion); aliasing both names (two words for one thing is the defect doubled).

## 4. The evaluation is a hand tool, and the difference is stated, not implied

The withdrawn `tools/measure/` was a standing surface: instruments that read the machine, journals they wrote, a
census the session carried. The evaluation this change adds is the opposite shape on all three counts.

**Chosen:** one runner, one task set, run by a hand at the moment a description or a name changes; prints four
numbers; writes nothing into the repository; referenced by no install step, no hook, no rules line. It starts its
own session through pi's own non-interactive entry - which one, and with what arguments, is what row 5.1 reads out
of pi's documentation before any code is written, so the runner is not built on an assumed flag.
**Rejected:** adding it to `install.sh --check` (that makes it standing, which is the withdrawn shape); driving the
installed bridge to produce sessions (a live run in the reader's chat is his road, not the agent's); an always-on
session log analyser (an instrument again, and the four numbers do not need one).

## 5. Where the durable material lives

**Chosen:** three places, each with a different life. The dated research note lives with this change, so the claim
and the change that made it cannot drift apart. The machine-wide skill `review-agent-tools` carries what to check
and how to measure, and is found by the moment that needs it, not paid for by every request. One sentence in the
machine's rules file points at the skill from the rule that already sends a new tool to the workbench extension.
**Rejected:** the rules file as the home of the checklist (it is four rules, and the reader named that scope); a
skill per finding (the surface grows the wrong way, the article's caution); the change directory as the home of the
checklist (a checklist outlives the change that wrote it).

## 6. What this change deliberately does not take

Service-and-resource namespacing, a `response_format` knob on our own tools, and verb-per-tool splitting: the
reasons are in the research note, §5, and a later review that wants one of them back owes the note a number, not
a preference.

## 7. `bash` gets no advice until the door exists

Rewriting a third-party tool's description is a job the extension carrying our tools is allowed to do, by the
machine's rules. The strongest candidate is `bash`, whose own description names no tool to defer to. Whether pi
lets an extension override another tool's description is unverified, and row 5.1 does not cover it: if no door
exists, this is closed as impossible in the research note rather than held open as a wish.
