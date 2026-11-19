## MODIFIED Requirements

### Requirement: The agent reads a steered message before it decides its next step

The system SHALL deliver steering to the agent no later than the boundary the agent itself offers between finishing one step's work and deciding the next, and SHALL bring every reader text that waits at that boundary to the same boundary rather than spacing them over later ones. The system SHALL report in the run's record where the message landed and how long it waited for that boundary, including when that boundary never came.

#### Scenario: A long run receives the reader's words mid-run
- **WHEN** a run is going and the reader sends text the agent has to see
- **THEN** the agent holds that text before its next model request, and the run's record carries the fact that it was delivered mid-run

#### Scenario: The run ends before the boundary arrives
- **WHEN** the run ends while a steered message has not been read
- **THEN** the message is not lost: the system delivers it as the next thing the agent reads, and the record says it arrived after the boundary was asked for

#### Scenario: Reader texts waiting at one boundary share it
- **WHEN** the reader sends two or more texts while one step of a run is still going
- **THEN** the agent holds all of them before the same model request, and none of them waits for a boundary later than another's

#### Scenario: The wait for the boundary is named
- **WHEN** the agent reads a steered text at the boundary it waited for
- **THEN** the run's record carries the wait between the hand-over of that text and the boundary, and a reader asking afterwards can see which of his texts were read at which point
