# Tasks

Written 2026-11-12 against the readings kept in `the-tool-surface-pays-for-itself/research-surface-2026-11-11.md`
(section 5) and in `var/measurement/readings.jsonl`, which together are the baseline every row below is measured
from. No row asks a run to stage a session: the transcripts are read as they already stand.

## 1. A pass over the table's tool is said out loud

- [x] 1.1 Land the declaration in the classifier the guard and the census share: the line, its two shapes (a line of
      its own, and a trailing comment), the here-document rule that stops a session writing *about* the line from
      declaring a pass, and the refusal of an angle-bracket template as a tool name. Verify:
      `node --test tools/agent-extensions/route-guard-core.test.js` green, holding a declared pass as `record` and
      never as `block`, a pass with no reason as an empty reason, a declaration inside a here-document body as no
      declaration, `# pibot-ignore: <tool> - <why>` as no declaration, and the refusal text carrying the exact line
      to write.
  Measured 2026-11-12: Measured 2026-11-12: node --test tools/agent-extensions/ = 245 tests, 245 pass, 0 fail; tools/agent-extensions/route-guard-core.test.js holds the new test `a pass past the table's tool is declared in the command itself, and then the call is the caller's`, asserting a declared pass decides as `record` and never as `block`, that the named tool and reason come back whole ({named: 'ripwire', why: 'the index is cold on this checkout', rowTool: 'symbol_search'}), that a declaration with no reason carries why: "", that the refusal text carries `# pibot-ignore: symbol_search - `, that a `#` line is not a second question (segments of `# pibot-ignore: read - ...\ncat app.min.js` is exactly [`cat app.min.js`]), that a declaration inside a here-document body returns null, and that `# pibot-ignore: <tool> - <why>` returns null - the last two caught live the same morning: the first reading of the census counted one pass `build-or-test -> <tool>: <why that tool does not answer here>`, which was this repository quoting its own rule inside a commit message. Commit 10abe58, classifier refactor in d815d01.
- [x] 1.2 Wire the decision at the seam: a declared call is neither blocked, rewritten, nor annotated, and the
      caller's reason reaches the log whole. Verify: `node --test
      tools/agent-extensions/route-guard.wiring.test.mjs` green over a host whose handlers are fired by hand,
      asserting `undefined` from the gate for a declared pass, the log line naming the tool the caller passed and
      the tool the row points at, "no reason given" for the bare form, and the result carrying no appended sentence.
  Measured 2026-11-12: Measured 2026-11-12: same suite (245 pass, 0 fail) with the new wiring test `a declared pass runs exactly as the caller wrote it, and the caller's words become a line in the log`: the gate returns undefined for a declared call (not blocked, not rewritten), the log carries `passed one search-symbol-or-literal call the caller passed on symbol_search for symbol_search - reason: the index does not read this generated file`, a bare `# pibot-ignore: symbol_search` logs `no reason given`, and the tool_result of a passed call comes back with no appended sentence. The refusal-wording test now asserts the line is handed over (`# pibot-ignore: symbol_search - `) and that the caller is told the pass is recorded. Commit 10abe58.
- [x] 1.3 Put the line in the table every session is given, and install it. Verify: the repository's
      `tools/agent-rules/AGENTS.md` and `~/.pi/agent/AGENTS.md` are byte-identical after `install.sh`, and
      `node tools/measure/guidance-tool-names.mjs` exits 0 with no undeclared name introduced.
  Measured 2026-11-12: Measured 2026-11-12 after `bash install.sh`: `cmp ~/.pi/agent/AGENTS.md tools/agent-rules/AGENTS.md` is silent - the table the machine runs with is the repository's bytes, section `Если всё-таки шелл: одна строка прямо в команде`. `node tools/measure/guidance-tool-names.mjs` exits 0: `guidance files read: 10`, `names a session can be given: 175`, `undeclared names in guidance: 0, names close to a declared one: 0` - the section introduces no name a session cannot be given, which is what its backtick rule is for.
