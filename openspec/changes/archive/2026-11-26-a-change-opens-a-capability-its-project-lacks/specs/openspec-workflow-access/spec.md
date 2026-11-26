## MODIFIED Requirements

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

## ADDED Requirements

### Requirement: A change may open a capability its project does not hold

A delta whose requirements are all ADDED SHALL be written for a capability the project holds no directory for, and
the answer SHALL name the capability as new and name the archive as what creates its directory under
`openspec/specs/`.

#### Scenario: A delta of added requirements opens a capability

- **WHEN** a call writes a delta whose requirements are all ADDED under a capability name the project holds no directory for
- **THEN** the delta is written inside the change and the answer names the capability as new