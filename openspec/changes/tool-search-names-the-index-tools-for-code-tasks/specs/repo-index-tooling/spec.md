# repo-index-tooling Specification Delta

## ADDED Requirements

### Requirement: The index tools answer to the words a code task searches by

The registration of the index tools SHALL carry, in the text a tool-discovery search reads, the words an agent uses
for a code question before it knows the tools exist. The claim SHALL be about kinds of answer, not about prices, and
SHALL keep the literal-text boundary.

#### Scenario: The agent searches in the words of its task

- **WHEN** a run has no index tool active and asks the discovery tool in the words of a code task - where a name is
  defined, who calls it, where it is used, what a change would break and which tests to run, how to replace one
  definition, what flows through a variable, what the repository holds
- **THEN** the index tools come back among the matches, ahead of the plain file-read and file-edit tools for the
  questions the index answers better

#### Scenario: The question is about literal text

- **WHEN** the same tool's words are read by an agent deciding between the index and a plain search
- **THEN** they say that a literal string in a source file is the ordinary search's job, and do not claim the index
  is better for it

#### Scenario: A word only the guidance carries

- **WHEN** a routing word lives only in the tool's guidance or its snippet, and the discovery search reads the
  description and the parameter descriptions
- **THEN** that word does not make the tool findable, and the requirement counts only words in the searchable text
