## 1. The reading that says what each engine answers

- [x] 1.1 A hand instrument prints, per engine, what this network answers
  Verify: node --test over the instrument's own test file answers `fail 0`; then the instrument run over the installed package prints duckduckgo and startpage with a zero count and the error their sweep raised, and yandex with a non-zero count and its milliseconds
  Measured 2026-11-17: Red first, for the reason the row names: the first run of `node --test tools/measure/web-engine-sweep.test.mjs` died with `Error [ERR_MODULE_NOT_FOUND]: Cannot find module .../tools/measure/web-engine-sweep.mjs` (tests 1, fail 1) before the tool existed, and the second red run died with `SyntaxError: The requested module './web-engine-sweep.mjs' does not provide an export named 'mergeReadings'` (tests 1, fail 1) naming the merge the row had to fix. After the tool: that file answers tests 7, pass 7, fail 0, and the whole `tools/measure/` directory answers tests 18, pass 18, fail 0. The instrument run over the installed package (pi-unsloth-webtools 0.11.0, copied to /tmp/pibot-web-sweep-5P2X32/pkg) printed the sweep the door runs: `yandex 5 478 200 11832 0 answered -`, `duckduckgo 0 2335 200 34646 0 empty-page EmptySweepError`, `startpage 0 616 200 22085 2 challenge EmptySweepError`. Two runs of the same instrument minutes apart show DuckDuckGo changing shape: 202 / 14231 bytes / 47 block-lines at 17:40, and 200 / 34646 bytes / 0 block-lines at 17:42 - both end in the same EmptySweepError, which is why the row carries both readings. The merge the new test pins was a real defect found while running the tool: a plain Object.assign folded the probe's zeros over the sweep and printed `yandex 0` for a sweep that returned five results, and hid EmptySweepError behind the probe's null. Commit 30dec9d.

## 2. The machine's search answers again

- [ ] 2.1 The machine declares the engine set instead of inheriting the dead defaults
  Verify: web_search asked in the reader's chat answers with titles and URLs rather than the sentence `No results found.`; reading the agent settings file shows the key unslothWebTools.engines with yandex first; and the backup named in this row's note exists on disk

- [ ] 2.2 A dated note carries the engine reach table and the routes already closed
  Verify: a measurement rather than a test: the note prints one row per engine with the status code, the body size and the block-word count measured on this machine, and names each rejected alternative with the signal it gave

## 3. The rule that keeps an empty search honest

- [ ] 3.1 The research-step rule says an empty search answer is not an empty internet
  Verify: grep counts the added sentence once in tools/agent-rules/AGENTS.md and once in the installed copy, and the installer's check answers `same` for the rules file after the re-copy
