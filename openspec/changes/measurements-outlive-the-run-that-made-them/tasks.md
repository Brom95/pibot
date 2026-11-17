# Tasks

## 1. The instrument answers the reach question

- [x] 1.1 Does a transcript say what the session was shown? Read the loadout entry the harness records and print the declared names per session.
  Verify: node --test tools/measure/session-scan.test.mjs answers red first over a fixture transcript whose loadout entry names four doors, then green with the entry read; a session with no entry answers 'declared: not recorded'.
  Measured 2026-11-17: node --test tools/measure/session-scan.test.mjs red first: "SyntaxError: The requested module './session-scan.mjs' does not provide an export named 'loadoutOf'" (tests 1, pass 0, fail 1) - the reading did not exist. Green after it was written: node --test tools/measure/ answers tests 8, pass 8, fail 0. The no-entry half was measured on the machine, not asserted from a fixture: loadoutOf over this project's newest session (5 879 lines) returns null, and the scan behind that found no tool set in any of the 5 848 entries (types message, custom_message, compaction, model_change, thinking_level_change, session, custom; the session entry holds cwd, id, timestamp, version).
- [x] 1.2 Which doors did the window's sessions reach? Print, per tool, registered / declared / called, each number naming where it came from - the question the deferral of three doors was decided on, which no tool in the repository answers today.
  Verify: node --test tools/measure/session-scan.test.mjs answers red first - the fixture expects three numbers per tool and the current tool prints none; the window totals line also states how many sessions carry no loadout entry.
  Measured 2026-11-17: node --test tools/measure/session-scan.test.mjs red first: "SyntaxError: The requested module './session-scan.mjs' does not provide an export named 'reachText'" - the view did not exist. Green after: node --test tools/measure/ answers tests 9, pass 9, fail 0. Live over this machine, one project's session directory: 13 sessions; registered - 11 of 29 tools named by tools/agent-extensions/workbench.ts registerTool names, 3 marked deferred; declared - 0 of 13 sessions carry a loadout entry, so declared prints 'not recorded' for all 13; called - openspec_project 0, openspec_install_state 0, openspec_install_update 0, agent_surface 0, beside openspec_query 283, openspec_row_close 317, openspec_work 66, openspec_change 60. The fixture also pins that the totals line names how many sessions cannot answer declared (1 of 2).
- [x] 1.3 Is a harness session started from inside another session counted as what it is? Count it as a nested run naming the call that started it, not as the one shell call it was.
  Verify: node --test tools/measure/session-scan.test.mjs answers red first: a fixture whose bash command runs pi -p prints one nested run and no shell reading, and a second fixture where those same words sit inside a quoted string counts nothing.
  Measured 2026-11-17: Reds read before the counter was right: (a) "SyntaxError: The requested module ./session-scan.mjs does not provide an export named nestedRuns"; (b) "1 !== 0 - a quoted pattern naming the flag is not a run: cd /repo && grep -nc pi -p|pi --print|nested tools/measure/session-scan.mjs" - the grep that searched for the flag inside quotes was counted as a harness session; (c) "0 !== 1 - a timeout-wrapped harness run is still a harness run", because four of the five real probe sessions here were started as timeout <n> pi -p. Green after: node --test tools/measure/ answers tests 10, pass 10, fail 0, the second fixture printing 0 nested runs for a command that only mentions the harness. Live over the session: 4 nested runs in 2 902 calls, each named by the call that started it (three of timeout 420 pi -p --exclude-tools ... in the CrossPost checkout, one of mkdir -p /tmp/pibot-surface-probe then timeout 600 pi -p ...).
- [ ] 1.4 What did this machine's sessions actually reach over a month? Run the widened reach view over the machine's own sessions and write the figures into a dated research note beside this change.
  Verify: a measurement rather than a test - the reach view over a named window prints, per tool, the three counts and the window it read; the note quotes those numbers with the window and cites no script outside the repository.

## 2. The surface answer says where the harness runs

- [ ] 2.1 Where does the program running this session live? One added line in the surface answer names the harness installation it read, so a session reading the harness's own source stops writing the path from memory.
  Verify: node --test tools/agent-extensions/surface-provenance.test.mjs answers red first with the words 'the answer never names where the harness runs from' on a fixture inventory whose built-in entries carry a package path, then green; an inventory with no readable path answers that none was read.

## 3. The two standards the probes earned

- [ ] 3.1 How is a reachability claim settled in writing? One paragraph in the review skill's How to measure section: a nested session with the file tools withheld, the exact call asked for, and the counts quoted before and after a search.
  Verify: tools/agent-skills/install.sh --check answers same for review-agent-tools after the edit, and the paragraph names the three things a probe must quote plus last night's measured numbers - one call, declared 7 of 11 before any search and 11 after one tool_search.
- [ ] 3.2 What makes a closed row's red worth quoting once the code is already in the tree? One sentence in rule 5: the evidence names the reading that prints that failure now, and for an implementation already present that reading is taken against the commit the change starts from.
  Verify: a grep over tools/agent-rules/AGENTS.md counts the sentence once and the rules-file installer check answers same after install; node --test tools/agent-extensions/ answers 0 failures with the new rule text in place.

## 4. One reading over the machine as installed

- [ ] 4.1 Does the widened instrument run over the machine as installed rather than only over fixtures? Run it over the newest real session and re-read the installed surface.
  Verify: node tools/measure/session-scan.mjs over the newest session of this project prints the nested-run line and the reach totals for a named window, and node --test tools/agent-extensions/ answers 0 failures with the pair agent_surface prints for a fresh session matching the eleven-name registry list.

## Workflow follow-up

- Archive the change once every row carries its evidence and the project's strict check passes.
- Verify the archived result: the two MODIFIED requirements and the two ADDED ones land in
  `openspec/specs/agent-tool-review/spec.md`.
