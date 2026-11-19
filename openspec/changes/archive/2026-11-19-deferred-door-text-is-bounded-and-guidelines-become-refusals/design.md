# Design

## Decisions

1. **The bound sits on the deferred text, not on the declared one.** The declared surface of this repository
   is zero doors and zero characters (measured 2026-11-19, and recorded the same way on 2026-11-18), so
   TOTAL_BOUND 34000 guards a thing that does not exist. The deferred doors carry 37 432 characters and no
   bound at all. A second constant bounds the deferred total, and the old one stays where it is so a future
   declared door is still caught.
2. **A guideline sentence leaves only when the same rule can bite in the same call.** The test for moving one:
   name the call that would break the rule, and show the call refused with text that says what was wrong and
   what to send instead. If no such call exists, the sentence stays - prose is the cheaper place for a rule no
   code can see.
3. **The lesson moves into the refusal's words.** The review checklist already asks an error to name the wrong
   thing, the thing wanted, and the exact call. A refusal costs nothing on the nine calls in ten that make no
   mistake, and costs a sentence on the one that does.
4. **The six wiring tests that quote door sentences are the floor of the trim.** A quoted sentence that is also
   the line naming the call the door replaces is the most valuable line in the description (review checklist,
   item 1) and does not move.

## Open questions

- **restart_own_host carries 1 144 characters of guidelines for 267 characters of parameters.** The prose
  walks the run through a hazard that is real: the door stops the process that called it, so the run must
  finish its answer before calling, and the bridge carries the next turn across the restart. Could a refusal
  do that work - for instance, refusing the call when it arrives before the run has produced its answer text?
  That depends on whether the extension can see the answer boundary at all, and it changes what row 2.2 builds.
  Whose word: the reader's, or a probe in row 2.2 first.