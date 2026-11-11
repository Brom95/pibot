# Tasks

## 1. The wait exists and is a number a test can cross

- [x] 1.1 `makeWarming` hands out the in-flight warming for a root (`warm(root)` → promise or `null`), and the call path
      consults it before spawning the CLI. Verify: the wiring test
      `tools/agent-extensions/repo-index.wiring.test.mjs` "a call during a running warm waits and spawns no second
      parse" is green (`node --test tools/agent-extensions/`).
  Measured 2026-11-09: wiring test 'a call during a running warm waits and spawns no second parse' green: while the warmer had not reported, the call had made 0 CLI runs and started no second parse; after it reported, the call answered with 1 run. node --test tools/agent-extensions/: 122 tests, 122 pass, 0 fail. Commit 4be76c4.
- [x] 1.2 The bound arrives as an argument with a 12 000 ms default and a `PIBOT_RIPWIRE_WARM_WAIT_MS` override; no
      package constant sits behind the call under test. Verify: the wiring test "the wait refuses at the bound the test
      gave it" passes a `Milliseconds(1)` bound and refuses, and `grep -n "PIBOT_RIPWIRE_WARM_WAIT_MS"
      tools/agent-extensions/repo-index.ts` names both the read and the default.
  Measured 2026-11-09: wiring test 'the wait refuses at the bound the test gave it' passes warmWaitMs 1 (MILLISECONDS(1)) and refuses with gaveUpOnWarmWait, 0 CLI runs. grep -n PIBOT_RIPWIRE_WARM_WAIT_MS tools/agent-extensions/repo-index.ts names the read and the default at line 129: warmWaitMs: envInt("PIBOT_RIPWIRE_WARM_WAIT_MS", core.DEFAULT_WARM_WAIT_MS); repo-index-core.js:385 holds the 12000 default.
- [x] 1.3 The refusal text names the action, the cache path, the warming pid, the waited time, and that no parse was
      started. Verify: the wiring test "the refusal says what it gave up on" asserts those five parts by name.
  Measured 2026-11-09: wiring test 'the refusal says what it gave up on' asserts the five parts by name: /repo_read outline/, the cache path taken from cache(dir).path, /pid 4242/, /waited \d+ ms/, /no parse was started/i. 36 wiring tests, 36 pass.
- [x] 1.4 Two calls landing during one warming wait on the same child and spawn nothing. Verify: the wiring test
      "concurrent calls share one warming" asserts the spawn counter stayed at 1.
  Measured 2026-11-09: wiring test 'concurrent calls share one warming': a repo_read and a repo_edit land during one warming; the warmer child counter stays 1 and the CLI counter stays 0 until the warming reports. Mutation check: waitForWarm neutered to a no-op fails the five row tests (36 tests, 31 pass), restoring them returns 36/36. Commit 580add3.
- [x] 1.5 A warming that exits nonzero releases the waiters, lets exactly one call answer by its own run saying the
      warming died, and lets a later call start a fresh warming. Verify: the wiring test "a dead warming is told, not
      hidden" asserts the sentence and the second spawn.
  Measured 2026-11-09: wiring test 'a dead warming is told, not hidden': close(1) releases both waiters; the first answer carries 'the background warming (pid 4242, cache ...) died with exit 1' and 'ran the index itself' with exactly 1 CLI run; the second is refused with 'only one call per process may re-run the parse itself'; a later warming.start() spawns again, counter 2.
- [x] 1.6 `core.warmNotice` states the bound the first call honours instead of "no call waits for it". Verify: the
      core test asserting the notice line matches the new sentence, and the old sentence is gone from the module
      (`grep -c "no call waits" tools/agent-extensions/` returns 0).
  Measured 2026-11-09: core test asserts /waits for it up to 12\.0 s/ from warmNotice, and 'up to 1 ms' when the bound arrives as 1; the old sentence is gone - a grep of it over tools/agent-extensions/ returns 0 hits, and the test that pins its absence no longer quotes it. node --test tools/agent-extensions/: 122 tests, 122 pass.

## 2. The suite and the machine agree

- [x] 2.1 The whole extension suite is green and the installer stays idempotent after the change. Verify:
      `node --test tools/agent-extensions/` totals (passes and failures named) and a second
      `bash tools/agent-extensions/install.sh` reporting every file unchanged.
  Measured 2026-11-09: node --test tools/agent-extensions/: 122 tests, 122 pass, 0 fail, 1.73 s. bash tools/agent-extensions/install.sh --extension=repo-index --force -> 'agent extensions: 2 installed, 0 unchanged'; a second bash tools/agent-extensions/install.sh --extension=repo-index -> '0 installed, 2 unchanged' (index.ts, repo-index-core.js).
- [x] 2.2 `NOTES.md` carries the before and after numbers of the first call on a cold cache. Verify:
      `grep -n "first-index-call-waits-for-warm" NOTES.md` names a dated line holding the before number (19 375 ms,
      measured 2026-11-09) and the after number taken from the run that closes this row.
  Measured 2026-11-09: grep -n first-index-call-waits-for-warm NOTES.md names the 2026-11-09 line holding the before number (19 375 ms, a first call that parsed the tree itself) and the after number from this run: 3 411 ms for a first call that waited for its process's own warming (pid 2208055, cache 74f158241a1ea1a.idx rebuilt at 13:09), and the same call with PIBOT_RIPWIRE_WARM=0 - the old shape, parsing itself - at 11 094 ms cold and 454 ms once ripwire's blob store was warm. Live, through the installed extension and the real binary.
- [x] 2.3 `ripwire-verbs` says that the first call of a process may wait up to the bound, and that a refusal naming a
      warming pid means the index is being built, not broken. Verify: `grep -n "warming"
      ~/.pi/agent/skills/ripwire-verbs/SKILL.md` names that sentence in the price section.
  Measured 2026-11-09: grep -n "warming" ~/.pi/agent/skills/ripwire-verbs/SKILL.md names the sentence in the price section (lines 66-70, under "Карта цен"): "the first call of a process does not pay that build alone: repo_read and repo_edit wait for the background warming ... up to a bound of 12 s (PIBOT_RIPWIRE_WARM_WAIT_MS) ... a refusal naming a warming pid means the index is being built, not broken". The same edit repaired a table row that today's cleanup had left below the paragraph it belongs to.
