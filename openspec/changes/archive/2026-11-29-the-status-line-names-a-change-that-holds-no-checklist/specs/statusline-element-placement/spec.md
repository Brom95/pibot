## ADDED Requirements

### Requirement: A change with no checklist written yet is still named

The status line SHALL name the open change a project's work stands on when that change holds a proposal and
no checklist yet, and SHALL say it holds no tasks written yet. No share of tasks is drawn for a checklist
that does not exist.

#### Scenario: The only open change holds no checklist

- **WHEN** the status line is rendered for a project whose only open change holds a proposal and no checklist
- **THEN** the change element carries that change's name, the line says it holds no tasks written yet, and the progress element contributes nothing

#### Scenario: A project with no open change stays as it is

- **WHEN** the status line is rendered for a project holding no open change
- **THEN** the line carries neither a change name nor a share of tasks