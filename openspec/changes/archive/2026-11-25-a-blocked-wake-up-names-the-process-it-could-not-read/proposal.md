# Proposal

## Why

On 2026-11-25 an accepted self-restart ask ended its host, the bridge raised a fresh harness for the
conversation twice, both state reads hit the 15-second bound, and the wake-up was declared blocked. The
failure the reader received said only that the harness «answered no usable read of itself, twice» with two
15-second timings - it could not say whether the process was still alive, what command it was started as,
or whether the rpc channel produced anything that was not a reply. The same machine, measured minutes
later, answers the first state read of a freshly raised harness in 450 ms to 1.0 s.

## What Changes

- A raise that gives up names the process it started: the command it ran, its arguments and the working
  directory it was started in.
- It names what that process was doing while the read waited: whether it was still alive at the bound, and
  whether the rpc channel produced any line at all - and if it did, that the line was not the reply asked
  for. Today those three shapes all collapse into one timeout.
- Those lines travel where the failure already travels: the failure text, the journal line and the report
  the blocked wake-up sends to the conversation, so the reader is not left digging the journal to learn what
  the bridge saw.
- The probe bound stays 15 s per read, and the code now states the measurement behind it rather than the
  number alone.

## Capabilities

### New Capabilities

None. The work belongs to the capability that already governs how a self-restarted host is raised
and what its failure owes the conversation.

### Modified Capabilities

- `agent-host-restart`: the requirement that a failed raise names the read it asked and what that read
  answered is rewritten to name the process the raise started and, per attempt, what that process was doing
  while the read waited.

## Impact

- `internal/agent/pi/live.go` - the raise, its attempts and the failure text built from them.
- `internal/agent/pi/client.go` - the small reading of what the channel produced and whether the process is
  alive, which the raise reports.
- `internal/agent/pi`, `internal/ui/telegram` - tests over the failure text and the wording the chat receives.
- `internal/agent/pi/raise_read_timings_test.go` - the standing opt-in measurement (PIBOT_RAISE_PROBE=1)
  whose figures are the reason the bound is not the defect.