# Tasks

## 1. The wait exists and is a number a test can cross

- [ ] 1.1 `makeWarming` hands out the in-flight warming for a root (`warm(root)` → promise or `null`), and the call path
      consults it before spawning the CLI. Verify: the wiring test
      `tools/agent-extensions/repo-index.wiring.test.mjs` "a call during a running warm waits and spawns no second
      parse" is green (`node --test tools/agent-extensions/`).
- [ ] 1.2 The bound arrives as an argument with a 12 000 ms default and a `PIBOT_RIPWIRE_WARM_WAIT_MS` override; no
      package constant sits behind the call under test. Verify: the wiring test "the wait refuses at the bound the test
      gave it" passes a `Milliseconds(1)` bound and refuses, and `grep -n "PIBOT_RIPWIRE_WARM_WAIT_MS"
      tools/agent-extensions/repo-index.ts` names both the read and the default.
- [ ] 1.3 The refusal text names the action, the cache path, the warming pid, the waited time, and that no parse was
      started. Verify: the wiring test "the refusal says what it gave up on" asserts those five parts by name.
- [ ] 1.4 Two calls landing during one warming wait on the same child and spawn nothing. Verify: the wiring test
      "concurrent calls share one warming" asserts the spawn counter stayed at 1.
- [ ] 1.5 A warming that exits nonzero releases the waiters, lets exactly one call answer by its own run saying the
      warming died, and lets a later call start a fresh warming. Verify: the wiring test "a dead warming is told, not
      hidden" asserts the sentence and the second spawn.
- [ ] 1.6 `core.warmNotice` states the bound the first call honours instead of "no call waits for it". Verify: the
      core test asserting the notice line matches the new sentence, and the old sentence is gone from the module
      (`grep -c "no call waits" tools/agent-extensions/` returns 0).

## 2. The suite and the machine agree

- [ ] 2.1 The whole extension suite is green and the installer stays idempotent after the change. Verify:
      `node --test tools/agent-extensions/` totals (passes and failures named) and a second
      `bash tools/agent-extensions/install.sh` reporting every file unchanged.
- [ ] 2.2 `NOTES.md` carries the before and after numbers of the first call on a cold cache. Verify:
      `grep -n "first-index-call-waits-for-warm" NOTES.md` names a dated line holding the before number (19 375 ms,
      measured 2026-11-09) and the after number taken from the run that closes this row.
- [ ] 2.3 `ripwire-verbs` says that the first call of a process may wait up to the bound, and that a refusal naming a
      warming pid means the index is being built, not broken. Verify: `grep -n "warming"
      ~/.pi/agent/skills/ripwire-verbs/SKILL.md` names that sentence in the price section.
