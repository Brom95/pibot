## REMOVED Requirements

// The behaviour stays; only its home moves. Every block below is copied whole from this repository's own
// spec file, and the matching ADDED blocks stand in pi-workbench's change
// 2026-11-26-the-tool-specs-move-to-the-extension-that-writes-them, which is archived first so the text is
// never held by neither side.

### Requirement: The machine carries the checklist for its own tools

The system SHALL install, machine-wide and for every project a session runs in, the checklist a review of the tools
a repository adds to an agent's own session works through. The checklist SHALL be found by the moment it applies - a
tool added, a tool changed, a review of the tool surface written - and SHALL NOT be a standing rule repeated into
every request. The checklist SHALL reach the text of a tool as well as its shape: the four parts a description owes,
and the source of any standard in it that this project did not measure itself. A review of the surface SHALL state
what that surface costs every request, measured as characters and approximate tokens of the descriptions it sends,
and SHALL keep a budget for that cost in the repository, where a later run re-measures it against the baseline a
dated note records. A trim that removes a sentence carrying a measurement is a loss and not a saving.

#### Scenario: The checklist is complete enough to review against

- **WHEN** the checklist is opened to review or to write such a tool
- **THEN** it covers naming the call the tool replaces, the shape of a workflow over an API passthrough, names that
  do not clash across the machine, signal over plumbing, bounded answers with honest counts, refusals that teach,
  where the agent's authority boundary belongs, and what a description must say about its own actions

#### Scenario: A tool is added

- **WHEN** a session adds or changes a tool it intends the agent to call
- **THEN** the checklist is available to that session under the machine's own skills, with no path of this
  repository in it

#### Scenario: A review of the tool surface is written

- **WHEN** the reader asks what to improve about the agent's tools, or a review of them is being written
- **THEN** the review works through the checklist and names the number each of its claims rests on

#### Scenario: The apparatus that used to route the agent is gone

- **WHEN** a standing routing table or measuring apparatus is withdrawn from the machine
- **THEN** what it knew moves into the descriptions of the tools it steered, and no smaller table takes its place

#### Scenario: A description is checked as text

- **WHEN** the checklist is worked through the description of one tool
- **THEN** it asks for four things in that text: what the tool answers, the call it stands in for, which argument
  each action reads with what it answers, and what the tool does not answer and where that belongs instead

#### Scenario: A standard comes from outside this project

- **WHEN** the checklist or a review states a standard this project did not measure itself
- **THEN** it names where the standard came from and when it was read, beside the number this project measured

#### Scenario: The cost of the surface is measured, not felt

- **WHEN** a review reports that the surface's descriptions grew or were trimmed
- **THEN** it names the character and token figures, the file they were measured from, and that the figure is
  multiplied by every project the surface is installed into

#### Scenario: The budget is re-measured rather than re-argued

- **WHEN** a later change adds or rewrites a description
- **THEN** a run in the repository answers the current figures against the recorded baseline, and the change is
  refused only when a bound it states is crossed

#### Scenario: A sentence carrying a measurement survives a trim

- **WHEN** shortening a description would remove the measured case that put a sentence there
- **THEN** the review keeps the sentence and names the measurement, rather than reporting the token saving
### Requirement: A claim about a tool carries where its number can be re-run

Every claim a review rests on a measurement SHALL be recorded with its evidence in a dated research note kept with
the change that made the claim, naming what the next review is to re-measure rather than re-argue, and the review
SHALL state plainly which of its findings were measured and which were read off the shape of the code. When the
claim is about what a session spent, the note SHALL name the transcript it was read from and the window it was read
with, and the machine SHALL carry the instrument that reads a session transcript and counts the doors the agent
called and the shell readings they were to replace as two numbers, per window and for the whole session. The same
instrument SHALL answer the reach question across the sessions of a window - for each tool of the machine: was it
registered, was it declared to the model, was it called - and SHALL treat a session of the harness started from
inside another session as a session of its own, naming the call that started it, rather than as one shell call.
A measurement written for one run only, in a place the repository does not keep, SHALL NOT be cited as evidence a
later review can re-run. Every class the instrument counts SHALL be named in words that say what its pattern
matches, and a class quoted in a report SHALL NOT gather documents the machine's own doors do not answer. A check
written to show that something is absent SHALL be reported as a check that answered, when the absence is the
answer asked for, and SHALL NOT be counted among the wasted moves.

