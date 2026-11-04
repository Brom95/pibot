# Spec Delta

## Purpose

Pins which agent kernel pibot's core builds on, what the core may assume from it, and what an adapter for a different agent must still translate.

## ADDED Requirements

### Requirement: The core names the agent kernel it builds on
The system SHALL name one agent kernel that its core builds on, and the core MAY rely on that kernel's own capabilities - its extension API, the tools it registers, and its request/response sub-protocol - instead of hiding them behind a lowest-common-denominator interface the core invents.

#### Scenario: A kernel capability is used openly
- **WHEN** a capability of the named kernel carries part of a conversation (an agent asks the reader a question and waits for the answer)
- **THEN** the record names the kernel and the layer that owns the carrying side, rather than presenting the capability as something the core provides on its own

#### Scenario: The kernel's limits are stated where they bite
- **WHEN** the kernel cannot carry something the agent asked for (a terminal widget, a window title, an editor buffer)
- **THEN** the daemon says what it refused and why, in its own log, and the reader is not left with silence about a decision the daemon made

### Requirement: Another agent stays an adapter, not a constraint on the core
The system SHALL allow an adapter for a different agent, and the core SHALL keep for a shared concept the smaller shape the adapters can both express, each adapter translating up to it. Adding an adapter MUST NOT move the core off the named kernel, and MUST NOT force a kernel capability out of the core because another agent lacks it.

#### Scenario: A foreign adapter arrives with a bigger shape
- **WHEN** an adapter for another agent carries a concept in a larger shape than the core holds
- **THEN** the core keeps the smaller shape and that adapter translates to it, and the translation is named in that adapter's own package

#### Scenario: A concept is placed in the core vocabulary
- **WHEN** a concept is proposed for the core vocabulary
- **THEN** the row that places it names the agent implementations compared and what each one called the thing, so the decision can be retraced

### Requirement: The kernel choice is recorded where a reader can find it
The system SHALL record the kernel decision, the date it was made, and the requirements it re-scopes, in the change that made it, and MUST NOT leave a requirement that contradicts the decision unmarked in another open change.

#### Scenario: A decision contradicts an open requirement
- **WHEN** the kernel decision collides with a requirement an unarchived change still holds open
- **THEN** the collision is written into the proposal of the change that resolves it, and the open change's rows carry a pointer to that decision instead of silently surviving it