- [x] 1.4 Quote the installed guard meeting a real call in a process that booted after it. Verify: this change
      carries the refusal the call actually returned, with its wording naming the line to write, the row, and the
      ceiling in force - a thing no running process can be made to show, since it holds the copy it started with.
  Measured 2026-11-12: Measured live 2026-11-12 in the process the reboot started after the guard was installed (journal: pibot.service active, restarted 08:02). The call was `sed -n '60,90p' install.sh` - a read the table routes to `read` - and the refusal returned, verbatim: `the routing table of this machine puts "read-a-file" in another tool: read answers it (read_symbol / read_enclosing for the body of a named symbol). Ask that instead. or write one line into this command - # pibot-ignore: read - <why that tool does not answer here> - and the call runs as you wrote it and the machine records that you passed. once the refusals are spent your own command runs as you wrote it, and the shell keeps its half of the table - a row is refused 12 times per session and this is refusal 5 of 12.` The refusal names the tool, quotes the exact line to write, states the ceiling in force (12 for this row) and which number this is; the session used `read` rather than writing the line, and the row's refusal count is visible in the machine's own answer.

## 2. The reading that lets a change be judged

- [x] 2.1 Land `tools/measure/tool-surface.mjs`: three origins and a named `unclaimed`, the ripwire MCP prefix, and
      the lists each name belongs to. Verify: the module's own test holds a fixture tool name per origin, the
      `unclaimed` answer for an unknown name, and the prefix rule for `mcp__ripwire__` names.
  Measured 2026-11-12: Measured 2026-11-12: node --test tools/measure/ = 28 tests, 28 pass, 0 fail, tools/measure/tool-surface.mjs landed with tools/measure/tool-surface.test.mjs holding: three origins and the named `unclaimed` remainder (an unknown name and an empty name both answer `unclaimed`), the `mcp__ripwire__` prefix rule (and that another server's prefix is not claimed), no name claimed by two origins, and the non-vacuous one - the tool names read out of the extension sources in ../agent-extensions/ must each be declared as pibot's own, with the test refusing to pass on an absent tree or on fewer than five names. That last assertion earned its keep the moment it was written: it failed with `ripwire_state (repo-index.ts), ripwire_update (repo-index.ts)` undeclared, which is exactly a share silently starting to mean something else. Commit d815d01.
- [x] 2.2 Count origins and declared passes from the transcript, and print both: "who answered, by where the tool
      comes from", one sentence naming the shares, the `unclaimed` count called out, and the declared passes quoted
      with their reasons. Verify: `node --test tools/measure/bash-census.test.mjs` green on a fixture transcript
      holding a pibot tool, an installer tool, a pi tool and one declared pass; and a real reading of this machine
      prints the sentence rather than leaving it implied.
  Measured 2026-11-12: Measured 2026-11-12, real transcripts, `node tools/measure/bash-census.mjs --since 2026-11-11T19:00:00Z`: the report prints `who answered, by where the tool comes from` with `303 pi's own, 11 pibot's own, 2 what the installer brings` and the sentence `the surface the installer put in front of this session answered 13 of 316 calls (4%): 11 from pibot's own extensions (3%), 2 from what the installer brings (1%); pi's own answered 303 (96%), of which bash alone 179 (57%)`. Declared passes print as their own section with the caller's reasons quoted, and the census reads them through the guard's own `ignoreNote` - one classifier, so a count and a refusal cannot disagree (the shared-classifier test is in the same suite). Fixture side: the same suite counts a pibot tool, an installer tool, a pi tool and one declared pass out of a fixture transcript. Commit 3f015a4.
- [x] 2.3 Keep a reading and compare it with the one before: `--ledger=<path>`, `ledgerRow`, `readLedger`,
      `ledgerDelta`. Verify: the same suite green, holding the four numbers a row keeps, the direction word
      (`better` / `worse`) on both an improvement and a regression, an empty ledger answering as a baseline, and a
      corrupt line refused by name and line number rather than skipped.
  Measured 2026-11-12: Measured 2026-11-12: node --test tools/measure/ = 28 pass, 0 fail, holding `a reading kept is a reading a later change can be judged by: the ledger row, the delta, the file` - the row keeps asked/bash/own/installed/unclaimed/passes plus the two rows the table exists to move and both window instants; the delta says `shell as a share of everything asked: 43% -> 14% (-29 pp, better)` on an improvement and `this installer's tools as a share: 43% -> 0% (-43 pp, worse)` on a regression; an absent ledger answers the baseline, not an error; a corrupt line is refused by path and line number (`line 2 of <path> is not JSON`). The live run of `--ledger=var/measurement/readings.jsonl` printed, between its two rows: `shell as a share of everything asked: 58% -> 56% (-2 pp, better)` / `this installer's tools as a share: 9% -> 4% (-5 pp, worse)` / `pibot's own extensions as a share: 8% -> 3% (-5 pp, worse)` / `read-a-file ... 21% -> 12% (-9 pp, better)` / `search-symbol-or-literal ... 29% -> 17% (-12 pp, better)`. Commit 3f015a4.
- [x] 2.4 Write the baseline rows for this machine into `var/measurement/readings.jsonl` and quote them. Verify:
      the file is tracked, each row carries its window's two instants, and the change's research note quotes the
      pair with the numbers the instrument printed, not with numbers copied from a chat.
  Measured 2026-11-12: Measured 2026-11-12: `var/measurement/readings.jsonl` is tracked (2 rows, `git ls-files` names it), each row carrying its two instants - `2026-11-10T03:39:36.781Z` and `2026-11-11T19:01:19.348Z` as the windows' near ends, both stamped by the transcripts' own call stamps. The change's note `research-review-baseline-2026-11-12.md` quotes the pair with the numbers the instrument printed (3 209 asks / 58% shell / 8% pibot's own versus 334 asks / 56% / 3%, and the delta block verbatim), states that no run was staged to produce them, and keeps the worse half beside the better. Commit d815d01.

