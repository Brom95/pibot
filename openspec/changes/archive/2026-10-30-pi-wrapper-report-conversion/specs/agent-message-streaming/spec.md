# Spec Delta

## ADDED Requirements

### Requirement: Stream blocks include reports
The system SHALL treat report blocks (compaction, retry, summarization) as stream blocks delivered via the same interim delivery path as thinking and tool actions, so all interim content is delivered as it finalises.

#### Scenario: Report delivered via stream path
- **WHEN** a run streams a report block alongside thinking and tool actions
- **THEN** the report is delivered via the interim stream path as its own silent rich message
