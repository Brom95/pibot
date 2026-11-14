# run-interruption — delta

## ADDED Requirements

### Requirement: An emergency ask escalates the restart it finds held

Where a restart is already held behind a conversation's run, an emergency reboot naming that same conversation
SHALL escalate that held request rather than be collapsed into it: the run is cut, its record is closed as cut,
and the process replacement is asked in the same handling pass. Exactly one replacement is asked for the held
request and the emergency ask together, and the chat is told which of the two paths acted.

#### Scenario: The same chat asks for a held restart, then for the emergency one

- **WHEN** a conversation asks for a held restart while its run is in flight, and then asks for the emergency
  reboot before that run reported any ending
- **THEN** the emergency ask cuts that run and gives up on its record in that pass, and the process replacement is
  asked
- **AND** the chat is answered with the line naming the run it cut and the process being replaced, not with a
  refusal that a restart is already planned

#### Scenario: The held request does not fire a second time

- **WHEN** the record the held request was waiting behind is closed as cut by that escalation, and the run later
  reports an ending anyway
- **THEN** the restart door is asked once in total for the two requests, and the journal says in words that the
  held request was escalated rather than left to fire again

#### Scenario: Another chat's held restart is not this emergency's business

- **WHEN** an emergency reboot names a conversation whose run is in flight while a restart is held behind a
  different conversation's run
- **THEN** the emergency ask cuts only the conversation it names, the other conversation's held request stays
  held to its own ending, and neither path issues a second replacement

#### Scenario: An emergency ask with nothing held still cuts in one pass

- **WHEN** an emergency reboot arrives with no restart held at all
- **THEN** the behaviour is what this capability already requires: the run is given up on in that pass, its record
  is closed as cut, and the replacement is requested
