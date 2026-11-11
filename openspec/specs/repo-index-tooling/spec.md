# repo-index-tooling Specification

## Purpose

Defines how the agent reads and changes this repository through the ripwire index: one reading tool, one
addressed editing tool, the version pair that says what is installed and what an update would involve, and
the failure modes that leave ordinary tools usable.

## Requirements

### Requirement: Repository reading goes through the index

The system SHALL offer the agent tools that answer orientation, symbol, relation, reach and text questions about the
repository without reading files one by one, and SHALL make every verb usable in the call that wants it - no discovery
round trip, no lookup of how to ask. Where the question is a literal string, the ordinary text search SHALL stay the
answer the guidance names.

#### Scenario: Orientation before any file is opened

- **WHEN** the agent is about to work in a repository it has not read yet
- **THEN** one call returns the files, symbols and relations that the task touches, ranked

#### Scenario: One hop of a symbol

- **WHEN** the agent asks who calls a named symbol
- **THEN** one call returns the symbol with its direct callers and callees, the counts it holds, and a handle that
  fetches the body without a second lookup

#### Scenario: A location is what the agent has

- **WHEN** the agent holds a stack frame, a diff hunk or an error line rather than a name
- **THEN** one call resolves that `file:line` to the definition enclosing it, or refuses with a named reason

#### Scenario: A sweep of many lookups

- **WHEN** the agent needs several independent lookups of the same kind
- **THEN** one call carries all of them and returns every answer in the order asked, and a failed part names itself
  without discarding the parts that answered

### Requirement: Replacement is addressed

The system SHALL replace or insert code by an address - a definition, an addressable span, a line seed - and SHALL
leave every byte outside that address verbatim. The system SHALL refuse a replacement whose address is ambiguous,
stale or unreachable, and a refusal SHALL change nothing in the file.

#### Scenario: A body is replaced

- **WHEN** the agent asks to replace one named definition
- **THEN** the definition's span is replaced and everything around it, including comments and blank lines, is
  byte-identical to before

#### Scenario: Two definitions share one name

- **WHEN** the address names more than one definition
- **THEN** nothing is written and the answer lists the candidates as `file:line` for the agent to choose between

#### Scenario: The index is behind the file

- **WHEN** the file on disk no longer matches what the index holds
- **THEN** nothing is written and the answer names the staleness and the read that would clear it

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

### Requirement: The index tool tells its own version story

The system SHALL report, as data, the version and build revision of the installed index binary, the revision of the
clone it was built from, the latest release published upstream, and how far apart those three are. The report SHALL be
safe to ask at any moment: read-only, bounded in time, and honest when the network is not there.

#### Scenario: The agent asks what it is running

- **WHEN** the version state is asked
- **THEN** the answer names installed version, build revision, clone revision, latest upstream release and the
  distance between them, and wrote nothing

#### Scenario: Upstream is unreachable

- **WHEN** the upstream query fails
- **THEN** the answer says which part it could not reach and still reports the local revisions

### Requirement: An update is planned and reported, never applied by the agent

The system SHALL answer an update request with the exact commands it would run and SHALL change nothing: applying an
update belongs to the reader. Once the reader has applied one, the state answer SHALL report the revision that is
installed now and the newest release tag the answer could reach.

#### Scenario: Update asked for

- **WHEN** the agent asks what an update would involve
- **THEN** the answer names the fetch and build commands and no file or process was touched

#### Scenario: The reader applies an update

- **WHEN** the reader has replaced the binary himself
- **THEN** the state answer names the revision now installed and the tag it sits at or behind, and the agent never
  started a build

### Requirement: The extension fails open

When the index binary is missing, errors, or answers too long, the tool SHALL say so in its result and the agent SHALL
be able to continue with ordinary tools. The extension SHALL NOT block a tool call that is not its own.

#### Scenario: The binary is gone

- **WHEN** the index binary cannot be executed
- **THEN** the result names that failure, and `read`, `grep` and `bash` keep working unchanged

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

When the extension is activated for a repository, the tool SHALL start warming that root in the background, SHALL run at
most one warming per root per process, and SHALL let the reader turn the warming off by an environment variable. The
warming SHALL belong to the process that started it and SHALL NOT survive that process. A call that lands while that
warming is still running SHALL wait for it up to a bound that arrives as an argument, and SHALL answer from the cache
that warming produced; it SHALL NOT start a second parse of the same tree. When the warming ends in failure the tool
SHALL release the waiters, and at most one waiting call SHALL answer by its own run while saying that the warming died.

#### Scenario: A question arrives while the index is being warmed

