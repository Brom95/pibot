# Tasks

The reader's decision of 2026-11-27 replaced this change's two options with a third: a file the extension inserts
and re-reads at every run. What is left for the bridge is the record and the reading.

## 1. The machine stops pretending it installs a rules file

- [x] 1.1 The install record keeps no line for a rules file whose source checkout is gone
  Verify: the guard over the agent environment refuses while the stale rules-file line stands in the install record, and passes once it is taken out
  Measured 2026-11-27: Red first, in words the run printed: "the machine's install record keeps a line whose source checkout is gone: /home/brom/.pi/agent/AGENTS.md\t3664e9f24572f49168c21ee399ec028041aae83a1ccc24568872b3c72d69357e\t/media/brom/storage/Projects/personal/pibot/tools/agent-rules/AGENTS.md" (actual that one line, expected []). The fixture half passed already, so the prune was doing its work on a scratch machine. Green: PIBOT_PRUNE_RECORD_ONLY=1 bash tools/agent-environment/agent-env.sh install answered "pruned install record: /home/brom/.pi/agent/AGENTS.md (source gone: /media/brom/storage/Projects/personal/pibot/tools/agent-rules/AGENTS.md)" and "install record at /home/brom/.pi/agent/.installed-record: 0 line(s) kept"; node --test tools/agent-environment/installer.test.mjs then answered pass 8, fail 0.
- [x] 1.2 The agent surface reading counts no gone source for a rules file
  Verify: the installed-surface reading names no rules file part and answers a gone-source count of zero; the test fails while a rules file is counted
  Measured 2026-11-27: Red first: the new test failed on the first run of node --test tools/agent-extensions/installer.test.mjs (tests 25, pass 23, fail 1) while the record line with the gone source stood. Green after the prune of row 1.1: "the installed-surface reading reads a record with no gone source and names no agent-home rules file (1.2)" passed in 11245 ms (it starts a pi process to read the loadout), suite answered pass 24, fail 0, skipped 1. The skipped one is the pre-existing loader test, opened as row 1.3 rather than left quietly skipping.
- [ ] 1.3 The loader test that skips on every run of this machine is repointed at the pi this machine actually runs
  Verify: the test runs on this machine and answers pass or fail, never skipped; the check fails while it reports skipped