## 3. The review can find its instrument from any project

- [x] 3.1 Land `tools/agent-environment/self-record.sh` as a declared part: the checkout path and its commit,
      written under `${AGENT_DIR}/pibot/install.json`, with `installed` / `differs` / `missing` / `unowned` and a
      refusal to overwrite a file it did not write. Verify: `node --test tools/agent-environment/installer.test.mjs`
      green, and its newest test plants a fake secret at `${AGENT_DIR}/pibot.json` - the path this step first chose,
      which is where the daemon's own configuration lives - and fails if the record ever writes there or the report
      names that path.
  Measured 2026-11-12: Measured 2026-11-12: node --test tools/agent-environment/ = 27 tests, 27 pass, 0 fail, the newest holding a fake secret at `${AGENT_DIR}/pibot.json` - the path this step first chose, which is where the daemon's Telegram token and user id live (`internal/config/config.go`) - and failing if the record writes there, alters those bytes, or names that path in its report; the record itself lands at `${AGENT_DIR}/pibot/install.json` and the test asserts it is there. The first draft really did collide: `install.sh` answered `unowned .pi/agent/pibot.json ... somebody else wrote this file and this installer will not overwrite it`, and the ownership rule is the only reason the token survived. On the scratch machine the part answers `installed .pi/agent/pibot/install.json <- /media/brom/storage/Projects/personal/pibot (6b4da85)` and `--check` repeats it. Commit 6b4da85.
- [x] 3.2 Write the phase as a skill the installer carries, short enough to be read whole and strict enough to be
      refused by. Verify: `node --test tools/agent-skills/` green with the installed tree derived from the source
      tree (so the fourth skill is a skill, not a test failure), and the skill names the instrument, the four
      numbers, the prediction form, the reader's word, the restart, and the revert.
  Measured 2026-11-12: Measured 2026-11-12: node --test tools/agent-skills/ = 12 tests, 12 pass, 0 fail, with `INSTALLED` now derived from the source directories rather than naming three skills - the test that had been holding a count failed the morning `self-review` arrived, and now the rule it holds is that the installed tree is the source tree, file for file, plus `one named skill alone installs that skill and nothing else` and the headless-directory refusal. The phase itself is `tools/agent-skills/self-review/SKILL.md`: it names the instrument and where it lives, the four numbers, the prediction form, the reader's word, the restart, and the revert with the reason recorded. The scratch rehearsal installed it: `installed /tmp/pibot-rehearsal-2026-11-12/.pi/agent/skills/self-review/SKILL.md`. Commit 6b4da85.

## 4. A rehearsal rehearses somewhere else

