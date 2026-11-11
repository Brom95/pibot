# Spec Delta

## ADDED Requirements

### Requirement: Entities-based markdown to Telegram conversion
The system SHALL convert agent markdown to a plain-text string paired with a
`MessageEntity` array (type, offset, length) using UTF-16 code-unit offsets, and
send it without `parse_mode`, so formatting is applied by Telegram from entities
without any MarkdownV2-string escaping.

#### Scenario: Bold entity via entities
- **WHEN** agent text contains `**bold**` markdown syntax
- **THEN** the converter produces plain text `bold` and a `bold` entity at
  offset 0 with the correct length

#### Scenario: Nested bold containing italic via entities
- **WHEN** agent text contains `**bold *italic***`
- **THEN** the converter produces plain text `bold italic` with a `bold` entity
  covering the whole string and an `italic` entity covering `italic`

#### Scenario: UTF-16 offset correctness with emoji
- **WHEN** agent text contains astral-plane characters (emoji) alongside
  formatted runs
- **THEN** entity offsets and lengths are computed in UTF-16 code units, so the
  entities align with Telegram's expectations and do not cause "can't parse
  entities"

### Requirement: Support all Telegram entities via AST
The system SHALL convert all supported Telegram entities through a goldmark AST:
bold, italic, strikethrough, underline, inline code, code blocks with language,
links, spoilers, blockquotes, headings, and ordered/unordered lists.

#### Scenario: Strikethrough, underline, spoiler conversion
- **WHEN** agent text contains `~~struck~~`, `__under__`, or `||spoiler||`
- **THEN** the converter emits the corresponding `strikethrough`, `underline`,
  and `spoiler` entities

#### Scenario: Code block with language
- **WHEN** agent text contains a fenced code block with a language label
- **THEN** the converter emits a `pre` entity with the language preserved

#### Scenario: Inline code within emphasis
- **WHEN** agent text contains inline code adjacent to or inside emphasis
- **THEN** the converter renders code as plain text with literal backticks when
  nesting would violate Telegram's rules, and emits entities for the surrounding
  emphasis

### Requirement: List numbering and heading rendering
The system SHALL render ordered list numbers escaped (`1\. item`) so Telegram
does not misinterpret them, and render headings as styled text with a
configurable emoji prefix.

#### Scenario: Ordered list rendering
- **WHEN** agent text contains `1. first` / `2. second`
- **THEN** the converter emits `1\. first` / `2\. second` as plain text with no
  list entities

## MODIFIED Requirements

### Requirement: Convert supported markdown entities
The system SHALL convert supported markdown entities into their Telegram MarkdownV2 equivalents.

#### Scenario: Bold conversion
- **WHEN** assistant text contains `**bold**` markdown syntax
- **THEN** the outgoing message contains the Telegram bold entity

#### Scenario: Inline code conversion
- **WHEN** assistant text contains backtick-delimited inline code
- **THEN** the outgoing message contains the Telegram inline code entity
