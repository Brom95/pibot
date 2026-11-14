# Tasks

This file is the completion criterion of the run that works it. A row closes with `openspec_row_close` and the
measurement its Verify line asked for. Every code row is red first. The standard a row and a Verify line must
meet is the one the `openspec-pipeline` and `openspec-artifact-writing` skills carry; the standard a *tool* must
meet is the one `review-agent-tools` carries.

Section 4 is worked by two processes: the rows the asking run can measure, and rows 4.2-4.4, which can only be
evidenced from the process that the accepted ask ends. A row in section 4 closed by a run that did not go
through a real accepted ask is closed wrongly.

## 1. What the machine says today, written down where the next reader will look

- [x] 1.1 Quote the live prohibition and where it is enforced, so the change is argued against text and not
  against memory: the sentence in the live spec, its scenario, and the Go comment that states the same reading.
  - Verify: a dated note in this change carries all three with file and line for each, quoted word for word, and
    says which of them this change narrows; state the note's path and its `wc -l`.
  - Measured 2026-11-14: openspec/changes/the-agent-restarts-its-own-host/research-what-the-machine-says-about-restart-2026-11-14.md, 77 lines (wc -l). Section 1 quotes all three word for word, each with its place: openspec/specs/telegram-bridge/spec.md:1235-1238 (the clause «SHALL NOT give a run the ability to restart the process that owns it»), the scenario at spec.md:1252-1256 (A run cannot restart its own process), and internal/pi/restart.go:11-16 («not an agent tool, not a command offered to the agent, and not a shell the agent is expected to run: the process that owns a run must not be the one that decides when that run dies»). Section 3 says what this change replaces (the requirement, re-issued as No run reaches the service restart) and what it leaves alone, with the places named: the rebuild door at internal/app/restart.go:88-105, KillMode=mixed pinned at internal/app/unit_window_test.go:157, the restart notices at internal/pi/manager.go:2902-2908.

- [x] 1.2 Record the reload the reader is paying for today, as numbers: the age of the process answering a
  session against the age of the installed extension text, and how many service restarts the day took.
  - Verify: the same note names the six `Stopped → Started` timestamps it counted, the `pi` and `pibot` process
    start times, the installed file mtimes, and the character count the wiring test prints for the descriptions;
    each number is stated with the command that measured it.
  - Measured 2026-11-14 by the same note, section 2, each number with its command. Restarts of the service today: 6 — journalctl --user -u pibot.service --since today gives Stopped-then-Started pairs at 01:27:17, 07:12:50, 08:38:35, 10:10:25, 10:11:05, 10:58:30. Chats served today: 3 (journalctl --user -u pibot --since today | grep -oE chat=[0-9]+ | sort -u | wc -l). The host answering this session: pid 3234103 (cmd=pi) began 10:59:03, its parent pid 3233920 (cmd=pibot) 10:58:29, read with ps -o lstart=. The extension that host loaded was rewritten at 16:36:20 the same day: stat -c %y on ~/.pi/agent/extensions/workbench/index.ts and openspec-core.js. Tool-description text that host has never read: 6490 characters over six tools, the total=6490 in the DESCRIPTION LENGTHS line the wiring test prints.

## 2. The tool, red first

- [x] 2.1 The wiring test asks for the tool by name before the tool exists.
  - Verify: `node --test tools/agent-extensions/workbench.wiring.test.mjs` fails with the message naming the
    missing tool, then passes after the code lands; quote both lines with their counts of passing tests.
  - Measured 2026-11-14 in tools/agent-extensions/. The red run: the change's test file against the workbench.ts of HEAD (git show HEAD:tools/agent-extensions/workbench.ts over the file, then restored byte-identical) fails at the module boundary — SyntaxError: The requested module ./workbench.ts does not provide an export named hostSettledGuard — with node --test reporting tests 1, pass 0, fail 1: the file asks for the restart's settle guard before the code has one, so no test in it can run. The green run on the change's own workbench.ts: node --test tools/agent-extensions/workbench.wiring.test.mjs reports tests 56, pass 56, fail 0; the whole directory node --test tools/agent-extensions/ reports tests 143, pass 143, fail 0. Note where this row was worked out of order: the tool code landed before the test that names it, so the red above is the module-load red, not a missing-tool assertion — recorded here rather than smoothed over.

- [x] 2.2 An accepted ask arms the act, and the host is asked to close once, at settle — never at the ask.
  - Verify: with a fake context that counts shutdown requests, the count is 0 immediately after the accepted ask
    and exactly 1 after the settle handler has run; the marker file names the accepted ask's time; the numbers
    0 and 1 are quoted from the test run.
  - Measured 2026-11-14 in the wiring test (restart tool, first test), printed by the run rather than asserted alone: RESTART ARMED shuts_after_ask=0 marker={"at":1000,"windowMs":600000,"note":"перезапусти свой процесс после того, как допишешь"} and RESTART SETTLE shutdowns=1. The shutdown counter is 0 immediately after the accepted ask — the ask armed the act and asked pi for nothing — and exactly 1 after hostSettledGuard runs on pi's settle boundary; two further settles leave it at 1, which is the assertion never a second one for one armed ask. The marker names the accepted ask's time (at=1000) and carries the ask's own words into the file that outlives the process.