- [x] 4.1 Make `install.sh --rehearse` refuse to write into the machine it is run on, and take a scratch root it
      owns. Verify: `./install.sh --rehearse` without `PIBOT_REHEARSE_HOME` exits non-zero with the reason and the
      command to run; with it, HOME, the XDG directories and the Go caches are moved inside before any path is
      computed, and the run's own log names the root it wrote into rather than the live machine's.
  Measured 2026-11-12: Measured 2026-11-12: `./install.sh --rehearse` with no scratch root printed `ERROR: --rehearse отказывается запускаться без PIBOT_REHEARSE_HOME=<каталог>: иначе он пишет бинарь, юнит и расширения в эту машину, а это установка, а не репетиция. Запуск так: PIBOT_REHEARSE_HOME=$(mktemp -d) ./install.sh --rehearse` and wrote nothing - no build, no unit, no extensions. With the root given, the run's own first lines are `==> Репетиция развёртывания в /tmp/pibot-rehearsal-2026-11-12: HOME, каталоги XDG и кеши Go перенесены туда же.` and `Живая машина не тронута: юнит, бинарь, расширения и скиллы пишутся внутрь этого корня.`; every path in its transcript is under that root (`/tmp/pibot-rehearsal-2026-11-12/.pi/agent/extensions/...`, `.local/bin/gopls`, `.config/systemd/user/pibot.service`), and the Go caches move with it, so the gopls it built was a cold build, not a borrowed one. The need for the row is measured too: the same flag, run at 07:5x the same morning without thinking, had rebuilt the live binary, rewritten `~/.config/systemd/user/pibot.service` and re-copied every extension into `~/.pi/agent/extensions`, then printed `OK: pibot rehearsed into /home/brom/.pi/agent` - only the absence of a systemctl call kept the reader's own daemon alive under it. Commit 6b4da85.
- [x] 4.2 Run that rehearsal to completion on this machine and keep its transcript. Verify: the run exits 0, every
      declared part answers `installed` - including the Go language server, built from the pinned version because
      the scratch machine had never built one - and the transcript is kept beside this change.
  Measured 2026-11-12: Measured 2026-11-12: `PIBOT_REHEARSE_HOME=/tmp/pibot-rehearsal-2026-11-12 ./install.sh --rehearse` ran to completion, transcript kept as `openspec/changes/the-tool-surface-pays-for-itself/rehearsal-deploy-2026-11-12.log` (56 lines), last line `OK: pibot rehearsed into /tmp/pibot-rehearsal-2026-11-12/.pi/agent as "pibot"; nothing was asked of systemd and nobody was messaged.` - the branch that prints it is followed by `exit 0`. Inside that scratch, `./install.sh --check` prints `installed` for AGENTS.md, gopls (built from `golang.org/x/tools/gopls@v0.24.0` because the scratch had never built one), the pi-lens settings, the record of the checkout, and `deferred` for pi's own first file, closing with `checked: everything declared is installed or absent` at exit 0. Commits 9a4d53a, 6b4da85, 3f015a4.

## 5. Close the loop once, in public

