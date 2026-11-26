# Spec Delta

## MODIFIED Requirements

### Requirement: The mode message names what a ready-made tool replaces in the shell

The system SHALL carry, in the message that tells a script-only session its tool mode, a catalog of the ready-made tools the process reports, with one line for each kind of work those tools answer and a tag on every line naming the shell work it replaces. The catalog SHALL cover every ready-made tool the process reports, whether or not the harness declares it to the model, and the machine SHALL refuse a ready-made tool that has no line and no tag, naming that tool.

#### Scenario: A script-only run begins where tools are reported

- **WHEN** a session in the script-only tool mode begins a run and the process reports ready-made tools,
  whether or not the harness declares them to the model
- **THEN** the message names those tools grouped by the work they answer, and each group says in its tag
  which work in the shell it takes over

#### Scenario: A declared door the script tool keeps inside its own description is named like the rest

- **WHEN** a ready-made tool of another extension is registered and active, and the script-only mode keeps
  its declaration inside the script tool's own description instead of showing it as a tool of its own
- **THEN** the catalog names that tool with the work it answers and the shell work it takes over, on the
  same footing as a tool the harness hides from the model

#### Scenario: A tool arrives with no line in the catalog

- **WHEN** a tool is registered in the machine's extension and the catalog built for a script-only session
  carries no line for it
- **THEN** the check over the message fails, naming that tool, and the tool stays out of the session until
  the line and its tag are written

#### Scenario: The run expects a tool this process does not report

- **WHEN** the message is composed for a process that reports no such tool, whatever the run has seen of
  that name elsewhere
- **THEN** the message does not name the tool, and the refusal a script gets for calling it says what the
  process does offer instead
