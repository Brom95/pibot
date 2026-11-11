# Spec

## Purpose

The system SHALL deliver the whole agent run as a single live message via the
Telegram Draft API. This delta adds crash-safety: the stream is finalised when
the agent process dies, a fallback message is sent when the process dies before
any run starts, and prompts that were in flight at death are not re-queued.

## ADDED Requirements

### Requirement: Detect agent process death

The system SHALL treat the `pi` process exiting as an observable event and
report it to the manager immediately, without waiting for a request timeout.

#### Scenario: Death is reported during a send

- **WHEN** the agent process exits while a prompt send is in flight
- **THEN** the system returns a process-exited error to the caller instead of
  blocking until the request timeout

### Requirement: Finalise the stream on agent death

The system SHALL persist the in-flight draft when the agent process dies, so the
partial run reaches the user instead of expiring with the ephemeral draft.

#### Scenario: Draft finalised with accumulated blocks

- **WHEN** the agent process dies while a draft is in flight
- **THEN** the system finalises the draft with `sendRichMessage`, appending the
  thinking and tool-action blocks accumulated so far

### Requirement: Notify when the process dies before a run

The system SHALL inform the user when the agent process dies before any run
starts, so they are not left waiting on a draft that will expire.

#### Scenario: Fallback message on early death

- **WHEN** the agent process exits before any prompt has been sent
- **THEN** the system sends a plain text message explaining the agent is
  unavailable instead of leaving the draft unpersisted

### Requirement: Do not re-queue prompts in flight at death

The system SHALL not queue a prompt that was in flight when the process died,
because the dead process cannot run it and the death notification covers
delivery.

#### Scenario: In-flight prompt not re-queued

- **WHEN** a prompt is sent and the process has already died
- **THEN** the system does not append the prompt to the pending queue
