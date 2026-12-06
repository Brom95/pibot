# openspec-workflow-access delta

## ADDED Requirements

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
