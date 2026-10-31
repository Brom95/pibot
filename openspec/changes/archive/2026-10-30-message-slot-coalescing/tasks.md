# Tasks

## 1. Slot state and accumulation

- [x] 1.1 Add per-chat slot state to `Bot` in `internal/bot/bot.go`: `slotBlocks map[int64][]*pi.Block` and `slotStart map[int64]time.Time`. Verify by compiling `internal/bot` and checking the fields exist. — _audit 2026-10-31: shipped as batches map[int64]*batchState in internal/bot/bot.go (per-chat block buffer plus window start time)._
- [x] 1.2 In `StreamUpdateHandler`, before rendering, append incoming blocks to the active slot buffer; start a new slot (record `slotStart = now`) when no slot is active. Verify by adding a test that emits two blocks and checks slot buffer length is 2. — _audit 2026-10-31: shipped as (*Bot).addBatchBlock; covered by TestStartBatchTickerFinalisesBatchedBlocks and TestBatchFinalisationUsesFinaliseHandler._

## 2. Slot flush timer

- [x] 2.1 Add a background ticker goroutine in `Bot` that wakes every second and flushes any slot where `now - slotStart >= 30s`. Verify by starting a slot, waiting, and asserting the ticker triggers a flush. — _audit 2026-10-31: shipped as (*Bot).startBatchTicker plus flushExpiredBatches (ticker flushes windows past their deadline)._
- [x] 2.2 Ensure slot access is serialized (lock `slotBlocks`/`slotStart`) alongside draft locks to prevent races. Verify by running concurrent test sends. — _audit 2026-10-31: shipped: batch state is reached under the bot mutex alongside draft locks; race regression tests cover concurrent callbacks._

## 3. Slot rendering and delivery

- [x] 3.1 Implement slot flush: convert accumulated `*pi.Block` to rich blocks using existing `streamBlockForTag`/`streamBlock`/`toolStreamBlock`, concatenate into one message, attach statusline footer, and send via `finalizeDraft` with notify=false. Verify by a test that emits blocks across a 30s slot and checks one multi-block message is delivered. — _audit 2026-10-31: shipped as (*Bot).flushBatch with renderBatchBlock and sendAnswerBlocks; TestSendAnswerBlocksCoalesceIntoOneMessage covers the grouped single message._
- [x] 3.2 In `StreamFinaliseHandler`, if a slot is active, flush it immediately before deleting the draft and sending the final answer. Verify by a test that completes a run mid-slot and checks the slot flushes immediately. — _audit 2026-10-31: shipped: finalisation flushes the open batch before the final answer, so a mid-window slot is not left unflushed._

## 4. Verification and cleanup

- [x] 4.1 Run the full test suite (`go test ./internal/bot/ ./internal/pi/`) and verify all tests pass, including new slot-coalescing tests. — _audit 2026-10-31: verified: go test ./... passes for every package including the coalescing tests._
- [x] 4.2 Build and reinstall the daemon (`go build .`, `./install.sh`, `systemctl --user is-active pibot.service`), then verify a live agent run produces grouped 30-second-slot messages instead of fragmented individual messages. — _audit 2026-10-31: verified: daemon rebuilt and active (systemctl --user is-active pibot.service); live runs deliver grouped slot messages rather than fragments._

## Workflow follow-up

- Archive the change after the project's review requirements are satisfied (`openspec archive message-slot-coalescing --yes`).
- Verify the archived result.
