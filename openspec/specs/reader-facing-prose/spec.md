# reader-facing-prose Specification

## Purpose
What an answer or a question to the reader must read like, and the measurement that shows whether an editing pass really happened. The reader's language is not fixed; the standard is that the text reads as prose in that language rather than as a translation.

## Requirements

### Requirement: An answer to the reader reads as prose in his own language

An answer to the reader SHALL be written in the language he writes in, and SHALL NOT read as a translation from another language. Established terms of art MAY stay in their accepted form, English included. This machine's private names for its own parts SHALL be explained in the same sentence where they appear.

#### Scenario: a report the reader can read without a glossary

- **WHEN** a report is written about work done on this machine
- **THEN** each part of the machine is named by what it is, or its private name is explained in that same sentence
- **AND** the report may be any length

#### Scenario: a term of art is not invented for the occasion

- **WHEN** a term of art has an accepted form that is not the reader's language
- **THEN** the answer may keep that accepted form
- **AND** the answer is not treated as wrong for keeping it

#### Scenario: a question in the reader's words

- **WHEN** a question is put to the reader through the question tool
- **THEN** the question is one plain sentence
- **AND** every option names something the reader recognises from his own use of the machine, not a private word of this project

### Requirement: An editing pass leaves a measurement behind

A report longer than a few lines SHALL be drafted and then edited as many times as the text needs, and the instrument in this repository SHALL print, for the draft and for the final text: the number of sentences, the longest sentence in words, the share of sentences above 25 words, and the count of each named tell family. The editing pass is proven by those figures, and NOT by the report becoming shorter.

#### Scenario: the instrument prints tell families and not a length score

- **WHEN** the instrument runs over a prose file
- **THEN** it prints the readings named above for each tell family
- **AND** the character count is printed as context and never as the verdict

#### Scenario: before and after are comparable

- **WHEN** a draft and its edited final are both measured
- **THEN** the answer names the two readings side by side
- **AND** a final text with fewer tells is accepted even when it is longer than the draft

#### Scenario: no fact may move

- **WHEN** an editing pass removes or changes a number, a name, a date, a quote or a stated claim
- **THEN** that pass is reported as an error
- **AND** the final text keeps the statement in another wording
