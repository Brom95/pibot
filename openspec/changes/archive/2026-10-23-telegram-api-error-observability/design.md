# Design

## Context

See proposal.md - Why. The Telegram bridge client sends Bot API method payloads as raw JSON maps and surfaces errors to callers, but the error detail (method, error_code, description) is not logged when a call fails.

## Goals / Non-Goals

**Goals:**

- Log Telegram API errors with method and error detail.

**Non-Goals:**

- Add alerting, metrics, or user-facing notification pipelines.

## Decisions

### Decision 1: Log the full error envelope at the client layer

The `Call`/`callEnvelope` path SHALL log the failing method together with the Telegram error envelope fields (`error_code`, `description`, `ok`).

- Rationale: a single choke point captures every Telegram API failure, including callback answers.
- Alternatives considered: logging at each caller site; structured logging sink integration.

## Risks / Trade-offs

- [Risk] Increased log volume on repeated failures. -> Mitigation: log at error level only.

## Migration Plan

No data migration required; restart the `pibot` systemd service after deployment.

## Open Questions

None blocking.
