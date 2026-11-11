# Tasks

## 1. Final answer delivery

- [x] 1.1 Deliver the final agent response when a run ends even if no streamable
      text was accumulated, using the last assistant text as fallback.
- [x] 1.2 Deliver the final answer through the persisted rich-message send path.

## 2. Block persistence

- [x] 2.1 Finalise accumulated thinking and tool-action blocks before emitting the
      final answer.

## 3. Verification

- [x] 3.1 Add regression tests for final-answer delivery and block finalisation.
- [x] 3.2 Run the full Go test suite and the daemon reinstall/smoke check.
