# service-boot-report Specification

## Purpose

What the boot report carries and what it refuses to carry: the version the binary was built from,
the working directory, the current project with its path - and nothing else.

## Requirements

### Requirement: The boot report names the service version it was built from

The boot report the service sends to its user when it comes up SHALL name the version the running
binary was built from, stamped into the binary at build time. A binary no build stamped SHALL name
the fact that it carries no stamp, and SHALL NOT name the Go toolchain's version as the service's.

#### Scenario: A release build boots

- **WHEN** a binary built from a tagged release comes up
- **THEN** the boot report names that release's version

#### Scenario: An unstamped build boots

- **WHEN** a binary no build stamped comes up
- **THEN** the boot report names that it carries no version stamp, and the Go toolchain's version
  stands nowhere in the report

### Requirement: The boot report names the working directory and the current project with its path

The boot report SHALL name the working directory the service runs in, and the project the reader's
chat is bound to - its short name beside the full path. A chat bound to no project SHALL be told
none, and the report SHALL NOT invent a project for it.

#### Scenario: The chat is bound to a project

- **WHEN** the boot report is built for a chat whose bindings hold a project directory
- **THEN** the report names the working directory, and the project by its short name with its full
  path beside it

#### Scenario: The chat is bound to no project

- **WHEN** the boot report is built for a chat whose bindings hold no project
- **THEN** the project line says none, and no path is offered in its place

### Requirement: The boot report carries nothing else

The boot report SHALL carry the facts above and nothing else: no session count, no service-state
line, no hint. The report's shape stays one message to the allowed user on boot, and a deployment
with no user fixed sends no report, as it sends none today.

#### Scenario: The report is built

- **WHEN** the boot report is built
- **THEN** it names the version, the working directory and the project, and holds no session count,
  no state line and no hint

#### Scenario: No user is fixed

- **WHEN** the service comes up with no allowed user fixed
- **THEN** no boot report is sent