- **WHEN** a call is made while the background warming of the same root is still running
- **THEN** the call waits for that warming, answers from the cache it built, and no second parse of that root is started

#### Scenario: The wait passes its bound

- **WHEN** the warming has not finished within the bound the tool was given
- **THEN** the call refuses, names the cache and the warming process and the time it waited, says that it started no
  parse of its own, and spawns nothing

#### Scenario: The warming dies

- **WHEN** the warming process exits with a failure while calls are waiting on it
- **THEN** the waiting calls are released, at most one of them answers by its own run and says the warming died, and a
  later call starts a fresh warming

#### Scenario: The bound is crossed by a test without a clock

- **WHEN** a test hands the tool a bound of milliseconds and holds the warming open past it
- **THEN** the refusal arrives inside the test run and no part of the test waited on production time

#### Scenario: The bridge drains a restart

- **WHEN** the process that started the warming is stopped
- **THEN** the warming stops with it and no parser is left behind

#### Scenario: Warming is switched off

- **WHEN** the environment turns warming off
- **THEN** no process is started, no call waits, and every call is answered by its own run as before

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

### Requirement: A knob the verb does not read is dropped, not sent

ripwire reads `--json` and `--limit` for some verbs only, and on the verbs that do not read them it
does not ignore the knob - it exits non-zero and the answer is lost. The tool shall know which verbs
answer JSON and which page (the sets are produced by a live probe of the installed build, recorded in
the repository, not remembered), and when a caller asks a knob the verb does not read the tool shall
drop that knob, run the lookup, and state in the answer which knob was dropped and what to ask
instead.

#### Scenario: A text verb is asked for machine output

- **WHEN** a caller asks `symbol` (or any verb the probe found to answer in text) with `machine`
- **THEN** the answer arrives in text, the call carries no `--json`, and the answer names the dropped
  knob together with the verbs that do answer JSON

#### Scenario: A pageable verb is asked for a page

- **WHEN** a caller asks `search` with `limit` and `offset`
- **THEN** both go out on the wire and nothing is reported as dropped

#### Scenario: A non-pageable verb is asked for a page

- **WHEN** a caller asks `fetch_body` with `limit`
- **THEN** the call carries no `--limit`, the answer still arrives, and the answer says that the verb
  has no page to walk and names `top_k` or `max_tokens` as the bound to ask for instead

### Requirement: The verb set is priced by what it replaces

The set of lookups the index tools offer shall be chosen by how many ordinary calls one verb replaces,
measured over this repository's own sessions against the index's own symbol universe, and not by how
often the verb has been called. A lookup that replaces nothing measured stays out, and a lookup ripwire
already answers while the tool does not carry it shall be either carried or refused with a stated
reason.

#### Scenario: The price of a verb is recorded

- **WHEN** the change closes
- **THEN** the repository holds the measuring script and the run's numbers: how many names cost the
  agent two or more ordinary calls, how many calls that cost, and how many a single index call would
  have cost

#### Scenario: Work the index cannot replace stays named as such

- **WHEN** the measurement counts a lookup class ripwire does not answer (a literal string search, a
  build or test run, git history)
- **THEN** the count is reported as not replaceable, and no verb is invented to claim it

#### Scenario: A question ripwire answers has a place in the tool or a reason not to

- **WHEN** the measurement names a ripwire lookup the tool does not carry
- **THEN** each such lookup is either offered as a verb or written down as refused, with the rule or
  the missing evidence behind the refusal

### Requirement: The index tools answer to the words a code task searches by

The registration of the index tools SHALL carry, in the text a tool-discovery search reads, the words an agent uses
for a code question before it knows the tools exist. The claim SHALL be about kinds of answer, not about prices, and
SHALL keep the literal-text boundary.

#### Scenario: The agent searches in the words of its task

- **WHEN** a run has no index tool active and asks the discovery tool in the words of a code task - where a name is
  defined, who calls it, where it is used, what a change would break and which tests to run, how to replace one
  definition, what flows through a variable, what the repository holds
- **THEN** the index tools come back among the matches, ahead of the plain file-read and file-edit tools for the
  questions the index answers better

#### Scenario: The question is about literal text

- **WHEN** the same tool's words are read by an agent deciding between the index and a plain search
- **THEN** they say that a literal string in a source file is the ordinary search's job, and do not claim the index
  is better for it

#### Scenario: A word only the guidance carries

- **WHEN** a routing word lives only in the tool's guidance or its snippet, and the discovery search reads the
  description and the parameter descriptions
- **THEN** that word does not make the tool findable, and the requirement counts only words in the searchable text
