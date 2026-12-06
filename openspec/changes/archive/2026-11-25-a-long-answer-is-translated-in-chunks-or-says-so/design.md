# Design

## Decisions

1. **Pieces along prose boundaries.** The unit of translation stays a prose run between code fences (the rule
   the translator already holds). A run longer than the byte budget is cut at paragraph boundaries first, then
   at sentence boundaries, and only as a last resort mid-sentence. A fenced block is never a cut point and is
   never sent. Rejected: cutting the whole text at a fixed byte size - it can split a fence and it cuts words,
   which is how a translation starts inventing things.

2. **`finish_reason: length` is a failure, not an answer.** Measured: 12060 source characters answered with
   1998 completion tokens, `finish_reason: length`, 5172 output characters. The client returns the original
   text with the reason naming the running-out of room and the byte counts, and the bridge posts the original.
   Rejected: posting the truncated translation with a marker - in a chat a cut-off message looks like a
   finished one, and the reader has no way to tell where it stopped.

3. **Sizes are defaulted, time is not (the reader's word of 2026-11-25).** «We remove the time-response limit
   for long responses and for any response. In the settings we create a field for the timeout; by default
   there are no restrictions. If there is a timeout and you did not stay within it, submit the report as it
   is.» So `maxBytesPerCall` is defaulted to 3000 (a size the measured service can finish), while
   `answerBudgetMs` and `timeoutMs` are read exactly as written and zero means no deadline - in the client
   that is Go's no-timeout HTTP client, and `New` no longer substitutes a default. Rejected: a default time
   budget of 45 s (the shape this change first proposed) - it cut an answer short on a machine where the
   reader had asked for nothing. Rejected as well: asking the service what it can hold - measured, `GET /props
   on the running llama-server answers without any `n_ctx` or `total_tokens` key.

4. **Latency is the constraint, not the context window - and pieces do not cost more.** Measured single call:
   4140 characters 35.3 s. Measured in pieces at the 3000-byte budget: the same shape of answer (4560
   characters) went as 3000 bytes in 15.6 s plus 1560 bytes in 11.4 s - 27.0 s total, both pieces finishing
   with `finish_reason: stop`. Rejected as the fix: raising `--ctx-size` - it raises the wait with the size
   and the memory with it, while a 12060-character source was truncated and a 24120-character one refused.

5. **What a named budget did not reach travels unchanged and is named.** One journal line per answer: the
   direction, the bytes translated, the bytes left as written, and the reason. Rejected: a background job that
   finishes the translation afterwards - the reader reads the message once.

6. **The reader-message direction keeps one call.** Measured 644 ms for 91 characters, 2598 ms for ~100
   words: a prompt is short. Chunking applies to answers, whose length is not bounded. Rejected: applying the
   loop to every text - it would add a second call to a message that needs one.

7. **The HTTP 400 case stays as it is.** Measured: a 24120-character source is refused with 400, and the
   bridge already names such a refusal and posts the original. The piece budget makes that case rarer rather
   than redefining it.
