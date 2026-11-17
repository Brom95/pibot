## Why

Every «web_search» on this machine answers «No results found.» while «web_fetch» works: a research step looks like it searched the internet and found nothing. The cause was read by running the installed extension's own sweep code (the installed «pi-unsloth-webtools» files, copied out of node_modules because Node refuses type-stripping there) with one query per engine, five runs for the mixed case. The two engines the extension sweeps by default both come back empty: «duckduckgo» raised EmptySweepError after 1 486 ms, «startpage» after 918 ms. The engine the extension ships opt-in, «yandex», returned 5 real results in 1 131 ms, and a mixed list «["yandex","duckduckgo","startpage"]» returned 5 results in all 5 runs, 475–1 061 ms each. The defaults are hardcoded at engines.ts:913 as «["duckduckgo","startpage"]».

Why those two are empty is visible from the same machine in the same minute: DuckDuckGo's HTML endpoint answers HTTP 202 with its anti-bot challenge page (14 252 bytes, 47 lines matching anomaly/challenge), «lite.duckduckgo.com» answers the same 202 challenge, Startpage answers 200 with a page carrying no result markers, mojeek answers 200 with a captcha page, ecosia 403 «not a robot», brave 429, yahoo no connection at all, google CSE without a key 403. Only the DuckDuckGo Instant Answer API answered cleanly (200, 1 252 bytes, RelatedTopics present), and it is not a web index.

The sentence «No results found.» is what a dead sweep sounds like, and it is the same sentence a genuinely empty query produces: the answer names no engine and no response code. So a research step on this machine silently becomes a step that searched nothing.

## What Changes

- The machine stops inheriting a pair of defaults that this network bot-walls and declares the set it sweeps: the key «unslothWebTools.engines» in the agent's own «settings.json», set to «["yandex","duckduckgo","startpage"]». Measured: 5 results in 5/5 runs at 475–1 061 ms. The third-party extension's code is not forked — it is configured through the key its own settings code reads.
- A hand instrument in the repository answers, per engine, what this network says back: result count, time, and the HTTP signal seen. One reading, so the next outage is measured in seconds rather than rediscovered by hand.
- A dated research note beside this change carries the reach table measured here (status code, body size, marker count per engine) and the two alternatives that were considered and rejected with those numbers: an own extension built on DuckDuckGo (its own endpoints answer this IP with a challenge), and the other public engines (captcha, 403, 429, no connection).
- The machine's rules gain one sentence in the research-step rule: an empty search answer is not evidence that the internet is empty; the evidence for a search row names the engine swept and the code or error seen.

## Capabilities

### New Capabilities
- «machine-web-access»: what this machine can search and fetch on the public web, which engines it sweeps, and what its answer must say when an engine returns nothing.

### Modified Capabilities
None.

## Impact

- The reader's own «~/.pi/agent/settings.json» gains one key. The file is copied aside before the edit, and the path of the backup goes into the change's note.
- One new hand tool under «tools/measure/», and one test file beside it.
- No change to the bridge's Go, and no change to the installed third-party extension's code: the fix is configuration plus a reading instrument.
- Out of scope: replacing «pi-unsloth-webtools» with a project extension; any route to DuckDuckGo results from this network (measured blocked); paid or keyed search APIs (a Brave or SearXNG key is the reader's to obtain, and the note records what they would cost in configuration only).
