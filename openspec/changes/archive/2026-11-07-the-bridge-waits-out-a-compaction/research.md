# Research: what a compaction does, measured on pi 1.5.0

pi is the machine's own: `~/.local/bin/pi`, package at `~/.pi/agent/install/releases/1.5.0/node_modules/@earendil-works/pi-coding-agent`. Line numbers are that install. `AGENTS.md` requires this pass before implementation; it was run 2026-11-07 before the proposal was written, and the proposal's claims all come from here.

## 1. The prompt response really does wait for the compaction

- `dist/modes/rpc/rpc-mode.js:298-317` — the `prompt` case starts `session.prompt(...)` immediately but emits the response **only from the `preflightResult` callback**: `preflightResult: (disposition) => { preflightSucceeded = true; output(success(id, "prompt", { disposition })) }`.
- `dist/core/agent-session.js:1649-1700` — `prompt()` reaches that callback after the extension-command check, the compaction-in-progress check, the input handlers, the template expansion, and the model/auth validation. Automatic compaction is part of the run preparation on the way to a response (`:2540-2666`, and the between-turn check documented in `docs/compaction.md:37-39`), so a threshold compaction sits between the prompt and its answer.
- Conclusion: **a missing prompt response during a compaction is pi behaving correctly.** Reading it as a wedged agent is the bridge's own mistake.

## 2. The compaction is visible while it runs

- `agent-session.js:2558` — `compaction_start` is emitted **before** the summarization call (`_runDefaultCompaction` at `:2590`), so the notice arrives before the long silence, not after it.
- `agent-session.js:2627` — success emits `compaction_end` with `{ reason, result: { summary, firstKeptEntryId, tokensBefore, estimatedTokensAfter, usage, details }, aborted: false, willRetry }`.
- `agent-session.js:2640-2650` — the failure path emits `compaction_end` with `result: undefined`, `aborted`, `willRetry: false` and `errorMessage` (worded `Auto-compaction failed: …` or `Context overflow recovery failed: …`).
- `dist/modes/rpc/rpc-mode.js:265-273` — every session event is written to stdout as it happens, from `session.subscribe`, independently of the pending command handler. Node's event loop is not blocked by the awaited summary call, so events keep flowing while the prompt response is still owed.
- `docs/compaction.md:94-98` — a cut or cancelled compaction appends nothing: recovery "appends no compaction", and the success path appends the entry only after the summary returns. So re-sending the prompt to a fresh process re-does the identical summarization work.

## 3. The reader can get out of the wait

- `agent-session.js:1989-1999` — `abort()` calls `abortCompaction()`, and `:2378-2381` — `abortCompaction()` aborts both the manual (`_compactionAbortController`) and the automatic (`_autoCompactionAbortController`) controllers. A cancelled compaction emits `compaction_end` with `aborted: true`.
- `agent-session.js:1666-1668` — a prompt submitted while a **manual** compaction holds `_compactionAbortController` throws: "Cannot submit a prompt while compaction is in progress. Wait for compaction to finish and retry." During an **automatic** compaction a submission is accepted and queued (interactive mode at `dist/modes/interactive/interactive-mode.js:3023-3038` says so in a comment: "Keep editor active; submissions are queued during compaction"). So the bridge must never treat a mid-compaction resend as harmless: for manual compaction it is a rejection, and in both cases it is a wasted prompt.

## 4. pi's own interface does exactly what this change asks for

`dist/modes/interactive/interactive-mode.js:3023-3060`:

- on `compaction_start`: turn the terminal progress bar on (`setProgress(true)`) and show a `CompactionStatusIndicator`; **re-bind Escape to `session.abortCompaction()`** so the reader can cancel;
- on `compaction_end`: progress off, indicator cleared, and the two outcomes separated — `event.aborted` shows "Compaction cancelled"/"Auto-compaction cancelled", a `result` shows what was compacted.

The precedent is the shape this change copies: a start notice that does not claim completion, an end notice that names the outcome, and a cancel that works. In the terminal the cancel is Escape; in the chat it is `/stop`.

## 5. The numbers, measured on this machine

- Trigger: `contextTokens > contextWindow - reserveTokens` (`docs/compaction.md:29-31`). The chat's session `01a1b08e-c9da-730f-8793-aa2f1e7ed0a3` carried 135 415 tokens against 262144 − 127144 = **135 000** — over by 415 tokens.
- Duration: the bridge's own cycle is 2–5 minutes end to end (report timestamps 22:16:45 → 22:21:56 → 22:24:42 → 22:28:09, and each of those is one cut-off compaction plus a process replacement plus a resend). The control figure comes from the console session the Master ran against the same model without a bridge: its compaction entries are 2 min 18 s and 2 min 39 s apart. **Minutes, not seconds, and always longer than the 120 s ceiling.**
- Waste per cycle: one summarization call over a ~135k-token context on `strata/qwen3.8-flash-next-unsloth-ud-iq3_xxs` at `http://127.0.0.1:8080/v1`, discarded because the entry is appended only on success. Five cycles means five to ten summarizations of the same context, none kept.
- What ended the live incident: `/new` at 06:21:21 on 2026-11-07. A fresh session is under the threshold, so the next prompt reached preflight: `agent_settled` at 06:22:28 and again at 06:31:13. The chat works now; nothing about the shape changed.

## 6. Telegram's published limits (for the follow-up notice)

`core.telegram.org/bots/faq` (retrieved 2026-11-07): in a single chat, avoid sending more than **one message per second**; ~30 messages per second across all chats. The follow-up report this change adds is one silent message every three minutes — three orders of magnitude inside the per-chat figure, so no coalescing or edit trickery is needed, and the existing silent-report delivery stays untouched.

## 7. The settings retune, and why it is not the fix

`~/.pi/agent/settings.json`, `compaction` block: `reserveTokens` 127144 → **90000**, `keepRecentTokens` 4000 → **20000**, backup written first at `~/.pi/agent/settings.json.pibot-bak-20261107-061827`. The new threshold is 262144 − 90000 = **172144** tokens, so the session that was stuck at 135 415 is now 37k tokens under the trigger, and `keepRecentTokens: 4000` (a quarter of the documented default 20k) meant every compaction threw away almost the whole context for nothing. This reduces how often the bridge meets a compaction. It says nothing about what happens when one arrives — which is the point of the change.
