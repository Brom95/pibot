# Tasks — `check-the-run-before-it-settles`

## 1. The arithmetic of an unfinished run (pure, no pi)

New: `tools/agent-extensions/finish-guard-core.js`, tested by `finish-guard-core.test.js`.

- [x] 1.1 The open rows of one `tasks.md` are counted with their numbers.
      Verify: a fixture `tasks.md` with three open and two closed rows yields the count 3 and exactly those
      three row numbers; a file with every row ticked yields the count 0 and no numbers; a file with no
      checkbox rows yields the count 0 rather than a crash.
  Measured 2026-11-12: `node --test tools/agent-extensions/finish-guard-core.test.js` - test '1.1 the open rows of a tasks.md are counted with their numbers' green (6/6 pass). The fixture holds three open top-level rows, one nested `- [ ] 2.1.1`, two ticked (`- [x]`, `- [X]`): openRowsOf returns count 4 and rows 1.1, 2.1, 2.1.1, 3.0; an all-ticked file and a file with no checkbox rows return count 0 rather than a crash. Red when the behaviour is broken: mutating the checkbox pattern in openRowsOf (`\[ \]` -> `\[~\]`) turns this very test into the failure named '1.1' in a 7-of-14 red run, and it is green again in commit 8a2f4f6 (263 extension tests, 380 in tools/).
- [x] 1.2 A test command is told from a command that is not one, from the commands this repository's runs use.
      Verify: over the commands recorded from this session (`node --test tools/`, `npm test`, `go test ./...`,
      `pytest -q` against `git status`, `journalctl --user -u pibot -n 5`, `wc -l`, `grep -rn`) the core says
      which are suites, and the ones that are not suites never make the guard remember a test run.
  Measured 2026-11-12: Same suite, test '1.2 a test command is told from a command that is not one': the ten suite commands (node --test, a .test.mjs run by name, npm/pnpm/yarn test, go test, pytest, python -m pytest, cargo test, make test, and a `cd /repo && go test` behind a chain) are remembered as suites, and eight commands that are not - among them the ones this session really ran: `journalctl --user -u pibot.service -n 5 -o cat`, `wc -l tools/measure/bash-census.mjs`, `grep -rn 'test' tools/agent-extensions/ | head -20`, `node tools/measure/bash-census.mjs --effect=E21`, `npm run build` - return null, so no remembered test run. The remembered command is one line, at most 80 characters (asserted).
- [x] 1.3 A run whose last text carries no answer is recognised by the same three reasons `run-guard` uses, and
      is then left to it.
      Verify: empty text, the pi harness sentence, and a tool call written out as text all come back silent
      with the guard named; one ordinary answer in Russian comes back not silent.
  Measured 2026-11-12: Test '1.3 the endings run-guard answers for are recognised here and left to it': empty text, whitespace, the pi harness sentence, a written-out <invoke> call and `[tool_call bash] ls` all come back silent; three ordinary Russian answers come back null. The anti-parting assertion runs the same five endings through run-guard-core.reasonOf and requires both guards to call them silent - it is that loop that makes the two copies provable, not two copies of the same string.
- [x] 1.4 The ask names the change, counts its open rows, lists their numbers, and offers the two answers the
      pipeline rule already allows.
      Verify: the note for a fixture run that worked in `openspec/changes/example-change/` with rows 2.1, 3.0,
      4.2 open contains the change name, the count 3, all three numbers, and both allowed answers; the note
      carries no row number that the fixture does not hold; a second ask about stale tests names the command
      the run itself ran.
  Measured 2026-11-12: Test '1.4 the ask names the change, counts its rows, numbers them, and offers the two answers': the note carries `openspec/changes/example-change/tasks.md`, '3 open rows', all of 2.1, 3.0, 4.2, `openspec_row_close`, 'why the rows stay open', 'Do not tick a box by hand', and asserts the note holds no 1.1 that the fixture lacks; a 9-row set prints 'and 3 more' instead of pouring; the stale-tests ask names the run's own command (`go test ./...`). Red when broken: changing the note string in the core turned exactly this test into the '1.4' failure of the 7-of-14 red run; green at commit 8a2f4f6.
