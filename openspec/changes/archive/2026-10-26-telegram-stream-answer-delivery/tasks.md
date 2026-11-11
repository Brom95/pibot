# Tasks: Send the Telegram answer as a separate message

Non-authoritative breakdown.

## Telegram bridge — stream delivery

- [x] 1. Add a typed `*telegramAPIError` to `internal/telegram/client.go`
       carrying HTTP `error_code` and `description`; make `callEnvelope` return
       it instead of a plain `fmt.Errorf`.
- [x] 2. In `Call`, detect HTTP 429, parse `Retry-After` from the description,
       wait that delay (capped) and retry within the existing attempt budget;
       fall back to exponential backoff when `Retry-After` is absent.
- [x] 3. Add `streamTextCap` constant (and a small helper) to
       `internal/bot/bot.go`.
- [x] 4. In `StreamUpdateHandler`, bound the accumulated stream text: drop the
       oldest thinking block when the cap would be exceeded, else skip the new
       block.
- [x] 5. In `StreamFinaliseHandler`, finalize the stream message first (drop
       the `<tg-thinking>` placeholder, keep thinking + tool_call blocks) and
       then send the answer as a separate message when non-empty.
- [x] 6. Add unit tests for the new behavior (answer sent separately; stream
       bounded; 429 parsed) in `internal/bot` and `internal/telegram`.
- [x] 7. Build and run the full test suite; fix failures.
- [x] 8. Reinstall the daemon (`./install.sh`) and verify
       `systemctl --user is-active pibot.service` is `active`.
