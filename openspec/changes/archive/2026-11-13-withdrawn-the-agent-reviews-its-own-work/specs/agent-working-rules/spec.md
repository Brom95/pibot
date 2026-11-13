# agent-working-rules

## ADDED Requirements

### Requirement: A call that passes on the tool the table names declares the pass

Where the routing table assigns a kind of question to a tool, a shell call that answers that question while passing
on the tool SHALL declare the pass inside the command, in one comment line naming the tool and the reason. The
machine SHALL then run the call as written - not blocked, not rewritten, not annotated - and SHALL record the tool
named, the tool the row points at, and the reason as given.

#### Scenario: The caller declares and explains

- **WHEN** a shell call the table would route elsewhere carries `# pibot-ignore: <tool> - <reason>`
- **THEN** the call runs, the answer comes back unaltered, and the log and the next reading carry the caller's words

#### Scenario: The caller declares without a reason

- **WHEN** the declaration names a tool and gives no reason
- **THEN** the call runs, and the record says there was no reason, which is read as a tax paid without an answer

#### Scenario: Nothing blocks the call to make the point

- **WHEN** a call the table routes elsewhere is made
- **THEN** the call runs as written and its answer carries the note naming the row and the tool it points at,
  because the machine accompanies the choice instead of refusing it - and the declaration line is named in that
  note, so a pass made on purpose has the way to say so

### Requirement: A declaration is read only where it cannot change what runs

The declaration SHALL be recognised only in text a shell would treat as a comment, SHALL NOT be read from a
here-document body, and SHALL NOT be accepted when the named tool is a placeholder in angle brackets.

#### Scenario: A session writes about the rule

- **WHEN** a here-document body or a quoted template contains the declaration line
- **THEN** no pass is recorded, because the caller was describing the rule and not using it
