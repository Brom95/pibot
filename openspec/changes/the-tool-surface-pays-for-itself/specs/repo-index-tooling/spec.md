# Spec Delta

## ADDED Requirements

### Requirement: A root whose files the index does not parse says so before the parse is paid for

The index tool SHALL state, in the first lines of an answer about a root, which source languages its index
reads and what this root holds that it cannot read, counted by file. Where the root holds nothing the index
can parse, the tool SHALL give that answer without running a parse of the tree, and SHALL name the route that
does answer instead.

#### Scenario: The root is written in a language the index does not read

- **WHEN** a lookup is asked about a root whose code files are all of languages the index does not parse
- **THEN** the answer's first lines name the languages the index reads, count the files it cannot read, name
  the route that answers for this root, and no parse of that tree was started

#### Scenario: The index read a part of the root

- **WHEN** the root holds both files the index parses and files it does not
- **THEN** the answer carries its usual content together with the count of unread files, and the confidence
  it reports is stated with what was not read

#### Scenario: The answer is measured with the binary standing in for

- **WHEN** a test asks the question with the index binary replaced by a stand-in that records what it was
  called with
- **THEN** the refusal for an unreadable root is produced with no call recorded, and the same test for a
  readable root records exactly the call the answer is built from

#### Scenario: The route named is a tool the agent does not have

- **WHEN** the answer for an unreadable root names a route that no session of this machine is given
- **THEN** the check over the tool's own text reports it, since guidance may name only a route the agent can
  actually be given
