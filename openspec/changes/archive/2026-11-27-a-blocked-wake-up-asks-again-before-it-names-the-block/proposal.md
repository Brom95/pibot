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
- The reading this change waits on was made by inducing it, and that is said here rather than hidden in the evidence.
  Read again 2026-11-27 (`journal { action: "find", unit: "pibot.service", pattern: "wake-up", since: "2026-11-27" }` -
  35 lines, and the same window read for `probe` - 49 lines): no wake-up in that window carries the diagnosis this change
  reads, and the only line naming a raise that gave up stands at 2026-11-25 17:35:18 - before the bridge binary that carries
  the diagnosis, written 2026-11-25T19:04:16Z. The three shapes are therefore read off real harness processes driven into
  them in a scratch working directory by `internal/agent/pi/raise_diagnosis_shapes_test.go`, which names in its own comment
  what it does and leaves no session record behind. A natural blocked wake-up is still read against the policy when one
  happens, and the row that closes the reading quotes what was induced.