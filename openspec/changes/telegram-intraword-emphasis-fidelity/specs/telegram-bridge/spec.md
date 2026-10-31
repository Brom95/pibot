## ADDED Requirements

### Requirement: Intraword underscores stay literal
The system SHALL treat an underscore run as an emphasis delimiter only when it is
not glued to a word character on the side that would open or close it, following
CommonMark's rule that `_` is not used for intraword emphasis, so identifiers,
tool names, command names and file names keep their underscores.

#### Scenario: An identifier with double underscores survives
- **WHEN** agent text contains `mcp__ripwire__uses`
- **THEN** the delivered text contains `mcp__ripwire__uses` with both underscore
  pairs intact

#### Scenario: A command name with an underscore survives
- **WHEN** agent text lists the command `/opsx_propose`
- **THEN** the delivered text contains `/opsx_propose`, not `opsxpropose`

#### Scenario: A single intraword underscore survives
- **WHEN** agent text contains `snake_case_name`
- **THEN** the delivered text contains `snake_case_name` with both underscores

#### Scenario: Genuine emphasis is still converted
- **WHEN** agent text contains `This is __underline__ and _italic_ text`
- **THEN** the delivered text keeps the words `underline` and `italic` formatted
  as underline and italic, without marker characters

### Requirement: Markdown stripping respects escapes and code spans
The system SHALL strip markdown markers before removing escape backslashes and
SHALL not reinterpret the content of an inline code span, so a literal that was
escaped stays a literal and code text is delivered verbatim.

#### Scenario: An escaped literal underscore stays a literal
- **WHEN** agent text carries an escaped underscore (`foo\_bar`) produced by the
  conversion step
- **THEN** the delivered text contains `foo_bar` and no formatting is invented

#### Scenario: Code span content is not re-parsed for emphasis
- **WHEN** agent text contains `` `mcp__ripwire__uses` ``
- **THEN** the delivered text carries `mcp__ripwire__uses` inside the code region
  with its underscores intact
