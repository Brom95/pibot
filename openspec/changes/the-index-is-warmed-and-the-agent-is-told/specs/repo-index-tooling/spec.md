# repo-index-tooling Specification Delta

## ADDED Requirements

### Requirement: The index cache outlives a transient temp directory

The tool SHALL name the repository's own cache path on every call and SHALL key that path by the repository root, so
that clearing the system temp directory or restarting the machine does not make the next question pay for a cold
parse.

#### Scenario: The machine was restarted

- **WHEN** a run asks its first question of a repository after the machine rebooted
- **THEN** the call passes the repository's cache path and answers in the time a warm call takes

#### Scenario: Two repositories are open on one machine

- **WHEN** two runs read two different roots
- **THEN** each call carries a cache path keyed by its own root, and neither answer reads the other's artifact

### Requirement: The first question finds a warm index

When the extension is activated for a repository, the tool SHALL start warming that root in the background, SHALL NOT
await it before answering anything, SHALL run at most one warming per root per process, and SHALL let the reader turn
the warming off by an environment variable. The warming SHALL belong to the process that started it and SHALL NOT
survive that process.

#### Scenario: A question arrives while the index is being warmed

- **WHEN** a call is made while the background warming of the same root is still running
- **THEN** the call is answered by its own run of the CLI and nothing waits for the warming

#### Scenario: The bridge drains a restart

- **WHEN** the process that started the warming is stopped
- **THEN** the warming stops with it and no parser is left behind

#### Scenario: Warming is switched off

- **WHEN** the environment turns warming off
- **THEN** no process is started and every call still works

### Requirement: A cold parse says what it was

When a call spent longer than the bound it was given because the index had to be built, the tool SHALL say the wait
was a cold parse and SHALL name the bound it crossed. The bound SHALL arrive as an argument, so a test can cross it
without waiting on a clock.

#### Scenario: The answer waits on a build

- **WHEN** the run of the CLI outlives the bound the tool was given
- **THEN** the first line names a cold index build, and the rest of the answer is the answer

#### Scenario: A warm answer is not annotated

- **WHEN** the run of the CLI stays within the bound
- **THEN** no word about a build appears in the answer

### Requirement: The cost of a verb is told where reading it is cheap

The tool's own registration SHALL say which questions belong to the index and which belong to an ordinary literal
search, in a bound measured in bytes. The map of verbs with their measured costs SHALL live in a skill the agent
reads by task, and every cost in it SHALL name the date, the method and what the measurement does not cover.

#### Scenario: A literal string is what the agent has

- **WHEN** the agent's question is a literal string in the source
- **THEN** the tool's own description tells it to search instead of consulting the index

#### Scenario: The agent asks for a blast radius

- **WHEN** the agent asks what a change would touch
- **THEN** the tool's own description points at the index verb and names no file-reading route

## MODIFIED Requirements

### Requirement: Guidance travels with the tool

The rules that tell the agent when to use the index SHALL live in the tool's own registration, SHALL be present only
while the tool is active, and each rule SHALL name the tool it speaks about. The routing between the index and an
ordinary search SHALL be in that registration too, and the detailed cost map SHALL live in a skill body rather than
in every prompt. Deleting those rules from the agent's prose contract SHALL NOT remove any of them.

#### Scenario: The tool is active

- **WHEN** the index tools are among the active tools of a run
- **THEN** the rules naming them are in the run's rules section

#### Scenario: The tool is not active

- **WHEN** a run has the index tools switched off
- **THEN** their rules are absent, and no other tool inherits them

#### Scenario: The cost map is not paid for by every run

- **WHEN** a run never reads the skill that carries the verb cost map
- **THEN** that map costs the run nothing beyond the skill's name and description
