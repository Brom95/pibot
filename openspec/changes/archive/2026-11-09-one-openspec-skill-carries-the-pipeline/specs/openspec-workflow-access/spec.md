# openspec-workflow-access Specification Delta

## ADDED Requirements

### Requirement: A store is a named argument, not a copied flag

For every OpenSpec question whose CLI accepts a store, the system SHALL take the store as an argument of the call and put
it where the CLI expects it. Where the CLI has no store flag, the system SHALL refuse the argument and say so, and nothing
runs. The system SHALL answer which stores are registered on the machine, in the CLI's own words, as one read question.

#### Scenario: One question, one store, no prose

- **WHEN** a call asks about a change that lives in a registered store
- **THEN** the call carries the store as its own argument, and the answer names the store it answered from

#### Scenario: A store given to a command that has none

- **WHEN** a call passes a store to `store list`, to `templates`, or to `init`
- **THEN** the call is refused naming the action, and 0 commands run

#### Scenario: The machine has no stores

- **WHEN** the agent asks which stores are registered
- **THEN** one call returns the CLI's own empty answer, and no second question is needed to be sure

### Requirement: Initialization is asked for, never done on the side

The system SHALL answer `no OpenSpec root` for a directory without one without creating anything, and SHALL create a
root only when the caller repeats the project's path exactly. An initialization the tool performs SHALL configure no AI
instruction files, so that the tool surface stays the surface.

#### Scenario: The path is not repeated

- **WHEN** an initialization arrives without the path repeated
- **THEN** nothing is written, nothing spawns, and the refusal says what repetition would do

#### Scenario: The path is repeated

- **WHEN** the caller repeats the absolute project path
- **THEN** the CLI initializes that project and the answer carries the CLI's own report, with no generated instruction
  files for the agent to inherit

### Requirement: One skill carries the pipeline

The project's OpenSpec surface for an agent SHALL be the tools plus exactly one hand-written skill and no generated
`opsx-*` prompt files. The skill SHALL state only what a tool cannot enforce - the order of the pipeline and its
boundaries, what an artifact owes, the row and evidence discipline, and what belongs to the reader's word - and every
question it points at SHALL be answerable by the tools.

#### Scenario: A run reaches OpenSpec without the skill loaded

- **WHEN** an agent asks OpenSpec questions with no OpenSpec skill loaded
- **THEN** the tools answer, and the guidelines of the tools carry the pipeline's order and boundaries

#### Scenario: A generated instruction file comes back

- **WHEN** someone runs an initialization that writes generated skills or prompts again
- **THEN** the project says so in its own records and the guard test names the shape it expects

## MODIFIED Requirements

### Requirement: The generated skills stay the CLI's own files

A change that answers OpenSpec questions SHALL NOT carry a local edit to a generated `openspec-*` skill, and the
findings about those files - the commands they name that the installed CLI does not have, and how far behind the
generator they are - SHALL be recorded in the project's dated observations together with the measured leakage that
produced them. Where the project retires the generated surface, it SHALL remove it entire rather than keep some of it,
SHALL quote the generator's own answer that nothing of the project is configured any more, and SHALL keep one hand-owned
skill in its place.

#### Scenario: a measurement points at a generated skill

- **WHEN** the answer to a measurement looks like editing a generated skill
- **THEN** the change puts the pointer where this repository owns the file instead, and the skill keeps its generated text

#### Scenario: the number is quoted

- **WHEN** an answer claims the tools did or did not remove the shell habit
- **THEN** it names the measurement window, the count of tool calls, and the count of shell runs that stayed

#### Scenario: the surface is retired

- **WHEN** the project decides the generated instruction files are not its surface
- **THEN** the change removes them whole, quotes the generator's own answer about the unconfigured tool, and leaves one
  hand-written skill whose every step is a tool call
