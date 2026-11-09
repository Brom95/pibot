# Tasks

## 1. The core decides, in words, from the text alone

- [x] 1.1 `silentEnding(text, toolNames)` answers not silent for an ordinary answer and names the reason
      (empty, harness line, written-out call) otherwise; the wording for the second silence names the tools the
      run last used. Verify: `node --test tools/agent-extensions/run-guard-core.test.js` green; the harness-line
      case quotes the same prefix the bridge matches at internal/agent/pi/protocol.go:432, and the reader-facing
      wording asserts it carries no resend request.
  Measured 2026-11-09: node --test tools/agent-extensions/run-guard-core.test.js -> whole directory green: tests 156, pass 156, fail 0. The reasons are named apart by `the three silences are named apart`: reasonOf of blank text is `empty`, of the pi sentence is `harness-line`, of the `<invoke name="bash">...<parameter name="command">...` sample is `written-out-call`, and an ordinary answer is `not-silent` (`an ordinary answer is not an ending, and nothing is ever injected for it`). The prefix is quoted whole in `the guard's prefix is the sentence pi writes, quoted whole`, which also asserts that `🏁 a draft line the agent wrote itself` is NOT an ending - the bridge matches the emoji prefix at internal/agent/pi/protocol.go:432, the guard matches the whole sentence and is stricter on purpose. The reader-facing line is held by `what the reader is told at the end never asks him to resend`: it names the last three tools (`edit, bash`), and asserts no `again` and no `send` anywhere in it.
- [x] 1.2 One retry per settle chain, held as an argument (attempts so far) and never as a package variable: the
      first silence asks for an injection, the second does not. Verify: named tests counting 1 and 0 injections.
  Measured 2026-11-09: The count is an argument, never a module variable: `settle(attempts, lastText, toolNames)`. Core test `the guard speaks once to fix the shape, then once to ask for prose, then stops` asserts settle(0,...) injects NUDGE_CORRECTIVE (`never as text`), settle(1,...) injects NUDGE_ANSWER_ONLY (`plain text right now`), settle(2,...) injects nothing, with `core.MAX_ATTEMPTS === 2` - the third silence is asserted directly, no wait involved. The same bound is asserted through the event path by counts in the wiring test: injections land as 1, then 2, then stay at 2.

## 2. The glue injects once and never mounts a terminal

- [x] 2.1 An `agent_settled` handler injects exactly one `sendUserMessage` for a silent ending and zero for an
      ordinary answer. Verify: `run-guard.wiring.test.mjs` with a fake pi/ctx recording the calls; counts asserted;
      nothing reaches a dialog or a terminal.
  Measured 2026-11-09: run-guard.wiring.test.mjs, 6 tests, 0 fail, over a fake pi whose `on()` records handlers and whose `fire()` calls them by hand. `an ordinary answer leaves the reader's message exactly as it was`: agent_start, an assistant message_end with answer words, agent_settled -> `sent` is [] and nothing logged. `a written-out tool call is caught, and the correction goes back into the session once`: sent grows 1 (corrective) then 2 (prose) then stops at 2, and the log carries `stopped twice without writing an answer`. The fake host never carries a `ui`, so a dialog or a terminal could not be reached even by accident; `the guard registers no tools, so it cannot shadow anything the reader taps` asserts registerTool is never called. `an aborted run is left alone` fires agent_settled with aborted=true and asserts nothing was sent - the reader stopped that run himself.
- [x] 2.2 A written-out tool call is caught even when the harness line is absent. Verify: a named wiring test whose
      final text is the "<invoke" form, asserting one injection with the reason recorded.
  Measured 2026-11-09: Wiring test `a written-out tool call is caught, and the correction goes back into the session once`: the assistant text is `Сейчас посмотрю журнал.` followed by the `<invoke name="bash">` block, with no harness sentence anywhere in it, and the assertion is on the first injection (`never as text`) - so the catch does not depend on pi writing its own line. The reason is recorded independently in the core test (`written-out-call`), and the guard's reason reaches the log on the third silence with `(reason: ...)`.

## 3. Installed, loaded, verified

- [x] 3.1 `install.sh` installs `run-guard.ts -> run-guard/index.ts` and its core, and stays idempotent. Verify:
      `node --test tools/agent-extensions/installer.test.mjs` green, the counts quoted from the run.
  Measured 2026-11-09: node --test tools/agent-extensions/installer.test.mjs -> tests 9, pass 9, fail 0: the SOURCES and LAYOUT lists now carry run-guard.ts / run-guard-core.js and run-guard/index.ts / run-guard/run-guard-core.js, and the idempotency test over a scratch --dest asserts `0 installed, 8 unchanged`. The real run: `bash tools/agent-extensions/install.sh --extension=run-guard` -> `agent extensions: 2 installed, 0 unchanged -> /home/brom/.pi/agent/extensions`.
- [x] 3.2 The installed entry point loads through pi's own loader. Verify: the loader test in installer.test.mjs
      imports `<dest>/run-guard/index.ts` with jiti and asserts the handler it subscribes.
  Measured 2026-11-09: installer.test.mjs, `what the installer writes is what pi loads`: pi's own loader (createJiti with interopDefault, the installed release under node_modules/@earendil-works/pi-coding-agent) imports the installed `<dest>/run-guard/index.ts`; the EXPECTED map now reads `"run-guard": []` - a factory function that registers no tool, because it subscribes to events instead. Making that test run exposed the host check: the fake had to carry `on()`, so activate now names a host without an event bus instead of crashing (`a host without an event bus is named, not guessed at`).
- [x] 3.3 Gate and service: `node --test tools/agent-extensions/` counts quoted; the restart, `is-active` and the
      journal line of the new start quoted.
  Measured 2026-11-09: Suites, re-run after the restart: `node --test tools/agent-extensions/` -> `tests 156`, `pass 156`, `fail 0`. No Go file was touched by this change so far, so nothing was rebuilt; only extension files were installed. Restart, issued from the run it cut (`systemctl --user restart --no-block pibot.service`, and the calling bash answered `Script aborted: This operation was aborted` - exactly what AGENTS.md predicts for a restart asked for by a process inside the daemon): active MainPID=2333239 ActiveEnterTimestamp=Mon 2026-11-09 16:08:37 MSK 2026-11-09T16:08:21+03:00 linux systemd[1387]: Stopping pibot.service - pi Telegram bot bridge... 2026-11-09T16:08:37+03:00 linux pibot[2333239]: 2026/11/09 16:08:37 pibot: telegram call ok: method=deleteWebhook status=200 answer=68 bytes 2026-11-09T16:08:38+03:00 linux pibot[2333239]: 2026/11/09 16:08:38 pibot: restartable, rebuild happens in /media/brom/storage/Projects/pers --- расширения этого процесса --- openspec repo-index run-guard user-ask The process writing this line is a child of that new MainPID, so the extension files it loaded are `~/.pi/agent/extensions/user-ask/index.ts` (the lowercase schema) and `~/.pi/agent/extensions/run-guard/index.ts` (the guard) - both byte-identical to the repository copies, both proven loadable by the jiti loader test in installer.test.mjs.

## 4. The harness line itself never reaches the chat

- [ ] 4.1 The bridge stops delivering pi's "🏁 The run ended without writing an answer" sentence as if it
      were the agent's answer: that ending is reported as what it is (a run that stopped acting), and the
      answer that the guard's injection draws out is what the reader reads. Verify: a Go test in
      `internal/agent/pi` or `internal/bot` over the recorded event pair - harness line, then a real answer -
      asserts the harness line is not sent as the chat's answer; the existing ending-kind and closing-cause
      tests stay green.
