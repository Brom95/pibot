# Proposal

## Why

The diagnosis of a blocked self-restart wake-up is installed and has never been read on a live failure. Quoted from
the journal of 2026-11-25: the wake-up for chat=123456789 gave up after two attempts, each a 15-second read that
answered nothing (attempt 1 - probe asked at +0s and answered in 15.001s: get_state failed: pi rpc timeout: the
harness did not answer the read: context deadline exceeded). The change that installed the diagnosis also measured
that the bound is not the defect: a fresh raise on this machine answers its first usable state read at +450ms, at
+1.214s over the largest session record here, and at +1.009s over this repository.
Whether the probe should retry therefore waits on one thing - reading the new diagnosis (exited / alive and silent /
alive while the channel produced lines that were not the reply) against one real blocked wake-up.

## What Changes

- The next live blocked wake-up is read through the diagnosis it now carries, and its three possible shapes are
  recorded with the attempt timings the answer already names.
- From that reading: whether the probe asks again, with what bound and how many attempts, before the wake-up is
  declared owed to the next wake-up of that session.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-host-restart`: the requirement that names a raise which gives up gains the attempt policy the reading chooses.

## Impact

- internal/agent/pi (the state-read attempts, the probe), internal/manager (the owed wake-up).
- This change stays queued until a live failure is available to read; its rows cannot be written from a fixture. Searched for
  that failure 2026-11-27 (`service_journal { action: "find", pattern: "wake-up", since: "2026-11-25", unanchored: true }` -
  47 lines, and the same reading for `self-restart` - 33): every wake-up in that window was either driven to its chat with the
  ask accepted (`owed=false`) or armed the next ask, and one reached the conversation 23m32s after the ask. No wake-up in the
  window carries the blocked diagnosis this change is to read, so the reading still waits for a live failure. It
  carries no spec delta for the same reason: the capability changes only once the reading names the attempt policy, and
  the change declares `skip_specs: true` so the validator says the absence is meant rather than forgotten.