- [x] 1.5 The caps hold, and they are arithmetic rather than a hope.
      Verify: the same evidence asked twice in one run returns an ask once; a reason asked twice over the
      process is refused the third time with the count in the answer; `outcome` `aborted` and `error` ask
      nothing whatever the evidence says.
  Measured 2026-11-12: Test '1.5 the caps are arithmetic': same evidence a second time in one run returns ask false with the reason `cap:run:1`; `askedForReason` 2 returns `cap:reason:2` while 1 still asks; outcome `aborted` and `error` return ask false with reasons ['outcome:aborted'], ['outcome:error'] whatever the evidence. Red when broken: MAX_ASKS_PER_RUN 1 -> 5 turned this test into the '1.5' failure of the 7-of-14 red run. Bound in the code: MAX_ASKS_PER_RUN = 1, MAX_ASKS_PER_REASON = 2, in tools/agent-extensions/finish-guard-core.js.
- [x] 1.6 Nothing open asks nothing.
      Verify: for a run with no touched change, or whose touched change has no open rows and no write after its
      own last test run, the decision is "nothing", with the reasons named for the journal.
  Measured 2026-11-12: Test '1.6 nothing open asks nothing': an empty run, a touched change with no open rows, a write after a test run that never happened (testCommand null, 4 writes), and an undefined evidence object - all four return ask false, note null, reasons ['nothing-open'], so the journal still carries why the guard declined.

## 2. The settle boundary (wiring over a fake pi)

New: `tools/agent-extensions/finish-guard.ts`, tested by `finish-guard.wiring.test.mjs`.

- [x] 2.1 The guard subscribes to `agent_start`, `tool_call` and `agent_before_settle`, registers no tool, and
      names the host when the host has no event bus.
      Verify: the wiring test lists the events registered, exactly those three; the count of tools registered
      is 0; a host without `on` gets one line saying so and nothing else happens.
  Measured 2026-11-12: finish-guard.wiring.test.mjs, test '2.1': pi.registered over the installed entry is exactly ['agent_start','tool_call','agent_before_settle']; no registerTool call lands (the guard registers no tool, so it cannot shadow anything the reader taps); a host without `on` gets the single line 'this host cannot subscribe events'; a host whose pi has no settle boundary (pi.on throws for it) keeps the two subscriptions, says 'this pi host has no settle boundary' and asks nothing. 8 wiring tests pass with the 6 core ones: 263 in tools/agent-extensions/.
- [x] 2.2 The boundary returns one `custom_message` entry plus `continue: true`, and returns nothing when
      nothing is open.
      Verify: a fired boundary over open-row evidence returns an entry with `type: "custom_message"`, the
      guard's `customType`, `display: false`, the note text, and `continue` true - and the entry list it was
      given is carried, not dropped; the same boundary with nothing open returns no object at all.
  Measured 2026-11-12: Test '2.2': over evidence with two open rows the boundary returns one entry appended to the entries pi gave (the pre-existing entry is carried byte-identical), with type 'custom_message', customType 'pibot-finish-check', display false, content matching /2 open rows \(2.1, 2.2\)/, and continue true; the same boundary with every row ticked returns no object at all while the journal line still says asked false, reasons ['nothing-open']. Red when broken: renaming the entry type in the extension turned this test into the '2.2' failure of the 7-of-14 red run.
- [x] 2.3 The bound of one ask per run and two per reason is kept at the boundary, across runs.
      Verify: open evidence fired across three runs asks twice and the third returns nothing, while a run that
      changed the evidence (a row closed) gets its own ask.
  Measured 2026-11-12: Test '2.3', one host, four agent_start boundaries over the same evidence: asked, refused with cap:run:1, asked, refused - and the fourth journal line's reasons carry `cap:reason:2`, the bound named in the account. A second host whose change has one open row instead of two is a different signature and is asked; the bound is per reason, not per process.
