# Spec Delta

## ADDED Requirements

### Requirement: A run's order for a next session reaches the centre through the agent side's reading

The centre SHALL learn that a run left an order for a fresh session of its conversation by asking the agent side's reading of the records that agent keeps about its sessions, in the shape it already asks how a run ended. The centre SHALL NOT open such a record, name an entry type of the harness, or read a field of its protocol.

#### Scenario: The record carries an order

- **WHEN** the centre asks the agent-side record reading about a conversation whose last run recorded an order for a next session
- **THEN** the answer says the record holds one and carries the command, the session that wrote it and the order's own moment

#### Scenario: The record holds no order

- **WHEN** the same question is asked of a record that carries no such order
- **THEN** the answer says there is none, and the centre owes that conversation no act

#### Scenario: The guard over the centre's own hands

- **WHEN** the guard that counts production files of the centre naming an entry shape of the harness is run over the tree this change hands on
- **THEN** it prints 0, and the reading of the order stands in the agent adapter alone
