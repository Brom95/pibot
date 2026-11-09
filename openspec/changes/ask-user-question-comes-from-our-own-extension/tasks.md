# Tasks

## 1. The core holds the shape and the bounds

- [x] 1.1 `questionsProblem` refuses a malformed questionnaire before anything is asked: 1..4 questions, 2..4 options
      per question, header at most 16 characters, label at most 60, description at most 200, preview at most 1200, a
      label repeated inside one question. Verify: `node --test tools/agent-extensions/` green, the named tests in
      `user-ask-core.test.js` quote the field and the position in each refusal.
  Measured 2026-11-09: node --test tools/agent-extensions/user-ask-core.test.js -> 9 tests, 9 pass, 0 fail; the whole directory node --test tools/agent-extensions/ -> 144 pass, 0 fail. The test `every bound is refused by name, with the place it failed` asserts the joined refusal quotes field and position: `question 1: header is 27 characters, the bound is 16; question 1 option 1: label is 61 characters, the bound is 60; question 1 option 1: description is 201 characters, the bound is 200; question 1 option 2: label must be a non-empty string; question 1 option 2: description must be a non-empty string; question 1: options 3 and 4 carry the same label; question 1: multiSelect must be true or absent; preview is 1201 characters, the bound is 1200`. `a question with too few or too many options is refused, and so is a malformed list` holds the counts: `offers 1 options, the tool asks 2 to 4`, `questions holds 0 entries; the tool asks 1 to 4`, `questions must be a list of 1 to 4 questions`, `question 1 is not a question object`.
- [x] 1.2 `questionTitle` and `selectOptions` split what the reader reads from what he taps: the title carries the
      header, the question, one "label - description" line per option and the preview; the options are the short labels
      with the typed-answer entry last, and no option longer than the label bound. Verify: named tests over a fixture
      question whose descriptions are long.
  Measured 2026-11-09: Core test `what the reader reads spells every choice, and what he taps stays short` over a fixture whose two descriptions run 82 and 87 characters: the title matches `^\[Criterion\] Where must the completion criterion live\?`, every `label - description` line of optionTexts is present in the title, and the preview text is in it. The controls: `selectOptions` returns exactly ["The centre", "An extension", OTHER_LABEL], each control within core.LIMITS.labelChars (60). Blank header: `a header the asking side left out carries no empty brackets` asserts the title starts with the question, no `[]`. 9 tests, 0 fail.
- [x] 1.3 `multiPlan` walks one yes/no per option in the given order, and the answer lines name chosen and declined
      sets; a refusal line ends the questionnaire and says the rest was not asked. Verify: named tests.
  Measured 2026-11-09: Core test `several choices become one yes/no per option, in the order given`: multiPlan over a 2-option multiSelect question returns 2 steps, labels in the given order, titles carrying `(1 of 2)` and `(2 of 2)`. The chosen/declined wording is core.multiAnswerLine/refusedLine/notAskedRest, held by the wiring tests `several choices become a yes/no per option - the shape the third-party tool got wrong` (asserts `chose 2` in the answer line) and `the questions the refusal stopped are named as not asked` (asserts `Question 1 of 2` then `Question 2 of 2 ... not asked after the reader refused`). The line for an answer that never arrived is held by `an answer that never came is never written as the reader refusing` (4 assertions: `the wait ran out`, `closed without an answer`, `typed nothing`, and that the text never says `refused`).

## 2. The glue asks the host and never mounts a terminal

- [x] 2.1 `user-ask.ts` registers `ask_user_question` and drives one dialog per question through `ctx.ui`. Verify: the
      wiring test `user-ask.wiring.test.mjs` with a fake `ctx.ui` asserts the methods called - `select` for one choice,
      `confirm` per option for several, `input` only after the typed-answer entry - that `custom` is never called, and
      that a malformed call asks nothing (the fake records 0 dialogs). `node --test tools/agent-extensions/` green.
  Measured 2026-11-09: user-ask.wiring.test.mjs: 11 tests, 11 pass, 0 fail, over a recording fake `ctx.ui`. A single choice: calls are exactly ["select"] with options ["The centre", "An extension", OTHER_LABEL]. Several: calls are exactly ["confirm", "confirm", "input"] and the test asserts no select ever carried options numbered for typing (`the options were never numbered for him to type`) - the exact shape the third-party tool got wrong. `input` only after the typed row: `the typed row opens a text box, and his words are what comes back`. A malformed call asks nothing: `a malformed questionnaire is refused before a single control is shown` asserts `host.calls.length === 0`. `custom` is never called: grep for `.custom(`, `ctx.cwd`, `cwd(` over user-ask.ts answers one line, line 9, which is the comment describing the third-party tool's bug; the 4 occurrences of the word are comments and the `custom_row` detail key.
