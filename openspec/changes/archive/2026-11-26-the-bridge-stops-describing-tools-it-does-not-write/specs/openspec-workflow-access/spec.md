## REMOVED Requirements

// The behaviour stays; only its home moves. Every block below is copied whole from this repository's own
// spec file, and the matching ADDED blocks stand in pi-workbench's change
// 2026-11-26-the-tool-specs-move-to-the-extension-that-writes-them, which is archived first so the text is
// never held by neither side.

### Requirement: Counts come from one call

The system SHALL answer, in a single call, how many task rows are open and how many are closed in each active change
and in a named change, reading the files at the moment of the call. The answer SHALL name the file each count came
from, so that a report and a re-check cannot disagree by silence.

#### Scenario: The closing report needs a number

- **WHEN** the agent is about to report the state of a change
- **THEN** one call gives the open count of that change with the file it counted, and the report uses that number

#### Scenario: Several changes are open

- **WHEN** the agent asks what is open in the repository
- **THEN** one call lists every active change with its open and closed counts, and no shell command was run to build
  the table

#### Scenario: A row is changed while the answer is being built

- **WHEN** the file on disk no longer matches what the call read
- **THEN** the answer says so rather than reporting a count that is no longer true
### Requirement: Closing a row carries its evidence

The system SHALL close one named row only together with the evidence line that row's own Verify line asked for, SHALL
write that evidence as the note under the row, and SHALL return the row as it was, the row as it became, and the counts
after the change. A row without a Verify line SHALL NOT be closed silently.

#### Scenario: Evidence given

- **WHEN** the agent closes a row and gives the measured output that satisfies its Verify line
- **THEN** the row is ticked, the evidence stands under it, and the answer carries the new open count

#### Scenario: No evidence given

- **WHEN** a close request arrives without evidence
- **THEN** nothing is written and the answer quotes the row's Verify line as the thing that is missing

#### Scenario: The row name is not there

- **WHEN** the named row does not exist in that file
- **THEN** nothing is written and the answer lists the nearest row names it did find
### Requirement: The wrapper answers in the CLI's own words

For every question the CLI can answer, the system SHALL run that CLI and pass its answer through, including its
failure. The system SHALL NOT invent an answer a failed CLI did not give, and SHALL NOT rephrase a schema or a template
it was given. Where the CLI's failure message sits inside its own JSON envelope, the system SHALL answer with the
sentences that envelope carries - what is wrong and, when the CLI states one, what would fix it - within the bound the
answer already keeps; it SHALL NOT fall back to a fragment of that JSON when the envelope named something readable.

#### Scenario: The CLI answers

- **WHEN** the agent asks for a change's status, a spec, or an artifact's instructions
- **THEN** the answer is the CLI's own content, addressed by change name and the command that produced it

#### Scenario: The CLI refuses

- **WHEN** the CLI exits non-zero
- **THEN** the answer carries the exit code and the CLI's own message, and adds nothing

#### Scenario: The refusal is inside the CLI's own envelope

- **WHEN** the CLI exits non-zero with a JSON answer that names the problems it found
- **THEN** the answer the agent reads quotes those problems, with the file each one is about, and not a fragment of
  the JSON that carried them
### Requirement: One call returns what is linked to a change

The system SHALL answer, for a named change, in one call: its identity (root, schema, change name), the state of its
artifacts in the CLI's own words, its open rows with the Verify lines they demand, the spec capabilities its delta
touches, the result of validating the change, and its row counts. Each part SHALL name the command or the file it came
from, so that a report can quote one part and say where that number stands. This requirement replaces the narrower
promise this same file carried before (the linked set without identity, without counts, and without the source of each
part): one text, not two that say different amounts.

#### Scenario: Picking up a change after a restart

- **WHEN** the agent resumes work on a change it has not read in this process
- **THEN** one call gives the open rows, the Verify lines they demand, the artifact states and the delta's capabilities

#### Scenario: A part has no answer

