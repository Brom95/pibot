# agent-questions Specification

## Purpose
TBD - created by archiving change user-ask-asks-the-reader. Update Purpose after archive.

## Requirements

### Requirement: The question the agent asks is carried by the wrapper own ask tool

The ask tool that reaches the reader SHALL be a file this repository carries and can read in one screen, and
it SHALL hold no state of its own: the question and its options go to the harness dialog, and the answer the
reader chose comes back as the tool result. The wrapper SHALL NOT depend on a package it does not own for
the question surface a reader drives this project with.

#### Scenario: The agent asks with the wrapper own tool

- **WHEN** an agent working through this bridge asks the reader a question with 2 to 4 options
- **THEN** the reader gets one message with one control per option, the run waits, and the run resumes with
  the option the reader chose

#### Scenario: The harness gives no dialog to the tool

- **WHEN** the tool is called where the harness has no user interface to ask through
- **THEN** the tool says the dialog is unavailable and asks nothing, rather than opening another channel to
  the reader

### Requirement: The tool enforces the transport limits and leaves the asking style to prose

The ask tool SHALL refuse what this transport cannot render - an empty question, an option list shorter than
two, an option without its description - and SHALL NOT try to enforce by code the rules a reader reads as
prose, which stay in the asking skill.

#### Scenario: A question arrives that the transport cannot carry

- **WHEN** the agent calls the tool with a single option or with an option that has no description
- **THEN** the call is refused with the reason named, and no message reaches the reader

#### Scenario: A style rule is broken

- **WHEN** an agent asks two questions in one call, or numbers its own options
- **THEN** the tool does not decide the matter, and the reading of the question stays with the asking skill
  and the reader judgement

### Requirement: A waiting question is known from the harness, not inferred

The daemon SHALL take the waiting state of a run from the harness events that fire around a blocking
question, SHALL keep the state open while a nested question is asked inside it, and SHALL clear it when the
harness says the prompt ended.

#### Scenario: A question opens while the run is going

- **WHEN** the harness reports a question prompt starting for a run in flight
- **THEN** the chat is marked as waiting for the reader, with the question title shown where the running
  state is shown

#### Scenario: The reader answers or refuses

- **WHEN** the harness reports the prompt ended, by an answer or by a refusal
- **THEN** the waiting state clears and the run either resumes or ends as the harness decides

### Requirement: The asking skill names the calling form the session can take

The skill that carries the asking rules of this project SHALL state which calling form a run uses to ask, and
SHALL say that a run without direct tool calls asks through the form its harness does execute. A question that
is written as prose instead of called reaches no dialog and no reader-side control, so the skill SHALL NOT
leave the calling form to be guessed from the run's own habits.

#### Scenario: A codemode-only run asks the Master

- **WHEN** an agent works in a run whose harness gives it no direct tool calls and asks the Master a question
- **THEN** the skill it reads names the script-callable form as the one that reaches the bridge, and the agent
  does not write the call into its answer text

#### Scenario: A run with direct calls asks the same question

- **WHEN** an agent works in a run that is given the question tool directly and asks the Master
- **THEN** the skill names that direct call as the form to use, and the same dialog reaches the reader
