## MODIFIED Requirements

### Requirement: A codemode-only run answers a written call before its reader hears
Where a session's harness reports codemode-only, a run whose assistant message carries harness tool-call markup while
that turn executed no call SHALL be treated as unfinished inside the run: the machine SHALL hand the agent the script
form that reaches that tool, or say that no script of this session declares one, and SHALL ask pi for one further
provider request. While such a correction runs, no line about an unexecuted call SHALL reach the reader for that
ending. A name that the harness itself hides from the model in that mode SHALL count as a name to be handed a form:
such a name stands in the session's declared list without the model ever being offered it as a call of its own, and a
name the model is actually shown as a callable call of its own SHALL be left to the ending the bridge writes.

#### Scenario: The run writes a nested call at the top level
- **WHEN** a turn of a codemode-only run ends with text carrying markup for `tools_write` and no call was executed
- **THEN** the run is continued with a machine-authored message naming `tools.write({ ... })` as the form that reaches
  that tool, and the reader is sent no line about an unexecuted call for that ending

#### Scenario: The run writes one of the names the harness hides
- **WHEN** a turn of a codemode-only run ends with text carrying markup for one of the host's own tool names, that name
  stands in the session's declared list, and the harness hides it from the model in that mode
- **THEN** the run is continued with a message naming the script form for that name, the repair writes its one journal
  line, and the reader is sent no line about an unexecuted call for that ending

#### Scenario: The same written name comes back
- **WHEN** the same run writes the same tool name as text again after being corrected once
- **THEN** no further correction is asked, the run ends as it does today, and the ask and the reader's line arrive
  unchanged

#### Scenario: A session not in that mode
- **WHEN** the harness does not report codemode-only
- **THEN** no correction is asked at that boundary and today's ending is untouched