When the calls of a session are carried inside one wrapper tool - the mode in which the model is shown a script tool and every call it really makes sits in that script's text - the instrument SHALL state that mode where the two numbers stand, SHALL answer the doors read out of the scripts as counts of their own beside them, SHALL keep apart the doors whose script came back an error, and SHALL name the deeper reading that goes through the same record and names every script that died with the error it died on. A door count quoted in a report SHALL name the reading that printed it, and the count taken from the names on the calls SHALL NOT be merged with the count read out of the wrapper scripts: the same transcript can answer zero to one and hundreds to the other, so a bare door count names neither reading and cannot be re-taken by the command a later review would run.

#### Scenario: A finding is written down

- **WHEN** a review reports a gap it measured in a tool's use
- **THEN** the note carries the source of the outside claim, the evidence quoted from the agent's own surface, and
  the number the next review re-runs

#### Scenario: A finding is inferred, not measured

- **WHEN** a finding rests on how names or text are shaped rather than on an observed call
- **THEN** the note says so, and says what sighting would confirm or close it

#### Scenario: The next review reads the note first

- **WHEN** a later review begins work on the same surface
- **THEN** it reads the newest dated note that touches tools, and disagrees with a number by re-measuring it

#### Scenario: A cost claim is read again from a later session

- **WHEN** a later review wants to know whether the doors it added took the shell readings down
- **THEN** it runs the instrument over the newest transcript, and the answer prints the door calls and the shell
  readings of planning files as two numbers for the window asked and for the session, beside the counts the earlier
  note recorded

#### Scenario: The reach question is re-measured, not remembered

- **WHEN** a review asks whether the doors kept out of the model's sight cost a session anything
- **THEN** the instrument answers, over the sessions of the window it is given, with the three counts per tool -
  registered, declared, called - and lists the nested harness sessions separately from the shell calls that
  started them

#### Scenario: A measurement that cannot outlive its run is not evidence

- **WHEN** a review would cite a figure produced by a script kept outside the repository
- **THEN** the figure is either re-taken by the instrument the repository keeps, or the finding is written as read
  off the code and says so

#### Scenario: a class name that promises more than the pattern matches

- **WHEN** the instrument prints a count of shell readings of planning files
- **THEN** the pattern behind that count names the files the doors answer - the checklist, the proposal, the
  design, a spec delta, the work record - and not any path under the planning directory
- **AND** the printed line names the class, so that a report can quote it without widening its meaning

#### Scenario: an absence that is the wanted answer

- **WHEN** a command in the session exists to show that a pattern occurs zero times, and it exits nonzero for
  exactly that reason
- **THEN** the instrument reports it as a check that answered, naming the count it returned
- **AND** the wasted-move count does not grow by it

#### Scenario: a call the harness sent back for another attempt

- **WHEN** a call in the session was returned by the harness to be tried again - a read record that expired, an
  anchor that was not in the file, a submit that applied in part
- **THEN** the instrument reports it in a class named for what happened, with its count for the window and for the
  session
- **AND** the wasted-move count does not grow by it, because the call was retried rather than wasted

#### Scenario: a sighting quoted from the record it came from

- **WHEN** a report quotes the calls that surrounded one numbered call of a transcript, and a later review wants
  that quote re-taken
- **THEN** the instrument prints those calls from the same walk it already makes, given the call number, and no
  second script is needed
- **AND** the figure or quotation in the report is re-taken by that one command

#### Scenario: A door count names the reading that printed it

- **WHEN** a report quotes how many doors a session called, or how many readings of planning files its shell still did
- **THEN** the report names the reading that printed the figure, and the count read off the names on the calls and the count read out of the wrapper scripts stay apart rather than becoming one number
- **AND** the named reading gives that figure back when the next review runs it, and the other reading is allowed to answer zero for the same transcript only if it says, beside the zero, that this mode hides the doors
### Requirement: A measurement that changes code names the text it changes

A measurement that changes a file in order to show what a test would catch - a mutation, a probe, a temporary
break - SHALL take the text it means to replace from the file it is about to change, SHALL refuse when that text
is not in the file, and SHALL name the file and the text it looked for in the refusal. Such a measurement SHALL
NOT report the absence of an effect as a result.

#### Scenario: The anchor moved

- **WHEN** the text the measurement means to replace is not in the file, because an earlier edit or an automated
  rewrite changed it
- **THEN** the measurement refuses, names the file and the text it looked for
- **AND** no byte of the file is written

#### Scenario: The anchor is there

- **WHEN** the anchor is found in the file
- **THEN** the measurement applies the change, runs the named test, and prints the anchor it used with the result
- **AND** the file is left as it was found
### Requirement: Text meant for another program travels as its own value

