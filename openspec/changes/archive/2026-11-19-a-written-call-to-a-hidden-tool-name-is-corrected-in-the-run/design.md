# Design

## 1. The check is what the model was shown, not what the session declares

The current guard asks pi's list of active tool names and refuses any name on it (workbench.ts:2550). In a
codemode-only session that list contains read, write, edit and bash while the prompt does not: pi computes its hidden
declarations as exactly the callable tools of direct exposure that stand in the declared list (pi 1.5.2,
dist/extensions/codemode/tool.js:284-286). So the guard's premise - the model may call this of its own - is false for
the four, and the run ends with nothing executed. The new check asks the exposure of the name: direct and declared in
that mode means hidden from the model, so the written call is corrected; model-only means the model was offered the
call, and the boundary leaves it to the bridge's ending as it does today.

## 2. pi's own reading of the loadout is the source, never a list of names copied into the extension

Writing read, write, edit, bash into the extension as a hidden-name list would be a guess that ages: pi chooses which
exposures it hides, and the extension already reads exposures for the surface counts (surfaceReading over
pi.getAllTools()). The correction asks the same reading for the one name in front of it. Rejected: a name table - the
extension has no word from pi about which of its own names a given host declares.

## 3. The names with no form keep their existing answer

An unmapped nested name (tools_code_mode) is still corrected without a form being invented, and a name the model is
shown as its own callable call (codemode, and the model-side finding call, recorded by pi as model-only at
dist/extensions/tool-search/tool.js:248) is still not corrected. Both decisions come from measurements already closed
in unexecuted-calls-are-carried-back-in-the-run rows 1.1 and 1.2, and they stay.

## 4. The bound and the journal line are unchanged

Two asks per run, never two for one name, one line per ask naming the name, the form and the attempt
(«The correction is countable from the journal»). Hidden-name repairs join that count without changing its shape, so
the reading that counts such endings keeps working: before this change it answered 0 own-signal lines for two days,
which is what showed the miss.

## 5. A fixture that misstates the harness hides the defect

The boundary fixture declares tool_search with exposure direct; pi 1.5.2 defines that tool as model-only. A fixture
that hands the code a wrong exposure teaches the code a wrong rule, so the fixture moves to pi's recorded exposures,
including the four direct names the bridge's pi process actually declares. The row's red is read from that fixture: it
fails on the real session shape, not on an invented one.