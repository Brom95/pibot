# Tasks

This file is the completion criterion of the run that works it. A row closes with `openspec_row_close` and the
measurement its Verify line asked for. Every code row is red first. The standard a row and a Verify line must
meet is the one the `openspec-pipeline` and `openspec-artifact-writing` skills carry; the standard a *tool* must
meet is the one `review-agent-tools` carries.

Section 4 is worked by two processes: the rows the asking run can measure, and rows 4.2-4.4, which can only be
evidenced from the process that the accepted ask ends. A row in section 4 closed by a run that did not go
through a real accepted ask is closed wrongly.

## 1. What the machine says today, written down where the next reader will look

- [ ] 1.1 Quote the live prohibition and where it is enforced, so the change is argued against text and not
  against memory: the sentence in the live spec, its scenario, and the Go comment that states the same reading.
  - Verify: a dated note in this change carries all three with file and line for each, quoted word for word, and
    says which of them this change narrows; state the note's path and its `wc -l`.

- [ ] 1.2 Record the reload the reader is paying for today, as numbers: the age of the process answering a
  session against the age of the installed extension text, and how many service restarts the day took.
  - Verify: the same note names the six `Stopped → Started` timestamps it counted, the `pi` and `pibot` process
    start times, the installed file mtimes, and the character count the wiring test prints for the descriptions;
    each number is stated with the command that measured it.

## 2. The tool, red first

- [ ] 2.1 The wiring test asks for the tool by name before the tool exists.
  - Verify: `node --test tools/agent-extensions/workbench.wiring.test.mjs` fails with the message naming the
    missing tool, then passes after the code lands; quote both lines with their counts of passing tests.

- [ ] 2.2 An accepted ask arms the act, and the host is asked to close once, at settle — never at the ask.
  - Verify: with a fake context that counts shutdown requests, the count is 0 immediately after the accepted ask
    and exactly 1 after the settle handler has run; the marker file names the accepted ask's time; the numbers
    0 and 1 are quoted from the test run.

- [ ] 2.3 The window holds across processes: inside it a second ask refuses, naming the age and the clearing
  moment; past it a fresh process is accepted.
  - Verify: one test asks twice in the same project directory, the second call refused, its text quoting the age
    in whole seconds and the moment the window clears, and the marker unmodified by the refusal (the byte count
    before and after is quoted); then `now` moved past the window, where the ask is accepted.

- [ ] 2.4 Where the harness offers no shutdown request, the ask refuses and writes no marker.
  - Verify: the ask against a context with no shutdown reports the refusal with its reason, and the test asserts
    on the filesystem that no marker file exists at the path the tool would have written; quote the assertion and
    the refusal line.

- [ ] 2.5 The act ends no process by any other route: no build, no unit, no signal, no other session.
  - Verify: `grep` over the new code for `spawn|exec|Kill|systemctl|go build|systemd-run` reports 0 matches
    outside comments, and the wiring test shows a CLI-running spy (the fake `runCli`) never called while an ask
    ran; quote the grep count and the test assertion.

## 3. The description pays for its own text

- [ ] 3.1 The registration test says seven tools, and the cost of the seventh description is printed and paid
  for, not assumed.
  - Verify: the `DESCRIPTION LENGTHS` line printed by the test, quoted with the seventh tool's length and the new
    total, and the budget line raised to that measured total with the number it now holds.

- [ ] 3.2 The description says what the tool never touches, what it cannot check, and where the other restart
  lives.
  - Verify: the generic test over every registered tool passes with the new member, and a named assertion in the
    wiring test requires the description to carry the window, the refusal of the service restart, the words that
    the reader's word cannot be verified by the tool, and the rule about asking a question in the same turn;
    quote the assertion's name and its passing line.

## 4. Installed, and then measured in the act

- [ ] 4.1 Install the extension into the machine and read the copy back.
  - Verify: the installer's self-check line, quoted with its match, differ and missing counts, and the number of
    files it says it changed.

- [ ] 4.2 The live act: an accepted ask ends this session's host, the reader keeps the answer, and the fresh
  process reads the new code.
  - Verify: the journal lines quoted — the `self-restart:` line for the accepted ask with the window it wrote,
    `onProcessExit` for that host with `draft=""` and no "Agent process exited unexpectedly" sent to the chat,
    and no `Stopped pibot.service` line at that moment; and the fresh process proving the code is loaded by
    asking the same tool and coming back refused inside the window, with the age it names.

- [ ] 4.3 The reach claim, live: one host ended, nothing else moved.
  - Verify: the `pibot` pid read before and after the act is the same number, and the `pi` pid differs; both
    quoted with the command that read them.

- [ ] 4.4 The reader was told in his own language, before the host ended, which restart this was and what it
  does not do.
  - Verify: the answer text that reached the chat, quoted from the session record, with the timestamp of the
    journal line that delivered it, and the sentence naming the reader's `/restart` as the way a Go change is
    reloaded.
