# Spec Delta

## ADDED Requirements

### Requirement: The agent's structured question is asked as choices, not as a prompt to type

The question tool this project ships SHALL put every choice it carries in front of the reader as a control
he answers with one tap: alternatives as a list dialog whose options are the choices, several of them as one
yes/no dialog per choice, free text only after the reader reached the entry that asks for it. It SHALL NOT ask a
question as a bare text prompt, nor reach for a terminal component a non-terminal host cannot render.

#### Scenario: One choice among several

- **WHEN** the agent asks one question with two to four options
- **THEN** the reader is shown that question with one control per option, the words of every option readable where he
  reads them, and his tap is the answer

#### Scenario: Several choices in one question

- **WHEN** the agent asks a question whose answer is a set of options
- **THEN** the reader is asked about each option in turn and answers yes or no, and the answer the agent receives names
  which were chosen and which were declined

#### Scenario: The reader wants his own words

- **WHEN** the reader chooses the entry that asks for a typed answer
- **THEN** only then is a text question asked, and what he types is what the agent receives

### Requirement: A malformed questionnaire is refused before the reader is touched

The question tool SHALL validate the questionnaire it was given before asking anything, and a refusal SHALL name the
field and the position that failed and SHALL leave the reader unasked. The bounds are the ones the tool states: one to
four questions, two to four options each, a header no longer than 16 characters, a label no longer than 60, a
description no longer than 200, a preview no longer than 1200.

#### Scenario: The agent sends a question with one option

- **WHEN** a call carries a question with fewer than two options
- **THEN** the call refuses, names the question and what it lacks, and no dialog is opened

#### Scenario: A host with no dialogs

- **WHEN** the tool runs in a process that offers no dialog methods
- **THEN** the refusal says that this host has no dialog to ask through, and nothing was waited on

### Requirement: One name, one owner

The tool that asks the reader a structured question SHALL be the one this repository ships, registered under the name
the project's skills and sessions already speak, and no other provider of that name SHALL be loaded alongside it. The
previous file of the reader's own settings SHALL be kept before the other provider is withdrawn.

#### Scenario: The reader's settings carry the old provider

- **WHEN** the settings name a third-party provider of the same tool
- **THEN** that entry leaves the file, the file as it was is kept under the backup directory, and the name resolves to
  this repository's tool alone
