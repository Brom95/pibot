# Spec Delta

## ADDED Requirements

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
