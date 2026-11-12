# Tasks

Written 2026-11-12 against the readings kept in `the-tool-surface-pays-for-itself/research-surface-2026-11-11.md`
(section 5) and in `var/measurement/readings.jsonl`, which together are the baseline every row below is measured
from. No row asks a run to stage a session: the transcripts are read as they already stand.

## 1. A pass over the table's tool is said out loud

- [ ] 1.1 Land the declaration in the classifier the guard and the census share: the line, its two shapes (a line of
      its own, and a trailing comment), the here-document rule that stops a session writing *about* the line from
      declaring a pass, and the refusal of an angle-bracket template as a tool name. Verify:
      `node --test tools/agent-extensions/route-guard-core.test.js` green, holding a declared pass as `record` and
      never as `block`, a pass with no reason as an empty reason, a declaration inside a here-document body as no
      declaration, `# pibot-ignore: <tool> - <why>` as no declaration, and the refusal text carrying the exact line
      to write.
- [ ] 1.2 Wire the decision at the seam: a declared call is neither blocked, rewritten, nor annotated, and the
      caller's reason reaches the log whole. Verify: `node --test
      tools/agent-extensions/route-guard.wiring.test.mjs` green over a host whose handlers are fired by hand,
      asserting `undefined` from the gate for a declared pass, the log line naming the tool the caller passed and
      the tool the row points at, "no reason given" for the bare form, and the result carrying no appended sentence.
- [ ] 1.3 Put the line in the table every session is given, and install it. Verify: the repository's
      `tools/agent-rules/AGENTS.md` and `~/.pi/agent/AGENTS.md` are byte-identical after `install.sh`, and
      `node tools/measure/guidance-tool-names.mjs` exits 0 with no undeclared name introduced.
- [ ] 1.4 Quote the installed guard meeting a real call in a process that booted after it. Verify: this change
      carries the refusal the call actually returned, with its wording naming the line to write, the row, and the
      ceiling in force - a thing no running process can be made to show, since it holds the copy it started with.

## 2. The reading that lets a change be judged

- [ ] 2.1 Land `tools/measure/tool-surface.mjs`: three origins and a named `unclaimed`, the ripwire MCP prefix, and
      the lists each name belongs to. Verify: the module's own test holds a fixture tool name per origin, the
      `unclaimed` answer for an unknown name, and the prefix rule for `mcp__ripwire__` names.
- [ ] 2.2 Count origins and declared passes from the transcript, and print both: "who answered, by where the tool
      comes from", one sentence naming the shares, the `unclaimed` count called out, and the declared passes quoted
      with their reasons. Verify: `node --test tools/measure/bash-census.test.mjs` green on a fixture transcript
      holding a pibot tool, an installer tool, a pi tool and one declared pass; and a real reading of this machine
      prints the sentence rather than leaving it implied.
- [ ] 2.3 Keep a reading and compare it with the one before: `--ledger=<path>`, `ledgerRow`, `readLedger`,
      `ledgerDelta`. Verify: the same suite green, holding the four numbers a row keeps, the direction word
      (`better` / `worse`) on both an improvement and a regression, an empty ledger answering as a baseline, and a
      corrupt line refused by name and line number rather than skipped.
- [ ] 2.4 Write the baseline rows for this machine into `var/measurement/readings.jsonl` and quote them. Verify:
      the file is tracked, each row carries its window's two instants, and the change's research note quotes the
      pair with the numbers the instrument printed, not with numbers copied from a chat.

## 3. The review can find its instrument from any project

- [ ] 3.1 Land `tools/agent-environment/self-record.sh` as a declared part: the checkout path and its commit,
      written under `${AGENT_DIR}/pibot/install.json`, with `installed` / `differs` / `missing` / `unowned` and a
      refusal to overwrite a file it did not write. Verify: `node --test tools/agent-environment/installer.test.mjs`
      green, and its newest test plants a fake secret at `${AGENT_DIR}/pibot.json` - the path this step first chose,
      which is where the daemon's own configuration lives - and fails if the record ever writes there or the report
      names that path.
- [ ] 3.2 Write the phase as a skill the installer carries, short enough to be read whole and strict enough to be
      refused by. Verify: `node --test tools/agent-skills/` green with the installed tree derived from the source
      tree (so the fourth skill is a skill, not a test failure), and the skill names the instrument, the four
      numbers, the prediction form, the reader's word, the restart, and the revert.

## 4. A rehearsal rehearses somewhere else

- [ ] 4.1 Make `install.sh --rehearse` refuse to write into the machine it is run on, and take a scratch root it
      owns. Verify: `./install.sh --rehearse` without `PIBOT_REHEARSE_HOME` exits non-zero with the reason and the
      command to run; with it, HOME, the XDG directories and the Go caches are moved inside before any path is
      computed, and the run's own log names the root it wrote into rather than the live machine's.
- [ ] 4.2 Run that rehearsal to completion on this machine and keep its transcript. Verify: the run exits 0, every
      declared part answers `installed` - including the Go language server, built from the pinned version because
      the scratch machine had never built one - and the transcript is kept beside this change.

## 5. Close the loop once, in public

- [ ] 5.1 Run the phase over the work that built this change, and record what it says: the baseline pair from 2.4,
      the declared-passes list (empty or not, quoted), the unrouted rows, and the three changes it proposes, each as
      a prediction with a number and a window. Verify: the change carries the reading's own output, the predictions
      are in the prediction form, and nothing was applied that the reader did not ask for.
- [ ] 5.2 Name the next reading's date and what it will judge, in this file, so the row can only be closed by a
      measurement. Verify: a paragraph at the end of this file names the window, the three predictions, and the
      action each takes when it fails.
