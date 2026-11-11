# Proposal

## Why

The first question about the code costs 19 375 ms and a grep costs 210 ms, so the agent stops asking the index.
Measured on this repository on 2026-11-09: the same `repo_read orientation` task answered in **19 375 ms** on a cold
cache (the call built the 8.8 MB cache itself and its own note admitted crossing the tool's 10 s bound), in **391 ms**
minutes later on the warm cache, while `grep -rIl` over the whole tree costs **210 ms**. The tool's own comment says why
the first caller pays: `makeWarming` starts the parse in the background and "nothing awaits it and nothing blocks on
it: a call that arrives while it runs is answered by its own run of the CLI". Under a run cut that this week landed at
15-25 s, an agent that fears losing a run reaches for the 0.2 s answer. The journal agrees: over 14 hours the bridge
made 331 `bash` and 277 `codemode` calls against 16 `repo_read` and 3 `repo_edit`, and in the last three hours of that
window the only `repo_read` calls were the two that measured this paragraph.

## What Changes

- A call that lands while its root is being warmed **waits for that warming** up to a bound, then answers from the
  warmed cache. It never starts a second parse of the same tree.
- Past the bound the call **refuses** and says what it gave up on: the cache path, the warming process id, the time it
  waited, and the fact that it did not start a parse. The refusal is the point, not a failure: a second parse would
  double the cost and still lose the run.
- The bound is an argument with a default and an environment override, so a test crosses it in milliseconds (the
  machine rule about wall clocks; the bridge's `Manager.agentWait`/`setAgentWait` is the existing shape).
- The one line the process prints about its warming stops saying "no call waits for it", because that becomes false.
- A warming that dies is noticed: the waiters are released, at most one call runs its own parse and says the warming
  died, and a later call starts a fresh warming.

**Non-breaking**: same tools, same verbs, same cache format, nothing ripwire-side changes.

## Capabilities

### Modified Capabilities

- `repo-index-tooling`: the requirement "The first question finds a warm index" changes. It today promises that a call
  landing during the warming "is answered by its own run of the CLI and nothing waits for the warming" — the exact
  behaviour this change removes.

## Impact

- `tools/agent-extensions/repo-index.ts` — `makeWarming` grows an awaitable handle; the call path awaits it (bounded)
  before spawning the CLI; new refusal text.
- `tools/agent-extensions/repo-index-core.js` — `warmNotice` wording, and the refusal text if the core owns it.
- `tools/agent-extensions/repo-index.wiring.test.mjs`, `repo-index-core.test.js` — the new assertions, all with a fake
  child whose exit the test drives.
- `~/.pi/agent/skills/ripwire-verbs/SKILL.md` — the price map gains the truth that the first call of a process may
  wait up to the bound, and that a refusal means "warming in flight", not "the index is broken".
- `NOTES.md` — the before/after numbers.
- Untouched: ripwire binary, cache format, the verb set, the Go bridge, the drain constants.
