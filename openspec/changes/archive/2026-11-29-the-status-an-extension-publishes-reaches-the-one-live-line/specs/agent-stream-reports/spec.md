## ADDED Requirements

### Requirement: A published status produces no report block

The bridge SHALL NOT deliver a published status as a report block or as a message of its own. The ruling of
2026-11-03 stands: an agent's status reaches the reader as one live line, not as messages arriving
mid-stream.

#### Scenario: Publishing a status drafts no message

- **WHEN** an extension publishes a status while a run is in flight
- **THEN** no message is drafted for that status and the status line carries it