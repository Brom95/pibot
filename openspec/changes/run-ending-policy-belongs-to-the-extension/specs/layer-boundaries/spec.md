## ADDED Requirements

### Requirement: The ending of a run is decided where the run was watched

The side that runs the agent SHALL state that its run ended and what kind of ending it reached, in a record it keeps
itself, and the daemon SHALL read that statement instead of deriving an ending from the fact that a process stopped.
The daemon SHALL keep what outlives the agent process: the delivery, the draft state, the run identity and the
ownership of that process.

#### Scenario: A process death does not re-decide an ending

- **WHEN** the process of a run whose ending the agent side stated exits, and anything asks what that run's ending
  was
- **THEN** the answer given is that statement, and no ending composed from the fact of the exit is published for it

#### Scenario: An agent side that states nothing is answered honestly

- **WHEN** the agent side wrote no statement - its extension is not installed, or the record cannot be read - and its
  process died with a run in flight
- **THEN** the daemon still closes that run at the exit so no draft is left replaying, and both its line to the chat
  and its journal say the statement is missing instead of naming a kind it never measured

#### Scenario: The statement outlives the process that wrote it

- **WHEN** a process asks what the last run of a session record reached, after the process that wrote that record is
  gone
- **THEN** the answer is the statement carried in the record the agent keeps, and the daemon holds no second copy of
  an ending of its own

#### Scenario: The statement arrives as a concept and not as a sentence

- **WHEN** the agent side's statement reaches the daemon through its adapter
- **THEN** it arrives as that project's own ending concept carrying the kind and the values the agent measured, and
  the agent's own event and entry names stop at the adapter that met them
