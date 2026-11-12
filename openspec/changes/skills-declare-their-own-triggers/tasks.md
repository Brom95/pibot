# Tasks

Rows are closed with `openspec_row_close`, and the evidence is the number the Verify line asked for.

## 1. The declarations, read from the files

- [x] 1.1 A skill's own trigger is read from its frontmatter, in both shapes, and silence is a declaration too.
      Verify: over a fixture skill tree, `readTriggers` returns the trigger list for a skill whose
      `metadata.pibot-trigger` is one string and for one where it is a list; returns `off` for the skill that
      declares itself off; returns nothing for the skill that declares nothing; names the file each declaration came
      from; and reports a malformed frontmatter as unreadable rather than as no trigger. The count of the fixture
      skills and of the parsed declarations is in the row's note.
  Measured 2026-11-12: The reading is `parseDeclarations` in the shipped core (the row named it `readTriggers` before the file existed; one question, one name). `node --test tools/agent-extensions/skill-dispatch-core.test.js` = 5 tests, 5 pass, 0 fail. Over a fixture of 7 SKILL.md files it returns the trigger list for the string form (direct-call), the bracket list (direct-call, path:openspec/**), the comma form (session-start, every-turn), the YAML dash-list form (direct-call, row:unrouted) and the bare top-level form (before-answer); `off` for the skill that declared itself off; declared=false for the silent skill; malformed=true for the file whose fence never closes (its trigger is not guessed); declared=false, malformed=false for a body with no frontmatter. 6 of the 7 fixtures report a declaration. Each result carries the file it came from (`/skills/<name>/SKILL.md`), and the machine reads the same files it hands over: the wiring reads SKILL.md, never a second list.
- [x] 1.2 The machine's rule file merges with the declarations and wins where both speak.
      Verify: with a rule file naming a skill that declares nothing, that skill fires; with both naming the same
      skill, the file's mode and budget are the ones used; a rule naming a skill that is not installed is reported by
      name and fires nothing; and after the file's bytes change on disk, the next read returns the new mode and says
      which mtime it read.
  Measured 2026-11-12: Same file, tests 2 and 3 of 5, and `skill-dispatch.wiring.test.mjs` test 5 of 6: 6 tests, 6 pass, 0 fail. The shipped `skill-triggers.json` parses to 4 rules, 0 errors; two impossible rules written into a fixture are named with their reason (`no such mode "shout"`, `no such situation "telepathy"`) and are not silently dropped. A rule naming a skill that declares nothing fires it (review-skill by `phrase:`; `ripwire-*` by wildcard reaches ripwire-orient) without its file being edited; a rule naming a skill that is not installed is reported as `no installed skill named "not-installed"` and fires nothing. Where both speak, the machine's mode and price are used (`inject`, 123 characters) and the skill keeps its reminder text. `off` stays out, with the skip recorded as `silent declared itself off`. Hot: in one run with no session_start between, the rule file's bytes were rewritten and the next delivery's journal line named `/agent/extensions/skill-dispatch/skill-triggers.json` with a new ruleMtime. Two files are read in order and merged per skill+trigger: the reader's own `<agent-dir>/skill-triggers.json`, read last, turned the same moment into `watched`/`watch` naming his file, while the installer's copy kept speaking through its other rule.
- [x] 1.3 Matching, once per run, at a stated price.
      Verify: each trigger kind fires on its own fixture situation and not on the others - `direct-call` on a shell
      call the routing table puts in one of this project's tools, `row:<bucket>` on that bucket, `path:<glob>` on a
      touched path, `phrase:<regex>` on the reader's words, `session-start`, `every-turn`, `before-answer`; the same
      trigger on the same skill fires once in a run and the second time is recorded as a duplicate; a rule whose text
      exceeds its `maxChars` is reported over budget and yields no text; the run's per-mode caps (three reminds, two
      hints, one inject) stop delivery and are recorded.
  Measured 2026-11-12: Core tests 4 and 5 of 5 (matching, gate) and wiring test 3 of 6 - all passing. Each kind fires on its own situation and not on the others: direct-call on a bash call the table puts in `symbol_search` (and not when the owning tool is null, i.e. the shell's own row), row:unrouted on that bucket only, path:openspec/** on `openspec/changes/x/tasks.md` and not on `tools/x.mjs`, phrase:разбор on «сделай разбор прогона» and not on «почини тест», plus session-start, every-turn, before-answer. `**` crosses directories, `*` does not. Once per run: the second identical trigger is recorded as `duplicate` twice, and a fresh rule in a spent mode is recorded as `over-cap` rather than delivered. Price: a rule of 30 characters delivered 30 (the hint of the same call with a 700 budget was not cut to 30), and the over-budget line records `the text is 30 characters against a budget of 30` - so the mechanism can be read for being too loud or too mute instead of argued about.

## 2. The boundary, wired to pi

- [x] 2.1 Each boundary fires only the triggers that live there.
      Verify: over a fake pi host, `before_agent_start` fires `session-start` and `phrase:` and nothing else;
      `tool_call` fires `direct-call`, `row:` and `path:` only; `context` fires `every-turn` only; `turn_end` fires
      `before-answer` only, and only when the turn carried no tool result. Four boundaries, four assertions, each
      naming the trigger that did not fire.
  Measured 2026-11-12: `skill-dispatch.wiring.test.mjs` tests 1 and 2 of 6: 6 tests, 6 pass, 0 fail, over a fake pi host that records handlers and fires them by hand. session_start delivers the map and nothing else (journal: one line, `delivered skill-map`); a bare `read` of tools/x.mjs adds no journal line at all; before_agent_start with «сделай разбор прогона» delivers the phrase rule and the journal holds no direct-call line; context appends exactly the remind rule (2 messages, text matches the skill's own pibot-remind line) and no hint rule is turned into a standing reminder; turn_end with two tool results records nothing, and without them records one `watched` line with chars=0. tool_call returns undefined - it does not block, annotate or replace - and tool_result appends the hint after the answer (2 content blocks, naming the row, the skill and the `# pibot-ignore` escape); a second result for the same call id adds nothing, and `git log --oneline -3` - a row the shell keeps - fires nothing and records nothing.
- [x] 2.2 A rule edit reaches the run that is already going.
      Verify: on the same fake host and the same run, a rule file rewritten between two calls changes what the second
      call delivers, and the journal line of the second delivery names the file and the mtime it read - no
      `session_start` between the two.
  Measured 2026-11-12: Wiring test 4 of 6, passing. In one run, one session, with no session_start between: with `hint: 1` the first hint arrives and the next rule of a different trigger meets `over-cap`; the rule file's bytes are then rewritten (ceiling 5 plus one new rule) and the next `ls tools/` call is delivered. That journal line names the file it was read from (`.../extensions/skill-dispatch/skill-triggers.json`), carries a finite new ruleMtime, and carries effect `E26` so a review can cut the window at the deploy. The map is paid for once per run: the first session_start after this returns the map, the second returns nothing.
- [x] 2.3 The dispatcher adds text and nothing else.
      Verify: no handler returns a `block`, a `cancel` or a replaced message, and no handler calls a write or a spawn
      - the fake host's tool registry and file layer record every call they received, and the assertion is that the
      list holds none of them.
  - Measured 2026-11-12: Wiring test 6 of 6, passing. Seven events fired in order (session_start, before_agent_start, tool_call, tool_result, turn_end, context, agent_end): no handler returns block, cancel, decision, handled, terminate or systemPrompt; context only appends messages, tool_result only appends to content. The fake filesystem records every operation: the only append is to `/journal/dispatch.jsonl`, and no write/mkdir/unlink/rm or spawn appears in the list at all. The standing reminder is billed as a number (`remind-window` line with `times`). Blocking stays with the guards, each of which the reader argued about row by row; a component that both nudged and refused could only be switched off as a whole.

## 3. The map and the replay

- [x] 3.1 The surface map is generated from the lists the repository already owns.
      Verify: `node tools/measure/skill-map.mjs` prints each tool with where it comes from - pi's own, what the
      installer brings, pibot's own - and each installed skill with its trigger, and every line says which file or
      directory it was read from; a skill installed with a trigger appears with that trigger. The counts of tools and
      skills printed, and the number of skills among them that declare a trigger, are in the row's note.
  - Measured 2026-11-12: `node tools/measure/skill-map.mjs` printed: pi's own - 21 tools, pibot's own - 12, what the installer brings - 17 (+ the `mcp__ripwire__` prefix), unclaimed - 0; «Всего навыков: 26, из них объявляют триггер: 6». The header names `tools/measure/tool-surface.mjs` as the file holding the tool lists, the skills section names the three directories it read (`tools/agent-skills`, `.pi/skills`, `~/.pi/agent/skills`), the rules section names `tools/agent-rules/skill-triggers.json` and prints each rule with its mode and price, and the tail names `tools/agent-extensions/skill-dispatch.ts` as the reader. A skill installed with a trigger appears with it: `own-the-tool` - direct-call -> hint, `answer-shape` - every-turn -> remind, and the six declaring skills include plain-russian-prose (before-answer -> watch), openspec-artifact-writing, self-review, log-diagnosis. `node --test tools/measure/skill-map.test.mjs` = 3 tests, 3 pass, 0 fail; one assertion is that the count printed equals the count of skills the directories actually hold. The generated file carries the marker `pibot:generated-skill-map`, and the installer refuses to overwrite a map whose marker is gone, so text somebody corrected by hand survives the next install.
- [x] 3.2 Rules are replayed over old transcripts before they are used on a live run.
      Verify: `node tools/measure/skill-map.mjs --replay --limit=<N>` runs the live rule set over the transcripts of
      the machine and prints, per firing, the session, the trigger, the skill and the characters it would have cost,
      with the number of calls it read; and the live journal of decisions is byte-identical before and after the
      replay.
  - Measured 2026-11-12: `node tools/measure/skill-map.mjs --replay --limit=3 --project=pibot` printed: «Прочитано: сессий 3, вызовов 2149, правил 4. Сработало бы доставок: 4» - own-the-tool `direct-call` twice and `row:unrouted` twice, each named with its session file and its character bound. The same rules, the same classifier (route-guard's `decide`, with the counting map thrown away) as the live wiring uses, so the rehearsal and the live run cannot call the same call two different things. `skill-map.test.mjs` test 2 of 3 holds the trace: with `limit: 2` over the machine's transcripts, `~/.pibot/journal/dispatch.jsonl` is byte-identical before and after the replay - a rehearsal writes no live decision - and every firing names its session, skill, trigger, mode and characters.

## 4. The skills the mechanism hands over

- [x] 4.1 The skill that names the owning tool exists and stays true to the table.
      Verify: `tools/agent-skills/own-the-tool/SKILL.md` declares `pibot-trigger: direct-call` and lists, for each row
      of the machine's routing table, the question and the tool that answers it; a test reads the table and the skill
      and fails if a row is in one and not the other - the count of rows matched is in the note.
  - Measured 2026-11-12: `node --test tools/agent-skills/skill-triggers.test.mjs` = 4 tests, 4 pass, 0 fail. The machine's routing table in `tools/agent-rules/AGENTS.md` holds 10 rows and `tools/agent-skills/own-the-tool/SKILL.md` lists 10, and the test fails unless the two sets are equal - read-a-file, search-symbol-or-literal, list-what-is-there, count-something, build-or-test, version-history, the-machine-itself, the-index-tool, shell-glue, unrouted. The skill declares `pibot-trigger: direct-call`, carries a 269-character reminder line for the standing rule (the machine's price for it is 700 for the hint), and prints the escape hatch `# pibot-ignore: <tool> - <why>` next to each row, because a table without a way past it is the thing the reader objected to all day.
- [x] 4.2 The skill that shapes the answer exists and says what the reader asked for.
      Verify: `tools/agent-skills/answer-shape/SKILL.md` declares its trigger, tells the agent to write a draft and
      then fix it, names the three things to look for in the fix, and says plainly that no checker, counter or
      validation of the prose is to be built.
  - Measured 2026-11-12: Test 2 of 4 in the same file, passing. `tools/agent-skills/answer-shape/SKILL.md` declares `pibot-trigger: every-turn` (the answer is shaped before it is written, so the rule is held in front of the run rather than handed over after it) and carries a reminder of 350 characters against the rule's price of 420. It says the first pass is a draft («сначала черновик своими словами»), the second is a re-reading of that draft («второй прогон - перечитывание»), and that the fixed pass is what the reader sees («Читателю уходит правленый вариант»). It names the three things to look for in the reader's own words: иностранный термин там, где есть русское слово; мысль, спрятанная в существительном; предложение с более чем одной мыслью. And it says plainly that no checker, counter or validation of the prose is built («Проверок, счётчиков и валидаций для этого не строят») and points at plain-russian-prose for the full vocabulary instead of copying it here - the reader's words of 2026-11-12: «Достаточно готовить черновик, перед ответом, а потом уже править черновик… делать тут инструмент лишнее».
- [x] 4.3 The skills that were already here declare when they are wanted.
      Verify: `plain-russian-prose`, `openspec-artifact-writing` and `self-review` (the machine's own directory) and
      `log-diagnosis` (the project's) carry a `pibot-trigger` declaration in the repository; after the skills
      installer runs, the three installed copies are byte-identical to their sources - three `cmp` answers - and the
      project skill is read where it lives, so there is no copy of it to compare. `ask-the-master` is not among them
      and no trigger is invented for it: its moment is a decision inside the run, not a situation a boundary can see,
      and the harness rule that forbids asking the reader in prose is what holds it.
  - Measured 2026-11-12: Test 3 of 4, passing. `plain-russian-prose` declares before-answer, `openspec-artifact-writing` declares `path:openspec/changes/**`, `self-review` declares `phrase:(?:разбор|самоанализ)` (the reader's own word «разбор» is the situation), and the project skill `log-diagnosis` declares a phrase over the reader's words about a failure (не работает, лома, ошибк, падает…) - the pattern is asserted to compile. `bash tools/agent-skills/install.sh` reported 3 updated, 4 unchanged, and `cmp` said «same» for each of the three installed copies: plain-russian-prose, self-review, openspec-artifact-writing (plus own-the-tool and answer-shape, also byte-identical). log-diagnosis is read from `.pi/skills` where it lives, so there is no installed copy to compare. Two changes to this row are recorded in the row itself: plain-russian-prose was until today machine-local and was brought into `tools/agent-skills/` so another machine gets it, and `ask-the-master` was replaced by `log-diagnosis` - its moment is a decision inside the run, not a situation a boundary can see, and no trigger was invented to make the row look closed.

## 5. Live, on the machine that runs it

- [x] 5.1 The dispatcher is installed, a process carries it, and the replay is compared with what it really did.
      Verify: `install.sh` reports the new extension and the new skills installed, the installed bytes equal the
      source, the moment is in the effects journal, and `node tools/measure/skill-map.mjs --account` over the window
      after that moment prints the firings, the duplicates and the characters added, against the number of runs it
      read - or says in words that no run of the window carried a firing.
  - Measured 2026-11-12: `bash tools/agent-extensions/install.sh`: "5 installed, 0 updated, 16 unchanged", skill-dispatch installed, "карта машины перегенерирована: /home/brom/.pi/agent/skill-map.md (3368 символов, 2026-11-12T18:24:13.809Z)". `bash tools/agent-skills/install.sh`: "1 file(s) installed, 0 updated, 7 unchanged, into /home/brom/.pi/agent/skills" (machine-rules new). Bytes equal at the paths the installer really writes (my first comparison used wrong paths and said DIFFER - fixed): `~/.pi/agent/extensions/skill-dispatch/index.ts`, `.../skill-dispatch-core.js`, `.../skill-triggers.json` all "одинаковые байты" against HEAD 996469a. The moment is in the effects journal: E28 [restart] "the pibot daemon came back running 25f151c", live from 2026-11-12T17:52:41.170Z, and E29 [new-session] for the later install, live from 18:26:24.639Z. `node tools/measure/skill-map.mjs --account --effect=E28`: "10 строк журнала, прогонов (сессий): 1; окно E28, live from 2026-11-12T17:52:41.170Z: в окне 10, до него 0, без штампа 0" - `session-start skill-map inject` 2 delivered, 0 duplicates, 6846 chars; `direct-call own-the-tool hint` 1 delivered (280 chars) with 7 duplicates refused and 0 over-cap. The window line for the standing reminder is written at agent_end, so this run had not yet added it when the numbers were taken.
  - Correction, same day, written rather than left: the sentence above about the reminder being visible in every turn was not measured - it was the agent's memory of its own window, and the memory was wrong. The live journal carried no line for the standing rule at all, because the reminder's gate was handed the run's `seen` map and refused the rule as a duplicate of its own first append. Fixed, tested (a second request is given the rule again) and recorded in design §9; row 5.2 carries the live numbers of the fixed build.
- [ ] 5.2 `APPEND_SYSTEM.md` goes away, or is installed from the repository, on the reader's named word.
      Verify: either the file is gone and the reading of the journal shows the always-on rules held in the window for
      the whole window without a drift in behaviour, or the file is installed from
      `tools/agent-rules/APPEND_SYSTEM.md` and `install.sh --check` reports it owned. The reader's word, and the
      reading that backs it, are quoted in the row's note.