A measurement or a tool call that carries a longer text - an evidence note, a commit message, a line quoted from
a log - SHALL pass that text as a value of its own, and SHALL NOT fold it into the source of the script that
carries it, where the script's quoting can end it early. Text that would reach a file still carrying an
unresolved substitution marker SHALL be refused before the file is written, and the refusal SHALL name the marker
and where it stands in the text; the same text sent again, with the marker replaced by the value it was meant to
carry, runs, with one journal line for the event.

#### Scenario: The text is longer than the script that carries it

- **WHEN** a note or a quoted line is given to a script as part of the script's own source
- **THEN** the call is refused or the text is corrupted, and this is measured rather than assumed
- **AND** the same text passed as one value of its own reaches the program unchanged

#### Scenario: a marker reaches for a file

- **WHEN** a write or an edit carries text with an unresolved substitution marker in it
- **THEN** the first attempt is refused, naming the marker and the place it stands in the text
- **AND** the file is left unwritten, and the repeated call writes it with one journal line for the event
### Requirement: The installed surface names the repository it comes from

An answer reachable from any project on the machine SHALL name the repository that is the source of the agent-side
files this repository installs machine-wide, and the map from each installed file to its source. Where that checkout
is absent from the machine, the answer SHALL say so plainly and SHALL NOT invent a path. The same answer SHALL name
where the harness that runs the session is installed, so that a session reading that program's own code reaches it
without writing the path from memory, and SHALL NOT name a harness path it has not read. The same door SHALL also
answer the installed machine itself in one call: what the harness lists as the packages of the machine, what this
repository's own check says about its installed files, and what a session started after that install registers,
with its counts.

#### Scenario: A session in another project finds the source without a hunt

- **WHEN** a session running in a project that is not this repository asks where the tool surface it is using comes
  from
- **THEN** one answer names the source repository and the installed-file to source map, and no filesystem search
  was needed to get there

#### Scenario: Absent checkout is an honest answer

- **WHEN** the machine carries the installed files but not the repository they came from
- **THEN** the answer names the installed paths and says the source is absent from this machine

#### Scenario: A defect found elsewhere reaches its source

- **WHEN** a session in another project finds a defect in the installed surface and records the finding in its own
  work
- **THEN** the answer it got names the source repository, so the finding can be carried there instead of dying in
  the other project's checklist

#### Scenario: The program running the session is named, not guessed

- **WHEN** a session asks the surface answer where the harness that runs it is installed
- **THEN** one line names that installation path as read from the machine, and the session can read code there
  without a search or a remembered path

#### Scenario: The installed machine is answered in one call

- **WHEN** a session asks the surface door what the installed surface of this machine is after an install
- **THEN** one answer carries the package listing, this repository's check line and the counts a session started
  after the install registers, and each line names where it was read
### Requirement: A reach claim is settled by a live probe

A review that claims a session can reach a tool the model is not shown SHALL settle it by starting one session of
the harness with the tools that read the filesystem withheld, asking that tool by its exact call, and quoting what
the probe cost: the project it ran in, the tools withheld, and the number of calls it took. A claim of reachability
read from a harness's documentation alone SHALL say that it is a reading of documentation.

#### Scenario: The probe runs

- **WHEN** a review reports that a door hidden from the model is still reachable
- **THEN** it names the probe: the other project the session ran in, the tools it was denied, the exact call made,
  and the calls it cost

#### Scenario: The price of a search is shown, not assumed

- **WHEN** the probe asks the surface's own counts twice, once before a tool search and once after it
- **THEN** both count-pairs are quoted apart, so that what the search added is visible as a number

#### Scenario: No probe was run

- **WHEN** a reachability claim arrives with no probe behind it
- **THEN** the claim is labelled as a reading of documentation, and the note says what probe would confirm it
### Requirement: A cited failure is reproducible when the row closes

Evidence written under a closed task row that cites a failing run - a test that went red, a count printed - SHALL
name the reading that reproduces that failure at the moment the row closes. Where the subject of that test is
already in the working tree, the reading SHALL be taken against the commit the change starts from, and the note
SHALL say which commit and which file were run. A failure quoted from memory is not evidence, and the row stays
open until the reading is taken.

#### Scenario: The implementation is already in the tree

- **WHEN** a row would close on the words of a red test whose subject the working tree already holds
- **THEN** the evidence names the reading that printed those words now - the previous commit, the file run - and
  the row closes only after that reading exists

#### Scenario: The red is quoted live

