# Design

## Decision 1. The shape is stated where a run is already reading, not in the refusal

Measured 2026-11-26 in the session that archived an-extension-writes-its-own-openspec-change: three calls to ask the
Master - `options: ["Archive it", "Leave it open"]` refused `questions.0.options.0: expected object, got string`, then
`{ text: ..., description: ... }` refused `questions.0.options.0.label: missing`, then a well-shaped call reached the
reader (tapped after 1008 seconds). Those two refusals are pi's own schema validator speaking over the declared
parameters: this repository does not compose them, so it cannot make them name the accepted shape. What it does compose
is the skill the run reads before asking and the description of the door it calls - and neither carries the shape
literally today. Measured 2026-11-26: the door description says "each with a label (the short thing he taps) and a
description (what choosing it means)" - fields named, no shape shown - and the skill's rule 4 speaks only of the label
cap (60 characters).

## Decision 2. A literal example, twice

The fix is the shape written as it is typed: `options: [{ label: "Archive it", description: "the change is filed under openspec/changes/archive/ and its rows stop being worked" }]` - in the skill's rule about option text and in the door's
own description. A run that reads either one writes the call right the first time; a run that reads neither still pays
the two failed calls, which is the cost this change is about.

## Decision 3. The capability is the questions one, not a new one

The proposal left open whether the rule belongs to the transport or to the questions spec. The text being changed is
what the asking skill must name and what the door states about itself, which is the requirement «The asking skill names
the calling form the session can take» - copied whole into the delta with the shape added to it, and no new capability.