- **WHEN** the change has no delta directory, or the CLI refuses to validate it
- **THEN** that part says what it is (no delta, or the CLI's own refusal), and the other parts are answered anyway

#### Scenario: The counts ride with the parts

- **WHEN** an agent reads a linked answer in order to write its report
- **THEN** the row counts come with it, stamped with the file they were counted from, and no second question is needed
### Requirement: The wrapper's own version is visible and updated by word

The system SHALL report the installed OpenSpec version and the latest release published upstream, and SHALL answer an
update request with the exact command it would run, changing nothing until the reader asks for the named action.

#### Scenario: The agent asks what version this is

- **WHEN** the state is asked
- **THEN** the answer names the installed version, the latest upstream release, their dates, and whether this machine
  is behind

#### Scenario: An update exists

- **WHEN** the upstream release is newer than the installed version
- **THEN** the answer names the install command and no file was written

#### Scenario: Upstream cannot be reached

- **WHEN** the release query fails
- **THEN** the installed version is still reported and the answer names the unreachable part
### Requirement: The wrapper works wherever OpenSpec lives

The system SHALL take the repository as an argument and answer for that repository, so that the same tool serves
projects other than the one it was written in, and SHALL say plainly when the given directory holds no OpenSpec root.
The command the answer is built from SHALL run in the repository the call named, so that one answer never carries
counts from one project and words from another. That argument is not named `path`, which other tools of this
machine use for a file.

#### Scenario: A different repository

- **WHEN** the call names another repository that uses OpenSpec
- **THEN** the counts and statuses come from that repository

#### Scenario: No OpenSpec root

- **WHEN** the named directory has no OpenSpec root
- **THEN** the answer says that, and creates nothing

#### Scenario: The command runs where the call pointed

- **WHEN** the call names a repository that is not the one this process works in
- **THEN** the command producing the answer runs in the named repository, and the answer carries neither the process's
  own directory nor its change names

#### Scenario: The name of the repository argument is the machine's own

- **WHEN** the agent looks for the argument that names a repository
- **THEN** it is not called `path`, and no argument of these tools reads as a file
### Requirement: An instruction call names its change

When the agent asks the tool for an artifact's instructions, the tool SHALL name the change it was asked about in the
call it makes, and when no change was named while more than one is active it SHALL refuse and list the active changes
instead of letting the CLI answer with its own error.

#### Scenario: One change, named

- **WHEN** the caller names a change and asks for an artifact's instructions
- **THEN** the call carries `--change` with that name and the CLI's answer is returned unchanged

#### Scenario: Several changes, none named

- **WHEN** the caller names no change and the root holds more than one active change
- **THEN** the tool refuses, lists the active changes, and makes no call
### Requirement: A change is opened and archived through the tool

The tool SHALL open a change directory when asked, SHALL refuse a name that is not one kebab-case word and a name that
already exists, and SHALL archive a change only when the caller repeats that change's exact name. An archive asked
without the repeat SHALL be refused and SHALL name the count of open rows; nothing is written either way until the
repeat arrives.

#### Scenario: A name that is not a name

- **WHEN** the caller asks to open a change with a name containing a space, an uppercase letter, or a path separator
- **THEN** the tool refuses and no directory is created

#### Scenario: A change opens on a clean name

- **WHEN** the caller asks to open a change whose name is one kebab-case word and is not taken
- **THEN** the tool makes the call and returns the path the CLI reported

#### Scenario: Archive is asked without the repeat

- **WHEN** the caller asks to archive a change without repeating its exact name
- **THEN** the tool refuses, names how many rows are still open, and nothing is written or moved

#### Scenario: Archive is confirmed by the name

- **WHEN** the caller repeats the change's exact name alongside the request
- **THEN** the tool makes the single call and returns the CLI's answer about what it moved and what it synced
### Requirement: A shell run of a covered question meets the tool pointer first

The system SHALL notice a shell run that puts an OpenSpec CLI verb the tools already answer at a command position, and
on its first attempt SHALL NOT let it run: the answer returned instead names the tool and the exact call that asks the
same question. A verb the tools do not answer SHALL never be blocked, and a repeated run of the same command SHALL go
through with one journal line saying the pointer was read and the run was made anyway. The answer SHALL also say that
the whole command line was refused, and SHALL name what did not run after the guarded verb in that line, so that a
state change chained after a guarded verb is not lost in silence.

#### Scenario: validate asked of the shell

- **WHEN** a shell run executes `openspec validate <change> --type change --strict`
- **THEN** nothing spawns, and the answer carries `openspec_query` with `action: "validate"` and the change
  name inside its own `args`

#### Scenario: the same run is repeated

- **WHEN** the identical command is attempted again in the same process
- **THEN** it runs, and the journal carries one line naming the command and the action that was offered first

#### Scenario: a verb that is not the tool's

- **WHEN** a shell run executes `openspec init`, `openspec update`, or `openspec store list`
- **THEN** nothing is blocked and no pointer is written

#### Scenario: a grep over the skills text

- **WHEN** a shell command mentions `openspec validate` inside a quoted search pattern rather than at a command
  position
- **THEN** the run is not blocked

#### Scenario: a state change chained after the guarded verb

- **WHEN** one shell line carries a guarded OpenSpec verb and, chained to it, a command that would change state
- **THEN** the refusal names the tool and the exact call to use instead
- **AND** it says that the whole line was refused, so the chained command did not run either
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
### Requirement: A list of OpenSpec questions answers in one call

The system SHALL answer a list of questions about one OpenSpec project in a single call, each answer under the
question that produced it, in the order the caller gave. A call that carries the list and no question of its own
SHALL be answered from the list alone. A call that carries both answers the question of its own first, and a
question the list also asks is answered once. A call that carries neither SHALL be refused in words that name both
arguments and run nothing. The call SHALL NOT write anything, whatever the list holds. A list the answer would not
fit SHALL be refused whole, naming its length, and nothing runs for it.

#### Scenario: A change is picked up after a restart

- **WHEN** one call asks for the open rows, the artifact states, the validation and the counts of one change
- **THEN** four answers come back under four headings from one call, and no shell command ran between them

#### Scenario: The list is the whole call

- **WHEN** a call carries the list of questions and names no question of its own
- **THEN** every element of the list is answered under its own heading, in the order given, and no element of the
  list is refused for want of a question outside it

#### Scenario: Neither a question nor a list

- **WHEN** a call carries neither a question of its own nor a list
- **THEN** the call is refused in words that name the two arguments it could have carried, and 0 commands ran

#### Scenario: The list is too long for one answer

- **WHEN** a list arrives whose answers would not fit the cap the answer is allowed
- **THEN** the call is refused, the refusal names how many questions were asked, and 0 commands ran

#### Scenario: One question of the list is malformed

- **WHEN** one element names an action that does not exist or is missing the argument it needs
- **THEN** that element answers with the refusal the same question would get alone, and the other elements are
  answered
### Requirement: A question asked of a read never writes to the project

The system SHALL answer the read verbs from the read call and refuse its write verbs there in words that name the tool
which asks for the caller's named word first, running no command for a refused verb and offering no write verb in the
schema of the read call.

#### Scenario: A read is asked to archive

- **WHEN** the read call carries the archive verb with a change name
- **THEN** the answer refuses in the reader's words, sends the caller to the tool that asks for the name to be
  repeated, and 0 commands ran

#### Scenario: The reads stay available

- **WHEN** the schema of the read call is read
- **THEN** it offers the read verbs and no write verb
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
### Requirement: A wrong argument is answered with the arguments that action takes

When a call reaches these tools with an argument the chosen action does not use, or without one it requires, the
answer SHALL name the arguments that this action takes, in the answer the agent reads, and SHALL NOT answer by
describing the whole tool again.

#### Scenario: An action asked without its change

- **WHEN** the agent asks a per-change action and gives no change name
- **THEN** the answer names that action's own arguments and runs nothing

#### Scenario: An argument meant for another action

- **WHEN** the agent passes an argument the chosen action does not read
- **THEN** the answer says which arguments this action reads, and no command runs

#### Scenario: An element of a batch named without its action

- **WHEN** an element of a batch question carries an action argument at the wrong level
- **THEN** the answer names that element's own action alongside the arguments it reads, and no command runs for it

#### Scenario: A batch call refused at the top names the actions its list carries

- **WHEN** a call carrying a list of questions puts one question's argument at the top of the call
- **THEN** the answer names the actions the list carries rather than an empty one, and 0 commands run
### Requirement: A tool name says what the tool is about

The tools that report on, or plan the update of, the OpenSpec installation SHALL be named for that installation, so
that a name cannot be read as a statement about the tool itself.

#### Scenario: The agent chooses between reading state and planning an update

- **WHEN** the agent looks at the names of the two tools that speak about the OpenSpec install
- **THEN** each name carries the installation as its subject, and neither reads as the state or the update of the
  tool being called

#### Scenario: Nothing points at the old names

- **WHEN** the rules, the skills and the specs of this project are searched for the names the two tools carried
  before
- **THEN** the search returns nothing
### Requirement: A call that asks several questions answers all of them

The query call SHALL answer every question a call carries, the call's own action first and then the questions
of its list in the order they were given, and it SHALL say in the answer what it ran. A question that appears
twice in the call SHALL be answered once. The cap on a batch SHALL count every question the call answers, and
a refusal over the cap SHALL state the number it counted and run no command.

#### Scenario: an action and a list arrive together

- **WHEN** a call carries an action of its own and a list of questions
- **THEN** the answer holds the action's question under its own heading, first, and each list question after it
- **AND** the answer says that the call's own action ran as the first question of the batch
- **AND** the number in every heading counts the whole batch the call answered

#### Scenario: the same question is in the action and in the list

- **WHEN** the call's own action and its arguments match a question already in the list
- **THEN** that question runs once
- **AND** the answer says it was already in the list

#### Scenario: a batch over the cap with the call's own action added

- **WHEN** adding the call's own action to the list puts the count over the cap
- **THEN** the call runs no command
- **AND** the refusal states the count it reached and the cap

#### Scenario: a call that asks one question

- **WHEN** a call carries an action and no list
- **THEN** the answer is what it was before this requirement: that question's answer and nothing else
### Requirement: A row's criterion reaches the agent in full

The query tool SHALL read a row's Verify line as the whole criterion the file holds: the label line and every line indented deeper beneath it, joined into one sentence. It SHALL print that sentence whole wherever it quotes a criterion, and SHALL NOT fold a measured note or a neighbouring row into it.

#### Scenario: a criterion that wraps over three lines

- **WHEN** a row's Verify sentence is written on a label line and two lines indented deeper
- **THEN** the answer carries all three as one sentence, joined with single spaces
- **AND** the words that sit only on the last line are present in the answer

#### Scenario: a closed row's evidence is not part of the criterion

- **WHEN** a closed row carries a measured note under its Verify line
- **THEN** the Verify the answer quotes ends where the criterion ends
- **AND** the note is not joined into it

#### Scenario: the closer refuses a tick without evidence

- **WHEN** a call asks to close a row and carries no evidence
- **THEN** the refusal quotes that row's Verify line whole
- **AND** the sentence it quotes is the one the file holds, not its first clause

#### Scenario: a criterion written on one line

- **WHEN** a row's Verify fits the line its label sits on
- **THEN** the Verify is that line, unchanged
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
### Requirement: The open-row answer is bounded and says what it bounded

The system SHALL accept a bound on how many open rows the answer lists for one change, and SHALL state the whole
counts of that change regardless of the bound. Rows the bound leaves out are counted out loud, with the call that
lists the rest.

#### Scenario: A bound under the open count

- **WHEN** the open rows of a change are asked for with a bound of 5 and the change holds 23 open rows
- **THEN** the answer lists 5 rows whole, names 23 as the open count, and says how many were left out

#### Scenario: No bound keeps today's answer

- **WHEN** the open rows of a change are asked for with no bound
- **THEN** every open row is listed with its Verify line, as the answer does today

#### Scenario: A bound cannot hide a count

- **WHEN** an answer under a bound quotes the rows of a change
- **THEN** the closed, open and total figures it carries are the figures the checklist holds, not the rows listed
### Requirement: The strict check is askable of the read door

The door that answers this project's OpenSpec questions SHALL take the strict check as an argument of its
validation question, SHALL pass the CLI's own flag for it and no other flag, and SHALL name in its answer the
command the CLI actually ran. No shape of this argument writes anything to the project.

#### Scenario: Strict asked

- **WHEN** the validation question is asked with the strict argument set, for one item or for the whole tree
- **THEN** the command named in the answer carries the CLI's `--strict`, and the answer is the CLI's own verdict
  and counts

#### Scenario: Strict asked as false

- **WHEN** the validation question is asked with the strict argument set to false
- **THEN** the command named in the answer carries no `--strict`, and the CLI's default verdict is what comes back

#### Scenario: Strict not asked at all

- **WHEN** the validation question is asked with no strict argument
- **THEN** one named item is still validated strictly, as it has been since 2026-11-09, and a whole-tree validation
  keeps the CLI's default

#### Scenario: Strict asked of an action that runs no check

- **WHEN** the strict argument arrives with an action that runs no CLI check
- **THEN** the answer names the arguments that action does read, and 0 commands ran

#### Scenario: A whole-tree check that refused items names them

- **WHEN** the validation question is asked with no item named and the CLI exits non-zero having printed its
  per-item verdicts
- **THEN** the answer names the items it refused with the reason the CLI gave each, states how many items passed
  and how many were checked, and names the question that asks one item on its own
### Requirement: An upgrade is quoted as a pair of versions and re-asked everywhere

The machine SHALL replace its OpenSpec install only on the reader's named version, and the answer SHALL quote the
installed version with its build date before the call and after it, beside the newest upstream release and the age of
that fact. After the replacement, every answer the wrapper carries SHALL be asked again of the new install, and any
path the old install's shape was relied on SHALL be read from the new one rather than remembered.

#### Scenario: The pair is quoted, not the act

- **WHEN** the reader names the version and the install runs
- **THEN** the answer carries the version and date it replaced and the version and date it now runs, and no row of
  work closes on the word "updated" alone

#### Scenario: A remembered hashed path is not trusted

- **WHEN** an answer or a test quotes a template path from the previous install
- **THEN** the path is asked again of the new install and read from disk, and the answer names the old directory and
  the new one

#### Scenario: A changed answer is named, not absorbed

- **WHEN** the new CLI words one of the wrapper's answers differently or drops an argument it used to take
- **THEN** the answer of the row that re-asked it names the difference, and the wrapper is fixed or the difference is
  written down before the change closes
### Requirement: The project takes no second copy of the CLI's generated surface

A project of this machine SHALL keep the skills it writes itself and SHALL NOT gain a second copy of the CLI's skills
or command files unless the reader asks for them, and the settings a new CLI retires but still accepts SHALL be left
as they stand in the reader's own configuration rather than rewritten by a project.

#### Scenario: The shared skill folder stays empty here

- **WHEN** the project is inspected after the CLI that writes `.agents/skills/` is installed
- **THEN** no file lies under that path in the project, and the skills the repository owns are counted where they are
  kept

#### Scenario: A retired setting survives its retirement

- **WHEN** a new CLI stops giving effect to a setting the machine's configuration still carries
- **THEN** the configuration is quoted as it stands, and no project edits the reader's file to remove it
### Requirement: A checklist row that wraps is read whole

The system SHALL carry a checklist row that continues over several lines as one row - its text and its criterion to the
end - in whatever answer it draws from the CLI's reading of the checklist, and the row SHALL NOT be cut at its first
line break.

#### Scenario: A Verify line over four lines arrives complete

- **WHEN** a row's criterion is written across four lines of the checklist and the guidance for a change is asked
- **THEN** the answer carries that criterion whole, and its length is quoted as measured

#### Scenario: A single-line row is untouched

- **WHEN** a row that fits one line is read by the same answer
- **THEN** the text it carried before the reading is unchanged
### Requirement: A checklist row is created with its context

The writing door SHALL refuse a call that adds a row to a change's checklist when that call carries neither the
files the row touches nor a note about it, and the refusal SHALL name the row's Verify line and the argument that
was not given. A refused call writes nothing: neither the checklist nor the record beside it changes.

#### Scenario: A row with no context is refused

- **WHEN** a call adds a row carrying only its text and its Verify line
- **THEN** the call is refused, the checklist keeps its rows untouched, and the refusal quotes the Verify line of
  the row that was asked for

#### Scenario: A note alone is context enough

- **WHEN** a call adds a row with one sentence of note and no files
- **THEN** the row is written, because the note is context the next session can read

#### Scenario: The refusal says which argument was missing

- **WHEN** the row is refused for having no context
- **THEN** the answer names the arguments that carry files and notes, so the caller can make the call again with
  them
### Requirement: One call writes a row and its record entry

The writing door SHALL write a new checklist row and the context attached to it as one act: the row enters the
checklist and the files and notes enter the record beside it under the row's number, or neither is written. The
answer SHALL carry the counts of the checklist after the write and the number of the row it wrote.

#### Scenario: Both halves appear together

- **WHEN** a row is written with its files and its notes
- **THEN** the checklist holds the row and the record holds that row's number with the same files and notes

#### Scenario: A record that cannot be written leaves no row

- **WHEN** the record beside the checklist cannot be written
- **THEN** the checklist keeps its previous rows, and the answer says the write did not happen

#### Scenario: The row just written is the row offered next

- **WHEN** the work door is asked for the next task after the write, and that row is the first open row of the
  checklist
- **THEN** it offers that row with the criterion the writing call carried and the files and notes it attached
### Requirement: A written row joins the shape of its checklist

The writing door SHALL take the group, the row number, the checkbox and the indent of the Verify continuation from
the checklist file it writes into, and it SHALL place the row in the group the call names or, when the call names
none, in the last group the file holds. When several rows are written into one checklist, each SHALL sit under the
heading of the group its call named, in the order that file's groups are written in, and the strict check of the
checklist SHALL find nothing to say about a row number and a group that disagree.

#### Scenario: A file that indents its Verify line keeps that indent

- **WHEN** a row is written into a checklist whose Verify lines are indented by two spaces
- **THEN** the new row's Verify line carries the same two spaces, and the file parses as it did before

#### Scenario: The number follows the group

- **WHEN** a row is added to a group that already holds three rows
- **THEN** the new row carries the group's next number, and no existing row is renumbered

#### Scenario: rows written across two groups in one checklist

- **WHEN** one run writes a row into the second group of a checklist and a row into its third group, in either
  order
- **THEN** each row appears under the heading of the group its call named, and the file's own order of groups is
  not disturbed

#### Scenario: the strict check agrees with the file

- **WHEN** the checklist is checked strictly after rows were written through the door
- **THEN** the check reports no mismatch between a row's leading number and the group heading over it
### Requirement: An artifact is written whole through the door

The writing door SHALL write a change's `proposal.md`, `design.md` and `tasks.md`, and a delta under
`specs/<capability>/spec.md`, from content the call carries. It SHALL refuse a delta that claims to change a
capability the project holds no directory for, naming the capabilities that do; a delta of ADDED requirements may
open such a capability, and its answer SHALL name the capability as new and say that creating its directory under
`openspec/specs/` belongs to the archive.

#### Scenario: A named capability that does not exist is refused

- **WHEN** a call writes a delta that carries MODIFIED or REMOVED requirements under a capability directory that is not in the project's specs
- **THEN** the call is refused, no file is created, and the answer lists the capabilities the project holds

#### Scenario: The guidance of the kind reaches the caller

- **WHEN** the caller asks the project door for the instructions of an artifact kind
- **THEN** the same kind written through this door keeps the sections those instructions name
### Requirement: The doors name each other's questions

The system SHALL carry in the description and the argument list of each OpenSpec door - the door that asks the
project's questions, the door that answers where the work stands, and the door that writes artifacts - the
questions that door does not answer and the door and call that do. No question is offered at a door that cannot
answer it.

#### Scenario: An agent hunting for the next row reads the project door first

- **WHEN** the questions and arguments of the project door are read by a session looking for the next row to work
- **THEN** that text names the work door and spells out the call that asks the next task there

#### Scenario: An agent hunting for validation reads the work door first

- **WHEN** the questions and arguments of the work door are read by a session looking for the change's strict
  validation
- **THEN** that text names the project door and spells out the call that asks the validation there

#### Scenario: An agent hunting for a row that is not written yet reads the writing door

- **WHEN** the questions and arguments of the writing door are read by a session that has a row to add
- **THEN** that text names the context the row must carry and the call that closes a row once it is done

#### Scenario: No question lives at two doors

- **WHEN** the argument lists of the three doors are read together
- **THEN** no question appears in two lists, and each list names the door where the missing question lives
### Requirement: A backlog item is opened as a change

An item of work the project has accepted but does not intend to work today SHALL enter the project as an active
change whose proposal names the problem and the capability it will touch, and SHALL carry no task rows until it is
picked up. The project SHALL NOT keep a list of such items in a file its tools do not read.

#### Scenario: An idea is queued rather than written into a file

- **WHEN** a run is asked to record work the project wants but will not start now
- **THEN** it opens a change carrying a proposal, and the project's change list names that change
- **AND** no checklist row is written for work nobody has taken

#### Scenario: The change answer tells a queued item from worked business

- **WHEN** the active-change answer is taken over a project holding one change with rows and one change with a proposal and no rows
- **THEN** each line says which of the two it is, and the counts of open rows are not mixed between them

#### Scenario: A queued item is picked up

- **WHEN** a run takes a queued change and writes its first row
- **THEN** the row arrives through the row door with the files it touches and the notes it needs, and the change reads as work in progress from that write
### Requirement: A change may open a capability its project does not hold

A delta whose requirements are all ADDED SHALL be written for a capability the project holds no directory for, and
the answer SHALL name the capability as new and name the archive as what creates its directory under
`openspec/specs/`.

#### Scenario: A delta of added requirements opens a capability

- **WHEN** a call writes a delta whose requirements are all ADDED under a capability name the project holds no directory for
- **THEN** the delta is written inside the change and the answer names the capability as new
