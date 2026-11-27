# harness-boundary delta

## MODIFIED Requirements

### Requirement: A compaction leaves the way back in the session's own record

When a session compacts, the harness MUST append exactly one entry naming the recall tool and the arguments that make it travel: the session identity, the work tree, and the instruments this repository ships for measuring its own sessions.

#### Scenario: A compaction leaves one pointer

- **WHEN** a compaction of the session finishes
- **THEN** one such entry stands appended, and a later compaction appends its own rather than repeating the first
