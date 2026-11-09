# Spec Delta

## ADDED Requirements

### Requirement: The count of open rows comes from the tool that owns them

The project's standing rule SHALL keep asking for a count of open task rows measured in the run that reports it,
and SHALL obtain that count from the OpenSpec query tool rather than from a text count over the task file. The
rule's promise - a number quoted from this run, never from memory - SHALL NOT change with the instrument.

#### Scenario: A run writes its closing report

- **WHEN** a run is about to report and the rows of its change need counting
- **THEN** the count is taken from the query tool's answer and that answer is what the report quotes

#### Scenario: The tool is the only instrument named

- **WHEN** the standing rule is read for the instrument to count rows with
- **THEN** it names the query tool and no text-counting command