- **WHEN** the failing run was watched in the same working tree the change edits
- **THEN** the evidence quotes that run and names the command, with no reproduction asked for

#### Scenario: A reproduction disagrees with the remembered red

- **WHEN** the reproduction prints a different failure from the one the row remembered
- **THEN** the note quotes what was printed, says what was expected, and the row is not closed on the remembered
  words
### Requirement: A check that reads the project's own work files survives the work finishing

A check that reads the project's own work files - a task checklist, a work record - SHALL ask about the shape of
those files, not about the state of the work in them, and SHALL NOT fail because the work it reads has finished.
Where nothing is left open, the check SHALL read the finished artifact whole, or say the work is finished and pass.
A change that carries a written proposal and no rows at all SHALL be read as a queued item and named as such, not
as a failure, while a change that carries neither a proposal nor a checklist SHALL still fail by name.

#### Scenario: the last row closed today

- **WHEN** such a check runs on the day its own change reached every row closed
- **THEN** it answers from the finished checklist's rows, or states that the work is finished and passes
- **AND** no test fails for want of open work

#### Scenario: a wrong path is not mistaken for finished work

- **WHEN** the check finds no work file at all where it looks
- **THEN** it fails, naming the directory it read
- **AND** finished work and a wrong path are told apart

#### Scenario: A queued item is read as queued

- **WHEN** the check meets a change directory holding a proposal and no task rows
- **THEN** the answer names that change as a backlog item and its exit does not call it a failure
- **AND** a directory holding neither a proposal nor a checklist is still named as a failure
### Requirement: A fixture for a shape of text is quoted from where it was seen

A test that pins a detector of text shapes - a prose tell, a class of calls, a pattern over documents - SHALL take
its failing fixture from the document or record where the shape was seen, so the red run can be checked against a
real sighting. A fixture invented from memory that passes against the un-fixed instrument is a vacuous fixture and
SHALL be replaced by the quoted one before the row that adds it closes.

#### Scenario: the invented fixture goes green too early

- **WHEN** a fixture written from memory passes against the instrument as it stands, before any code of the row is
  written
- **THEN** the row stays open, and the fixture copied out of the measured document - which goes red for the reason
  the row names - replaces it
- **AND** the replaced fixture and the document it came from are named in the row's evidence

#### Scenario: the red run is quoted as evidence

- **WHEN** the row's evidence quotes the failing test
- **THEN** it names the document the fixture was copied from, so a later reader can open that document and see the
  shape the test now pins
### Requirement: The standing machine rules arrive from the extension that runs the session

The system SHALL compose the standing machine rules inside the extension every pi process of the machine loads, and
SHALL deliver them to a session as a named part of the prompt the harness can diff and replace. The rules SHALL NOT
depend on a file some installer copied into the machine beforehand.

#### Scenario: A session starts with no rules file installed

- **WHEN** a pi process of this machine starts a run in a machine state where no rules file exists at the agent
  directory
- **THEN** the session is still shown the standing machine rules, as the same named prompt section the extension
  writes, and the harness reports that section among the parts of its prompt

#### Scenario: The standing text changes between two runs

- **WHEN** a session already running is handed a standing text that differs from the one it has
- **THEN** the harness patches only that part of the prompt rather than replaying the whole prompt to the model
### Requirement: The standing rules are measured as they are composed

The system SHALL state the standing rules as one text the tests measure as they ship: a bound on its size, a bound on
the share of its sentences that run long, and an assertion that it names the way to a tool the session was not shown
beside the shell that way comes before. Neither number SHALL be read out of a file the installer owns.

#### Scenario: The standing text grows past its bound

- **WHEN** the composed standing text exceeds the bound the surface check states
- **THEN** the check fails naming the measured character count and the bound, and the text does not ship

#### Scenario: The standing text goes stale against the live surface

- **WHEN** the standing text describes tools or counts of the machine surface that the run-start message also reports
- **THEN** the standing text carries no such copy: the mode, the tool names and the counts come from the message the
  process writes about itself
### Requirement: The installer writes no rules file into the agent directory

The installer of this repository SHALL NOT copy or own a rules file at the agent directory, and its check SHALL NOT
report one. A file at that path belongs to whoever put it there.

#### Scenario: A reader keeps his own rules file

- **WHEN** a file named AGENTS.md sits at the agent directory and this repository's installer runs over it
- **THEN** the installer neither reads it, reports it, nor rewrites it

#### Scenario: The machine used to have the installed copy

