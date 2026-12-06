# Proposal

## Why

The change that ended on 2026-11-16 gave a session a briefing on its first run, and the briefing works only while
a change is open. The session that wrote this proposal is the proof of what happens when it is not. Its own
transcript (`2026-11-15T17-08-40-996Z_01a1e02e-b9a3-70b8-9e38-7018825adff7.jsonl`, read by
`node tools/measure/session-scan.mjs <transcript> 700`) answers **777 calls in the session, 39 wasted in its last
700**, and the waste sits where the machine's own doors are:

- the session began by finding out where the planning lives at all: inside its first 25 calls sit `ls openspec/`,
  `cat openspec/specs/message-footer-statusline/spec.md`,
  `wc -l openspec/specs/*/spec.md && grep -n '^### Requirement' …` and `find tools -type f`. Across the whole
  transcript the scanner counts 15 shell readings of planning files against 62 calls at the openspec doors. A
  first run told that the repository holds no open change, and told which doors answer the questions it then asked
  `ls` and `cat`, spends those calls at a door instead of at a shell.
- 3 of the 5 wasted calls in its last 200 are refusals by this machine's own tools: `openspec_query` refused
  `strict` on `validate` ("action \"validate\" does not take strict"), refused a batch given as `calls` with no
  repeated `action` ("Validation failed for tool \"openspec_query\": - action: missing"), and the shell wrapper
  refused a compound command that mentioned `openspec list`. The first two are argument shapes the caller had no
  way to know, and each cost a call to learn and a call to redo.

The same argument shape cost the previous change a row: 4 of 14 `openspec_query` calls refused over an argument
name, recorded before this change began. And the quiet state is not a corner case: the moment a change is
archived - which is how every change ends - the repository its session worked in holds no open change, and the
next session there starts blind again. This checkout is in that state now.

Last, the machine cannot yet answer the question the previous change raised: whether the planning doors actually
replaced the shell reads. The note that change left quotes a window of 400 calls on a transcript of 2026-11-14 with
38 wasted and 29 shell readings of planning files; re-run over the whole of that same transcript, the scanner prints
1146 calls, 55 of them at the openspec doors and 89 shell readings of planning files, and over this session's
transcript 777 calls, 62 at the doors and 15 shell readings. The scanner counted one side of that pair - the shell
readings - and not the other, the door calls, so the payoff was argued rather than measured. Both numbers now come
out of one run.

## What Changes

- The first-run briefing answers a **quiet repository** as well as an open one: when the project holds no active
  change, or an active change whose rows are all closed, the first run is handed that state in words - no active
  change, the newest archived change with its counts - together with the doors that answer what a blind start
  currently asks the shell. It stays one briefing per session and stays bounded (the test keeps the 700-character
  bound and prints the length).
- The read door answers **a list of questions without its own repeated `action`**: a call carrying only `calls` is
  answered in full; `action` and `calls` together keep today's behaviour, the action first and never twice; a call
  carrying neither is refused in the words that name both arguments.
- The read door's `validate` takes **`strict`** and passes the CLI's own `--strict`, and the answer names the
  command the CLI ran. The work door's preflight keeps its own strict run; the two are the same CLI command, not
  two implementations.
- The session scanner counts the **planning doors and the shell reads side by side**, per window and for the whole
  session, so a claim that a door replaced a shell read is re-measured by the next session's transcript rather
  than re-argued from the last one.
- The `openspec-pipeline` skill names the work door as the first call of the apply step, so the order is written
  where the machine reads its steps.

## Capabilities

### Modified

- `openspec-workflow-access` / *A list of OpenSpec questions answers in one call*: the list alone is a complete
  call; the repeated `action` is a convenience, not a requirement.
- `agent-tool-review` / *A claim about a tool carries where its number can be re-run*: when the claim is about
  cost, the instrument that re-runs it is named and counts both the door calls and the shell reads it replaces.

### Added

- `openspec-workflow-access` / *The strict check is askable of the read door*: `validate` reads a `strict`
  argument - set it and the CLI's `--strict` is passed, set it false and the CLI's default check runs, leave it out
  and the check this action has run since 2026-11-09 stands. The answer names the command either way.
- `change-work-continuity` / *A first run hears the state of the work, open or quiet*: the briefing covers a
  repository with no open work instead of adding nothing to its first run.

### Removed

- `change-work-continuity` / *A fresh context window starts from the state of the work*: one of its scenarios
  mandates the silence over a quiet repository that the added requirement replaces; the delta carries the reason and
  the migration.

## Impact

- `tools/agent-extensions/workbench.ts` (the briefing, the schema and argument handling of the read door),
  `tools/agent-extensions/openspec-core.js` (argv for the strict check, the text of the quiet briefing), and their
  tests in `workbench.wiring.test.mjs` and `openspec-core.test.js`.
- `tools/measure/session-scan.mjs` and `tools/measure/session-scan.test.mjs`.
- `tools/agent-skills/openspec-pipeline/SKILL.md`, and the installed copy under `~/.pi/agent/skills/`.
- No Go code changes: the status side already answers a project with no open change, and no new file shape is
  introduced. `work.json` stays the record the door writes.
- A session that begins in a repository whose change was just archived starts from the state of the work instead
  of re-discovering the planning tree: the archive of the previous change is what exposed this.
