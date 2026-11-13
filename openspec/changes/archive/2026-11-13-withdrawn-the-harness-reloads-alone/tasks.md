# Tasks

Written 2026-11-11. The measurements quoted in `design.md` are from this machine on that date, pi 1.5.2. No row
asks a test to start a real pi: `internal/pi` already replaces the spawn with a recorder (`startClientFreshFn`
and the wiring seams the harness-event and process-group families use), so the ordering is proved against a
recorded spawn, and only row 4.1 asks for a live chat.

Taken after `the-tool-surface-pays-for-itself`, on the reader's word: the surface change is worked through, the
daemon is restarted by hand once, and the statistics of what the agent asks are read from the sessions that
start after that restart (row 6.2 of that change carries that measurement, with its two windows). This change
begins where that comparison exists, because its own value is a cheaper way to make the next such comparison.

## 1. The verb over one harness

- [ ] 1.1 Give the manager the reload of one chat: read the session path off the live client, stop it, start a
      client whose arguments carry that path, re-bind and `captureSession`. Verify: `go test ./internal/pi/
      -run TestReload` with the spawn recorder asserts the stop is recorded before any spawn, that the recorded
      argv holds `--mode rpc --session <the captured path>`, that the chat's bound session afterwards is that
      same path, and that a chat with no bound session issues neither stop nor spawn and reports why.
- [ ] 1.2 Leave the chat reachable when the new process does not come up. Verify: the same suite, with the
      recorder failing the fresh spawn, asserts the bound session path survives in the state store, no session
      is left marked running, and the returned error names the session file the conversation lives in.
- [ ] 1.3 Hold a reload asked of a chat whose run has not settled, and say that it is waiting. Verify: the same
      suite over a session marked running asserts nothing stops before the settle event, the retire happens on
      the settle path, the reader is answered with the waiting line at press time, and the existing reboot and
      emergency-stop suites stay green unchanged, since this door gained no power to end a run.

## 2. The reader's door and what it answers

- [ ] 2.1 Put the reader's door where his other doors are: `nav:action:reload` beside `stop`, `reboot` and
      `new`, with the wording of the press and of its result. Verify: `go test ./internal/ui/telegram/
      -run TestAction` enumerates the callbacks and finds the new one routed to the manager's reload, and the
      command-list test that states what an agent may call is unchanged by this row.
- [ ] 2.3 Give a run the asking door: a tool of this repository's extension emits a message of a named type,
      and the bridge carries that ask to the settle point of the asking chat. Verify: `go test ./internal/pi/
      -run TestReloadAsk` asserts a named-type message on a recorded stream queues a reload for that chat and
      nothing before the settle event, that a message of any other type queues nothing, that the tool's own
      answer states the schedule rather than claiming a reload happened, and `node --test
      tools/agent-extensions/` stays green with the new tool's declaration measured by
      `tools/measure/agent-tool-cost.mjs` and quoted in the row's evidence.
- [ ] 2.2 Answer the press with what the new harness came up with: the session file and message count from
      `get_state`, the installed harness release, the number of tools from the `toolsAdded` record the new
      session writes, the number of listed skills; a half that is not readable yet is stated as unread. Verify:
      the reload suite asserts each of those five fields appears in the answer for a recorded harness, and that
      a harness whose record carries no tools is answered with the unread half named rather than with a zero.

## 3. The idle harnesses in one word

- [ ] 3.1 Sweep the held pool with the same verb, naming what it left. Verify: `go test ./internal/pi/
      -run TestReloadIdle` with two detached sessions and one chat holding a run in flight asserts two
      harnesses retired and restarted on their own session paths, the third untouched, its chat named in the
      answer, and the count in the answer equal to the number of recorded spawns.

## 4. The live answer, measured

- [ ] 4.1 Reload one live chat and read what it says against the machine's own report. Verify: `node
      tools/measure/prompt-surface.mjs --json=/tmp/surface-live.json` counted for the reloaded session equals
      the tool count in the reload's answer; the journal lines of the reload (press, retire, spawn, answer) and
      the two numbers are recorded in `research-reload-2026-11-11.md` in this change directory, with the chat
      and the session file named.
- [ ] 4.2 Record the reload in the journal as a decision the reader made, with the counts it carried. Verify:
      `go test ./internal/pi/ -run TestJournal` finds one line per reload carrying chat, session file and the
      counts, and `python3 tools/measure/knowledge-hygiene.py` still reports no rule file holding an
      observation, since the numbers live in the journal and not in a rule file.
