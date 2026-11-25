# Tasks

## 1. One package directory, one layout

- [x] 1.1 The installer writes each unit inside one package directory instead of loose under the harness's extension directory
  Verify: installer.test.mjs case runs install.sh --dest into a scratch destination and reads the package tree: packages/pibot-agent/extensions/workbench/index.ts and packages/pibot-agent/extensions/pibot-integration/index.ts present with unit-support-core.js beside each, and nothing written at the destination's extensions directory; read it fail first against today's installer, which writes <dest>/workbench/index.ts and leaves <dest>/extensions populated.
  Measured 2026-11-25: Red first, in the words it printed (file tools/agent-extensions/installer.test.mjs, command `node --test tools/agent-extensions/installer.test.mjs`, tree before this row): ✖ both units are installed inside one package directory, not loose under the extensions directory — AssertionError [ERR_ASSERTION]: the installer wrote no package directory at /tmp/pibot-ext-dest-Fgzfaa/packages/pibot-agent: installed /tmp/pibot-ext-dest-Fgzfaa/workbench/index.ts ... (17 tests, 15 pass, 1 fail, 1 skipped). What the row settled while working: --dest names the package directory itself (default ${PI_CONFIG_DIR:-$HOME/.pi/agent}/packages/pibot-agent, units/<unit>/index.ts inside it), and the directory pi discovers extensions in is named separately (--extensions-dir, default extensions two levels above the package) so a scratch test never sweeps the machine's real install. Green: 17 tests, 16 pass, 0 fail, 1 skipped — the skip is the loader case, 'no installed pi release carries jiti, so the loader cannot be exercised here'. Whole extensions suite (`node --test tools/agent-extensions/*.test.js tools/agent-extensions/*.test.mjs`): 373 tests, 371 pass, 1 fail, 1 skipped; the one failure is tools/agent-extensions/written-call-pi-runner.test.mjs, which fails identically against the tree before this row (git stash push -u, same command: ENOENT: no such file or directory, open '/home/brom/.pi/agent/install/current-version'; git stash pop restored) — a machine fact about where this pi release sits, not a result of this row.

- [ ] 1.2 The package carries a manifest naming each unit's entry point, and no module file stands loose at its extensions root
  Verify: the same test reads packages/pibot-agent/package.json and asserts its pi manifest names exactly the two unit entry points and names no core module file as an extension; read it fail first, where the installer writes no manifest at all.

## 2. Declared where the harness keeps its packages

- [ ] 2.1 The installer asks the harness that runs sessions to declare the package, through a binary a test can fake
  Verify: installer.test.mjs case runs the installer with PIBOT_PI_BIN pointed at a fake that records its argv: the record shows one install call naming the package directory, and a second installer run over the same destination records no second declaration call. Read it fail first: today the installer calls no pi binary at all.

- [ ] 2.2 The unit directories this installer wrote under the harness's extension directory are removed, and one it did not write is left and named
  Verify: installer.test.mjs case pre-creates <dest>/extensions/workbench holding the bytes an earlier install wrote plus a foreign directory at the same place: after the install the first is gone, the foreign directory stands with its bytes unchanged, and the answer names it as not this installer's. Read it fail first, where both directories survive.

## 3. The check answers the declaration

- [ ] 3.1 The installer's check answers the declaration beside the per-file lines it already answers
  Verify: installer.test.mjs case runs install.sh --check twice over the same destination against a fake harness that names the package once and omits it once: the first run exits 0 and prints the declared line, the second exits non-zero naming the package as not declared. Read it fail first: today --check answers files only.

- [ ] 3.2 The install record beside the package names every installed file and the source it came from
  Verify: the test reads the record at the package destination and asserts one source=destination line for each entry point, each copied core module and the manifest, and tools/agent-extensions/surface-provenance.test.mjs keeps answering its installed-file to source map against it; read it fail first, where the record still stands at the extensions directory.

## 4. What the installed machine says

- [ ] 4.1 On this machine the harness's own package listing names the surface after the installer runs
  Verify: Not a test - a reading of the installed machine: pi list run over this machine after the installer names the pibot-agent package, and the evidence quotes the entry count before it (3, measured 2026-11-23) and after it.
- [ ] 4.2 A fresh session on the installed machine runs the doors it ran before the move, with none named twice
  Verify: Not a test - a reading quoted from the machine: agent_surface action=counts answers the registered and declared door counts for a session started after the installer, and those numbers match the ones taken before it with no door named twice.
- [ ] 4.3 The documents that name the installed layout name the package
  Verify: A document read: ARCHITECTURE.md, the installer's usage text and the header comment of each extension source name the package directory and the retirement of the loose unit directories; the evidence quotes the grep lines over those files and the installer's --help output.