# Delta: project-workspace-layout

## ADDED Requirements

### Requirement: The rules a run is given have a source a repository holds

The agent surface of this machine SHALL install the standing rules it puts in front of a run from a path a checkout of
this project holds, and SHALL record that path. An installed rules file whose recorded source no longer exists SHALL be
named by the surface reading as a part with no source, and the choice of which file becomes its home belongs to the
reader.

#### Scenario: The surface reading names a real source for every installed part

- **WHEN** a session asks what the agent surface of this machine installs
- **THEN** the answer names, for the rules file it installs, a source path that exists in a checkout of this project,
and reports no part as `source gone`

#### Scenario: A clean install reproduces the rules a run is given

- **WHEN** the surface install of this project is run on a machine that has nothing installed
- **THEN** the rules text a session of this project receives afterwards is the text the checkout installed, byte for
byte, and the install record names that checkout as its source

#### Scenario: A defect in a given rule has somewhere to be fixed

- **WHEN** a run reports a defect in a standing rule it was given
- **THEN** the fix is written into the file the install record names as that rule's source, and the next surface
install carries it to the machine