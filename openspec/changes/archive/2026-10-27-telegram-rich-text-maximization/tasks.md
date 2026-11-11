# Tasks

## 1. Final answer rich rendering (hybrid)

- [x] 1.1 Update the final answer block construction in the finalise path to build a rich block from the answer text (inline markdown, code fence with language, headings, lists) instead of a stripped plain paragraph.
- [x] 1.2 Update final answer rendering tests and verify the finalised run carries a rich answer block.
- [x] 1.3 Render markdown tables in the final answer as native Telegram rich table blocks (InputRichBlockTable: header row with is_header cells, separator row dropped) instead of dropping or leaking raw pipe markers.

## 2. Thinking rich formatting (hybrid)

- [x] 2.1 Update the thinking block mapping to resolve prose into rich text instead of raw markdown, keeping the collapsible details shape.
- [x] 2.2 Update thinking rendering tests and verify streamed thinking carries resolved rich text and splits over-length content without truncation.
- [x] 2.3 Apply the same hybrid fallback (rich text where supported, MarkdownV2 fallback otherwise) to thinking content.

## 3. Tool actions and streamed interim content

- [x] 3.1 Update tool action details and stream interim paragraph blocks to carry resolved rich text.

## 4. Plain fallback and error delivery

- [x] 4.1 Update plain send / error delivery to convert markdown entities, including code fences with language, before sending.

## 5. Verification

- [x] 5.1 Run the Go test suite for the affected packages and verify green.
- [x] 5.2 Add regression tests for the hybrid fallback: escaping correctness and table fallback rendering.

## 6. Escaping correctness

- [x] 6.1 Apply a single resolve/unescape pass so resolved prose into rich text (and its MarkdownV2 fallback) carries no leftover escape markers.
