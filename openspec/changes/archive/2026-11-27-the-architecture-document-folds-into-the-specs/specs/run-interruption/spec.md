## ADDED Requirements

### Requirement: The drain spends its window in a stated order

A drain SHALL spend its window in this order: the grace a run still answering is owed; asking the agent adapter
to end the turns that outlived that grace; waiting the delivery an ended turn was promised; giving up on a run
whose record is still open at that point; waiting out the rest of the window for what is left; then giving up on
what the window could not settle. The give-up SHALL be one decision of the centre, and the words a chat reads
SHALL be the interface half's.

#### Scenario: A step of that order is reached with no time left

- **WHEN** the grace, the bound the request to end a turn runs inside, and the delivery wait together outrun the
  window the drain was given
- **THEN** those waits are fitted into the window rather than added onto it, and the give-up still lands behind
  the cut's own bound instead of racing a cut that was still live

#### Scenario: A run outlives the delivery its ended turn was promised

- **WHEN** a run's record is still open once that delivery wait is spent
- **THEN** the drain gives up on that run and says so out loud, while a run that reported its end and still owes
  its delivery keeps the rest of the window

#### Scenario: A run already given up on is met again at the give-up

- **WHEN** the drain reaches the point where it gives up and one of the conversations was already given up on and
  told
- **THEN** that conversation is not given up on a second time, because the reading the give-up is decided from
  drops the runs this drain has already told about

#### Scenario: A conversation nobody could be told about

- **WHEN** the window is spent and a conversation remains unsettled that the interface half could not be reached
  for
- **THEN** the drain reports it as a run left standing with nobody to tell, rather than folding it into a
  finished shutdown
