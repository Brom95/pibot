# Proposal

## Why

The reader's word of 2026-11-27: the tools an agent calls must be named for what they do, and the project's own text must call them tools. The bridge registers `service_journal`, `restart_own_host`, `start_next_session` and `ask_user_question`; three of those names carry a filler or a reflexive phrase, and 987 mentions of the word "door" stand in this repository's live files.

There are two different uses of that word here, and only one of them is a tool. In `tools/agent-extensions` a door is a tool a run calls - that word goes. In the Go bridge the same word names a port the centre hands down (the draft door, the reader door, the restart seam in `internal/app`): that is how the bridge is wired, not what a run calls, and it stays.

## What Changes

- `service_journal` → `journal`, `restart_own_host` → `restart_host`, `start_next_session` → `next_session`. `ask_user_question` keeps its name: it already says the job. **BREAKING** for anything still calling an old name.
- The notices, the standing text and the run-continuity sentences this bridge puts in front of a session name the tools by those names.
- The agent-tool layer (`tools/agent-extensions`) says "tool" where it said "door", in its comments, descriptions and test names.
- The capability specs that name what a run calls - `run-interruption`, `change-work-continuity`, `harness-boundary`, `machine-web-access`, `agent-host-restart` - say tool. `agent-tool-evaluation` carries the word in its Purpose and in no requirement, so its Purpose is reworded where it stands. `layer-boundaries`, `agent-message-streaming` and `telegram-bridge` keep the word for a port the centre hands down, and their requirement text is untouched.
- The measured tool table is re-taken: a new dated fixture names the tools as the bridge registers them now; the 2026-11-25 fixture stays as the record it is.

## Capabilities

### Modified Capabilities

- `run-interruption` - the restart is asked through a tool, and the tool is named plainly.
- `change-work-continuity` - the first run hears which tools answer the questions about specs, changes and rows.
- `harness-boundary` - a compaction names the recall tool.
- `machine-web-access` - the machine sweeps search engines through its web-search tool.
- `agent-host-restart` - an owed wake-up names the tool the reader can reach.

## Impact

- `tools/agent-extensions/pibot-integration.ts` and its wiring tests, `installer.test.mjs`, `mode-visibility.test.mjs`, `tool-surface-budget.test.mjs`, `journal.wiring.test.mjs`, the ask tool's tests.
- Go text that names a tool: `internal/manager`, `internal/translate`, `internal/config`, `internal/app`, `internal/ui/telegram`.
- `AGENTS.md`, `tools/agent-measure` (its measure program, whose import of a moved file is repaired), and the capability specs listed above. `openspec/specs/agent-tool-evaluation/spec.md` has its Purpose line reworded where it stands: a delta carries requirements, and that capability's requirements are unchanged.
