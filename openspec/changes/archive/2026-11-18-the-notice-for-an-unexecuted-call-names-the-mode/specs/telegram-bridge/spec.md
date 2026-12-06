## MODIFIED Requirements

### Requirement: The ask the bridge sends for an unexecuted call says what failed

For the ending whose tool request never ran, the bridge SHALL ask the agent in words that name the tool the
run reached for and state that the harness declares no tool of that name. The ask SHALL NOT ask the agent to
re-issue the request in a different form while its name is what the harness could not take. Where the name the
run wrote is one the harness itself carries, and the run takes its calls inside a `codemode` script, the ask
SHALL name that mode in those words and give the script form `tools.<name>({ ... })`; it SHALL NOT name a mode
for a name the harness does not carry.

#### Scenario: The name is what the harness could not take
- **WHEN** the agent of a session is asked for the answer its run did not write, and that run's request named
  `code`
- **THEN** the ask quotes the name `code` and states that no tool of that name is declared, beside the
  standing instruction that the run is not finished and the reader has no answer, and it says nothing about a
  mode the run works in

#### Scenario: The run works with codemode as its way to call a tool
- **WHEN** the agent of a session is asked for the answer its run did not write, and that run's request named a
  bare `read`, a name the harness carries and the run was not given at the top level
- **THEN** the ask says plainly that the run works in codemode only, and gives `tools.read({ ... })` as the way
  to reach that tool, and the agent does not write the bare name a second time

#### Scenario: The bound on asking is what it was
- **WHEN** runs of one session end this way one after another
- **THEN** the bridge asks at most as many times in a row as it does today and then stops asking
