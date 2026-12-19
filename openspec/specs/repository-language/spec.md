# repository-language Specification

## Purpose

The repository's language guard: a tracked text file carries no Cyrillic outside the exceptions named by path - the files whose Russian is data a test weighs or a runtime message to the reader carries - a quote of the reader's words stands as an English rendering naming the source it renders, while the archive of changes and the scratch directory stand unwritten.

## Requirements

### Requirement: A tracked text file holds no Russian outside data under test

The repository SHALL carry no Cyrillic in a tracked text file outside the exceptions the guard names by path - the
files whose Russian is the data a test weighs or a runtime message to the reader carries. A quote of the reader's
words in a comment, a doc or an analysis SHALL stand as an English rendering that names the source it renders. The
archive of changes and the scratch directory SHALL stand unwritten: a record of what the reader said is not
rewritten into what he might have said.

#### Scenario: A comment carries the reader's words

- **WHEN** a tracked text file outside the named exceptions carries a Cyrillic character
- **THEN** the guard fails and names the file and the line

#### Scenario: A test weighs Russian as data

- **WHEN** a tracked file whose Russian is the data under test or a runtime message carries Cyrillic
- **THEN** the file stands named in the guard's exceptions and the guard passes

#### Scenario: An archived change record quotes the reader

- **WHEN** a file under openspec/changes/archive carries the reader's words as he wrote them
- **THEN** the record stands unwritten and the guard does not read it
