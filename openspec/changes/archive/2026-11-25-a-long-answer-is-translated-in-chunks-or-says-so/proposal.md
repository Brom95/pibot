# Proposal

## Why

Measured 2026-11-25 against the installed translator service on this machine (llama-server, `--ctx-size 4096`,
Hy-MT3-1.8B Q4_K_M): a 4140-character source is answered in 35.3 s; a 12060-character source is answered in
79.6 s with `finish_reason: length` and 5172 characters of output - **half the answer, with nothing in the
reply saying it is half**; a 24120-character source is refused outright (HTTP 400). The bridge posts whatever
the model answered, so a long answer reaches the reader cut off and looking complete. The reader lived the
other edge the same evening: his 11869-byte answer at 20:58:52 ran past the 15 s deadline and travelled
untranslated.

## What Changes

- A completion the model ran out of room for (`finish_reason: length`) becomes a named failure in the
  translation client. It is never posted as an answer.
- A long answer is translated in pieces along its own prose boundaries - each piece inside a byte budget the
  reader names - and the pieces are stitched back in the source order. A fenced block is never split and never
  translated, as it is today.
- A per-answer budget: pieces are translated while the budget lasts; what the budget did not reach travels
  unchanged, and one journal line names the bytes translated, the bytes left and the reason.
- The translator section of the settings grows two named budgets (bytes per call, seconds per answer).
  `timeoutMs` stays what it is: the deadline of one call.

## Capabilities

### New Capabilities

None. The behaviour belongs to the capability the bridge already owns.

### Modified Capabilities

- `telegram-bridge` - the requirement "The answer reaches the reader in his language" gains the piecewise
  delivery and the budget; the requirement "A translator that is not there changes nothing but a journal line"
  gains the case of a translation the model ran out of room for.

## Impact

- `internal/translate/translate.go` - the client reads `finish_reason`, and the chunk loop with its budget lives
  there rather than in the bridge.
- `internal/config/config.go` - the translator section grows `maxBytesPerCall` and `answerBudgetMs` with the
  defaults the design names.
- `internal/ui/telegram` - the journal line grows the two byte counts; the answer path itself does not change.
- `tools/translator/pibot-translator.service` unchanged; no new process, no new dependency, llama.cpp stays
  outside the repository exactly as it is today.
- The reader may name the budgets in `pibot.json`; with no section written, nothing in this change is reachable.
