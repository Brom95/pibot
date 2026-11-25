# Design

## Decisions

1. **Pieces along prose boundaries.** The unit of translation stays a prose run between code fences (the rule
   the translator already holds). A run longer than the byte budget is cut at paragraph boundaries first, then
   at sentence boundaries, and only as a last resort mid-sentence. A fenced block is never a cut point and is
   never sent. Rejected: cutting the whole text at a fixed byte size - it can split a fence and it cuts words,
   which is how a translation starts inventing things.

2. **`finish_reason: length` is a failure, not an answer.** Measured: 12060 source characters answered with
   1998 completion tokens, `finish_reason: length`, 5172 output characters. The client returns the original
   text with the reason "the model ran out of room (finish_reason length)" and the byte counts, and the bridge
   posts the original. Rejected: posting the truncated translation with a marker - in a chat a cut-off message
   looks like a finished one, and the reader has no way to tell where it stopped.

3. **The budgets are settings the reader names; the service is not asked what it can hold.** Measured:
   `GET /props` on this llama-server answers with `bos_token, build_info, chat_template, chat_template_caps,
   cors_proxy_enabled, default_generation_settings, endpoint_metrics, endpoint_props, endpoint_slots,
   eos_token, is_sleeping, media_marker, modalities, model_alias, model_ftype, model_path, total_slots, ui,
   ui_settings` - no `n_ctx`, no `total_tokens`. The bridge cannot learn 4096 from the service, so the byte
   budget is a setting (`maxBytesPerCall`, default 3000) and the time budget is a setting (`answerBudgetMs`,
   default 45000), both read from the translator section the reader already wrote.

4. **Latency is the constraint, not the context window.** Measured cost: 91 characters 644 ms; 280 characters
   2.7 s; 4140 characters 35.3 s; 12060 characters 79.6 s - about 9 ms per source character, and two chunks of
   3500 + 280 characters took 37.1 s in total. Rejected as the fix: raising `--ctx-size` - it raises the wait
   with the size and the memory with it, while what has to stay reasonable is the time one message costs the
   reader. Chunking keeps every call inside the reader's patience and lets the unread remainder stay original.

5. **What the budget did not reach travels unchanged and is named.** One journal line per answer: the direction,
   the bytes translated, the bytes left original, and the reason (budget spent / service refused / model ran out
   of room). Rejected: a background job that finishes the translation afterwards - the reader reads the message
   once, and a second message with the tail of his own answer is worse than the original text.

6. **The reader-message direction keeps one call.** Measured 644 ms for 91 characters, 2598 ms for ~100 words:
   a prompt is short and is better late by half a second than assembled from pieces. Chunking and the budget
   apply to answers, where the size is not bounded. Rejected: applying the loop to every text - it would add a
   second call to a message that needs one.

7. **The HTTP 400 case stays as it is.** Measured: a 24120-character source is refused with 400, and the bridge
   already names such a refusal and posts the original. The budget makes that case rarer rather than redefining
   it.
