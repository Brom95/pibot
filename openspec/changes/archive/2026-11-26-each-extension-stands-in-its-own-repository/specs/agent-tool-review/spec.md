## MODIFIED Requirements

### Requirement: Every agent extension this repository ships is installed, checked and retired on its own
The installer of this repository SHALL treat each extension it ships as its own unit: its own directory
inside the package it installs, its own entry point, its own module files, and its own lines in the record
it leaves beside what it wrote. Its check SHALL answer per that unit. An extension directory this
repository installed and no longer declares SHALL be removed by that installer; a directory it did not
install SHALL be left where it stands and named. An extension whose doors answer without the bridge SHALL
reach the machine from a repository of its own through the harness's own package command, and this
installer SHALL NOT write it.

#### Scenario: An extension the repository stopped shipping
- **WHEN** the installer runs over a machine that carries an extension directory this repository installed in an earlier run and no longer declares
- **THEN** that directory is removed, the record loses its lines, and the check of a later run answers that nothing is missing

#### Scenario: A directory the installer did not write
- **WHEN** the same installer meets an extension directory at the same place whose bytes are not the ones it wrote
- **THEN** nothing is removed, and the answer names the directory and says it is not this installer's

#### Scenario: Two extensions installed by one run
- **WHEN** the installer installs the extension of the run's own work and the extension of the bridge in one run
- **THEN** each lands in its own directory with its own entry point inside the package the installer writes, and the check answers a line for each file of each of them

### Requirement: The installed agent surface is declared where the harness keeps its packages
The installer SHALL declare the package it writes in the machine's own package settings, by asking the
harness that runs sessions to install it, and a later run over the same machine SHALL NOT add a second
declaration of the same package. The harness's own package listing SHALL name that package, and no unit
this installer wrote SHALL remain installed where the harness discovers extensions by directory, so no
unit loads twice. Every extension unit a session of this machine runs under SHALL be named by that
listing, whatever repository it came from.

#### Scenario: The machine's package listing names the surface
- **WHEN** the harness is asked which packages the machine declares after this installer has run
- **THEN** the answer names the package directory that holds both extension units, with the path it is declared at

#### Scenario: A second install run declares it once
- **WHEN** the installer runs twice over the same machine without the package being removed between the runs
- **THEN** the machine's package settings hold one entry for that package

#### Scenario: Nothing is installed in both places
- **WHEN** the installer finishes over a machine that carried the units in the harness's extension directory in an earlier install
- **THEN** that directory holds no unit this installer wrote, and each unit stands once inside the declared package

## ADDED Requirements

### Requirement: A unit that answers without the bridge lives in a repository of its own

An extension that answers questions no part of the bridge owns SHALL live in a repository of its own, carrying its
own installer, its own tests, its own OpenSpec root and its own package manifest, and SHALL be installed by the
harness's own package command. The bridge's repository SHALL ship only the extension whose doors are the bridge's.

#### Scenario: A session in a project that holds no bridge

- **WHEN** a session runs in a project that carries none of the bridge's code
- **THEN** the doors of the unit installed apart answer there, and its code and tests name nothing of the bridge

#### Scenario: The bridge repository stops shipping the unit

- **WHEN** the bridge's checkout no longer declares the unit and its installer runs over that machine
- **THEN** the unit is left standing where its own install put it, named as not this installer's, and the bridge's checkout holds no copy of it

#### Scenario: The listing names every unit a session reaches

- **WHEN** the harness is asked which packages the machine declares
- **THEN** each extension unit whose doors a session of this machine can reach is named there, with the source it was installed from