- **WHEN** the installed copy is removed from a machine that had it
- **THEN** the installer's check answers that nothing is missing, and a pi process started afterwards still reads the
  standing rules from the extension
### Requirement: The machine rules name the way to a tool, not the tools of one repository

The system SHALL carry, in the machine-wide rules text every session of this machine reads, one named way to reach a
tool that is registered on the machine and not declared to the session, and SHALL NOT list such tools by the names
one repository gave them. The rules SHALL state that a session is to ask that way for tools before it does through
a shell work that a registered tool already answers.

#### Scenario: A registered tool is hidden from the model

- **WHEN** a tool registered on this machine is not declared to a session
- **THEN** the standing rules text names the call that finds it, and no name of that tool appears in that text

#### Scenario: A session is about to rebuild a tool in a shell

- **WHEN** the standing rules text is read by a session about to run a shell command answering something a
  registered tool answers
- **THEN** the rules tell it to ask for tools first, and name that asking as the step before the shell rather than
  an alternative to it

#### Scenario: A list of names is withdrawn from the standing text

- **WHEN** the rules stop naming the tools of one repository
- **THEN** the figures saying what each hidden tool costs or saves every request stay in the standing text or in
  the change that withdrew the list, so the withdrawal reads as a measured trim and not as a lost fact
### Requirement: A session is told which tool mode it runs in

The system SHALL tell a session whose harness runs every tool call through a script what that mode is, at the start of
a run, and SHALL name in the same message the tools the repository registers that the model is not shown, the way a
script calls them, and the counts the process reports for its own surface. A session in another mode SHALL NOT be
handed that message.

#### Scenario: A codemode-only run begins

- **WHEN** a session whose harness reports the script-only tool mode begins a run
- **THEN** the session is handed a message naming that mode, naming the registered tools of this repository that the
  model is not shown, and stating as three numbers how many tools that repository registers, how many are declared to
  the model and how many are hidden

#### Scenario: A run begins in another mode

- **WHEN** a session whose harness does not report the script-only tool mode begins a run
- **THEN** no mode message is handed to it, and the tools of that repository keep the reach their own definitions
  declare
### Requirement: A script-only session is not declared a model-side finding call

The system SHALL keep the model-side tool-finding call out of the tools declared to a session whose harness runs every
tool call through a script, and the standing rules text SHALL name the finding call that lives inside the script as
the way to a tool the session was not shown.

#### Scenario: The model-side finding call is declared to a script-only session

- **WHEN** a session in the script-only tool mode has the model-side finding call among its declared tools
- **THEN** the extension removes it from the declared set, and every tool that repository registers stays registered
  and callable from a script

#### Scenario: A session looks for the way in the standing text

- **WHEN** a session reads the machine rules for the way to a tool it was not shown
- **THEN** the rules name the finding call that answers from inside a script, and name asking it as the step before a
  shell does the same work by hand
### Requirement: The text a door costs is bounded where it is actually paid

The machine SHALL bound the text of the doors it registers on the surface a session actually pays for: a door
that is deferred and loaded on demand is measured and bounded as deferred text, and the figure before any trim
is recorded with the date it was measured and the reading that produced it, so a later run can tell a shrink from
a drift.

#### Scenario: A deferred door grows back

- **WHEN** a row adds prose to a door that pi does not declare to the model
- **THEN** the surface test fails naming the deferred total, the bound it is over, and the reading that printed
  both

#### Scenario: A trimmed door says what it cost before

- **WHEN** a change lowers the text a door carries
- **THEN** the recorded figure names the number before the trim, the number after it, the day each was read, and
  the part of the door - description, parameter descriptions, guidelines, snippet - that lost the characters
### Requirement: Guidance a door gives in prose has a refusal where the rule bites

When a door's text warns the model away from a call the code can detect, the machine SHALL move that warning into a
machine-written statement the run is given beside the call. A warning that redirects the run to another tool - a
question a ready-made door answers more directly - SHALL NOT hold the call back: the call runs, and the statement
carrying the exact call to make instead travels with its result. A warning that states a requirement the very same
call can satisfy - the evidence a closed row carries, a text that still holds a leftover substitution marker - SHALL
stay a refusal whose text names what was wrong, what was wanted, and the exact call to send instead, and it SHALL be
given every time the same call is brought. Passing a refusal by repeating the call unchanged is not an answer the
machine may rely on. Prose that prevents something no code can detect stays in the door's text.

#### Scenario: A moved warning is still teachable

- **WHEN** a guideline sentence is removed from a door
- **THEN** a test makes the call that sentence warned against and quotes the statement the call now receives

