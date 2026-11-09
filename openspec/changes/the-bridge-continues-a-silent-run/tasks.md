# Tasks

## 1. The core decides, in words, from the text alone

- [ ] 1.1 `silentEnding(text, toolNames)` answers not silent for an ordinary answer and names the reason
      (empty, harness line, written-out call) otherwise; the wording for the second silence names the tools the
      run last used. Verify: `node --test tools/agent-extensions/run-guard-core.test.js` green; the harness-line
      case quotes the same prefix the bridge matches at internal/agent/pi/protocol.go:432, and the reader-facing
      wording asserts it carries no resend request.
- [ ] 1.2 One retry per settle chain, held as an argument (attempts so far) and never as a package variable: the
      first silence asks for an injection, the second does not. Verify: named tests counting 1 and 0 injections.

## 2. The glue injects once and never mounts a terminal

- [ ] 2.1 An `agent_settled` handler injects exactly one `sendUserMessage` for a silent ending and zero for an
      ordinary answer. Verify: `run-guard.wiring.test.mjs` with a fake pi/ctx recording the calls; counts asserted;
      nothing reaches a dialog or a terminal.
- [ ] 2.2 A written-out tool call is caught even when the harness line is absent. Verify: a named wiring test whose
      final text is the "<invoke" form, asserting one injection with the reason recorded.

## 3. Installed, loaded, verified

- [ ] 3.1 `install.sh` installs `run-guard.ts -> run-guard/index.ts` and its core, and stays idempotent. Verify:
      `node --test tools/agent-extensions/installer.test.mjs` green, the counts quoted from the run.
- [ ] 3.2 The installed entry point loads through pi's own loader. Verify: the loader test in installer.test.mjs
      imports `<dest>/run-guard/index.ts` with jiti and asserts the handler it subscribes.
- [ ] 3.3 Gate and service: `node --test tools/agent-extensions/` counts quoted; the restart, `is-active` and the
      journal line of the new start quoted.
