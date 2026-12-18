# layered-layout — delta

## Purpose

Holds the layout the reader's eye weighs: rows, order, coordinates and rides of a flowchart, and the measures
 each stand must meet before it becomes the default.

## ADDED Requirements

### Requirement: far ribbons ride with the flow

The system SHALL route every ribbon that spans three or more layers so that it leaves its source at the face
 the flow leaves from - downward in a top-down graph - travels free space on its own column, and lands its
 arrowhead on the target face; and SHALL NOT carry such a ribbon over the top edge of the sheet.

#### Scenario: no exit against the flow

- **WHEN** a dependencies picture renders with the shipped defaults
- **THEN** no ribbon spanning three or more layers leaves its source through the face above it

#### Scenario: arrowheads land on the face

- **WHEN** a far ribbon reaches its target
- **THEN** its arrowhead stands on the face of the target box, not above it

### Requirement: rides keep their pitch apart

The system SHALL ride every corridor and lane of the layered picture on its own column at a pitch of the
 14 pixel class, re-aiming a run whose neighbours pass closer, while the approved pictures keep their bytes.

#### Scenario: no welds between corridors

- **WHEN** the merge measure weighs the dependencies picture
- **THEN** no two corridor runs of different chains ride closer than the stated pitch along their length

#### Scenario: the approved picture is protected

- **WHEN** any pitch change lands
- **THEN** the love picture keeps its approved bytes and the layout gate stands green on all five fixtures
