# Design

## 1. The end is a section in the body, not a front-matter field

pi's skill loader uses the front matter to decide *whether* to load a skill (name plus description), and the
body is what the agent follows once the skill is open. A termination condition is a instruction to follow, so
it goes in the body as a short closing section - "Where this skill ends" - naming the fact that makes the
session stop following the skill and go back to plain work. The standing measure looks for that heading; it
does not require a particular wording under it.

## 2. The gate is one printed row per skill, not a scoring system

The paper's PPO gate scores a candidate skill against the behaviour it replaces on recorded trajectories.
This machine records no trajectories, so the gate takes the half it can: `tools/agent-measure/skill-structure-scan.mjs`
prints one row per installed skill - characters, share of sentences longer than 140 characters, and whether
the three parts are present. A change that edits a skill quotes that row taken with the old text and the same
row taken with the new, the way a mutation check quotes the death it caused. Reuse: the long-sentence count
comes from the same helper the tool-surface budget test uses, so the two measures agree on what a long sentence
is.

## 3. The drift is closed by the standing surface check, not by a new tool

The repository already has a standing question "what does this machine declare, and does the installed copy
match the repository", answered by `agent_surface` (action `installed`) for extensions. Skills are the same
kind of fact and are currently missing from it: today the only check over them (`installer.test.mjs`) looks at
the installed tree's shape, not its content. The change adds a skills line to the same answer - per skill:
same, differs, or not installed - measured by comparing the installed file with the repository source.

## 4. What is not taken, and what would make it takeable

- **Semantic gradients** (hindsight attribution to the part of a skill a trajectory touched, aggregated over a
  batch): needs a corpus of trajectories. The machine keeps session records and analyses, not trajectories;
  an attribution rule over them would name no input.
- **The PPO gate proper** (best-of-k candidate scored against the current skill on stored trajectories): needs
  the same corpus plus a scoring model. Decision 2 takes the before/after half only.
- **Score-based maintenance** (cumulative gain, invocation count, pruning): needs per-skill invocation counts,
  which nothing on this machine records. A counter that no one writes is a fake number.

What would change that: a place where sessions record which skills they loaded and what the run did with them.
That is a separate question, not a clause of this change.
