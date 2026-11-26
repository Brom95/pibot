# Proposal

## Why

The first run of the check this repository now tests (node tools/agent-measure/openspec-work-check.mjs, 2026-11-26)
answers over the archive: «STATE: finished 177, work in progress 2, backlog 6, failures 3 - open rows 222» and names
the three: 2026-11-05-blackhole-config-tuner-measured-on-the-model (17 of 23, 6 open), 2026-11-09-user-ask-asks-the-reader
(0 of 10 closed), 2026-11-15-layered-module-architecture (109 of 110, 1 open). Archived work is closed work by this
repository's own rule, and 14 withdrawn archives carry their open rows honestly under the withdrawn name - these three
are not withdrawn, so either they were archived mid-work or the rows mean something else.

## What Changes

- Each of the three is read: closed with the evidence it lacks, renamed as withdrawn, or named in the archive's answer
  as work the project stopped on purpose.
- The archive answer says what an open row in an archived change means, so the check cannot mistake history for damage.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-tool-review`: «A check that reads the project's own work files survives the work finishing» gains the state of
  archived work that stopped on purpose.

## Impact

- openspec/changes/archive/ - three directories read before anything is renamed.
- tools/agent-measure/openspec-work-check.mjs and its test - the states a moved directory can carry.