# openspec-workflow-access Specification Delta

## MODIFIED Requirements

### Requirement: The wrapper answers in the CLI's own words

For every question the CLI can answer, the system SHALL run that CLI and pass its answer through, including its
failure. The system SHALL NOT invent an answer a failed CLI did not give, and SHALL NOT rephrase a schema or a template
it was given. Where the CLI's failure message sits inside its own JSON envelope, the system SHALL answer with the
sentences that envelope carries - what is wrong and, when the CLI states one, what would fix it - within the bound the
answer already keeps; it SHALL NOT fall back to a fragment of that JSON when the envelope named something readable.

#### Scenario: The CLI answers

- **WHEN** the agent asks for a change's status, a spec, or an artifact's instructions
- **THEN** the answer is the CLI's own content, addressed by change name and the command that produced it

#### Scenario: The CLI refuses

- **WHEN** the CLI exits non-zero
- **THEN** the answer carries the exit code and the CLI's own message, and adds nothing

#### Scenario: The refusal is inside the CLI's own envelope

- **WHEN** the CLI exits non-zero with a JSON answer that names the problems it found
- **THEN** the answer the agent reads quotes those problems, with the file each one is about, and not a fragment of
  the JSON that carried them
