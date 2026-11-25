# Proposal

## Why

`tools/agent-extensions/written-call-pi-runner.test.mjs` does not test this repository. It imports pi's private
files (`dist/core/extensions/loader.js`, `dist/core/extensions/runner.js`) and drives them, to prove that pi's
own loader registers a handler and that pi's own runner dispatches a boundary. The same behaviour is already
guarded by `tools/agent-extensions/written-call-boundary.test.mjs` (row 1.1 of unexecuted-calls-are-carried-back-in-
the-run), which asks the turn boundary through a fixture and the documented message shape - and the behaviour
itself stands as a spec requirement: `run-interruption`, «A codemode-only run answers a written call before its
reader hears».

On this machine the probe is dead weight and a standing failure. Measured 2026-11-25:
«Error: ENOENT: no such file or directory, open '/home/brom/.pi/agent/install/current-version'» at
written-call-pi-runner.test.mjs:18 - the probe composes a managed-install layout by hand, while pi here runs
through bun (`command -v pi` is /home/brom/.bun/bin/pi, real target under
/home/brom/.bun/install/global/node_modules/@earendil-works/pi-coding-agent, `PI_MANAGED_INSTALL_ROOT` unset).
The extension suite carries 1 failure because of it.

The reader's word of 2026-11-25: «этот тест вообще не нужен».

## What Changes

- The probe file is removed. Nothing replaces it: the behaviour keeps its spec requirement and its fixture guard.
- The record says why, so the probe is not written again by a run that remembers the finding and not the ruling.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. No requirement changes: the requirement the probe was written under (`run-interruption`) keeps its other
guard, and no capability states that a measure must read the harness's private files.

## Impact

- `tools/agent-extensions/written-call-pi-runner.test.mjs` - removed.
- `tools/agent-extensions/written-call-boundary.test.mjs` - the guard that stays, untouched.
- `BACKLOG.md` - the record replaces the open item about the harness reading.