#### Scenario: A redirect does not hold the call back

- **WHEN** a run asks in the shell a question a registered door answers, or searches source text by a name a reading
  door answers
- **THEN** the call runs, its result carries the exact call to make instead, and the shell stays available without a
  repeat of the command

#### Scenario: A chained shell line is not stopped by a pointer

- **WHEN** a covered question stands chained to other commands in one shell line
- **THEN** the line runs whole and the pointer travels with the result, so no command is lost with the question

#### Scenario: A requirement the call can carry is refused every time it is brought

- **WHEN** a checklist row is ticked by hand with no evidence under it, and the same call is sent again unchanged
- **THEN** the second call is refused with the same text naming the row, its Verify line and the closer, and no tick
  without evidence runs

#### Scenario: A rule no code can see is left in prose

- **WHEN** a guideline prevents a mistake the door cannot notice
- **THEN** the sentence stays in the door's text
### Requirement: The mode message names what a ready-made tool replaces in the shell

The system SHALL carry, in the message that tells a script-only session its tool mode, a catalog of the ready-made tools the process reports, with one line for each kind of work those tools answer and a tag on every line naming the shell work it replaces. The catalog SHALL cover every ready-made tool the process reports, whether or not the harness declares it to the model, and the machine SHALL refuse a ready-made tool that has no line and no tag, naming that tool.

#### Scenario: A script-only run begins where tools are reported

- **WHEN** a session in the script-only tool mode begins a run and the process reports ready-made tools,
  whether or not the harness declares them to the model
- **THEN** the message names those tools grouped by the work they answer, and each group says in its tag
  which work in the shell it takes over

#### Scenario: A declared door the script tool keeps inside its own description is named like the rest

- **WHEN** a ready-made tool of another extension is registered and active, and the script-only mode keeps
  its declaration inside the script tool's own description instead of showing it as a tool of its own
- **THEN** the catalog names that tool with the work it answers and the shell work it takes over, on the
  same footing as a tool the harness hides from the model

#### Scenario: A tool arrives with no line in the catalog

- **WHEN** a tool is registered in the machine's extension and the catalog built for a script-only session
  carries no line for it
- **THEN** the check over the message fails, naming that tool, and the tool stays out of the session until
  the line and its tag are written

#### Scenario: The run expects a tool this process does not report

- **WHEN** the message is composed for a process that reports no such tool, whatever the run has seen of
  that name elsewhere
- **THEN** the message does not name the tool, and the refusal a script gets for calling it says what the
  process does offer instead
### Requirement: A reading counts the shell work a tagged tool would have answered

The system SHALL offer a reading, over the session files the machine already writes, that counts the runs reaching for the shell for work the catalog tags to a ready-made tool, and that reading SHALL print its own baseline so the next reading compares against a number and not against memory.

#### Scenario: The reading is taken after the catalog arrives

- **WHEN** the reading runs over session files written after the catalog reached the mode message
- **THEN** it prints the runs carrying a shell call for tagged work and the calls made to those tools, next to the baseline figures the reading itself names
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
### Requirement: Every agent extension this repository ships is installed, checked and retired on its own
The installer of this repository SHALL treat each extension it ships as its own unit: its own directory
inside the package it installs, its own entry point, its own module files, and its own lines in the record
it leaves beside what it wrote. Its check SHALL answer per that unit. An extension directory this
repository installed and no longer declares SHALL be removed by that installer; a directory it did not
install SHALL be left where it stands and named. An extension whose doors answer without the bridge SHALL
reach the machine from a repository of its own through the harness's own package command, and this
installer SHALL NOT write it.

#### Scenario: An extension the repository stopped shipping
- **WHEN** the installer runs over a machine that carries an extension directory this repository installed in an earlier run and no longer declares
- **THEN** that directory is removed, the record loses its lines, and the check of a later run answers that nothing is missing

#### Scenario: A directory the installer did not write
- **WHEN** the same installer meets an extension directory at the same place whose bytes are not the ones it wrote
- **THEN** nothing is removed, and the answer names the directory and says it is not this installer's

#### Scenario: Two extensions installed by one run
- **WHEN** the installer installs the extension of the run's own work and the extension of the bridge in one run
- **THEN** each lands in its own directory with its own entry point inside the package the installer writes, and the check answers a line for each file of each of them
### Requirement: One extension composes the surface a run is told about over the extensions that stand apart