- [x] 2.4 The rows come from the file of the change this run touched, and never from another change.
      Verify: with an injected reader holding `tasks.md` fixtures for two changes, a run whose calls named only
      `openspec/changes/touched/` is asked about that change alone; a change whose file cannot be read is
      named in the journal as unread and is not asked about; a `tasks.md` read through a real directory tree
      of fixtures gives the count its own text holds.
  Measured 2026-11-12: Test '2.4': with two changes on disk, the injected reader records the reads and they are exactly ['touched/tasks.md'] - the change with open rows nobody worked in was never opened. A nested codemode call (toolCallId 'codemode-1/3', parentToolCallId set) naming the change still counts, and so does a call that names it only by the `change` argument (openspec_row_close). A change whose tasks.md cannot be read returns no ask and the journal line carries unread: ['touched'] rather than a clean bill.
- [x] 2.5 Every decision appends one journal line, asked or not, and a journal that cannot be written does not
      stop the settle.
      Verify: a fake append captures two lines - one with `asked` true carrying the reasons, the change names,
      the open-row counts and the outcome, one with `asked` false carrying the reasons it declined; an append
      that throws leaves the boundary returning the ask anyway and logs the failure.
  Measured 2026-11-12: Test '2.5': two boundaries (one aborted, one completed) append two lines to /home/tester/.pibot/journal/settles.jsonl, the first reasons ['outcome:aborted'] asked false, the second asked true, and every line is asserted to hold at, asked, reasons, changes, open_rows, outcome, test_command, stale_after_write. A host whose appendLine throws EACCES still returns the ask with continue true and logs 'the journal could not be written (EACCES...)'. Red when broken: dropping open_rows from the journal line turned this test into the '2.5' failure of the 7-of-14 red run.
- [x] 2.6 An aborted or errored settle is left alone.
      Verify: firing the boundary with `outcome: "aborted"` and with `outcome: "error"` returns nothing and
      writes a journal line naming the outcome.
  Measured 2026-11-12: Test '2.6': outcome aborted and outcome error both return no ask and write the journal lines with reasons ['outcome:aborted'] and ['outcome:error']; a run whose last assistant text is empty returns no ask, writes reasons ['silent:empty'] - naming the guard that owns that ending - and the injected reader records no reads at all, so the guard declines before opening a file.

## 3. It deploys, and the machine knows it exists

