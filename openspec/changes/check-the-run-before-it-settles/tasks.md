# Tasks — `check-the-run-before-it-settles`

## 1. The arithmetic of an unfinished run (pure, no pi)

New: `tools/agent-extensions/finish-guard-core.js`, tested by `finish-guard-core.test.js`.

- [ ] 1.1 The open rows of one `tasks.md` are counted with their numbers.
      Verify: a fixture `tasks.md` with three open and two closed rows yields the count 3 and exactly those
      three row numbers; a file with every row ticked yields the count 0 and no numbers; a file with no
      checkbox rows yields the count 0 rather than a crash.
- [ ] 1.2 A test command is told from a command that is not one, from the commands this repository's runs use.
      Verify: over the commands recorded from this session (`node --test tools/`, `npm test`, `go test ./...`,
      `pytest -q` against `git status`, `journalctl --user -u pibot -n 5`, `wc -l`, `grep -rn`) the core says
      which are suites, and the ones that are not suites never make the guard remember a test run.
- [ ] 1.3 A run whose last text carries no answer is recognised by the same three reasons `run-guard` uses, and
      is then left to it.
      Verify: empty text, the pi harness sentence, and a tool call written out as text all come back silent
      with the guard named; one ordinary answer in Russian comes back not silent.
- [ ] 1.4 The ask names the change, counts its open rows, lists their numbers, and offers the two answers the
      pipeline rule already allows.
      Verify: the note for a fixture run that worked in `openspec/changes/example-change/` with rows 2.1, 3.0,
      4.2 open contains the change name, the count 3, all three numbers, and both allowed answers; the note
      carries no row number that the fixture does not hold; a second ask about stale tests names the command
      the run itself ran.
- [ ] 1.5 The caps hold, and they are arithmetic rather than a hope.
      Verify: the same evidence asked twice in one run returns an ask once; a reason asked twice over the
      process is refused the third time with the count in the answer; `outcome` `aborted` and `error` ask
      nothing whatever the evidence says.
- [ ] 1.6 Nothing open asks nothing.
      Verify: for a run with no touched change, or whose touched change has no open rows and no write after its
      own last test run, the decision is "nothing", with the reasons named for the journal.

## 2. The settle boundary (wiring over a fake pi)

New: `tools/agent-extensions/finish-guard.ts`, tested by `finish-guard.wiring.test.mjs`.

- [ ] 2.1 The guard subscribes to `agent_start`, `tool_call` and `agent_before_settle`, registers no tool, and
      names the host when the host has no event bus.
      Verify: the wiring test lists the events registered, exactly those three; the count of tools registered
      is 0; a host without `on` gets one line saying so and nothing else happens.
- [ ] 2.2 The boundary returns one `custom_message` entry plus `continue: true`, and returns nothing when
      nothing is open.
      Verify: a fired boundary over open-row evidence returns an entry with `type: "custom_message"`, the
      guard's `customType`, `display: false`, the note text, and `continue` true - and the entry list it was
      given is carried, not dropped; the same boundary with nothing open returns no object at all.
- [ ] 2.3 The bound of one ask per run and two per reason is kept at the boundary, across runs.
      Verify: open evidence fired across three runs asks twice and the third returns nothing, while a run that
      changed the evidence (a row closed) gets its own ask.
- [ ] 2.4 The rows come from the file of the change this run touched, and never from another change.
      Verify: with an injected reader holding `tasks.md` fixtures for two changes, a run whose calls named only
      `openspec/changes/touched/` is asked about that change alone; a change whose file cannot be read is
      named in the journal as unread and is not asked about; a `tasks.md` read through a real directory tree
      of fixtures gives the count its own text holds.
- [ ] 2.5 Every decision appends one journal line, asked or not, and a journal that cannot be written does not
      stop the settle.
      Verify: a fake append captures two lines - one with `asked` true carrying the reasons, the change names,
      the open-row counts and the outcome, one with `asked` false carrying the reasons it declined; an append
      that throws leaves the boundary returning the ask anyway and logs the failure.
- [ ] 2.6 An aborted or errored settle is left alone.
      Verify: firing the boundary with `outcome: "aborted"` and with `outcome: "error"` returns nothing and
      writes a journal line naming the outcome.

## 3. It deploys, and the machine knows it exists

- [ ] 3.1 `tools/agent-extensions/install.sh` knows the extension and installs exactly its two files.
      Verify: `install.sh --list` names it; a fresh `--dest` installation writes exactly `<name>/index.ts` and
      `<name>/<name>-core.js`; `install.sh --check` against the live destination reports neither `absent` nor
      `differs` for it; the assertions live in `installer.test.mjs` so a hand-installed file cannot pass.
- [ ] 3.2 The live daemon runs it and the first lines are in the journal.
      Verify: `journalctl --user -u pibot.service` shows the guard's own line after the deploy; 
      `~/.pibot/journal/settles.jsonl` holds at least one line with the fields the row 2.5 test asserts; the
      commit named.
- [ ] 3.3 The machine's rules and the review skill say what the guard is and where its account lives.
      Verify: the guard's name and `settles.jsonl` appear in `tools/agent-skills/openspec-pipeline/SKILL.md`
      and in `~/.pi/agent/skills/self-review/SKILL.md`, each in the sentence that says what the guard asks and
      what it does not.

## 4. The account can be read as a number

New: `tools/measure/settle-account.mjs`, tested by `settle-account.test.mjs`.

- [ ] 4.1 A window of the journal reads as counts with their denominators.
      Verify: over a fixture journal the script prints settles seen, asks made, the tally of reasons, how many
      of the runs it asked then closed a row before the next settle, and the same three counts for the runs it
      did not ask - each stated with its own denominator, so an ask that never helped is visible as such.
- [ ] 4.2 A reading names the ask's price in a live window and lands in the change's research file.
      Verify: the research file carries the window's start and end, the counts row 4.1 prints, and the
      decision they argue for - keep, narrow or withdraw - with the date.
