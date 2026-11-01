# Spec Delta

## Purpose

Defines how a script tool call (codemode) and a shell tool call (bash) are presented in a chat: what the collapsed line says, how the parts of a documented result are separated, and what has to stay reachable.

## ADDED Requirements

### Requirement: A script tool call stays a tool call and its parts are separated

The system SHALL present a codemode call as a tool call whose collapsed line states the outcome of the step, its wall time and how many parts of output it produced, and SHALL render the script, each output item, the console lines and the error as separate blocks rather than one payload dump. The system SHALL NOT invent structure a documented result does not carry: an unrecognised result shape keeps the current presentation.

#### Scenario: A completed script with two output items

- **WHEN** a run answer contains a codemode call whose result carries two text items
- **THEN** the collapsed line names the outcome and the wall time, and the chat shows the script and the two items with no separator markers from the result text visible to the user

#### Scenario: A failed script reads as a failure

- **WHEN** a codemode call's result reports a failure with partial output and an error
- **THEN** the collapsed line names the failure and the error is its own block, so a collapsed block still tells the user the step failed

#### Scenario: A tool this presentation does not know

- **WHEN** a run answer contains a tool call whose result shape the presentation does not recognise
- **THEN** the call is rendered as it is rendered today and nothing is guessed

### Requirement: Truncated output names where the full text is

The system SHALL keep the fact that output was cut visible and SHALL name the file holding the full text, so a shortened block never reads as the whole result.

#### Scenario: A shell call whose output was cut

- **WHEN** a `bash` call reports truncated output with a path to the full text
- **THEN** the chat says the output was cut and names that path
