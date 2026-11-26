# the-translation-requirements-move-to-their-own-root

## Why

Four requirements in this repository's `telegram-bridge` capability state the contract of a service another
repository runs: `The translator keeps its own settings file`, `The reader names the tools whose output the
translator translates`, `A long answer is translated in pieces along its prose boundaries` and `The bridge sets no
time limit of its own` (lines 3156, 3165, 3198 and 3217 of `openspec/specs/telegram-bridge/spec.md`, read
2026-11-26). Their text was copied byte-for-byte into the service's own root by
`the-translation-service-keeps-its-own-specs` in `pi-translator`, which writes the new capability
`translation-service` there. A requirement standing in two roots has two owners, and the first fix to one leaves
the other stale - the arrangement `an-extension-writes-its-own-openspec-change` set out to end.

## What Changes

- The four requirements are removed from this repository's `telegram-bridge` capability, each with a Reason and a
  Migration naming `translation-service` in the `pi-translator` root.
- Nothing else moves. The bridge keeps the transport it owns - prose reaching the agent in English, the answer
  reaching the reader in his language, the translator asked for prose and questions only, code and tool names
  surviving the round trip, the fallback when the service is not there, the translated question message - and
  keeps `The runtime configuration file has one authority`, which already refuses to write translator settings
  into the bridge's runtime document and moves a stale section out once.
- No code changes here. `internal/translate` keeps cutting and stitching the pieces and `internal/config` keeps
  reading the translator settings from the translator's own file (`pibot-translator.json`); the tests that guard
  them keep guarding them.

## Capabilities

### New Capabilities

None. The behaviour these requirements state is written down in the service's own root, not here.

### Modified Capabilities

- `telegram-bridge`: four requirements about the translation service are removed; what remains is the bridge's
  own side of the round trip.

## Impact

- `openspec/specs/telegram-bridge/spec.md` loses four requirements and eight scenarios when this change is
  archived.
- The order of the two archives is fixed by `the-translation-service-keeps-its-own-specs` (design decision 4):
  that change is archived first, so the behaviour arrives in the service's root before it leaves this one.
- No path, setting or unit changes; no test changes.
