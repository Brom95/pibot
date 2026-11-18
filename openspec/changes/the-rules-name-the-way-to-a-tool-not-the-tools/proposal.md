# Proposal: the rules name the way to a tool, not the tools

## Why
The machine-wide rules file grew a list of the eleven tools this repository registers, because a session shown only two tools had no other standing text saying those doors exist. A standing list of one repository door names does not travel to other projects, goes stale the day a door is added, and costs characters in every request of every project the surface is installed into. What standing text owes a session is the way to find a tool it was not shown, and the order that says to take that way before a shell does the same work by hand.

## What Changes
- The rules file stops naming the tools this repository registers: the paragraph that lists eleven names becomes text that names the finding call and keeps the figures saying what hiding those tools saves.
- The rules file states the order of work: a session asks the finding call for tools before it runs a shell command answering something a registered tool already answers.
- **BREAKING** the surface-budget check in tools/agent-extensions/tool-surface-budget.test.mjs stops requiring every hidden tool name to appear in the rules file; it requires the rules to name the finding call and to hold no door name of this repository.
- The installed copy at `.pi/agent/AGENTS.md` is refreshed by the environment installer, as it already is today.

## Capabilities
### New Capabilities
None.

### Modified Capabilities
- `agent-tool-review`: one added requirement about what the machine-wide rules owe a session whose tools are hidden - the way to find a tool rather than a list of one repository names, and the measured figures that make withdrawing the list a trim instead of a lost fact.

## Impact
- `tools/agent-rules/AGENTS.md`, the source of the machine-wide rules: the deferred-tool paragraph is rewritten and the order of work for shell use is added.
- `tools/agent-extensions/tool-surface-budget.test.mjs`: the named-door assertion is replaced by an assertion about the finding call.
- `tools/agent-environment/agent-env.sh` installs the rewritten copy. No Go code, no bridge behaviour, no wire format changes.