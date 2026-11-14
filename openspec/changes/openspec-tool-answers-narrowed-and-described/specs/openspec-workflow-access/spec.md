# Spec Delta

## ADDED Requirements

### Requirement: A spec too big for the bound is answered narrowed, and the narrowing is named

When a spec question cannot fit the bound the query tool keeps, the tool SHALL ask the same question in the CLI's
own narrowed shape and SHALL say in the answer what it narrowed, how many items the spec holds, and how to read
the rest. It SHALL NOT return a fragment of the CLI's document cut mid-sentence, and it SHALL NOT send the reader
to a file as its first answer.

#### Scenario: The biggest spec of this project

- **WHEN** an agent asks for a spec that holds more requirements than the bound carries - the bridge spec of this
  repository, which holds 122 - **THEN** the answer names the count, prints every requirement's title with the
  number that reads it, and says how to ask for one
- **AND** the answer is not a stopped fragment of the CLI's JSON

#### Scenario: The narrowed answer is still too big

- **WHEN** the narrowed question itself exceeds the bound
- **THEN** the answer states how many items it left out and which argument narrows further

#### Scenario: A spec that fits

- **WHEN** a spec question fits the bound as it does today
- **THEN** the answer is what it is now: the CLI's own content, whole

### Requirement: One requirement is readable by number

The query tool SHALL take a requirement number with a spec question and SHALL answer with that requirement's own
text and nothing else of the spec. The number SHALL be the number the narrowed list printed, so that the list
answer and the one-requirement answer fit together.

#### Scenario: A requirement named from the list

- **WHEN** an agent asks the bridge spec for the requirement numbered 37 in the list the tool printed
- **THEN** the answer carries that requirement alone, in the CLI's words

#### Scenario: A number outside the spec

- **WHEN** the number asked is above the count the spec holds
- **THEN** the answer names the count the spec holds and runs nothing further

### Requirement: A change name is accepted under either name the CLI uses

Where an action of the query tool needs the name of a change, the tool SHALL accept that value under either
`change` or `item`, SHALL run the same command for either, and SHALL name both accepted names in the description of
the action. An argument neither name reaches SHALL still meet the refusal that lists the action's own arguments.

#### Scenario: The same change asked two ways

- **WHEN** one call validates a change with `change` and another validates the same change with `item`
- **THEN** both run the same command and answer the same, and no call is refused for the name it used

#### Scenario: A name that means nothing here

- **WHEN** a call gives an argument neither accepted name reaches
- **THEN** the refusal names the arguments this action reads, as it does today

### Requirement: The active-change answer says what each change is about

The query tool's answer that lists a project's active changes SHALL say, beside each change's row counts, what
that change is about, in that change's own words: the one-line note it keeps with itself, or where it keeps none,
the opening paragraph of its own proposal. It SHALL name where the words came from when they are not the change's
own note, SHALL bound what it quotes and say what it left out, and SHALL NOT run the command-line program again
to get them.

#### Scenario: The question that opens a session

- **WHEN** an agent asks which changes are active, how far each has got, and what each one is about
- **THEN** one answer carries, for every active change, its row counts and words about what it is about
- **AND** no reading of a change's own proposal file follows that answer

#### Scenario: A change that keeps no note of its own

- **GIVEN** an active change whose note file is missing, or holds nothing but its title
- **WHEN** the active changes are listed
- **THEN** the answer quotes the opening of that change's proposal instead, and says those words came from there

#### Scenario: A change with nothing to say about itself

- **GIVEN** an active change with neither a note nor a proposal
- **WHEN** the active changes are listed
- **THEN** the answer says in words that the change holds no words about itself, rather than printing a blank

#### Scenario: The bound says what it left out

- **WHEN** what the answer would quote for one change is longer than the bound it keeps for one change
- **THEN** the answer keeps whole words only, and names how many characters of that text it left out

## MODIFIED Requirements

### Requirement: A tool description names the call it replaces

Each tool this project adds to an agent session SHALL say in its own description which call, or which shell
command, the tool stands in for. The sentence SHALL name what the agent would otherwise reach for, so that the
agent learns the door before it wastes a call on the other side of it. A tool with several actions SHALL also name
in its description what each action reads and what it answers, and SHALL say what the tool does not answer and
where that belongs instead.

#### Scenario: A wrapper over a command-line program

- **WHEN** the agent reads the description of a tool that answers what a command-line program would answer
- **THEN** the description names that program and the questions it answers, in words, before any refusal would be
  needed

#### Scenario: The reader's question tool

- **WHEN** the agent reads the description of the tool that asks the reader
- **THEN** the description names the calling form it replaces, and says in words what an answer written as text
  fails to do

#### Scenario: The pointer is read before the wasted call

- **WHEN** a session asks a question these tools answer, and its log is read afterwards
- **THEN** the log holds no shell run of the replaced command for that question

#### Scenario: An action's own argument is named with the action

- **WHEN** an agent reads the description of a tool whose actions read different names for one value
- **THEN** each action is named with the arguments it reads, and the answer the tool would refuse is not the only
  place that fact appears

#### Scenario: The wrong door is named too

- **WHEN** an agent reads the description of one of these tools
- **THEN** the description says what that tool does not answer, and which tool or which file answers it instead