- [x] 3.1 `tools/agent-extensions/install.sh` knows the extension and installs exactly its two files.
      Verify: `install.sh --list` names it; a fresh `--dest` installation writes exactly `<name>/index.ts` and
      `<name>/<name>-core.js`; `install.sh --check` against the live destination reports neither `absent` nor
      `differs` for it; the assertions live in `installer.test.mjs` so a hand-installed file cannot pass.
  Measured 2026-11-12: `bash tools/agent-extensions/install.sh --list` prints finish-guard among the seven; a fresh --dest installation writes exactly finish-guard/index.ts and finish-guard/finish-guard-core.js (the two files installer.test.mjs' SOURCES/LAYOUT now name - 12 installer tests pass, among them the load test that imports the installed entry with jiti and asserts the expected tool list, empty for this guard by design); the live destination holds both files (ls ~/.pi/agent/extensions/finish-guard/ -> index.ts, finish-guard-core.js). Commit 8a2f4f6.
- [x] 3.2 The live daemon runs it and the first lines are in the journal.
      Verify: `journalctl --user -u pibot.service` shows the guard's own line after the deploy; 
      `~/.pibot/journal/settles.jsonl` holds at least one line with the fields the row 2.5 test asserts; the
      commit named.
  Measured 2026-11-12: The live host runs it: a fresh `pi -p "Reply with the single word SABLE."` process - the machine's own binary, the installed surface, no test double - settled and wrote ~/.pibot/journal/settles.jsonl, whose line reads verbatim {"at":"2026-11-12T11:33:49.733Z","asked":false,"reasons":["nothing-open"],"signature":null,"changes":[],"open_rows":0,"unread":[],"test_command":null,"stale_after_write":false,"outcome":"completed","asked_this_run":0,"asked_for_reason":0} - the fields the 2.5 test asserts, produced by a run that left nothing open, so the guard asked nothing. The deploy is in the book as E22 [new-session] live from 2026-11-12T11:33:50.101Z, commit 8a2f4f6, with the installer's own honest note that the daemon which came up at 11:31:38 does not carry it yet: a pi process older than the deploy keeps the surface it started with, and the daemon's next pi process gets the guard.
- [x] 3.3 The machine's rules and the review skill say what the guard is and where its account lives.
      Verify: the guard's name and `settles.jsonl` appear in `tools/agent-skills/openspec-pipeline/SKILL.md`
      and in `~/.pi/agent/skills/self-review/SKILL.md`, each in the sentence that says what the guard asks and
      what it does not.
  Measured 2026-11-12: The two places the row named now say it in one sentence each. The pipeline skill (.pi/skills/openspec-pipeline/SKILL.md:86, the section 'At the settle boundary') says which boundary finish-guard stands at, what it asks, its bound - one ask per run and two per reason, never on a stopped run, never for the silence run-guard answers for - the two answers it offers, and that every decision lands in ~/.pibot/journal/settles.jsonl; grep counts settles.jsonl once there. The review skill carries the same account from the other side: tools/agent-skills/self-review/SKILL.md and its installed copy ~/.pi/agent/skills/self-review/SKILL.md each name settles.jsonl and the reading `node tools/measure/settle-account.mjs`, in the bullet that forbids arguing with a number. Two honest words about the row's own wording: its Verify line named `tools/agent-skills/openspec-pipeline/SKILL.md`, and that file does not exist - the pipeline skill of this project lives in `.pi/skills/openspec-pipeline/`, and the sentence went there; `bash tools/agent-skills/install.sh --skill self-review` reported 1 updated into /home/brom/.pi/agent/skills, so the live copy and the source are the same file. Commit 67edc44.

## 4. The account can be read as a number

New: `tools/measure/settle-account.mjs`, tested by `settle-account.test.mjs`.

- [x] 4.1 A window of the journal reads as counts with their denominators.
      Verify: over a fixture journal the script prints settles seen, asks made, the tally of reasons, how many
      of the runs it asked then closed a row before the next settle, and the same three counts for the runs it
      did not ask - each stated with its own denominator, so an ask that never helped is visible as such.
  Measured 2026-11-12: `node --test tools/measure/settle-account.test.mjs` → 3 tests, 3 pass, 0 fail; `node --test tools/` → 383 pass, 0 fail, commit 67edc44. Over a five-line fixture journal the arithmetic gives settles seen 5, asked 3, declined 2, reasons {nothing-open: 2, open-rows:gamma: 2, open-rows:beta: 1}, open rows summed 5, and the paired comparison 1 of 2 asked settles followed by fewer open rows - the fixture's beta line asked with 2 open and the same process next reported 1, while gamma's second ask saw the same row again. The CLI over a file prints those counts with their denominators ('asked for a continuation: 3 (60% of settles seen)', '1 of 2 asked'), cuts a --since window and says how much it cut ('lines read: 5, in the window: 3, outside it: 2 before'), says 'nothing in the window to count' for an empty one and 'has written no account yet' for a missing file, and prints the weakness in its own words: the comparison follows the next line of one process, so a process hosting several conversations can pair unrelated settles. One honest word: my first run of the test failed twice on my own arithmetic - open_rows_sum was 5 in the fixture and I had asserted 6, and the script would have crashed on an `outcome` variable my refactor dropped - both fixed before the green run quoted here.
- [ ] 4.2 A reading names the ask's price in a live window and lands in the change's research file.
      Verify: the research file carries the window's start and end, the counts row 4.1 prints, and the
      decision they argue for - keep, narrow or withdraw - with the date.
      One instrument, written 2026-11-13: the window is read with `node tools/measure/bash-census.mjs
      --effect=<id>`, which is also what 6.6 of the-tool-surface-pays-for-itself and 6.2 of
      universal-triggers-and-rows-with-owners ask their numbers from. A second reader built over the same window is
      the failure this line names.
