## MODIFIED Requirements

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