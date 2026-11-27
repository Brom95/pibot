# machine-web-access delta

## MODIFIED Requirements

### Requirement: The machine sweeps search engines that answer from its own network

The machine's web-search tool SHALL sweep a set of search engines declared in the machine's own settings, and that set SHALL include at least one engine measured to answer from this machine's network. The search extension's code is not forked: the set is the configuration its own settings code reads.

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