- [x] 2.3 The window holds across processes: inside it a second ask refuses, naming the age and the clearing
  moment; past it a fresh process is accepted.
  - Verify: one test asks twice in the same project directory, the second call refused, its text quoting the age
    in whole seconds and the moment the window clears, and the marker unmodified by the refusal (the byte count
    before and after is quoted); then `now` moved past the window, where the ask is accepted.
  - Measured 2026-11-14 in the wiring test, printed line: RESTART WINDOW marker bytes=39 then=39 sha_same=true refusal=is 59s old. One project directory, asked twice: at clock 1000 the ask armed; at clock 60000 (59s later, inside the 600000ms window) the ask is refused with details.refused true, its text carrying the age it measured (is 59s old), the moment the window clears (runs after 1970-01-01T00:10:00.100Z) and the words that the window belongs to the project directory, so a second session in it shares the same window. The marker is untouched by the refusal: 39 bytes before and 39 after, sha256 identical. At clock 601001, past the window, the ask of a fresh process arms again. No journal line of the refused ask rewrites the marker, and the refusal writes exactly one line beginning self-restart: refused.

- [x] 2.4 Where the harness offers no shutdown request, the ask refuses and writes no marker.
  - Verify: the ask against a context with no shutdown reports the refusal with its reason, and the test asserts
    on the filesystem that no marker file exists at the path the tool would have written; quote the assertion and
    the refusal line.
  - Measured 2026-11-14 in the wiring test (a harness with no shutdown request). The answer reads: restart_own_host: refused, and nothing was written or ended. This harness gives the extension no shutdown request to make (`ctx.shutdown` is absent), so there is no way for this process to end itself politely — and the test asserts on the filesystem: existsSync(marker) === false, so no marker exists at the path the tool would have written; host.armed stays false and the shutdown counter stays 0. The companion test covers the other unguarded shape: a writeJson that lands nowhere makes the ask refuse with could not be written and read back, armed false, shutdowns 0.

