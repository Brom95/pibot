## ADDED Requirements

### Requirement: An archive refuses while a named capability has no delta

The system SHALL refuse to archive a change whose proposal names a capability under New, Modified or Removed Capabilities while that change holds no delta file for it, and the refusal SHALL name each such capability, the delta path expected inside the change directory, and the tool action that writes it. A capability the proposal never names SHALL NOT be checked, and a change whose deltas agree with its promises SHALL archive exactly as before, in the same argv it used before the refusal existed. A delta that no capability line names SHALL NOT be refused: the answer SHALL name it as a spec change the proposal did not promise.

#### Scenario: A promised capability has no delta

- **WHEN** a change names agent-tool-review under Modified Capabilities and the change directory holds no specs/agent-tool-review/spec.md
- **THEN** the archive is refused before any command is built, the refusal names the capability and the path it looked for, and nothing is moved

#### Scenario: Promise and delta agree

- **WHEN** a change names a capability and holds a delta for it
- **THEN** the archive runs with the same arguments it ran with before the refusal existed, and the answer says the change moved

#### Scenario: A delta arrives that the proposal never promised

- **WHEN** a change holds a spec delta for a capability no capability line in its proposal names
- **THEN** the archive still runs, and the answer names that capability as a spec change the proposal did not promise

#### Scenario: A capability line promises nothing at all

- **WHEN** a proposal carries a bullet under those headings that names no kebab-case capability, saying for instance that behaviour is unchanged
- **THEN** the reading treats it as no promise, the archive runs, and the audit of archived changes does not report that change

### Requirement: The way a run is pointed at ready tools is chosen by a reading

The way a run is pointed at the ready-made tools of a script-only session - the wording the session is handed, or declaring the tools to the model - SHALL be chosen by a reading that states what each candidate costs every request and what each changed in the runs, and the installed form SHALL be the one that reading shows effective at the lower cost. This requirement was promised by the proposal of make-a-run-choose-the-ready-tool-by-wording-or-by-declaring on 2026-11-19 and never written as a delta, so it reached neither the spec nor any later session; it is carried here in that proposal's own shape.

#### Scenario: Both candidates are priced on the machine

- **WHEN** the machine weighs adding wording to an always-delivered message against declaring tools to the model
- **THEN** each candidate is quoted with what it costs per request and with what it changed in the runs, and the cheaper effective one is installed

#### Scenario: A candidate is left out

- **WHEN** the machine installs one candidate and leaves the other
- **THEN** the change records the number of the candidate not taken, so the next reading compares against a figure rather than against a memory