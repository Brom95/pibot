# Tasks

## 1. The record names the file the installer generates

- [x] 1.1 The installer marks the record line of the file it generates
  Verify: a new case in tools/agent-extensions/installer.test.mjs runs the installer against a scratch package directory and reads the record line it left for package.json: the case fails first - the line carries three fields and no marker - and passes when a fourth field names the line generated.
  Measured 2026-11-26: Red first, in words the run printed (tools/agent-extensions/installer.test.mjs:644): "AssertionError: the record line of the file this installer generates carries no marker, so the map reads field three as its source and compares a JSON manifest against a shell script: [\"/tmp/pibot-ext-dest-qy1Nci/packages/pibot-agent/package.json\",\"572bfdf8f8a976e4fa7cc87adf00a6187d9c24c4b0fa9c7a5430bb83dd8ec4f2\",\"/media/brom/storage/Projects/personal/pibot/tools/agent-extensions/install.sh\"]" with "actual: undefined, expected: \"generated\"" and "1 fail" - the record line carried three fields. After the change: `bun test --timeout 30000 tools/agent-extensions/installer.test.mjs -t "the record names the manifest"` prints "1 pass / 0 fail", the fourth field reading generated while the line of the copied units/workbench/index.ts still carries three fields (the row's last assertion).

- [x] 1.2 The installer's own check keeps agreeing with the manifest it wrote
  Verify: bun test --timeout 30000 tools/agent-extensions/installer.test.mjs passes with its counts printed after the marker is written, so --check still compares the manifest against the manifest and calls it the same.
  Measured 2026-11-26: A check that answered, quoted from the run: a scratch install (`./tools/agent-extensions/install.sh --dest <tmp>/packages/pibot-agent`) leaves a record whose manifest line reads `fields=4 marker=[generated]` while the lines of the copied files read `copied fields=3`, and the same installer's own check still prints "agent extensions check: 8 same, 0 differ, 0 missing - 8 declarations -> <tmp>/packages/pibot-agent" - the marker changed nothing about what --check compares. Suite: `bun test --timeout 30000 tools/agent-extensions/installer.test.mjs` prints "21 pass / 1 skip / 0 fail" (the skip is the pi module-loader case, skipped on this machine).

## 2. The map answers a generated line as generated

- [ ] 2.1 The map reads the marker and answers a generated line as generated
  Verify: a case in tools/agent-extensions/surface-provenance.test.mjs puts a record line marked generated whose installed bytes match the digest on that line; it fails first with the answer reading differs for it, and passes reading generated, with the surface count line carrying generated 1 and differs 0.

- [ ] 2.2 A generated file touched after install is named as edited after install
  Verify: a second case in the same file writes other bytes over the generated destination; it fails first (the answer calls it differs and nothing else), and passes with the line named generated, edited after install and carried under that name in the counts.

- [ ] 2.3 A record line with no marker keeps its comparison and says it carries no marker
  Verify: a case over a three-field record line fails first - the answer says nothing about a missing marker - and passes when the map's lines name that fact, while the statuses that line already had keep their words.

## 3. The machine re-read, and the record kept

- [ ] 3.1 The door's description names the state a session can meet
  Verify: the agent_surface description carries the word generated, and the bound over the door text is re-taken: bun test --timeout 30000 tools/agent-extensions/tool-surface-budget.test.mjs prints its counts with 0 fail, with the door's character count quoted before and after.
- [ ] 3.2 The machine is re-installed and the map is read again
  Verify: Not a test - a live read. Quote agent_surface action=map after running ./tools/agent-extensions/install.sh from the repository root: the extension-files line reads generated 1 and differs 0 where it read differs 1 before.
- [ ] 3.3 The suites stand green and the backlog records the finding closed
  Verify: bun test --timeout 30000 tools/agent-extensions/ tools/agent-measure/ tools/agent-skills/ prints its pass count with 0 fail, and BACKLOG.md item 3 of "what waits on the reader's word" carries the closed line quoting the map answer it was closed on.