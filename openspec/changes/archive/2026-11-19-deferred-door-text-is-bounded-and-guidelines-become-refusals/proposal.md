# Why this change

The eleven doors this repository registers are deferred: pi does not show them to a model until a session
loads them, so their text is paid by the session that reaches for one and not by every request. That text
weighs 37 432 characters (measured 2026-11-19 by the surface test, which builds the doors as they ship:
descriptions 15 538, parameter descriptions 11 651, prompt guidelines 8 931, prompt snippets 1 312; the
three heaviest doors are openspec_query at 7 158, openspec_work at 7 094 and service_journal at 4 836).
Nothing guards that figure. The budget test bounds the declared surface, which today holds zero doors, and
prints the deferred figure without judging it. The reader's word of 2026-11-19 is that the context tools
cost stays compact, and that the machine should lean on deterministic rules in its own extension rather
than on steering a model with prose.

Much of the guidelines text repeats what the parameter shape already says, or states a rule the code behind
the door already enforces. That text buys nothing at the moment it is read and costs the same at every load.
A refusal, placed where the mistake is made, carries the same lesson at zero context cost for every later
call that does not make the mistake.

# What changes

- The surface test gains a bound for the deferred text, set from the figure measured today and lowered as the
  trim lands, so prose cannot grow back into a door without a test saying so.
- **BREAKING** Guideline sentences that restate a parameter shape, or state what the code already refuses,
  leave the door text. What they carried turns into a refusal that names the wrong thing, the thing wanted,
  and the exact call that fixes it - the shape the review checklist already asks an error to have.
- The reading that prints per-door parts (description, parameters, guidelines, snippet) also prints the
  subtotal of each part, so a trim is aimed at the part that carries prose rather than at the whole door.
- What stays: the line in a description that names the call the door replaces, the parameter names, and every
  sentence a wiring test quotes. Those tests are the reason the trim is not a straight length cut, and they
  stay green.

# Capabilities

- Modified: agent-tool-review. It already says a claim about a tool carries where its number can be re-run;
  it now also says the deferred text is bounded, and that guidance a door gives in prose has a refusal that
  says the same thing where the rule bites.

# Impact

- tools/agent-extensions/workbench.ts - the door text built as it ships: descriptions, prompt guidelines,
  parameter descriptions.
- tools/agent-extensions/openspec-core.js, tools/agent-extensions/journal-core.js, tools/agent-extensions/
  user-ask-core.js - the refusals that take over what the guidelines told the model to avoid.
- tools/agent-extensions/tool-surface-budget.test.mjs - the new bound on deferred text and the recorded before
  figure.
- tools/measure/tool-surface.mjs - the per-part subtotals.
- The wiring tests that quote sentences out of door text (guards 4.1, 7.3, 2.1, 2.3, 1.2 and 11 named in the
  budget test's own comment) - they stay green, and each trimmed guideline needs a refusal test in its place.
- Nothing in Go, nothing the reader sees in Telegram: this change costs a session less text and refuses it
  earlier.