# Design

## Context

See proposal.md for motivation. The surface in play is the eleven doors this repository registers from
`tools/agent-extensions/workbench.ts`; since the previous change every one of them arrives with exposure
`deferred`, which pi reads as "registered and callable, not declared to the model". The machine's own pi settings
carry `codemode.mode: "only"` and `defaultTools: ["+codemode", "+tool_search"]`, so a session of this bridge is
declared two tools: the script call and the model-side finding call.

Three readings taken while the first rows of this change were worked (2026-11-18, one session of this bridge):

- One call to the model-side finding call declared all eleven doors of this extension, and the surface counts of that
  process then answered declared 11 of 11 and hidden 0. The budget test measures the deferred text at 37 432
  characters, which is what the declaration put back into every later request of that session.
- A script reached a tool that had never been declared to that model (a pi-lens door outside this repository's set)
  and it answered. The same script read `ALL_TOOLS`, which listed 27 script-callable tools, and `searchTools`, which
  answered a deferred door of this extension with its full description. Neither answer needed a declaration.
- A direct model-side call to a tool that was not declared to the model was dropped by the harness: a call of `bash`
  written as a call of its own produced no result at all in the session record.

## Goals / Non-Goals

**Goals:**

- An agent learns its own tool mode without asking for it, and learns it before its first call of the run.
- A codemode-only session is declared exactly the call the mode uses, and no tool text for a path the mode does not take.
- Ready-made tools are preferred to redoing their work in a shell, and the standing text says so in the order the agent reads it.
- The numbers that decide all of this live in a test the next review can re-run, not in a note about one session.

**Non-Goals:**

- A finding call of our own. pi already ships two: one beside the model, one inside the script.
- Making a hidden door uncallable. Every door of this extension stays registered and script-callable.
- The bridge's arguments and the reader's `~/.pi/agent/settings.json` stay as they are; the withdrawal is conditional
  on the mode, so it belongs to the extension, which can read the mode and tests can fake it.

## Decisions

**1. The mode is read from the harness, not defaulted in the extension's code.**
`buildTools` already takes the mode as its fifth argument (decision 5 of the-notice-for-an-unexecuted-call-names-the-mode),
and `activate()` calls it without one, so the repository's own name for the mode is what every session gets. From now
on `activate()` passes what pi reports for `codemode.mode`: the harness value `only` maps to this repository's
`codemode-only`, anything else maps to the plain-tools fixture the mode-visibility test already keeps. Alternative
considered: keep the default and never read the setting - refused, because on a machine that sets `codemode.mode: "on"`
the extension would still register the surface written for the other mode, and the exposure rule would stop describing
the session it is loaded into.

**2. The mode is reported by a message handed to the session at the start of a run, composed from the same reading the
surface-counts door already makes.** `deps.sessionToolInventory()` is pi's `getAllTools()` and `getActiveTools()`
narrowed to name, exposure and source; the counts door refuses to print one number without the other, and the notice
reuses that answer rather than inventing a second reading. Injection shape: the run-start handler already returns
`{ message: { customType, content, display, details } }` for the work briefing, so the notice rides the same channel.
Alternatives considered: a `promptGuidelines` bullet or an edited prompt section - both describe the mode for every
request and cost characters on every one of them, and neither can carry the counts of the moment; and answering only
when a session asks (the counts door does exactly that) - refused, because the session that does not know its mode is
the one that does not ask. Measured: this change's own row about the fresh-process reading was only possible because a
checklist row happened to ask for that measurement.

**3. The notice names the doors of this extension by name; the standing rules still do not.** One message per session,
generated from the live inventory, is current by construction and costs about two hundred characters once. The
withdrawal of the standing list (rows 1.1 and 1.2) stays as it is: a hand-written list of one repository's names in a
file installed into every project is what the budget test refuses, and it is not what a per-process notice is.

**4. No finding call of our own is registered: the model-side one is withdrawn from the declared set of a
codemode-only session, and the script-side globals are named as the way.** Three alternatives were weighed:

- A workbench door that answers what exists without declaring anything: a second finding call for a job pi already
  answers twice, and it costs its own description on every request the moment it is declared.
- Keeping the built-in and hiding what it loads, through a `prepareLoadout` hook adding the loaded doors to pi's
  `hiddenDeclarations`: refused because pi builds that hiding for tools with direct exposure (see
  `prepareCodemodeLoadout`), a loaded door stays active and executable, and the saving would then rest on a hook pi
  runs only for active tools.
- Removing the built-in from the reader's settings: refused because settings are the reader's file, and the withdrawal
  has to follow the mode rather than outlive it.

**5. The withdrawal is applied at the start of every run through pi's own declared-set call, and it logs one line.**
pi documents that calling it inside the run-start handler has the same effect as editing the run's selected tools. The
journal line names the call it removed and the mode that made it worth removing, so the next review counts the
withdrawals instead of asking whether the guard fired.

## Risks / Trade-offs

- A session that reads the notice and ignores it has no model-side way to discover a hidden door. It still has the
  script-side one, which the notice names and which is measured above as answering for a deferred door of this
  extension with no declaration; the rules text names the same call in the same breath as the shell it comes before.
- Withdrawing the model-side finding call could strand a tool only it reaches. Mitigated by what it is: the withdrawal
  removes it from the declared set only, so it stays registered, and every tool of this extension is reached from a
  script without help. A session of another mode keeps it.
- Older pi hosts may not answer `getSettings`. The reading is a runtime check, and a host that answers nothing gets
  today's behaviour: the surface this repository registers today, and no claim about a mode the extension cannot name.
- The notice costs characters once per session, about two hundred for the name list. What it keeps out is the 37 432
  characters of door text the model-side finding call re-pays when a session loads a door it can already call.
