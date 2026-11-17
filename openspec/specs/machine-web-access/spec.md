# machine-web-access Specification

## Purpose
What this machine can reach on the public web through its search tools, which search engines it sweeps, and what its answers and its evidence must say when one of those engines returns nothing.

## Requirements

### Requirement: The machine sweeps search engines that answer from its own network

The machine's web-search door SHALL sweep a set of search engines declared in the machine's own settings, and that set SHALL include at least one engine measured to answer from this machine's network. The search extension's code is not forked: the set is the configuration its own settings code reads.

#### Scenario: a search that should return something does

- **WHEN** a web search is asked on this machine for a query with known public results
- **THEN** the answer carries results, each with a title and a URL
- **AND** the answer is not the bare sentence «No results found.»

#### Scenario: the declared set carries an engine that answers

- **WHEN** the sweep instrument runs over each engine of the declared set on its own
- **THEN** at least one engine returns a non-zero result count together with the time it took
- **AND** every engine that returned nothing names the error its sweep raised

#### Scenario: the reading of the set says where it came from

- **WHEN** the machine's declared engine set is read
- **THEN** the reading names the settings file and the key the set came from
- **AND** the reading does not rest on the search extension's hardcoded default pair

### Requirement: An empty web answer says what was swept

When a web-search answer on this machine is empty, a reading taken on that machine SHALL report, for each engine swept, the engine, the result count, the time, and the HTTP status or the error seen. The sentence «No results found.» on its own SHALL NOT stand as evidence that a query has no results.

#### Scenario: the instrument prints the sweep

- **WHEN** the instrument runs over a named set of engines
- **THEN** it prints one row per engine with the four values named above
- **AND** the row of an engine that was blocked shows the status code it was given

#### Scenario: a research claim carries the sweep

- **WHEN** a task row claims that a search on this machine found nothing
- **THEN** its evidence names the engine swept and the status code or error seen
- **AND** a row whose evidence is only the sentence «No results found.» is not closed
