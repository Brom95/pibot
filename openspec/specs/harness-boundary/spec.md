# harness-boundary Specification

## Purpose
The wrapper is the part of this project that talks to a harness, and the
harness is installed apart from it. This capability keeps that seam where the
reader put it on 2026-11-06: the repository ships no code that runs inside the
harness process, the daemon reaches the global `pi` through its documented
RPC protocol only, and the extensions the reader installed in his own `pi`
remain his environment - the wrapper renders what the protocol hands it and
never edits his settings or registers anything there.

## Requirements

### Requirement: The repository ships no agent-side code

The project SHALL NOT carry code that runs inside the harness process. The wrapper owns the transport, the
rendering, the controls, the queue, the interrupt and the recovery, all of them in this repository own
language, and it reaches the agent through the harness documented protocol only.

#### Scenario: The repository is checked for agent-side code

- **WHEN** the repository is listed for files the harness would load as an extension
- **THEN** the list is empty, and the harness loads nothing this repository owns

#### Scenario: The process the daemon starts is named

- **WHEN** the launch line the daemon composes for an agent is printed
- **THEN** it names the harness binary the reader has and its RPC mode, and no path owned by this repository

### Requirement: The reader agent environment is the reader act

The daemon SHALL NOT install, register, enable, disable or remove anything in the harness configuration the
reader owns. An extension the reader installed himself is his environment: the daemon carries what its
protocol delivers from it, refuses what this transport cannot render, and names whose request it refused.

#### Scenario: An installed extension floods the transport with chrome

- **WHEN** an extension the reader installed keeps asking for terminal chrome this transport cannot carry
- **THEN** the daemon keeps refusing it, says whose request it was, and leaves the decision to remove that
  extension to the reader

#### Scenario: The reader wants a capability the harness does not carry

- **WHEN** work needs something the documented protocol does not deliver
- **THEN** the daemon names what is missing and asks the reader through the question path, instead of
  patching the harness or carrying code into its process

### Requirement: A withdrawn direction says so where it is read

A change that is withdrawn SHALL be moved out of the active changes and SHALL carry, in front of the text
that will be read first, the word that says it is withdrawn, the day it was decided, the reason in one line,
and the name of whatever replaced the direction. Its rows SHALL stay as they were written and SHALL NOT be
ticked or implemented.

#### Scenario: A later reader greps for the withdrawn idea

- **WHEN** a later reader searches the change archive for the withdrawn concept
- **THEN** the first line of what he finds says the direction is withdrawn and names the replacement, and
  the task rows beneath it remain open

#### Scenario: A withdrawn row is offered as work

- **WHEN** an implementation pass meets a row that belongs to a withdrawn change
- **THEN** the pass skips it and says so, rather than closing it

### Requirement: The tools a coding session needs are declared without the model deciding

At session start the code-pattern search tools offered by the repository's lens extension MUST be in the tool set declared to the model, without any call by the model. Where the lens offers nothing, the declared set MUST be left as it is and the journal MUST say that nothing was offered.

#### Scenario: A session starts where the tools are offered

- **WHEN** a session of this repository starts and the lens extension declares its situational tools
- **THEN** the code-pattern search tool stands declared before the model asks for anything

#### Scenario: A session starts where nothing is offered

- **WHEN** the lens extension declares no such tool
- **THEN** the declared set is unchanged and the journal names that nothing was offered

### Requirement: A text search aimed at source files is refused with its replacement named

A shell call that text-searches source files MUST be blocked before it runs, with a reason naming the code-pattern tool and the pattern that matched. The same shape of call over logs, configuration or work records MUST run unchanged.

#### Scenario: A source search is refused

- **WHEN** a tool call runs a text search over files of a source kind
- **THEN** the call is blocked with a reason naming the code-pattern tool and the matched pattern

#### Scenario: A reading of logs or work records is not refused

- **WHEN** the same shape of call searches a log, a configuration file or a work record
- **THEN** the call runs unchanged

### Requirement: A compaction leaves the way back in the session's own record

When a session compacts, the harness MUST append exactly one entry naming the recall door and the arguments that make it travel: the session identity, the work tree, and the instruments this repository ships for measuring its own sessions.

#### Scenario: A compaction leaves one pointer

- **WHEN** a compaction of the session finishes
- **THEN** one such entry stands appended, and a later compaction appends its own rather than repeating the first
