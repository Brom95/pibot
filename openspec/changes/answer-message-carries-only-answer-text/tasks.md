# Tasks

## 1. Red first, on the current tree

- [ ] 1.1 A test in `internal/pi` or `internal/bot` that a run which produced thinking and tool blocks delivers its answer without carrying those blocks into the answer message. Run it against the current tree first: it is expected red, and the red message must name what leaked.
- [ ] 1.2 A test that the same run still delivers its thinking and tool blocks as their own collapsed messages, so the fix cannot be achieved by dropping them.
- [ ] 1.3 A test that a run ending without an answer keeps the existing closing word, unaltered by this change - the guard that keeps this fix out of the `telegram-bridge` behaviour.

## 2. Fix the hand that passes blocks into the answer

- [x] 2.1 Read the finalisation path before changing it. Measured, with file and line named in design.md: the hand is `answerAlreadyDelivered` in `internal/bot/bot.go`, which suppresses the final delivery when the run-end text equals an answer the same run released earlier; `sendAnswerBlocks` builds its blocks from the answer markdown alone and is clean; `sendBufferIfActive` carries the interim working blocks; `StreamFinaliseHandler` at `internal/bot/bot.go:3731` walks the order the Master named - batch, buffer, draft closed, answer - and loses the last step in the suppression case. The guess this change first printed (`internal/pi/manager.go` around 1854-1857, `emitBlock` at 1962) was not the hand, and is corrected here rather than quietly dropped.
- [ ] 2.2 Make the answer carry answer text only, keeping the block delivery path the stream already uses intact.
- [ ] 2.3 Remove duplication rather than adding a second carrier: if the answer path and the stream path build the same block list twice, consolidate them into one place, per the project rule against duplication.

## 3. Gate and live proof

- [ ] 3.1 `go test ./...`, `go vet ./...`, `go build .`, `openspec validate answer-message-carries-only-answer-text --strict`.
- [ ] 3.2 Rebuild with `go build -o ~/.local/bin/pibot .` and restart with `systemctl --user restart pibot.service`; confirm `systemctl --user is-active pibot.service` is `active`, then read the journal.
- [ ] 3.3 Prove live on a real run that used tools: the answer message the Master receives carries no tool or thinking block, the stream still shows them as their own collapsed messages, and the raw-response journal lines for that run are quoted as the evidence.
