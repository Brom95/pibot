# Spec Delta

## Purpose

The service-status-notify capability delivers the operational status of the pibot service to the Telegram UI on boot and before systemd-triggered shutdown, so the single configured user is always informed of the service state.

## ADDED Requirements

### Requirement: Service notifies status on boot
The system SHALL send a status message to the configured user (`telegramAllowedUserId`) after the bot service successfully initializes its state (`pm.Init()` completes), reporting service online status, binary version, active session count, working directory, and current service state.

#### Scenario: Boot notification sent after initialization
- **WHEN** the bot service starts and `pm.Init()` succeeds
- **THEN** the service sends a status message to the configured user containing the service online indicator, binary version, active session count, working directory, and current service state

#### Scenario: Boot notification skipped when user not configured
- **WHEN** the bot service starts and `telegramAllowedUserId` is zero (user not yet configured)
- **THEN** the service does not send a boot status message and waits for the user to be registered

### Requirement: Service notifies status before shutdown
The system SHALL register a `SIGTERM`/`SIGINT` signal handler that, upon receiving a shutdown signal, sends the current status message to the configured user before the process exits, enabling a "before reboot" notification when the service is restarted via `systemctl`.

#### Scenario: Status sent on shutdown signal
- **WHEN** the service receives `SIGTERM` or `SIGINT` (for example from `systemctl restart`)
- **THEN** the service sends the current status message to the configured user and then exits

#### Scenario: Status handler ignores non-shutdown signals
- **WHEN** the service receives a signal other than `SIGTERM` or `SIGINT`
- **THEN** the service applies default signal handling and does not send a status message

### Requirement: Status message includes service details
The system SHALL format the status message with as much service detail as available: a service online indicator (emoji), the binary version, the active session count relative to the maximum, the working directory, and the current service state.

#### Scenario: Status message format includes all details
- **WHEN** the service sends a status message
- **THEN** the message includes the service online indicator, the binary version, the active session count relative to the maximum, the working directory, and the current service state

#### Scenario: Status message handles empty session count gracefully
- **WHEN** there are no active sessions when the status message is sent
- **THEN** the message reports "0 active / <max> max sessions" without error