The repository SHALL carry one extension that composes what every session of the machine is told about its own tool
surface: the mode the harness runs in, the doors this repository installs that a script can reach, and the shell work each
of them takes over. That composition SHALL count the doors this repository installs wherever they are registered, and the
wording of a door's description SHALL remain this layer's to rewrite wherever that wording stands. The extensions whose
doors count SHALL be the units named by the destinations recorded in the installers' own record files — a record file is
never itself a unit, and a recorded destination that is not code is never an extension unit.

#### Scenario: A door registered by another extension of this repository

- **WHEN** a door this repository installs is registered by an extension other than the one that composes the message, and the session runs wrapper-only
- **THEN** that door is counted among the doors of this repository and carries a line naming the work it takes over

#### Scenario: The composition sees only its own directory

- **WHEN** the composed message counts only the doors of the extension that composes it, while another extension of this repository registers doors the session can reach
- **THEN** the check over the message fails, naming the doors of this repository it left out

#### Scenario: The standing units are read from what the installers recorded

- **WHEN** the composition needs to know which extensions of this repository stand installed on the machine
- **THEN** it reads the recorded destination paths inside the installers' record files and counts the directory of each code destination, and a record file or a markdown destination names no unit

#### Scenario: A record that cannot be read leaves the composing unit counted

- **WHEN** no record file is readable on a machine running this repository's extension without an install
- **THEN** the doors of the extension that composes the message are still counted, and the composition is handed to the run
### Requirement: A pointer names only doors the session's own surface carries

Every door a machine-written pointer names to a run SHALL be a door this process reports as registered or declared in
that session, and every door the mode message's catalog names SHALL be named with the arguments a script writes for
it. A pointer that sends a run to a door shaped for a different question costs that run a call it cannot pass.

#### Scenario: A question asked by name is pointed at the door that reads names

- **WHEN** a guard answers a search whose pattern is one name
- **THEN** the statement beside the call names the door that reads names, with the arguments a script writes for it,
  and not the door shaped for a text pattern

#### Scenario: A door the process does not report is not named

- **WHEN** the process reports neither reading door and a guard answers a search over source files
- **THEN** the statement beside the call names no door and says where the run can read what this process does carry

#### Scenario: A catalog door with no shape written for it

- **WHEN** the catalog of the mode message names a tool whose arguments no line states
- **THEN** the check over the catalog fails, naming the tool and the work its line was meant to answer
### Requirement: The installed agent surface is declared where the harness keeps its packages
The installer SHALL declare the package it writes in the machine's own package settings, by asking the
harness that runs sessions to install it, and a later run over the same machine SHALL NOT add a second
declaration of the same package. The harness's own package listing SHALL name that package, and no unit
this installer wrote SHALL remain installed where the harness discovers extensions by directory, so no
unit loads twice. Every extension unit a session of this machine runs under SHALL be named by that
listing, whatever repository it came from.

#### Scenario: The machine's package listing names the surface
- **WHEN** the harness is asked which packages the machine declares after this installer has run
- **THEN** the answer names the package directory that holds both extension units, with the path it is declared at

#### Scenario: A second install run declares it once
- **WHEN** the installer runs twice over the same machine without the package being removed between the runs
- **THEN** the machine's package settings hold one entry for that package

#### Scenario: Nothing is installed in both places
- **WHEN** the installer finishes over a machine that carried the units in the harness's extension directory in an earlier install
- **THEN** that directory holds no unit this installer wrote, and each unit stands once inside the declared package
### Requirement: The installer's check answers the declaration beside the files
The check this repository runs over its own installed surface SHALL answer, in its own line, whether the
package it writes is declared in the machine's package settings, beside the per-file lines it already
answers for each unit. A package the machine does not declare SHALL be reported as missing rather than
counted as installed.

#### Scenario: An undeclared package is a failure the check names
- **WHEN** the package directory stands on the machine but the machine's package settings do not declare it
- **THEN** the check answers a line naming that package as not declared, and its exit says the surface is not in place
### Requirement: The machine reading of the agent surface is asked away from any project

The reading that asks a harness what a fresh session registers SHALL be started by the door in a scratch
directory, never in a project directory, under a timeout the door owns, and the caller SHALL NOT be able to
choose either. The answer SHALL name the directory it was started in. A reading the door could not take SHALL
be named with the command it asked and what came back, and SHALL NOT arrive as an empty answer.

#### Scenario: A measurement does not become work on the project

- **WHEN** a session in this repository asks for the machine reading of its own surface
- **THEN** the fresh harness it asked for was started in a scratch directory, the answer names that directory,
  and no turn of that fresh session ran against this repository's checklist

