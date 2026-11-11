# Worked examples

## A naming, not a mechanism

| The row | Why it holds |
| --- | --- |
| A refused rich delivery is named by the block that refused it | says what changed and what the reader gets |
| A draft-only block never enters a delivered message | states the rule and its effect, no mechanism |
| A working marker keeps its place until the next block | in the reader's words: what stays visible |
| ~~render pipeline hardening~~ | borrowed word, no effect, nothing to ask for later |

## A Verify line that goes red

```markdown
- [ ] 2.1 The refused kind is recorded and named to the reader.
      Verify: an offer the transport refuses with RICH_MESSAGE_BLOCK_UNSUPPORTED is retried, and the
      journal records the kind it refused.
```

Write the test first and watch it fail, then make it pass, then close the row with the number:

```bash
go test ./internal/bot/ -run TestRefusedDelivery -v
# TestRefusedDelivery: wants kind=details in the journal record, got none - FAIL
# ... after the code ...
# ok  github.com/.../internal/bot  0.031s  TestRefusedDelivery 3 passed
```

The failure proves the guard is wired; a green first run means the test measured nothing.

## MODIFIED is a copy

The main spec holds:

```markdown
### Requirement: Deliver stream blocks as they finalise
The system SHALL accumulate mid-run blocks into one draft per run and deliver the final answer as
the notifying final message.

#### Scenario: Interim block is delivered to the draft
- **WHEN** a thinking, tool, text or report block finalises mid-run
- **THEN** the draft carries it
```

The change adds a rule to it, so the delta repeats the heading, the body **with the new sentence
inside**, and every scenario unchanged:

```markdown
## MODIFIED Requirements
### Requirement: Deliver stream blocks as they finalise
The system SHALL accumulate mid-run blocks into one draft per run and deliver the final answer as
the notifying final message. A block that only a draft may carry never enters a delivered message.

#### Scenario: Interim block is delivered to the draft
- **WHEN** a thinking, tool, text or report block finalises mid-run
- **THEN** the draft carries it
```

If a requirement is being retired, it goes under REMOVED Requirements with its heading - never by
deleting a scenario from a MODIFIED block, which is how a requirement disappears without being
discussed.

## Naming a thing that is being renamed

Two names in one file mean two different things, and the difference belongs in the names:

```go
// Compose builds the blocks a message carries. It adds no decoration; that rides on the
// list sendRichContent offers, so an offer that gives up decoration still carries this
// function's blocks.
func Compose(blocks []map[string]any) []map[string]any
```

Say the word the project already says. If a code word appears only in a comment that explains a
renaming, the renaming is not finished: finish it in the code, then delete the comment.
