# Tasks

## 1. Final answer rich rendering

- [x] 1.1 Update the final answer block construction in the finalise path to use rich text instead of a stripped plain text, keeping the answer as the last block of the final message
- [x] 1.2 Update final answer rendering tests and verify the finalised run carries a rich answer block

## 2. Thinking details-like block

- [x] 2.1 Update the thinking block mapping in the stream block construction to the details shape (summary + content, `is_open`) used for tool action blocks
- [x] 2.2 Update thinking rendering tests and verify the streamed thinking block uses the details shape

## 3. Verification

- [x] 3.1 Run the Go test suite for the affected packages and verify green
