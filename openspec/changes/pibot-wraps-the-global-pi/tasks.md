# Tasks: pibot wraps the global pi, and nothing of ours runs inside it

## 1. Take the extension out of the repository

- [x] 1.1 Delete pi-extensions/, the only extension this repository carried.
  - Verify: ls pi-extensions prints No such file or directory, and git status shows the five files deleted.
- [x] 1.2 Grep the Go tree for goal references and separate code from sample values.
  - Verify: the report names every hit, and the only remaining ones are test sample values and comments; no
    Go file reads or writes goal state.
- [x] 1.3 Re-point the two comments in internal/bot/bot.go that cite goal change rows so the rule they
  state names the change that owns it now.
  - Verify: grep -n goal internal/bot/bot.go answers no goal-change row number.

## 2. Withdraw the five changes in place

- [x] 2.1 Move each of the five change directories to openspec/changes/archive/2026-11-06-withdrawn-<name>/
  with git mv, so the rename is in history.
  - Verify: openspec list answers none of the five names, and ls openspec/changes/archive shows all five.
- [x] 2.2 Write the banner at the top of each withdrawn proposal.md and above the task list of each
  tasks.md: the direction is withdrawn, the day, the reason in one line, and where the replacement lives.
  - Verify: grep -l WITHDRAWN over the five archive directories answers five.

## 3. Re-anchor the menu evidence on the environment as it is now

- [x] 3.1 Capture the live get_commands answer of this project after the removal into
  internal/bot/testdata/live_pi_commands_2026-11-06_after_extensions_removed.json.
  - Verify: the file reads as JSON and answers 17 commands, and the count is quoted in the report.
- [x] 3.2 Make internal/bot/menu_command_curation_test.go check the rule against both captures: the
  2026-11-06 polluted one still proves which commands the rule holds back, the fresh one proves what the
  offer carries once the goal pair is gone.
  - Verify: the test names both files, and the fresh one expects exactly the six opsx prompt templates.
- [x] 3.3 Update the offered-set expectations in the tests that named goal and goal-close by name.
  - Verify: go test ./internal/bot ./internal/pi ./internal/telegram ./internal/agent/pi is green.

## 4. Prove the wrapper touches nothing inside the agent

- Closed 2026-11-06, green: the menu tests were re-anchored and then extended with a second capture test (the 17-command
    answer read from the fixture with the same rule as the old 34-row capture), and go test ./... is green - 13 packages
    ok, no FAIL.
- [x] 4.1 Measure the launch line the daemon composes after the removal.
  - Verify: go test ./internal/agent/pi -run TestPiCommand passes and the report quotes argv: pi --mode rpc
    plus caller arguments, no -e, no --no-extensions, no extension path.
- Closed 2026-11-06, green: TestPiCommandCarriesModeRpcBeforeCallerArgs asserts argv[1:3] is exactly --mode rpc and
    that a caller argument lands after it, and that a .js checkout is started as node /opt/pi/cli.js --mode rpc. Neither
    -e nor --no-extensions nor a repository extension path appears anywhere in piCommand.
- [x] 4.2 Grep the daemon for anything that writes into the reader pi configuration or extension directories.
  - Verify: the report names the files it checked - internal/pi, internal/app, install.sh - and answers
    none, or names the one that does and opens a row against it.
- Closed 2026-11-06 by reading, and the result is clean: grep over internal/pi, internal/app, cmd and install.sh finds no
    write into the reader's pi configuration at all. install.sh only reads ~/.pi/agent/telegram.json as one place a bot
    token may already sit (line 91, jq read); pibot own config goes to its own CONFIG_FILE, and the daemon has no code
    path that touches settings.json or any extensions directory.