- [x] 2.2 A host with no dialog UI is named, not guessed at. Verify: the wiring test passes a `ctx` with no `ui` and
      asserts the refusal text, and that no dialog was attempted.
  Measured 2026-11-09: Wiring test `no interface attached is said plainly instead of asking nobody in silence`: the ctx is `{ mode: "rpc" }` with no `ui` key at all, and the assertion is on the refusal text `nobody was asked - 0 of 2 questions`, with `outcome.ok === false`. No dialog was attempted because the glue returns right after `deps.dialogs(ctx)` yields null, before any wait; the same path is taken for a pipe run and for `pi --print`.

## 3. Ours is installed, the third party is gone

- [x] 3.1 `install.sh` installs `user-ask.ts -> user-ask/index.ts` and `user-ask-core.js -> user-ask/user-ask-core.js`,
      and stays idempotent. Verify: `node --test tools/agent-extensions/installer.test.mjs` green, and a scratch
      `--dest` run reports "installed" then "unchanged" (the counts are quoted from the run).
  Measured 2026-11-09: node --test tools/agent-extensions/installer.test.mjs -> 9 tests, 9 pass, 0 fail. It covers both halves: the layout expectations now carry `user-ask/index.ts` and `user-ask/user-ask-core.js`, and the idempotency test `run twice, the same installer reports unchanged and changes nothing` asserts the counts `0 installed, 6 unchanged` over a scratch --dest. The real run for this row: `bash tools/agent-extensions/install.sh --extension=user-ask` first refused with a diff (`this installer did not write it`), because an earlier run of the same installer had put that file there and the source had gained the loader-honesty comment since; `--force` then reported `agent extensions: 2 installed, 0 unchanged -> /home/brom/.pi/agent/extensions`, and `cmp` says both installed files match the repository copies byte for byte.
- [x] 3.2 The third-party package leaves `~/.pi/agent/settings.json`, the previous file kept in `~/.pi/backups`. Blocked
      until the Master names it: it is his file, outside the repository. Verify: the diff of the line removed and the
      backup path.
  Measured 2026-11-09: The Master named it in this conversation ("Убрать, я записываю backup"). Backup: /home/brom/.pi/backups/settings.json.2026-11-09-user-ask (cp -a of the file as it stood). The diff of the line removed: - "npm:@juicesharp/rpiv-ask-user-question", leaving packages: ["npm:pi-unsloth-webtools","npm:@sting8k/pi-vcc"] - read back with node, so the file is still valid JSON. Nothing else in the file was touched (one line out, diff -u shows one hunk).
- [x] 3.3 The installed entry point loads through pi's own loader and registers exactly one `ask_user_question`.
      Verify: the wiring test loads the installed file with jiti (as `installer.test.mjs` does for the other two) and
      asserts the tool name it registers.
  Measured 2026-11-09: installer.test.mjs, the test `what the installer writes is what pi loads: the installed entry point registers the tools it ships`: pi's own loader (createJiti from the installed release with interopDefault) imports the installed `<dest>/user-ask/index.ts`, the entry exports a factory, and the registrations recorded through registerTool are exactly ["ask_user_question"] - one tool, the expected name (the EXPECTED map now reads `"user-ask": ["ask_user_question"]` alongside repo-index and openspec). 9 tests, 0 fail. The live copy at ~/.pi/agent/extensions/user-ask/ is byte-identical to the repository copy (cmp).

## 4. The gate, the service and the reader's tap

- [x] 4.1 The suites are green and the service runs the new extension. Verify: `node --test tools/agent-extensions/`
      counts quoted; `systemctl --user restart pibot.service`, `is-active` prints `active`, and the journal line of the
      new start is quoted.
  Measured 2026-11-09: Suites, fresh on this machine: `node --test tools/agent-extensions/` -> `tests 144`, `pass 144`, `fail 0` (core 9, wiring 11, installer 9, plus the two extensions already in the directory). No Go file changed in either commit of this change (`git show --stat 9590666` and `b2470a0` report zero `.go` lines), so nothing was rebuilt - only the extension files moved. Restart, issued from the run it cut, exactly as AGENTS.md warns: `systemctl --user restart pibot.service` at 15:21 - the calling bash came back `Script aborted: This operation was aborted`, and the unit restarted anyway. After: `systemctl --user is-active pibot.service` -> `active`; `systemctl --user show pibot.service -p ActiveEnterTimestamp -p MainPID` -> `MainPID=2303608`, `ActiveEnterTimestamp=Mon 2026-11-09 15:21:09 MSK`. Journal of the new start, first lines of the new PID: 2026-11-09T15:21:11+03:00 linux pibot[2303608]: 2026-11-09 15:21:11 pibot: agent event chat=123456789 type="message_start" The new pi child is the one this answer is written in, so the extension that file `~/.pi/agent/extensions/user-ask/index.ts` - byte-identical to the repository copy - is what it loaded; the loader test in installer.test.mjs is what proves that path registers `ask_user_question`.
- [ ] 4.2 One real question answered by a tap in the Master's Telegram. Blocked until he taps. Verify: the journal line
      "a tap answered question token=..." quoted with its token.
