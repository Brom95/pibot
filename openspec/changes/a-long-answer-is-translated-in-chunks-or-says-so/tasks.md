# Tasks

The change stands on the measurement taken 2026-11-25 through the installed service: 12060 source characters
answered in 79.6 s with `finish_reason: length` and 5172 output characters; 24120 characters refused with HTTP 400;
4140 characters in 35.3 s; 3500 + 280 characters in two pieces took 37.1 s stitched.

## 1. The client knows when the model ran out of room

- [ ] 1.1 finish_reason length becomes a named failure in the translation client
  Verify: Red first: a test in internal/translate/translate_test.go drives an httptest fake that answers with finish_reason length and fewer characters than it was sent, and asserts the Result is not Applied and the reason names the running-out of room; run before the client reads finish_reason it fails with 'the translation was applied'. After: it passes and the existing tests stay green.

- [ ] 1.2 An answer the model could not finish is posted in its original language, with the journal line
  Verify: Red first: a test in internal/ui/telegram drives the answer path with a service that answers finish_reason length and asserts the chat is posted the original English text and the captured journal names 'finish_reason'; it fails while the client reports such an answer as applied. After: it passes, and TestTheAnswerReachesTheChatInTheReadersLanguage still passes.

## 2. Pieces: the budget, the boundaries, the stitching

- [ ] 2.1 A prose run longer than the byte budget is cut along its own boundaries
  Verify: Red first: a test in internal/translate names the pieces a 9000-character prose run is cut into with a 3000-byte budget - every piece within the budget, the pieces rejoin to the source in order, a paragraph boundary preferred over a sentence boundary, and a fenced block never split nor sent. Run before the cutter exists it fails naming the missing function. After: it passes.

- [ ] 2.2 The answer is translated piece by piece while the time budget lasts, and stitched in order
  Verify: Red first: a test drives the client over an httptest fake with a byte budget of 3000 and a time budget covering two of three pieces, and asserts the text returned is the stitched translation of the pieces it managed followed by the remainder exactly as written, the pieces arriving in source order, and no fenced block ever sent; run before the loop exists it fails. After: it passes, and the single-call tests for a short answer stay green.

- [ ] 2.3 One journal line names the bytes translated, the bytes left and why
  Verify: Red first: a test in internal/ui/telegram captures log output for an answer that needed pieces and ran out of budget, and asserts one line carries the direction, the translated byte count, the untranslated byte count and the reason 'budget'; it fails while the line names only one size. After: it passes and the existing failure-line test stays green.

## 3. The settings and the record

- [ ] 3.1 The two budgets are read from the translator section, with defaults, and stay unreachable when the section is absent
  Verify: Red first: a test in internal/config names the fields maxBytesPerCall and answerBudgetMs with the defaults 3000 and 45000 when a section is written without them, and an absent section leaves both zero; run before the fields exist it fails with 'has no field or method'. After: it passes and the portable-defaults test still passes.
- [ ] 3.2 The measured cost of a piecewise answer is written down
  Verify: A document row, not a test: BACKLOG F5 carries the piecewise measurement taken through the installed service - source characters, number of pieces, seconds per piece and total - beside the single-call numbers it already holds, and names the ceiling the service refuses (a 24120-character source answered HTTP 400).