#### Scenario: A reading that failed is a named failure

- **WHEN** the harness the door asked for is not on the machine, or answers nothing inside the timeout
- **THEN** the answer names the command it asked, what it got back, and says nothing was read, and it prints no
  number it did not read
### Requirement: A standing measure does not read the harness's private files

The system SHALL NOT hold a standing measure of this repository that reads the harness's private source files to
answer a question about this repository's behaviour. A question about the harness's own machinery is answered
through what the harness documents; where it cannot be, it is recorded as a question this repository does not
answer.

#### Scenario: The behaviour has a guard that does not import the harness

- **WHEN** a measure asks whether a written tool call is answered inside the run
- **THEN** the guard standing for it asks the boundary through the protocol and the message shape the harness
  documents, and no standing test imports the harness's internal modules to prove the same thing

#### Scenario: A machine where the harness cannot be reached

- **WHEN** a check needs the harness's own code and this machine does not expose it where the check expected
- **THEN** the answer names what was looked for and says the question is not answered here, rather than failing a
  suite or composing a path the machine never gave
### Requirement: A machine skill states its three parts

Every skill the repository installs for the machine MUST state three parts in natural language: when the skill
applies, what following it consists of, and where it ends - the fact that makes the session stop following the
skill and return to plain work. A standing measure MUST print, per installed skill, whether all three are
present, and a skill missing one is a failed check, not a style note.

#### Scenario: A skill with no end fails the standing check

- **WHEN** the standing measure runs over a skill whose front matter says when to load it and whose body never
  says where following it stops
- **THEN** the skill's row names the missing part, and the check exits non-zero
### Requirement: A skill edit is measured on both sides

A change that edits a machine skill MUST record the same measurement taken with the old text and with the new:
the skill's row from the standing measure. An edit whose record names only the after side is an unguarded edit.

#### Scenario: An edit recorded with one side

- **WHEN** a closed row about a skill edit names the shape after the edit and no number measured before it
- **THEN** the standing check over the change's rows reports the row as missing its before side
### Requirement: The installed skill copy is the repository's copy

The standing surface check MUST report, for each machine skill, whether the installed copy equals the repository
source: same, differs, or not installed, naming both paths. Closing a difference means installing from the
repository, not editing the installed file.

#### Scenario: An installed skill edited in place

- **WHEN** a session writes to the machine's installed skill file without changing the repository's source of
  the same skill
- **THEN** the surface answer names that skill as differing from its source, with the two paths
### Requirement: A file the installer generates is named as generated

The map from installed agent-side files to their sources SHALL name a destination the installer writes itself as
generated, and SHALL check such a line against the digest the installer recorded for those bytes instead of
against a file in the checkout. A generated line whose bytes still match that digest SHALL NOT be counted as a
difference, and one whose bytes no longer match SHALL be named as edited after install.

#### Scenario: The generated manifest is not a standing difference

- **WHEN** the map is asked on a machine whose install record carries a line marked generated for a file the
  installer wrote
- **THEN** the answer counts that line as generated and the difference count says nothing about it

#### Scenario: A generated file touched after install is named

- **WHEN** the bytes of a generated destination no longer match the digest its own record line carries
- **THEN** the answer names that line as edited after install and carries it in the counts under that name

#### Scenario: A record written before the marker exists says so

- **WHEN** a record line names no generated marker, whatever the installer that wrote it knew
- **THEN** the map compares that line as it has always compared one, and says the record carries no marker, so
  the installer's next run is what makes the line honest
### Requirement: A unit that answers without the bridge lives in a repository of its own

An extension that answers questions no part of the bridge owns SHALL live in a repository of its own, carrying its
own installer, its own tests, its own OpenSpec root and its own package manifest, and SHALL be installed by the
harness's own package command. The bridge's repository SHALL ship only the extension whose doors are the bridge's.

#### Scenario: A session in a project that holds no bridge

- **WHEN** a session runs in a project that carries none of the bridge's code
- **THEN** the doors of the unit installed apart answer there, and its code and tests name nothing of the bridge

#### Scenario: The bridge repository stops shipping the unit

- **WHEN** the bridge's checkout no longer declares the unit and its installer runs over that machine
- **THEN** the unit is left standing where its own install put it, named as not this installer's, and the bridge's checkout holds no copy of it

#### Scenario: The listing names every unit a session reaches

- **WHEN** the harness is asked which packages the machine declares
- **THEN** each extension unit whose doors a session of this machine can reach is named there, with the source it was installed from
