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
while the tool is active, and each rule SHALL name the tool it speaks about. Deleting those rules from the agent's
prose contract SHALL NOT remove any of them.

#### Scenario: The tool is active

- **WHEN** the index tools are among the active tools of a run
- **THEN** the rules naming them are in the run's rules section

#### Scenario: The tool is not active

- **WHEN** a run has the index tools switched off
- **THEN** their rules are absent, and no other tool inherits them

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
