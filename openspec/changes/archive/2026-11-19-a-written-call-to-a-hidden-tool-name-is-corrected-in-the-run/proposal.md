# Proposal

## Why

The reader's word of 2026-11-19: «Отслеживать вызовы инструментов мимо codemode в режиме codemode: only это обязанность
расширения. Если оно это не делает, то это баг». The extension does carry that duty (rows 1.1-1.4 and 2.1 of
unexecuted-calls-are-carried-back-in-the-run), and it missed one case: a call written as text whose name is one of
pi's own four - read, write, edit, bash.

The miss is measured. At 2026-11-19 02:43:55 the bridge wrote «pibot: run closed with no answer chat=123456789
stop="stop" kind=call_not_executed tool=write», and the reader was sent the bridge's own sentence about a tool this
session "declares no tool of that name". In the two days before that line the extension's journal line for this repair
(written-call-caught) was never written as the line's own signal: asked with service_journal count over 2 days, 8 lines
matched the phrase and all 8 were quoted payload material inside another line, 0 carried it themselves. The repair
does work for a name outside that list - at 2026-11-19 06:04:02 the same mechanism logged «written-call-caught:
turn=12 boundary=turn name=tools_write form=tools.write({ ... }) attempt=1» and the run went on without the reader
hearing anything.

The guard that let it through is one line of the extension (tools/agent-extensions/workbench.ts:2550): a written name
that the session declares is left to the bridge, because such a call is "a call the model may make of its own". In a
codemode-only session that reading is wrong about pi's own four. pi keeps them in the session's declared list - the
system record of this very session adds bash, edit, read and write as tools of the session - while hiding exactly
those names from the model: pi 1.5.2 computes its hidden declarations as the callable tools of direct exposure that
are declared, when the mode is "only" (dist/extensions/codemode/tool.js, prepareCodemodeLoadout, lines 284-286). So the
model was never offered a call named write, wrote one as text, nothing ran, and the extension refused to correct it
because the name appeared in a list the model cannot act on.

## What Changes

- The turn-boundary correction stops treating "the session declares this name" as proof that the model was shown it.
  A name the harness hides from the model in codemode-only mode is corrected like any other written name: the agent is
  handed the script form (tools.write({ ... })) and pi is asked for one further provider request.
- The refusal keeps its use for names the model is actually shown - codemode and the model-side finding call, whose
  exposure pi records as model-only (dist/extensions/tool-search/tool.js:248) - and for a name whose script form
  cannot be named, which is corrected without a form being invented, as it is today.
- No breaking change: what the reader hears for such an ending changes from the bridge's line to nothing, which is
  what the existing requirement already promises; the journal line gains these cases.

## Capabilities

### Modified Capabilities

- run-interruption: «A codemode-only run answers a written call before its reader hears» now covers a written name the
  harness hides from the model, not only a name no script of this session declares.

## Impact

- tools/agent-extensions/workbench.ts - writtenCallCorrection: the name check it runs before offering a form.
- tools/agent-extensions/written-call-boundary.test.mjs - the fixture's list of declared names, and a case for a name
  hidden by the mode. Today's fixture declares tool_search with the wrong exposure for pi 1.5.2, which is part of why
  the wrong rule stayed invisible.

- tools/agent-extensions/written-call-pi-runner.test.mjs - the same case through pi's own loader and boundary runner.
- Deployment: a pi process that is already running keeps the extension copy it started with, so the fix reaches a
  session only when its host begins again (install.sh says this in its own header).