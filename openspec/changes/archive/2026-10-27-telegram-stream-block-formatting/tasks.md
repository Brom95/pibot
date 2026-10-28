# Tasks

## 1. Thinking block heading + body

- [x] 1.1 Update thinking block emission to carry a `Thinking` heading with the
      thinking text as the block body in the stream
- [x] 1.2 Update thinking fallback emission in `finish` to use the same heading +
      body shape
- [x] 1.3 Update thinking rendering tests and verify the streamed thinking block
      uses the heading + body shape

## 2. Per-tool-action messages

- [x] 2.1 Update tool action delivery to emit each tool action as its own
      finalised message instead of folding into the run draft
- [x] 2.2 Update tool action delivery tests and verify each tool action is
      delivered separately

## 3. Interim delivery frequency

- [x] 3.1 Emit interim run messages during the run so the owner can observe agent
      work, keeping draft-based live text updates

## 4. Verification

- [x] 4.1 Run the Go test suite for the affected packages and verify green
- [x] 4.2 Run `openspec validate` on the change and verify the delta is accepted

## Workflow follow-up

- Archive the change after the project's review requirements are satisfied.
- Verify the archived result.
