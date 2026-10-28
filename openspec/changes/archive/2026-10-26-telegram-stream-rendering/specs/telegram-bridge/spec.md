# Spec

## Purpose

The system SHALL render the streamed agent run with collapsible and structured
blocks so the user can scan a long run: thinking is collapsible, tool actions are
expandable with a one-line summary, and sections are marked with headings.

## ADDED Requirements

### Requirement: Render thinking as a collapsible block

The system SHALL render the agent's thinking as an `expandable_blockquote` so a
user can collapse the reasoning to a one-line placeholder.

#### Scenario: Thinking is collapsible

- **WHEN** the agent produces thinking and the thinking level is summary or full
- **THEN** the system adds an `expandable_blockquote` block with the thinking to
  the streamed draft instead of a plain quotation

### Requirement: Render tool actions with a summary

The system SHALL render each tool action as a `details` block whose summary
names the tool and its argument, so a long run of tool actions reads as a
compact list until expanded.

#### Scenario: Tool action shows a one-line summary

- **WHEN** the agent runs a tool and the tool-action level is summary or full
- **THEN** the system adds a `details` block whose summary is the tool name and
  argument and whose nested block carries the action text

#### Scenario: Tool action without a summary

- **WHEN** the agent runs a tool that produces no summary
- **THEN** the system still adds a valid `details` block with the tool name as
  its summary

### Requirement: Mark run sections with headings

The system SHALL add `SectionHeading` blocks to give the scrollable run visual
anchors.

#### Scenario: Tool-actions section is headed

- **WHEN** the first tool action of a run is emitted
- **THEN** the system adds a `SectionHeading` before the tool-actions section