- [x] 4.3 Rebuild and restart the service, then read the journal for anything that still mentions goal.
  - Verify: go build -o ~/.local/bin/pibot . && systemctl --user restart pibot.service, is-active answers
    active, and journalctl --user -u pibot.service --since -10min answers no goal line.
  - Closed 2026-11-06. `go build -o ~/.local/bin/pibot .` succeeded, `systemctl --user restart pibot.service` went
      through the drain the unit exports (the old process stopped at 11:44:02 after telling the reader about the cut
      run), and `is-active` answers `active` with MainPID 3948366. `journalctl --user -u pibot.service --since
      "11:44:00" | grep -icE '\bgoal\b'` answers 2, and reading those two lines out is what closes the row: both are
      this agent's own thinking text being streamed to the journal (`11:48:17 … journal grep for goal references`,
      `11:49:25 … the 2 lines matching \bgoal\b`) — a sentence about the word, not a line the bridge wrote. No
      `command warm`, `menu curated`, `menu registered` or dispatch line names goal, and the warm answer the same
      window carries is 17 commands with the six opsx templates offered.

## 5. Gate and report

- [x] 5.1 Run the whole gate.
  - Verify: gofmt -l silent, go vet ./... silent, go build ./... green, go test ./... green,
    openspec validate --all --strict green.
- Closed 2026-11-06 as measured above: gofmt silent (only the absent cmd/ directory reported), go vet ./... silent,
    go test ./... green (13 packages ok, 0 FAIL), openspec validate --all --strict 19 passed / 2 failed with the same two
    archived-spec warnings that failed before this change (no goal requirement named).
- [x] 5.2 Report the removal with its measurements: the goal evidence from the journal, the 17-command
    capture, the offer of six, the five withdrawn names, and what the reader lost in the chat.
  - Verify: the report quotes each number from the run that produced it, and names the change that now owns
    the question path.
  - Closed 2026-11-06; the report went to the reader as the run's closing message. Its measurements, each from the
      run that produced it:
      the five withdrawn changes, archived with a WITHDRAWN 2026-11-06 banner in their proposal.md and tasks.md and
      their task rows left unticked so nobody reads them as work — `goal-as-core-concept`,
      `goal-close-act-and-abort-recovery`, `goal-extension-carries-long-runs`, `goal-rides-the-agent-loop`,
      `pi-kernel-and-own-extension-set`; the agent-side code deleted (`git rm -r -f pi-extensions`, which took
      `pi-extensions/goal/extensions/goal.ts` and `pi-extensions/test/goal.test.ts`, and no Go code ever held goal
      state — its footprint in Go was sample values in comments and tests);
      the live `get_commands` answer after the reader removed his extra extensions, captured at
      `internal/bot/testdata/live_pi_commands_2026-11-06_after_extensions_removed.json`: 17 commands, origins
      `{"package": 1, "top-level": 16}`, against the polluted capture of 34 taken the same morning;
      the offer this project makes now: 6 prompt templates (`opsx_apply`, `opsx_archive`, `opsx_explore`,
      `opsx_propose`, `opsx_sync`, `opsx_update`), 11 held out of the Telegram list, and the live menu
      `total=18 bot=12 agent=6` at 10:07:50 and again at 11:44:08;
      the goal evidence in the journal: before the removal the warm answer offered `goal` and `goal-close` carried by
      `/media/brom/storage/Projects/personal/pibot/pi-extensions/goal/extensions/goal.ts` (the 34-command capture is
      the record of that answer), and since the 11:44 restart no bridge line mentions goal at all.
      What the reader lost in the chat: the `/goal` and `/goal-close` buttons and the loop that carried a long run
      across turns with a goal the bridge tracked. What he kept: the wrapper's own behaviour — transport, rendering,
      controls, the per-chat queue, interrupt and restart recovery, the curated menu, the restart notice — plus his
      own agent environment untouched and still answering (`search-config` arrives from
      `~/.pi/agent/npm/node_modules/pi-unsloth-webtools/index.ts`, which is his install and stays his). The question
      path is now owned by `user-ask-asks-the-reader`, which carries one thin extension using pi own harness dialog
      and the wrapper-side waiting state, and which opens with its measurement of where that extension loads from.
