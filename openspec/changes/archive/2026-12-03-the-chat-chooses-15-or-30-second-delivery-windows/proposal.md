# Proposal

## Why

The reader asked on 2026-12-03 for a 15-second window beside the standing 30-second one («добавить не только 30 секундное окно стриминга и сбора сообщений, но и 15 секундное»). Today the window length is not a choice anywhere: `internal/ui/telegram/bot.go:855` holds `const batchFlushInterval = 30`, and four sites read that one figure - the buffer window's expiry (bot.go:1028), the safety-net batch flush (bot.go:1206), the guard that keeps a batch from duplicating what the draft already delivered (bot.go:1283) and the quiet interval that replays a live draft (bot.go:941). A reader who wants the scrollback copy of a long run sooner has nowhere to ask for it.

## What Changes

- The delivery submenu of a chat's detail menu carries a third choice: "blocks gathered into 15-second windows", beside the existing "each block as its own message" and "blocks gathered into 30-second windows".
- The window a chat chose drives that chat's accumulation: the buffer message, the safety-net batch, the duplicate-delivery guard, and the live-draft replay. A chat that chose nothing keeps today's behaviour unchanged - each block as its own message, 30 seconds for the batch safety net and the draft replay.
- The length stops being a constant the bridge reads and becomes a fact of the cadence the chat holds: `manager.Cadence` gains the 15-second window value and answers the length of the window it gathers with.
- In `agent-message-streaming` the buffer requirement is retired and re-added as "Stream buffer message every delivery window": a MODIFIED requirement is written against the heading it replaces, and that heading promises ~30 seconds in a spec where a chat may now hold 15 (design D6).
- No stored state changes shape or meaning: the value `windows` still means 30 seconds, so every state document written before this change reads back as it does today. Not breaking.

## Capabilities

### New Capabilities

None. The behaviour belongs to capabilities this project already keeps.

### Modified Capabilities

- `chat-detail-settings`: the per-chat delivery cadence gains a 15-second-window choice, and the detail-menu control shows three choices instead of two.
- `message-slot-coalescing`: the accumulation slot is as long as the window the chat chose - 15 or 30 seconds - instead of a fixed 30.
- `agent-message-streaming`: the buffer-message requirement is retired and re-added under a name that states no figure, and the notification requirement names the window the chat chose instead of a fixed ~30 seconds.

## Impact

- Centre: `internal/manager/chatstate.go` (the cadence values, `Cadences()`, `ParseCadence`, and the window length a cadence answers), `internal/manager/settings_ports.go` and `internal/manager/centre_settings.go` (the settings port's wording, which today names only the 30-second windows), `internal/manager/manager.go` (`SetCadenceMode`, which parses the name the menu sent).
- Interface: `internal/ui/telegram/wording.go` (the control's code and its sentence, and the lines `CadenceMenu` lists), `internal/ui/telegram/bot.go` (`cadenceMenuRows`, `cadenceCode`, and the four reads of `batchFlushInterval`, which become one per-chat question - `chatCadence` and `chatDeliveryWindow`).
- Tests standing on the shapes this change moves: `internal/manager/chatstate_cadence_test.go` (the cadence list round-trips; `"30s"` and friends stay unknown names), `internal/ui/telegram/cadence_delivery_test.go`, `internal/ui/telegram/menu_control_marks_test.go`, `internal/ui/telegram/batch_nested_call_test.go`, `internal/ui/telegram/draft_replay_test.go`, and `internal/ui/telegram/wording_centre_scan_test.go`, whose pinned delivery-submenu text is re-measured to the three choices this change draws.
- No migration and no new transport risk: the state document's field and its existing values are untouched, and 15 seconds stays fifteen times the floor two message boundaries of one chat may be put at (`internal/ui/telegram/cadence.go:20`, `BoundaryFloor = time.Second`). The submenu moves from 3 rows to 4, inside the 10-row menu budget (`internal/ui/telegram/layout.go:18`).
