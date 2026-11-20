# Spec Delta

## ADDED Requirements

### Requirement: Every agent extension this repository ships is installed, checked and retired on its own

The installer of this repository SHALL treat each extension it ships as its own unit: its own destination directory, its own entry point, its own module files, and its own lines in the record it leaves beside what it wrote. Its check SHALL answer per that unit. An extension directory this repository installed and no longer declares SHALL be removed by that installer; a directory it did not install SHALL be left where it stands and named.

#### Scenario: An extension the repository stopped shipping

- **WHEN** the installer runs over a machine that carries an extension directory this repository installed in an earlier run and no longer declares
- **THEN** that directory is removed, the record loses its lines, and the check of a later run answers that nothing is missing

#### Scenario: A directory the installer did not write

- **WHEN** the same installer meets an extension directory at the same place whose bytes are not the ones it wrote
- **THEN** nothing is removed, and the answer names the directory and says it is not this installer's

#### Scenario: Two extensions installed by one run

- **WHEN** the installer installs the extension of the run's own work and the extension of the bridge in one run
- **THEN** each lands in its own directory with its own entry point, and the check answers a line for each file of each of them

### Requirement: One extension composes the surface a run is told about over the extensions that stand apart

The repository SHALL carry one extension that composes what every session of the machine is told about its own tool surface: the mode the harness runs in, the doors this repository installs that a script can reach, and the shell work each of them takes over. That composition SHALL count the doors this repository installs wherever they are registered, and the wording of a door's description SHALL remain this layer's to rewrite wherever that wording stands.

#### Scenario: A door registered by another extension of this repository

- **WHEN** a door this repository installs is registered by an extension other than the one that composes the message, and the session runs wrapper-only
- **THEN** that door is counted among the doors of this repository and carries a line naming the work it takes over

#### Scenario: The composition sees only its own directory

- **WHEN** the composed message counts only the doors of the extension that composes it, while another extension of this repository registers doors the session can reach
- **THEN** the check over the message fails, naming the doors of this repository it left out
