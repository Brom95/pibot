## ADDED Requirements

### Requirement: The bridge's wrapper over pi carries no method nothing calls

The bridge SHALL keep in its wrapper over pi's RPC only the calls some part of this repository makes or a test
asserts, and a method that neither is removed rather than kept as a surface a later run might want.

#### Scenario: A method nothing calls is gone rather than documented

- **WHEN** a method of the wrapper is named by no code and by no test of this repository
- **THEN** the wrapper no longer carries it, and the sweep of the checkout does not name the wrapper as holding
  a file nothing reads

#### Scenario: A kept call is named by the code that keeps it

- **WHEN** a call of the wrapper stays
- **THEN** a call site or a test names it, and that is what the sweep finds