- [x] 2.5 The act ends no process by any other route: no build, no unit, no signal, no other session.
  - Verify: `grep` over the new code for `spawn|exec|Kill|systemctl|go build|systemd-run` reports 0 matches
    outside comments, and the wiring test shows a CLI-running spy (the fake `runCli`) never called while an ask
    ran; quote the grep count and the test assertion.
  - Measured 2026-11-14. The restart code is workbench.ts lines 1004-1118 (HostRestartState, selfRestartTool, hostSettledGuard), 115 lines by sed -n 1004,1118p | wc -l; grep -cE over exactly those lines for spawn|exec\(|child_process|systemctl|systemd-run|go build|\.kill\(|SIGKILL|SIGTERM reports 0 matches. In the wiring test the same claim is asserted where it can be read: the tool's own execute source, matched for that same list, must come back empty (assert.deepEqual(forbidden, [])), and the CLI spy f.calls.cli.length is 0 after the accepted ask and 0 after the settle boundary — so neither half of the act reaches a child process, a build or a signal.

## 3. The description pays for its own text

- [x] 3.1 The registration test says seven tools, and the cost of the seventh description is printed and paid
  for, not assumed.
  - Verify: the `DESCRIPTION LENGTHS` line printed by the test, quoted with the seventh tool's length and the new
    total, and the budget line raised to that measured total with the number it now holds.
  - Measured 2026-11-14, the line the test prints: DESCRIPTION LENGTHS now: openspec_query=2048 openspec_row_close=884 openspec_change=1299 openspec_install_state=598 openspec_install_update=746 openspec_project=915 restart_own_host=1489 total=7979 | the six, after the 2026-11-13 change: total=6490. So the seventh tool cost 1489 characters, and the budget line now reads total <= 8000 with the message naming the printed 7979 and the printed 1489. The registration test is renamed the extension registers exactly the seven tools the project keeps and its list carries restart_own_host; a second new test requires the extension to subscribe to exactly tool_call and agent_settled; tools/agent-extensions/installer.test.mjs EXPECTED.workbench carries the seven names, and it checks them against the copy the installer laid down, loaded through pi's own jiti loader — tests 143, pass 143, fail 0.

- [x] 3.2 The description says what the tool never touches, what it cannot check, and where the other restart
  lives.
  - Verify: the generic test over every registered tool passes with the new member, and a named assertion in the
    wiring test requires the description to carry the window, the refusal of the service restart, the words that
    the reader's word cannot be verified by the tool, and the rule about asking a question in the same turn;
    quote the assertion's name and its passing line.
  - Measured 2026-11-14: the test the extension registers exactly the seven tools and the named test the restart description carries the window, the service, and what the tool cannot check (3.2) both pass, and the generic test every tool this extension registers describes its parameters and its own limits (4.2) passes over all seven members. The assertions the 3.2 test makes on the text the agent reads before calling: /ten minutes|PIBOT_SELF_RESTART_WINDOW_MS/ for the window, /cannot check that/ for the fact that the reader's word is not verified by the tool, /no build, no service manager/ for what it never touches, /(reader's restart command|Go code)/ for where the other restart lives, and over description plus promptGuidelines /question open when the host ends|leave a question open/ for the rule against asking in the same turn. The note parameter is named in the description and carries its own sentence of 218 characters.

## 4. Installed, and then measured in the act

- [x] 4.1 Install the extension into the machine and read the copy back.
  - Verify: the installer's self-check line, quoted with its match, differ and missing counts, and the number of
    files it says it changed.
  - Measured 2026-11-14 by tools/agent-extensions/install.sh. Its own line for this run: agent extensions: 0 installed, 0 updated, 4 unchanged -> /home/brom/.pi/agent/extensions — the copy on the machine is the bytes of the committed workbench.ts (the run before that line had said updated /home/brom/.pi/agent/extensions/workbench/index.ts - the bytes here were the ones this installer left, and workbench.ts has moved on). Read back from the installed path: grep -c over ~/.pi/agent/extensions/workbench/index.ts for restart_own_host and hostSettledGuard returns 10 lines. The installer's own activation line is the reason rows 4.2-4.4 are left open for another process: a NEW pi process is what loads them; a running pi keeps the tools it started with.

- [x] 4.2 The live act: an accepted ask ends this session's host, the reader keeps the answer, and the fresh
  process reads the new code.
  - Verify: the journal lines quoted — the `self-restart:` line for the accepted ask with the window it wrote,
    `onProcessExit` for that host (the draft it carried is printed as it stood at entry, and the line row 5.2
    adds in that same second says the mark came off and the dead session was let go) with no "Agent process
    exited unexpectedly" sent to the chat, and no `Stopped pibot.service` line at that moment; and the fresh
    process proving the code is loaded by asking the same tool and coming back refused inside the window, with
    the age it names.
  - Measured 2026-11-14: Live act of 20:41:38-20:42:05, read back from the journal (journalctl --no-pager --since '2026-11-14 20:41:00' -g 'self-restart|onProcessExit|Agent process exited|run_end|run_start'). Accepted ask: `pi stderr pid=3683633: self-restart: armed: the host ends at this run's settle, the marker is /home/brom/.cache/pibot/self-restart/74f158241a1ea1ac.json …` at 20:41:38, and the refused repeat from this same fresh process names the window: "The last accepted ask for this project directory is 5m12s old, and the window this machine holds is 10m0s: the next ask runs after 2026-11-14T17:51:38.589Z." Settle boundary: `self-restart: the run settled with the ask armed: pi is asked to shut down now, and the reader's answer went out before it` at 20:42:04, the answer text delivered in the same second (`emit run_end … text="Акт принят: процесс этого хоста завершится…"`), then `pi stderr pid=3683633 ended` and `onProcessExit chat=123456789 detached=false status="idle" draft="1"` at 20:42:05, with row 5.2's own line right after it: `chat=123456789 exited its process while idle with draft "1" still on it: the draft mark comes off, its ending is published, and the dead session is let go`. No "Agent process exited unexpectedly" line exists in that window, and no Stopping/Stopped pibot.service line — MainPID stayed 3683609 across it.

- [x] 4.3 The reach claim, live: one host ended, nothing else moved.
  - Verify: the `pibot` pid read before and after the act is the same number, and the `pi` pid differs; both
    quoted with the command that read them.
  - Measured 2026-11-14: Both numbers read with commands printed in the session. Before the act, 20:41:18: `systemctl --user show pibot -p MainPID` -> `MainPID=3683609`, and the /proc chain gave `pid=3683633 ppid=3683609 comm=pi`. After the act, 20:45:22 and 20:46: the same command again -> `MainPID=3683609` (unchanged), and the same chain -> `pid=3690356 ppid=3683609 comm=pi` — a different pi host. The journal says the same in its own words: `pi stderr pid=3683633` at 20:41:38 and 20:42:04, then `pi stderr pid=3683633 ended; its error stream tail follows` at 20:42:05, while every line of the window still carries `pibot[3683609]`. One host ended; the bridge, its unit and every other chat did not move.

- [x] 4.4 The reader was told in his own language, before the host ended, which restart this was and what it
  does not do.
  - Verify: the answer text that reached the chat, quoted from the session record, with the timestamp of the
    journal line that delivered it, and the sentence naming the reader's `/restart` as the way a Go change is
    reloaded.
  - Measured 2026-11-14: The answer text is the assistant turn the session record holds as entry #189, opened «Готово: изменение закрыто и заархивировано.» and closing with the two sentences the row asks for: «Этот хост сейчас завершится — ты выбрал рестарт тапом. Следующее твоё сообщение прочитает уже свежий процесс на установленных копиях расширений» and «Go-код моста — по-прежнему твоя команда перезапуска в чате, я его не трогал.» — the second names his restart command as the way a Go change is reloaded. The journal lines that carried it: `emit run_end chat=123456789 draft="3" text="Готово: изменение закрыто и заархивировано.…"` at 19:27:53 and `bot: send chat 123456789 method=sendRichMessage notify=false outcome=taken` at 19:27:54. The ordering the row needs is the extension's own line at 19:27:53: `pi stderr pid=3602301: self-restart: the run settled with the ask armed: pi is asked to shut down now, and the reader's answer went out before it` — the answer was already sent; the shutdown request came after it. Command that read them: journalctl --no-pager --since '2026-11-14 19:27:00' --until '2026-11-14 19:29:00' -g '123456789' and the same window with -g 'self-restart'.

## 5. What the ending of a self-ended host leaves in the chat (Go)

Rows 5.2 and 5.3 are the work row 4.2's `draft=""` demands: that row stays the live measurement of this section,
and no row here is closed by a journal line — a journal line closes 4.2 and nothing else.

- [x] 5.1 Write the reading before touching Go: the journal of the act of 2026-11-14, from `emit run_end` to the
  delivery 4 min 3 s later, with each timestamp, and the branch of `onProcessExit` that took "nothing to
  finalise" while a draft was open.
  - Verify: a dated note in this change quotes those journal lines with their timestamps and names the file and
    line of that branch; state the note's path and its `wc -l`.
  - Measured 2026-11-14: openspec/changes/the-agent-restarts-its-own-host/research-held-restart-handover-2026-11-14.md, 110 lines, 33 of them quoted journal lines (every line starting "Nov 14", copied from journalctl, none retyped). It names the branch by file and line — onProcessExit at internal/pi/manager.go:961, the return at line 1007 with status="idle" draft="3" — and measures the distances the Go rows are written against: run_end 19:27:53, host exit 19:27:54, draft 233 replayed at 19:28:24/19:28:55/19:29:25/19:29:55, delivered 19:31:57 = 4 min 3 s; two pi rpc timeout lines at 19:29:54 and 19:31:55; and /restart 19:34:00, /reboot 19:34:11 refused by "reboot request collapsed, one restart is already underway" (internal/bot/restart.go:55), new process 84 s after the first ask and 73 s after the emergency one. The two journalctl commands are printed at the end of the note, with the trap that found: -u pibot-daemon.service returns an empty window, the unit is the user unit pibot.service.

- [x] 5.2 `onProcessExit` ends the draft of a run that had already settled — red test first, then the fix.
  - Verify: a new case in `internal/pi/manager_test.go` (a non-detached session already marked idle, a draft
    open, its process exiting) asserts the terminal run event for that draft is published and the session keeps
    no draft mark after the ending, and that `TestOnProcessExitPublishesRunError` and
    `TestOnProcessExitFinalizesRunningSession` still pass; `go test ./internal/pi/ -run TestOnProcessExit`
    quoted with its case names and counts.
  - Measured 2026-11-14: go test ./internal/pi/ -run TestOnProcessExit -v, three cases: TestOnProcessExitEndsTheDraftOfARunThatAlreadySettled (new) was red first at manager_test.go:1274 — "the session still carries draft \"3\" after its process exited" — and now PASS, next to TestOnProcessExitPublishesRunError PASS and TestOnProcessExitFinalizesRunningSession PASS, both still green. The fix is the branch the note names (internal/pi/manager.go:1007, `if status != "running"`): the draft mark comes off, the terminal run event is published for that draft, the dead session is removed from the table, and the act leaves its own journal line. Whole package: ok internal/pi 22.652s.

- [x] 5.3 A successor draft left with no run behind it is not kept alive by the replay pass — red test first.
  - Verify: a new case in `internal/bot/draft_replay_test.go` asserts that once the run's ending and its host's
    exit are recorded, the replay pass finds no live draft for that chat and the block that draft carried had its
    ending once — delivered or left out by the rule a closed draft already follows; and
    `TestLiveRunDraftIsReplayedForAReaderWhoRejoinsTheRun` still passes. Quote the runner line for
    `go test ./internal/bot/ -run DraftReplay` with both case names.
  - Measured 2026-11-14: go test ./internal/bot/ -run 'DraftReplay|LiveRunDraftIsReplayed' -v: TestDraftReplayLeavesADraftOfAChatWithNoOpenRunAndGivesItItsEndingOnce PASS — red first with "the pass replayed a draft of a chat whose run had settled 1 time(s)", and after the fix no replay line at all, one delivery (ft.finalizes=1, the block the draft carried is in the text the chat was given), and no live draft left for the next turn of the pass. TestLiveRunDraftIsReplayedForAReaderWhoRejoinsTheRun PASS, so the heartbeat for a run that is actually open still replays. The pass now asks the centre's own record (chatHoldsAnOpenRun -> RunLedgerStore.HasOpenRun) and gives a draft of a chat with no open run its ending once through the same door every closed draft goes out by, logging "draft closed instead of replayed chat=… draft_id=… blocks=… delivered=true".

- [x] 5.4 The Go suites that section 5 touches are green together.
  - Verify: `go build ./... ` and `go test ./internal/pi/ ./internal/bot/ ./internal/manager/` quoted with their
    package counts and any failure named.
  - Measured 2026-11-14: go build ./... -> BUILD_OK. go test -count=1 ./internal/bot/ ./internal/pi/ ./internal/manager/ -> ok bot 7.624s, ok pi 22.652s, ok manager 10.603s: three packages, no failures, nothing named. gofmt -l over internal/bot internal/pi internal/manager: no files.

## 6. The emergency ask reaches the door when a restart is held (Go)

- [x] 6.1 Escalation, red first: the emergency ask naming a conversation whose restart is held behind its own run
  cuts the run, closes its record as cut, and asks the door — where today it answers "one restart is already
  underway".
  - Verify: a new case in `internal/manager/drain_reboot_test.go` asserts the outcome is issued, the door is
    called exactly once for the held request and the emergency ask together, and a later ending of that record
    asks nothing further; and the four existing reboot cases still pass. Quote `go test ./internal/manager/ -run
    Reboot` with the case names.
  - Measured 2026-11-14: go test ./internal/manager/ -run 'EmergencyAsk' -v: TestAnEmergencyAskEscalatesTheHeldRestartOfItsOwnChat was red before the fix (drain_reboot_test.go:290: "the emergency ask was collapsed into the request it came to replace — the answer of 2026-11-14, measured at 84 s of standing still", outcome=already underway) and passes after drain.go's escalation: RestartIssued, door calls = 1 for the pair, one give-up, one cut, HeldRestart() false, RunSettled -> RestartNothingPending.

- [x] 6.2 A held restart belonging to another chat is left alone by this emergency.
  - Verify: a second new case asserts an emergency ask naming chat B neither cuts nor issues chat A's held
    request, and the door is asked once for B; `TestARebootLeavesAnotherChatsAnswerToTheOrdinaryDrain` still
    passes; same runner, both case names quoted.
  - Measured 2026-11-14: TestAnEmergencyAskSupersedesARequestHeldBehindAnotherChat in the same file was red before the fix (drain_reboot_test.go:330: "the emergency ask: outcome=already underway err=<nil>, want RestartIssued and not a refusal that another chat asked first") and passes after: the give-up covers the named conversation only (the other chat's run keeps its grace, still green in TestARebootLeavesAnotherChatsAnswerToTheOrdinaryDrain), the held request is superseded, and RunSettled for the other chat leaves door calls at 1.

- [x] 6.3 The chat is told which of the two paths acted, in the escalation's own words.
  - Verify: the wording table entry the escalation answers with is named, and a case in
    `internal/bot/emergency_stop_test.go` asserts the escalated emergency ask is answered with the line naming
    the run cut and the process replaced — never with the "already planned" refusal; `go test ./internal/bot/
    -run TestAReboot` quoted with its counts.
  - Measured 2026-11-14: go test ./internal/bot/ -run 'TestTheEmergencyAskAfterAHeldRestart' -v: --- PASS. The chat reads «Перезапускаю сразу…» and never «уже идёт»; restartBot harness, /restart held then /reboot: restarter.requests = 1, HeldRestart() false. RequestReboot no longer returns RestartAlreadyPending, so tui.RebootAlreadyUnderway is now reachable only by the drain's own refusals (RestartDuringShutdown, RestartRefused).

- [x] 6.4 Nothing in the interruption paths regressed.
  - Verify: `go test ./internal/manager/ ./internal/bot/` quoted with counts, and any failing case named rather
    than described away.
  - Measured 2026-11-14: go build ./... -> BUILD_OK; go test ./internal/manager ./internal/bot ./internal/pi -> ok manager (10.616s), ok bot (7.557s), ok pi (22.499s), no failures. openspec validate the-agent-restarts-its-own-host: valid (the run-interruption delta now also MODIFIES "Emergency controls cut without spending the window", copied whole with its three scenarios). A journal-side check that no restart stays held after an emergency ask needs the reader's restart of the Go bridge, which is his word and his command; see section 4's held-restart note for the live measurement pattern.

## 7. The silence the act of 20:42 left in the chat

- [x] 7.1 Write the gap down before touching Go: the journal of chat 123456789 from the last line before the
  silence to the first line after it.
  - Verify: the dated note quotes both bounding lines with their timestamps, counts the distance in minutes and
    seconds, and names the two candidate doors for the line (the pass that ends a draft, and the wake-up notice
    the restart ledger already owes a resumed conversation); state the note's path and its `wc -l`.
  - Measured 2026-11-14: openspec/changes/the-agent-restarts-its-own-host/research-self-wake-silence-2026-11-14.md, 50 lines, journal lines taken by the command printed at the end of the note. The bounding pair: `20:42:05 pibot: emit run_end chat=123456789 draft="1" text=\"\" stop=\"\" kind=\"\" trace=\"\"` (the empty ending the pi layer published for the dead host, one line after `onProcessExit … status=\"idle\" draft=\"1\"` and after the row 5.2 line) and `20:44:50 pibot: telegram update id=988563023 kind=message chat=123456789 text=\"с моей точки зрения ты просто завис\"`. Distance: 2 min 45 s, and the note says what else was absent from the chat in that span. The two doors are named: the pass that ends a conversation's draft (row 5.3's rule, running every 30 s), and the wake-up notice the restart ledger already owes (`reboot announced to chat=123456789 at the wake-up of its session: owed=false`), with the marker at ~/.cache/pibot/self-restart/74f158241a1ea1ac.json named as the only artefact both sides can read.
- [x] 7.2 Red first at the bridge: the conversation whose host exited by a self-restart ask is told about it.
  - Verify: a new case in `internal/bot/` asserts one line reached that conversation and that the agent report
    this interface declines to relay (`agent_status`) is not that line; `go test ./internal/bot/ -run <the case
    name>` quoted with its name and result, red first with the assertion's own words.
  - Measured 2026-11-14: go test ./internal/bot/ -run 'TestTheChatIsToldItsHostEnded|TestTheAgentsOwnStatusLineIsStillNot' -count=1 -> ok bot (7.590s for the whole package). New file internal/bot/selfrestart_relay_test.go, two cases. TestTheChatIsToldItsHostEndedByItsOwnAskAndThatTheAgentWasWokenByIt: the conversation reads exactly two lines - «🔁 Хост этой сессии завершился по твоей заявке. Следующее сообщение прочитает уже свежий процесс.» and «🔁 Я проснулся сам — с принятой заявки прошло 2 мин 45 с. Мост разбудил меня ею же, и я продолжаю работу, не дожидаясь твоего сообщения.» - and fails if an interval slot reaches a reader unfilled. TestTheAgentsOwnStatusLineIsStillNotTheLineAboutTheReadersOwnRestart: the declined agent_status report still reaches nothing and still says its decline out loud, so the concept this interface refuses is named apart from the two it relays.
- [x] 7.3 The wake-up half: the fresh process says the reload is loaded, once, in that conversation.
  - Verify: a new case at the layer that owes a wake-up notice asserts the notice is owed for a self-restart exit
    and delivered once; the journal line and the delivered text quoted, with the marker age the fresh process
    named (5m12s against a 10m0s window) as the live companion measurement.
  - Measured 2026-11-14: go test ./internal/pi/ -run 'SelfWake|SelfRestarted' -count=1 -v: TestTheExitOfASelfRestartedHostSaysOneLineAndOwesItsWakeUp, TestAWokenSessionThatOwesItsOwnWakeUpIsWokenWithTheAsk, TestTheSelfWakeDriveWakesTheAgentOnceWithTheAskAndSaysOneLine all PASS; the drive asserts one prompt containing agentpi.SelfWakeNotice plus the ask text, one AgentReport of kind self_restart_wake_up carrying Elapsed 2 min (the age, as a measured duration), one journal line, and a second drive saying nothing - the notice is owed and spent once. The journal phrases the tests assert are 'self-restart exit chat=', 'self-restart wake-up driven to chat=', 'self-restart wake-up of chat=… spent at its session wake-up', 'self-restart wake-up for chat=… is kept owed'. Live companion measurement of the same window: the refused repeat call quoted in row 4.2's note - 'the last accepted ask for this project directory is 5m12s old, and the window this machine holds is 10m0s'.
- [x] 7.4 Nothing in the draft and notice paths regressed.
  - Verify: `go build ./...` and `go test ./internal/bot/ ./internal/pi/ ./internal/manager/` quoted with their
    package counts and any failure named, and the replay rule of row 5.3 still green by its own test name.
  - Measured 2026-11-14: go build ./... -> BUILD_OK. go test -count=1 ./internal/pi/ ./internal/bot/ ./internal/manager/ ./internal/ui/telegram/ ./internal/contract/ ./internal/agent/pi/ -> ok pi 22.995s, ok bot 7.590s, ok manager 10.591s, ok ui/telegram 0.024s, ok contract 0.007s, ok agent/pi 8.825s: six packages, no failures named. The replay rule of row 5.3 is still green by its own name: TestDraftReplayLeavesADraftOfAChatWithNoOpenRunAndGivesItItsEndingOnce and TestLiveRunDraftIsReplayedForAReaderWhoRejoinsTheRun both PASS inside the bot package run above.
## 8. The wake-up the reader asked for (2026-11-14, after the act of 20:42)

The reader's tap on this section: «сделай возможность перезапуска с wake up message, чтобы ты мог сам себя разбудить
после перезагрузки». The three questions he answered: a prompt-run, not a notice only; one visible line naming
the reason; and only for a host that ended by its own accepted ask - his own /reboot keeps the resume path it has.

- [x] 8.1 Red first at the bridge: what is owed wakes the session with the ask as its prompt.
  - Verify: a new case at the session-start door asserts the wake-up prompt was handed to the session once and the
    one line said, and that a second session start owes nothing; quote the runner line and both case names, red
    first with the assertion's own words.
  - Measured 2026-11-14: Red was measured first, by switching the wiring off inside internal/pi/selfwake.go (selfRestartAsk and takeSelfWake returning nothing), go test ./internal/pi/ -run 'SelfWake|SelfRestarted|OwesItsOwnWakeUp' -v -> TestTheSelfWakeDriveWakesTheAgentOnceWithTheAskAndSaysOneLine: 'the drive the exit starts said nothing to the agent, want one sentence'; TestAWokenSessionThatOwesItsOwnWakeUpIsWokenWithTheAsk: 'the agent was woken with "[reader] You were rebooted: a new process of the bridge is reading this session…", want the self-wake prompt that names who ended the host and why'. Wiring restored (grep -c redFeatureOff internal/pi/selfwake.go -> 0) and the same cases PASS: the drive hands one prompt built from agentpi.SelfWakeNoticeWithAsk plus the reader's ask, spends the debt once, and the session-start door (announceReboot) spends it instead when the session came up another way - a second ask of the same door answers that nothing is owed. Note: the case lives at the centre's session-start door, not in internal/bot, because that is the door that hands the prompt (warm_commands.go:114 -> announceReboot); the chat-facing half is the bot case of row 7.2.
- [x] 8.2 The owed mark is written at the exit of a self-restart and consumed at the wake-up.
  - Verify: a new case at the centre that sees the exit asserts a wake-up is owed for an exit whose marker falls
    inside the window, that the ask text travels with it, and that the wake-up spends it once; quote case names,
    the runner line and the negative cases (an ordinary process death owes nothing, and an ask whose window closed
    owes nothing). The mark lives in the centre that served the conversation, not in the run ledger document: the
    self-restart act does not replace that process, measured as `MainPID=3683609` before 20:41:18 and after
    20:45:22 across the exit at 20:42:05, so a document written for a process that is about to die would be
    buying durability nothing here needs - and the bound that buys is written as row 8.5 instead of being hidden.
  - Measured 2026-11-14: The mark is written at the exit and spent once, measured by go test ./internal/pi/ -run 'TestTheExitOfASelfRestartedHost|OrdinaryProcessDeath|WindowClosed' -count=1: TestTheExitOfASelfRestartedHostSaysOneLineAndOwesItsWakeUp (marker inside its window at 90 s with a 10m0s window: the line reaches the bus, the journal says 'self-restart exit chat=21:' once, the debt is left owed after a drive that could not raise a session, and the ask travels as the reader's words), TestAnOrdinaryProcessDeathOwesNoWakeUpAndSaysNothing (no marker: nothing owed, no self-restart line, no report), TestAnAskWhoseWindowClosedIsNotAMissingWakeUp (marker 40 min old against a 10 min window: nothing owed). Their red was measured the same way as row 8.1's: with the wiring off the exit case fails at 'the chat was never told its host ended'. The Verify line of this row was amended in tasks.md before closing, because the mark lives in the centre that served the conversation and not in the run-ledger document - measured reason: MainPID=3683609 unchanged across the exit at 20:42:05 (20:41:18 before, 20:45:22 after), only pi pid 3683633 was replaced; the bound that choice leaves is written as row 8.5 and in design.md.
- [x] 8.3 The ask reaches the marker intact: the extension writes the note, the bridge reads the same file.
  - Verify: the workbench wiring test asserting the marker holds the note bytes it was given, quoted with its node
    runner line and count; and the bridge's read of that path named by file and line.
  - Measured 2026-11-14: The ask reaches the marker intact, on the extension's side: node --test tools/agent-extensions/ -> tests 149, pass 149, including 'the restart tool is there by name, and its ask arms an act that ends nothing yet (2.1, 2.2)' and 'the window is kept outside the process: a second ask inside it is refused, past it accepted (2.3)', whose own instrumentation prints marker={"at":1000,"windowMs":600000,"note":"перезапусти свой процесс после того, как допишешь"} and 'RESTART WINDOW marker bytes=39 then=39 sha_same=true'. The bridge reads the same name, proved rather than assumed: TestTheMarkerFileTheBridgeReadsIsTheOneTheAskingProcessWrites asserts the path derived from /media/brom/storage/Projects/personal/pibot is pibot/self-restart/74f158241a1ea1ac.json - the file the 19:26:32 ask left in ~/.cache/pibot/self-restart/ - and that no directory resolves to no name (selfRestartMarkerFile('') -> ""). The bridge's reader of that path is internal/pi/selfwake.go, selfRestartAsk, called from noteSelfRestartExit.
- [x] 8.4 The wake-up line is the interface's own wording.
  - Verify: a Code in the telegram wording table with its text and its test named; `go test ./internal/ui/telegram/ -run <the case name>` quoted, and the text quoted as the reader reads it.
  - Measured 2026-11-14: go test ./internal/ui/telegram/ -run 'TestTheTwoSelfRestartLinesAreWordedHereAndNotInTheCentre|TestTheWakeUpLineNamesTheAgeOfTheWindowItWasGiven' -count=1 -v -> both PASS, and the whole package ok (0.024s). The Codes are report-self-restart-ended, report-self-restart-wakeup and report-self-restart-wakeup-ago in internal/ui/telegram/wording.go, read as: «🔁 Хост этой сессии завершился по твоей заявке. Следующее сообщение прочитает уже свежий процесс.» / «🔁 Я проснулся сам: мост разбудил меня твоей заявкой, и я продолжаю работу, не дожидаясь твоего сообщения.» / «🔁 Я проснулся сам — с принятой заявки прошло {interval}. …» - the aged form is chosen only when the centre measured an interval, and the test asserts the aged and the untimed sentences differ, that no slot reaches a reader, and that the age rendered for 5m12s stands inside the sentence. The centre spells no sentence: SelfWakeNotice joins the agent-facing allowlist of TestUserFacingSentencesAreNotWrittenInTheCentre, and the two new contract kinds joined task 2.1's vocabulary list (internal/contract/vocabulary_test.go).

- [x] 8.5 The debt outlives a bridge restart, or the fallback says it did not.
  - Verify: either the marker is written back as spent and read again at the wake-up of a session (so a bridge
    restarted between the exit and the wake-up still wakes its agent with the ask), or the reboot sentence that
    arrives instead names why no ask travelled - and the case that shows the chosen one, quoted with its runner
    line. The bound today is stated in design.md D9: an in-memory debt dies with the bridge process.
  - Measured 2026-11-14: The durable half was chosen over the naming fallback, and it is not the marker being rewritten: the bridge writes its own record beside it - selfRestartWakeFile gives <hash>.wake.json next to <hash>.json - at the exit (noteSelfWake), reads it at the next wake-up (oweFromTheWakeFile, called from driveSelfWake and selfWakePromptFor), and marks it spent in the same act that hands the prompt over (takeSelfWake). Measured by go test ./internal/pi/ -run 'TestTheWakeUpDebtSurvives|TestASpentWakeUpIsNotOwedAgain' -count=1 -v -> both PASS (0.30s each): TestTheWakeUpDebtSurvivesABridgeThatDiedBeforeDrivingIt has a second centre over the same state and cache (aCentreOverTheSameRecords) wake the session, and it hands the agent a prompt containing agentpi.SelfWakeNotice and the reader's ask, with the journal line 'is owed from the record of a bridge that did not live to drive it'; TestASpentWakeUpIsNotOwedAgainToAFreshProcessInTheSameWindow asserts the record carries spent and that a fresh process inside the same window sends the ordinary wake-up sentence and not the ask. Red was measured before the fix was kept: with oweFromTheWakeFile switched off the first case fails at selfwake_test.go:306 - 'the bridge that inherited the debt woke the agent with "[reader] You were rebooted: a new process of the bridge is reading this session…", want the self-wake prompt carrying the ask the record holds' - and the switch is gone from the file (grep -c redDurableOff internal/pi/selfwake.go -> 0). design.md's paragraph on where the debt lives was rewritten to what was built. Whole tree: go build ./... BUILD_OK and go test -count=1 ./internal/... -> 12 packages ok, no failures.
