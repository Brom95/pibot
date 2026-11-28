# Proposal

## Why

The reader cancelled the translator on 2026-11-28 and asked for it removed from the codebase. The machine side is already done: the translation service is stopped, its unit file is removed, the installed package copy is gone, and the translator repository no longer stands under the project root (it was moved to /home/brom/archive/pi-translator-2026-11-28, where it can be restored or deleted). What remains is the bridge itself: its runtime configuration still carries a `translator` section, its own packages still ask for translations in both directions, and its specification still carries six requirements that describe a translator as part of the system. A spec that describes a thing the machine no longer has is a defect the next run would inherit.

## What Changes

- The bridge no longer translates: the prose a reader sends reaches the agent exactly as he wrote it, and the answer the agent produced is what is posted. Questions the bridge puts to the reader travel the same way.
- The runtime configuration loses its `translator` section. A file that still carries one is reported as holding an unknown section, not migrated to a file of a service that no longer exists.
- The bridge's settings surface stops offering translator budgets and reader-language choices tied to a translator.
- Six requirements leave the bridge's specification and one is rewritten without the translator sentences. The reader-language behaviour that does not depend on a translator - what language the chat is conducted in - stays where it never named one.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `layer-boundaries`: the requirement `Every arrow a package may cross is stated in this spec` loses its row for `internal/translate`, and the row for `internal/ui/telegram` no longer names that import.
- `telegram-bridge`: six requirements are removed - the prose reaching the agent in English, the answer reaching the reader in his language, the translator being applied to prose and questions only, code surviving the round trip, a translator that is not there, and a question reaching the reader in his language. `The runtime configuration file has one authority` is modified: it no longer treats a translator's settings as a configuration of their own, and the scenario that moved them out of the bridge's file is gone.

## Impact

- `internal/config`, `internal/agent`, `internal/agent/pi`, `internal/app`, `internal/manager`, `internal/contract` and their tests - the wiring that calls a translation service and the settings that configure it.
- The deployment's runtime file: its `translator` section goes, and a stale one is reported rather than honoured.
- The machine: the user service and the installed package are already removed; the weights of the translation model stand at /home/brom/Models/hy-mt3 until the reader says otherwise.
- Nothing in pi-workbench or the harness's tool surface is involved: the translator's tool was already unregistered from what a run is offered.
