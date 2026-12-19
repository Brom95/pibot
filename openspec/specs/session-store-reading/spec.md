# session-store-reading Specification

## Purpose

The session store's listings answered without re-parsing what has not changed: a cache of parsed records keyed by each file's path, modification time and size, a record re-parsed only once its file has changed, so a listing never reports a state the record file does not hold.

## Requirements

### Requirement: The session store lists records without re-parsing what has not changed

The system SHALL answer the session store's listing asks - the project directories it holds records in, the
records of one project directory, and one record by path - from a cache of parsed records keyed by the
record file's path, modification time and size, and SHALL re-parse a record whose file has changed since it
was parsed, so a listing never reports a state the record file does not hold.

#### Scenario: An unchanged store is listed twice

- **WHEN** the store lists the records of a project and then lists the same project again while no record
  file has changed
- **THEN** the second listing names the same records and no record file is parsed a second time

#### Scenario: A record appended to since the last listing is listed with its new state

- **WHEN** a record file grows or carries a newer name entry after a listing, and the store lists that
  record's project again
- **THEN** the listing reports the record's new name and last message time, and the changed file is parsed
  again

#### Scenario: A removed record leaves the listing

- **WHEN** a record file is removed after a listing and the store lists the project again
- **THEN** the record is absent from the listing
