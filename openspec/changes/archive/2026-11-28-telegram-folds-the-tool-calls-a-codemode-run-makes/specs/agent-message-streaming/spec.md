## ADDED Requirements

### Requirement: A call made from inside a call is folded in the draft the reader is watching

When the interface draws a call that another call made inside the block of the call that made it, the system
SHALL keep that nested call's expander closed in the draft a reader is watching while the run goes on, and
SHALL keep the calling call's own expander open. A call the reader sees at the top of the draft SHALL keep its
expander open.

#### Scenario: The calls inside one block are folded while the run streams

- **WHEN** a call that made calls is drawn in the live draft of a chat whose cadence is per-block
- **THEN** each call made from it carries a closed expander holding its own summary line, and the block of the
  call that made the calls carries an open one
- **AND** the nested call's arguments and what it returned stay inside that closed expander, not dropped from
  the draft

#### Scenario: A call made inside a call that reports later stays folded

- **WHEN** a nested call's own result arrives and the draft rewrites the block it holds for that call
- **THEN** the rewritten block still carries a closed expander, with the result inside it

#### Scenario: A call the reader sees at the top of the draft keeps its expander open

- **WHEN** the interface holds no block for the call that made this one, because it never saw that call begin
  or because it declined the block that call carried
- **THEN** the call made from it stands as a block of its own at the top of the draft with its expander open

#### Scenario: The windowed batch folds the same tree

- **WHEN** the chat's delivery cadence is the windowed batch and one call makes calls
- **THEN** the interim batch holds one entry for the calling call with an open expander, and the blocks of the
  calls it made sit inside that entry with closed ones

## MODIFIED Requirements

### Requirement: A delivered copy of the working text arrives folded on every cadence
The interface SHALL fold the thinking and tool expanders of a run's working text on every message it delivers
of that text, whatever closed the draft that carried it, so the chat's history reads folded. The live draft of
the run SHALL keep open its own thinking and the blocks the reader sees at its top, and SHALL keep closed the
expander of a call made from inside another call.

#### Scenario: A per-block boundary leaves a folded copy
- **WHEN** a chat whose cadence is each block delivers what its live draft carried, holding a thinking block and a tool call
- **THEN** the delivered message carries both expanders closed
- **AND** the next draft of that chat shows the same working text open

#### Scenario: A run the reader stopped leaves folded content
- **WHEN** the reader stops a run and what its draft carried is delivered before the acknowledgement of the stop
- **THEN** that delivered content carries its thinking and tool expanders closed

#### Scenario: Prose and reports are left as they are
- **WHEN** the working text being delivered carries a report footer and prose paragraphs beside the thinking and tool blocks
- **THEN** the report footer keeps the folded shape it was minted with and the prose arrives as paragraphs, with no expander added to it and none taken from it
