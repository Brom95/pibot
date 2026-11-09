# Design

## Context

`makeWarming` (repo-index.ts:172) starts one background `ripwire` per root at activation, with `stdio: "ignore"` and
`unref()`, and the call path never looks at it: the comment states "nothing awaits it and nothing blocks on it". The
measured cost of that promise (2026-11-09): first call 19 375 ms, the same call warm 391 ms, `grep -rIl` 210 ms; 16
`repo_read` calls against 331 `bash` calls in 14 hours. The parse itself is not the target of this change — the second
parse is: the warming and the call that arrives during it build the same index twice.

Constraints: a run dies at 15-25 s under a restart (measured three times this week), the daemon's drain is 120 s with
`TimeoutStopSec=180`, a wall-clock wait may not appear in any test, and an index warmer must not outlive the process
that started it (requirement above, and the reason there is no `detached`).

## Goals / Non-Goals

**Goals:**

- One parse per root per cold period, whoever asked for it.
- A first call answers from the warm cache, or refuses with something the agent can act on — never silently pays twice.
- The wait bounded below the shortest run cut observed, so the refusal still reaches the agent inside the run.

**Non-Goals:**

- Making ripwire's parse faster, or changing the cache format.
- A systemd timer or any warming that runs when nobody asked a question.
- Making the agent prefer the index by rule text: the rule already exists, the price is what moved.

## Decisions

**D1 — the warming becomes a promise the call path can await.** `makeWarming.start(root)` keeps the child (today it is
dropped after `unref`) and hands out `warm(root)` returning the in-flight promise or `null`. The call path checks it
before spawning the CLI. Chosen over "warm synchronously at activation" (that would block activation for tens of
seconds on a machine running a local model) and over "call the CLI with a lock" (a lock does not help: the second
process would still have to wait or re-parse, and it cannot be cancelled by our drain).

**D2 — the bound is an argument: default 12 000 ms, `PIBOT_RIPWIRE_WARM_WAIT_MS` overrides.** 12 s sits below the
shortest run cut observed (15 s) and above the usual case (activation happens seconds before the first question, and
the parse took 19 s on a tree this size, so most first calls finish just past the point where today's caller would have
re-parsed). A production constant behind the call would be unmockable — the repository rule says such a bound arrives
as an argument (`agentpi.AwaitingBound` / `setAgentWait` in the bridge).

**D3 — the refusal is a real answer.** It names the action, the cache path, the warmer pid, the wait it gave up on, and
that no parse was started; then it suggests the two honest moves (ask again in a moment, or answer the question by
reading). Chosen over "run it anyway after the bound": that is today's cost with an extra 12 s on top.

**D4 — concurrent calls share one wait.** Today `started` already prevents a second warmer per root; the same handle
carries the waiters, so two calls landing during a warm both await the same child and spawn nothing.

**D5 — a dead warming is told, not hidden.** On a nonzero exit the waiters are released; at most one call proceeds with
its own run (correctness over cost: the tree still has to be answerable) and says the warming died; the `started` entry
is cleared so the next call may start a fresh warming. Chosen over "refuse until the process restarts".

**D6 — the notice follows the truth.** `warmNotice` stops claiming "no call waits for it"; it names the bound the
first call will honour. The wiring test that asserts the old sentence is updated in the same row, not after it.

## Risks / Trade-offs

- **A first call can now block up to 12 s.** Accepted: the same call blocks 19 s today, and the refusal returns the
  agent to a usable answer at the bound instead of at the end of the parse. The bound is one environment variable
  away from zero for anyone who wants today's behaviour without turning warming off.
- **A warm that dies mid-parse leaves a half-built cache.** ripwire writes the cache itself; our rule is to tell the
  agent the warming died and let one call through, not to guess about the artifact. If a partial cache were readable,
  the next call's answer would be wrong — that is the risk to watch, and the reason D5 insists on the sentence.
- **Tests could start sleeping on the fake child.** The fake drives `close` when the test says so; a test that wants a
  refusal holds the child open past a millisecond bound and never waits on the real clock.