- [x] 5.1 Run the phase over the work that built this change, and record what it says: the baseline pair from 2.4,
      the declared-passes list (empty or not, quoted), the unrouted rows, and the three changes it proposes, each as
      a prediction with a number and a window. Verify: the change carries the reading's own output, the predictions
      are in the prediction form, and nothing was applied that the reader did not ask for.
  Measured 2026-11-12: Measured 2026-11-12: the phase was run over the work that built this change, and what it said is kept in `research-review-baseline-2026-11-12.md` - the two windows as the ledger keeps them (3 209 asks at 58% shell / 8% pibot's own, against 334 at 56% / 3%), the delta block as the instrument printed it including the line it loses on (`this installer's tools as a share: 9% -> 4% (-5 pp, worse)`), the inventory that matters (`Zero declared passes in 2 196 shell calls` - before this change there was no line to write, so the column could only be zero), and the unrouted remainder as a queue (146 segments in the short window, 1 045 in the week, each printed quoted with the head that made it unreachable). Three proposals are recorded in the prediction form - search-row share 17% to below 12%, pibot's own share 3% to 8% or more, shell share 56% to 50% or less, each with the window and the revert named if it fails - and none of them has been applied: the instrument and the guard already installed are this change's own rows, not proposals of this review, and the review has touched nothing the reader did not ask for.
- [x] 5.2 Name the next reading's date and what it will judge, in this file, so the row can only be closed by a
      measurement. Verify: a paragraph at the end of this file names the window, the three predictions, and the
      action each takes when it fails.
  Measured 2026-11-12: Named in this file, group 6: row 6.6 `Judge the deploy of 392f765 from the window cut at its own row, against the numbers taken before it: shell 48,2% of everything asked, pibot's own tools 2,6%, the installer's 8,7%. Verify: the comparison run cut at that row is recorded in the book of readings, and each of the three numbers is called better or worse in words.` The reading is no longer named by a date: E8 in ~/.pibot/journal/effectiveness.jsonl is the moment, `node tools/measure/bash-census.mjs --effect=E8 --ledger=var/measurement/readings.jsonl` is the reading, and the book refuses to compare two readings cut at two different rows.

## 6. The ladder of moments, and the cost of a run

The reading of a change is worth nothing unless the window is the one the change lived in, and unless the
question being asked is not only "who answered". A week is not a window; a calendar cannot say which part of
itself a change was live in.

- [x] 6.1 Keep the ladder of moments where a measurement can read it: one row per change, and each row naming
  which of the three rules makes it live - a script the next measurement reads, an extension or a rule that
  reaches the next session, the daemon's binary and the unit. Verify: a paired test refuses a fourth word in
  `effect` and refuses a restart whose unit instant predates the files, and `show` prints the instant and the
  rule in words for every row.
  Measured 2026-11-12: tools/measure/effect-journal.test.mjs - the paired tests `an effect the journal does not know is refused, because a fourth word would be a row nobody can measure` (asserts Object.keys(EFFECTS) = immediate, new-session, restart and throws on --effect=eventually, on an empty --what, on --at="next tuesday") and `a restart is live when the unit came active, and a unit that came active earlier is a wrong instant, not a rounding` (throws /before the files were written/). `show` printed for E4: `E4 applied 2026-11-12T04:56:12.000Z live from 2026-11-12T04:59:04.000Z [restart]` then the rule in words: `живёт с момента, когда юнит вошёл в active: рестарт обрывает сессии, новые на нём уже стоят`. tools/measure: 54 passed, 0 failed.
- [x] 6.2 Let the deploy write its own rows, and keep the reading of the machine's facts out of shell. Verify:
  a real deploy leaves two rows in the journal, the restart one carrying the unit's own journal instant read
  from the microsecond epoch; and the two ways a deploy may not claim a restart - no instant, and an instant
  older than the deploy - are each refused by name in a paired test.
  Measured 2026-11-12: The deploy of 392f765 at 2026-11-12T06:24:27.405Z left both rows in ~/.pibot/journal/effectiveness.jsonl: E7 `pibot 392f765 installed: extensions, skills, the agent environment, the routing table` [new-session] and E8 `the pibot daemon came back running 392f765` [restart] live from 2026-11-12T06:34:15.351Z, that instant read from journalctl's __REALTIME_TIMESTAMP (microseconds), not from the locale string `Thu 2026-11-12 09:24:49 MSK`. tools/measure/record-deploy.test.mjs - 6 passed, 0 failed, the two refusals named: `a daemon that came up before this deploy is not evidence of a restart, and the row says so instead` and `a journal that never says the unit was started gives no instant, which is not the same as the instant being old`. The first shell version of this died on `COMMIT_SHORT: unbound variable` (exit 1 in the deploy log) - the reason the reading moved out of shell, commit 77ddc4e.
- [x] 6.3 Cut the window at a row of the ladder, and count the calls by their own stamps. A session made before
  the change and resumed onto it carries the new surface, so the split by the transcript's birthday is reported
  as composition, not as the criterion. Verify: the census prints the before and after pair with their shares,
  names which change its window was cut at, and says out loud when the after-window is empty.
  Measured 2026-11-12: `node tools/measure/bash-census.mjs --effect=E8` printed: `cut at E8, live from 2026-11-12T06:34:15.351Z: "the pibot daemon came back running 392f765" [restart]` / `before the cut: 27 session(s), 9771 calls - shell 48.2%, pibot's own tools 2.6%, the installer's 8.7%` / `after the cut: 1 session(s), 19 calls - shell 42.1%, pibot's own tools 0%, the installer's 10.5%` / `the after-window holds 1 session(s) made before the cut and resumed onto it - a resumed session re-attaches to the new daemon, so it carries the new surface - and 0 made after it`. With no session after the cut (--effect=E5) it prints `nothing was asked after the cut: no session has carried this change yet, so it has not been measured and no report should claim it was.` The ledger row carries its cut (`effect: {id, what, live_from, effect}`) and a reading cut at a different row prints `this reading is cut at E4 ..., the last one at E1 ...: the arrows below compare two windows of two different changes`. Paired tests: `a change reaches the sessions that booted after it, and not the ones that booted before it` (bornSince/bornBefore + birthday unknown counted), `a ledger row cut at no change says so, and one cut at a change carries it whole`.
- [x] 6.4 Measure what a run cost, not only who answered it: times the conversation was compressed and the size
  it held before that, tokens asked for, whether the record stops with the answer unwritten, the calls that came
  back failing, the slowest single call, and the files opened more than once. Verify: a paired test reads each
  of those out of fixture lines, in the shapes the harness actually writes, and the totals line prints them for
  the sessions read.
  Measured 2026-11-12: tools/measure/run-signals.test.mjs - 7 passed, 0 failed: the compaction read from the harness's shape (`{type:"compaction", tokensBefore:242000}` -> 1 compaction, largest held 242000), usage summed per assistant message ({input:4000,output:80,total:4080,reasoning:20,cacheRead:3600}), the record ending on `stopReason: toolUse` counted as `stops where the work did` versus `stop` counted as finished, `1 failed read` and the slowest call `4.2 s (read)`, the same file `2x measure/run-signals.mjs` and `1 file(s) read more than once`, outputBytes over text and image parts. Real totals line over this machine's two longest sessions: `over 2 session(s): 1515 calls, 204 808 672 tokens asked for, 8 compaction(s), 1 record(s) that stop with the answer unwritten`, with `37 failed edit, 27 failed bash`, `the slowest single call 483.9 s (ask_user_question)`, `17x measure/bash-census.mjs` opened again.
- [x] 6.5 Say plainly when the review may speak: never in the middle of a run, once, softly, at the end of one.
  Verify: the machine's rule file carries the section, and the review's own skill repeats it in the words a
  session reads when it loads.
  Measured 2026-11-12: `tools/agent-rules/AGENTS.md` carries the section `## After the work is finished, and not during it` (installed to ~/.pi/agent/AGENTS.md as part of the agent environment: `diff -q` says the installed copy and the source are the same, `grep -c` finds the section once). `tools/agent-skills/self-review/SKILL.md` 1.1.0, installed on this machine, repeats it in the words a session reads on load: `В конце законченной работы в последнем сообщении допустима **одна мягкая строка** с предложением разобрать; без чисел, без спора, и без повторного предложения, если её пропустили` and in `## Чего фаза не делает`: `Не мешает в середине прогона: замеченная привычка ждёт конца работы`. tools/agent-skills: 15 passed, 0 failed.
- [x] 6.6 Judge the deploy of `392f765` from the window cut at its own row, against the numbers taken before it:
  shell 48,2% of everything asked, pibot's own tools 2,6%, the installer's 8,7%. Verify: the comparison run
  cut at that row is recorded in the book of readings, and each of the three numbers is called better or worse
  in words.
  Measured 2026-11-12: Measured 2026-11-12, 11:52 MSK. `node tools/measure/bash-census.mjs --effect=E8 --ledger=var/measurement/readings.jsonl` — the book now holds two readings cut at E8 ("the pibot daemon came back running 392f765", live from 2026-11-12T06:34:15.351Z), and the cut prints its own verdict on the three numbers: shell as a share of everything asked 56% -> 57% (+1 pp, worse); this installer's tools as a share 11% -> 6% (-5 pp, worse); pibot's own extensions as a share: no change. The same windows read as shares of the direct calls: 9771 before / 241 after, shell 48.2% -> 57.3%, pibot's own 2.6% -> 2.9%, the installer's 8.7% -> 2.9% — the 48,2 / 2,6 / 8,7 this row names are the before-window, which is what the row was quoted from. The verdict words did not exist for a within-cut comparison until tonight: `ledgerDelta` grew a lead argument and the cut block calls it (test "a cut read on both sides of itself is judged in the same words the book of readings uses"). 68 tests in tools/measure, 357 across tools/, all green. Caveat the reading prints itself: the after-window is one session resumed across the cut, 241 direct calls — a direction, not a verdict.

## Amendment, written 2026-11-13, for the shape the guard takes next

The rows above were closed against a guard that refused. The reading of 2026-11-13 (1 260 shell calls in two days,
1 150 of them answerable by a row of the table, four of them touched by the guard) put that mechanism on the list of
things to unmake, and row 6.4 of `the-tool-surface-pays-for-itself` now owns it: the note stays, the refusal and its
ceiling of twelve go, the repeat count speaks. What this change is left to carry:

- [ ] A.1 The refusal-shaped expectations of this change's rows are rewritten to the shape 6.4 lands, and this
      change's delta requirement is read in its narrowed form: `A call that passes on the tool the table names
      declares the pass` keeps the caller's line and lost its refusal scenario on 2026-11-13, in favour of a scenario
      saying nothing blocks the call to make the point. Verify: `node --test tools/agent-extensions/` shows the suite
      green with no test asserting a blocked call or a quoted refusal line for a pass the table routes elsewhere, and
      the evidence of the closed rows above is read as the history of a mechanism being replaced rather than as this
      machine's present behaviour - which is what this section exists to say in words.
