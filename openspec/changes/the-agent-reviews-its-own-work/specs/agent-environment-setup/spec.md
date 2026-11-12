# agent-environment-setup

## ADDED Requirements

### Requirement: The machine records where the pibot checkout lives

The installed environment SHALL record, in the agent's own directory, the path and commit of the pibot checkout that
installed it, so a phase that measures the machine can find the instruments that live in that checkout from any
project. The record SHALL answer `installed`, `differs`, `missing`, or `unowned` like every other declared part,
and SHALL NOT be written over a file this installer did not write.

#### Scenario: A review runs in another project

- **WHEN** the review phase needs the repository's measurement script while working elsewhere
- **THEN** it reads the recorded path and commit and runs the script from there, without guessing and without the reader's help

#### Scenario: The path would land on the daemon's own configuration

- **WHEN** a step's output path coincides with the file the daemon reads its Telegram token and user id from
- **THEN** the step is refused, the configuration survives byte for byte, and a test keeps the two paths apart

### Requirement: A rehearsal of a second machine writes nowhere on the machine it is run on

An install run that declares itself a rehearsal SHALL refuse to proceed unless it has been given a scratch root, and
SHALL confine HOME, the XDG directories, the binary, the service unit, the extensions, the skills and the Go caches
inside that root before computing any path it writes to.

#### Scenario: The scratch root is missing

- **WHEN** `--rehearse` is run without a scratch root
- **THEN** nothing is built or written, the exit is non-zero, and the message names the flag and the command that would run it properly

#### Scenario: The scratch root is given

- **WHEN** `--rehearse` runs with a scratch root
- **THEN** every declared part is answered inside that root, the run's own log names the root rather than the live machine's paths, and the live machine's unit, binary and agent directory are untouched
