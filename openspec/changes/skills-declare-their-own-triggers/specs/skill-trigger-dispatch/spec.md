# Spec Delta

## ADDED Requirements

### Requirement: A skill says in its own file when it is wanted

A skill SHALL be able to declare, in the metadata field the Agent Skills specification already defines, which
situations want it. The dispatcher reads that declaration from the skill file on disk each time it decides, so an edit
to a skill reaches the run that is already going. A skill that declares nothing is never fired by this mechanism, and
a skill that declares itself off stays out.

#### Scenario: a skill declares a trigger

- **WHEN** a skill's frontmatter carries `metadata.pibot-trigger: direct-call`
- **THEN** the dispatcher knows the skill by that trigger without any rule written elsewhere, and names the file the
  declaration came from

#### Scenario: the same skill is switched off without moving it

- **WHEN** the declaration changes to `off` while a session is running
- **THEN** the next decision does not fire it, and no session was started and no extension reloaded

### Requirement: The machine's rule file says it for the skills that cannot speak

The system SHALL keep a rule file, installed from this repository, that attaches triggers to installed skills the
repository does not own and sets each rule's mode, character budget and order. The file is read from disk when its
bytes changed, and it takes precedence over a skill's own declaration where both name the same skill.

#### Scenario: a third-party skill gains a trigger

- **WHEN** the rule file names a skill installed by another project and gives it a trigger
- **THEN** that skill fires at the trigger without its file being edited

#### Scenario: the rule file is edited mid-run

- **WHEN** the file changes while a session is working
- **THEN** the next decision reads the new bytes, and the report says which file and which mtime it read

### Requirement: The skill arrives at the moment the situation happens

The system SHALL fire each trigger at the boundary where its situation is real: at the start of a run, at the call the
agent makes, before the next request to the model, and at a turn that carried no tool call. The decision whether a
call sat at a question another tool owns SHALL be taken by the same classifier the guard and the census use.

#### Scenario: the agent is caught on a direct call at a row another tool owns

- **WHEN** a shell call asks a question the routing table puts in one of this project's tools
- **THEN** the skill that names the owning tool is fired at that call, once for that row in that run, and the journal
  says which row it was

#### Scenario: a call that is the shell's own

- **WHEN** the same call sits in a row the table gives to the shell on purpose
- **THEN** nothing fires and nothing is journaled as a catch

### Requirement: A nudge has a mode and a price

The system SHALL deliver a fired skill in one of three modes - a hint naming it and its path, the skill's own text,
or a few hundred characters kept in the window until the answer is composed - and each rule SHALL state its character
budget. A run SHALL be given at most the budget it declares per mode, and the same trigger on the same skill SHALL not
fire twice in one run.

#### Scenario: the same situation returns

- **WHEN** the same trigger fires again in a run that already used its budget for that skill
- **THEN** nothing is added to the window, and the journal records the duplicate rather than the delivery

#### Scenario: a rule costs more than its budget

- **WHEN** the text a rule would inject is longer than the characters the rule declares
- **THEN** the rule is reported over budget and not sent, and the reading of the journal shows it as a rule to fix

### Requirement: A woken run is given the surface it actually has

The system SHALL generate, from the tool lists and the installed skills this repository already keeps, a map of the
tools and skills of the machine with each skill's trigger beside it, and SHALL give that map to a run at the start.

#### Scenario: the process woke

- **WHEN** a run begins in a session the bridge woke
- **THEN** the map arrives naming the tools by where they come from and the skills by what wants them, and the map
  says which file and which listing it was built from

### Requirement: Every decision is kept, and a rule is replayed before it is turned on

The system SHALL write one journal line per decision it made - trigger, skill, mode, characters, whether it was a
duplicate, and whether the rule came from the skill's own declaration or from the machine's file - and SHALL be able
to run its rules over the transcripts already stored on the machine and print what would have fired, before the rule
is used on a live run.

#### Scenario: a review asks what the dispatcher did

- **WHEN** the reading of the journal runs over a window
- **THEN** it prints firings per trigger and per skill with the number of runs each share is taken from, and says in
  words when the window holds too few runs to be a verdict

#### Scenario: a rule is being tuned

- **WHEN** the rules are replayed over stored transcripts
- **THEN** every firing is printed with the session it would have fired in and the characters it would have cost, and
  nothing is written to the journal of live decisions
