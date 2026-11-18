# Proposal: the rules name the way to a tool, not the tools

## Why
The machine-wide rules file grew a list of the eleven tools this repository registers, because a session shown only
two tools had no other standing text saying those doors exist. A standing list of one repository door names does not
travel to other projects, goes stale the day a door is added, and costs characters in every request of every project
the surface is installed into. What standing text owes a session is the way to find a tool it was not shown, and the
order that says to take that way before a shell does the same work by hand.

Two gaps sit behind that withdrawal, and both were measured while the first rows were worked. Nothing tells a session
that it runs in codemode-only mode at all: the model is shown one call and reaches for the shell inside it, doing by
hand work a ready-made tool already answers. And the model-side finding call pi ships hands that same session the
declarations of doors the mode means it to call from a script - measured 2026-11-18, one call to it declared all
eleven doors of this extension and put 37 432 characters of door text back into every later request of the session,
which is the exact amount the deferral takes out, while the same doors were already callable from a script with no
declaration at all.

## What Changes
- The rules file stops naming the tools this repository registers: the paragraph that lists eleven names becomes text
  that names the finding call and keeps the figures saying what hiding those tools saves.
- The rules file states the order of work: a session asks the finding call for tools before it does through a shell
  work that a registered tool already answers.
- The rules name the way that lives inside the script, not only the call that sits beside the model: ALL_TOOLS,
  searchTools and describeTool answer what a script can call, and they answer it without declaring anything.
- The extension reports the session's own mode to the agent: a session running codemode-only is handed, at the start
  of a run, the mode it runs in, the ready-made tools this extension registers, the counts the process reports for its
  own surface, and the rule that a ready-made tool comes before redoing the same work in a shell.
- The exposure rule keys off the mode read from the harness setting rather than off a default in the extension's code.
- **BREAKING** the surface-budget check in tools/agent-extensions/tool-surface-budget.test.mjs stops requiring every
  hidden tool name to appear in the rules file; it requires the rules to name the finding call and to hold no door
  name of this repository.
- **BREAKING** pi's model-side tool_search is no longer declared to a codemode-only session. The doors it would load
  are reachable from inside a script, and loading them re-pays the text the deferral removes.

## Capabilities
### New Capabilities
None.

### Modified Capabilities
- `agent-tool-review`: one added requirement about what the machine-wide rules owe a session whose tools are hidden -
  the way to find a tool rather than a list of one repository names, and the measured figures that make withdrawing
  the list a trim instead of a lost fact. Two more about the mode itself: a codemode-only session is told which mode
  it runs in and which ready-made tools it can call from a script, and the set declared to such a session carries no
  model-side finding call for tools the script already reaches.

## Impact
- `tools/agent-rules/AGENTS.md`, the source of the machine-wide rules: the deferred-tool paragraph is rewritten and the
  order of work for shell use is added.
- `tools/agent-extensions/tool-surface-budget.test.mjs`: the named-door assertion is replaced by an assertion about the
  finding call, and that assertion moves from the model-side call to the script-side one.
- `tools/agent-extensions/workbench.ts`: registration reads the mode from pi's setting; a run-start guard reports the
  mode to the agent and withdraws the model-side finding call from a codemode-only session.
- `tools/agent-environment/agent-env.sh` installs the rewritten copy. No Go code, no bridge behaviour, no wire format
  changes.
