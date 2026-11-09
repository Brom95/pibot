# Spec Delta

## MODIFIED Requirements

### Requirement: The first question finds a warm index

When the extension is activated for a repository, the tool SHALL start warming that root in the background, SHALL run at
most one warming per root per process, and SHALL let the reader turn the warming off by an environment variable. The
warming SHALL belong to the process that started it and SHALL NOT survive that process. A call that lands while that
warming is still running SHALL wait for it up to a bound that arrives as an argument, and SHALL answer from the cache
that warming produced; it SHALL NOT start a second parse of the same tree. When the warming ends in failure the tool
SHALL release the waiters, and at most one waiting call SHALL answer by its own run while saying that the warming died.

#### Scenario: A question arrives while the index is being warmed

- **WHEN** a call is made while the background warming of the same root is still running
- **THEN** the call waits for that warming, answers from the cache it built, and no second parse of that root is started

#### Scenario: The wait passes its bound

- **WHEN** the warming has not finished within the bound the tool was given
- **THEN** the call refuses, names the cache and the warming process and the time it waited, says that it started no
  parse of its own, and spawns nothing

#### Scenario: The warming dies

- **WHEN** the warming process exits with a failure while calls are waiting on it
- **THEN** the waiting calls are released, at most one of them answers by its own run and says the warming died, and a
  later call starts a fresh warming

#### Scenario: The bound is crossed by a test without a clock

- **WHEN** a test hands the tool a bound of milliseconds and holds the warming open past it
- **THEN** the refusal arrives inside the test run and no part of the test waited on production time

#### Scenario: The bridge drains a restart

- **WHEN** the process that started the warming is stopped
- **THEN** the warming stops with it and no parser is left behind

#### Scenario: Warming is switched off

- **WHEN** the environment turns warming off
- **THEN** no process is started, no call waits, and every call is answered by its own run as before
