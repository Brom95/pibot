# run-interruption: specification delta

## ADDED Requirements

### Requirement: An ask the bridge gave up on is ended by the bridge

When the bridge waits out its grace for the answer a closing ask may still produce, closes the run without it,
and tells the reader that no answer came, the bridge SHALL also end the turn that ask opened, through the same
cut the reader's stop control drives, and SHALL record in the journal what that cut reported. The line the
reader reads about his run SHALL stay the line written for that ending.

#### Scenario: The reader's next message opens its own run

- **WHEN** a closing ask brings no continuation within the grace, the run closes with its outcome line, and the
  reader then sends a message
- **THEN** the turn the ask opened is ended, and the reader's message opens a run of its own instead of waiting
  behind the abandoned turn

#### Scenario: A compaction is never the bridge's to throw away

- **WHEN** the session's compaction clock is running when that grace expires
- **THEN** nothing is sent to that session, the journal says the turn was left standing with the valve closed,
  and the state the valve reports is read before the run's close - the close clears the compaction clock, and a
  give-up that asked afterwards would report a clock it erased itself

#### Scenario: A cut the agent does not confirm is still not a claim

- **WHEN** the agent does not confirm the end of the abandoned turn within the bound the bridge states
- **THEN** the journal carries that verdict and the reader is told nothing new about it

### Requirement: The bound of that cut travels in a field

The wait the bridge allows itself for the end of an abandoned ask SHALL arrive to the code as a value it is
given, so a test states the number and never sits through the production wait.

#### Scenario: A test holds the number

- **WHEN** a test drives the grace expiry of a closing ask
- **THEN** the cut it asserts on is bounded by the value the test supplied, and no test waits on a real clock
