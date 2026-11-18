## MODIFIED Requirements

### Requirement: The host that ends itself leaves no draft open behind it

Where a run has settled and delivered its answer and the host serving that chat then ends, the chat SHALL hold no
open draft at the moment that ending is recorded, and no block of that run SHALL reach the chat after it. A draft
the ending leaves with no run behind it SHALL be closed at that ending, by the same delivery a closed draft already
uses, and SHALL NOT be kept alive by the replay timer. A draft's ending is read from the agent side's statement
about its run, not from its process exit.

#### Scenario: The ending is recorded with nothing open

- **WHEN** the host that was answering a chat ends after that run settled, and the bridge records the ending of
  that process
- **THEN** the line recording the ending names no open draft for that chat
- **AND** the chat is not sent a line about a process that exited unexpectedly, because the run had ended first

#### Scenario: A successor draft with no run behind it does not ride the timer

- **GIVEN** the closing of the run's draft opened a successor draft for a block the run will never carry, and the
  host that would have carried it is gone
- **WHEN** that ending is recorded
- **THEN** the successor draft is closed at that ending, its content delivered or left out by the rule this
  project already holds for a closed draft
- **AND** the periodic replay finds no live draft to refresh for that chat

#### Scenario: Nothing unsettled is left behind the ending

- **WHEN** a restart was held behind that run, or the reader's next message reaches the chat
- **THEN** the ledger counts no unsettled record for the run whose host ended
- **AND** the fresh host answers without the bridge waiting on the record of a process that is gone

#### Scenario: The ending the host left behind was stated by the run itself

- **GIVEN** the run of that chat stated its own ending - that it wrote its answer, and which kind of ending it
  reached - and the host then ended at the boundary its accepted self-restart ask chose
- **WHEN** the bridge records that exit and finds a draft mark on the session
- **THEN** the draft is closed on the strength of that statement, and no ending without words is published over the
  answer the run delivered
- **AND** the line recording the exit names the stated kind and says the ending was left alone because of it
