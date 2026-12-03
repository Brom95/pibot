# Design

## Context

See proposal.md - Why. The facts the explore read:

- The window length lives once, as `const batchFlushInterval = 30` (`internal/ui/telegram/bot.go:855`), read at bot.go:941 (the quiet interval that replays a live draft), bot.go:1028 (the buffer window's expiry), bot.go:1206 (the safety-net batch flush) and bot.go:1283 (the guard that a batch does not duplicate what the draft delivered).
- The cadence is a per-chat setting the centre holds and persists: `internal/manager/chatstate.go:114-143` (`CadenceEachBlock`, `CadenceWindows`, `CadenceDefault = CadenceEachBlock`, `Cadences()`, `ParseCadence`), stored on the chat state (`chatstate.go:61`), read through the settings door `StreamCadenceSettings` (`internal/manager/settings_ports.go:47-50`) and written by `Manager.SetCadenceMode` (`internal/manager/manager.go:1700-1710`).
- The bridge asks the cadence once per arriving block (`Bot.chatWantsEachBlock`, bot.go:5073-5085), so a tap takes effect with the chat's next block and no run is renegotiated mid-stream.
- The two accumulation windows run only for the cadence that gathers them: the buffer copy and the batch entry are filled under `if !eachBlock` (bot.go:4560-4580).
- The interface's own wording carries the figure: `CadenceWindows = "delivery-windows"` → "blocks gathered into 30-second windows" (`internal/ui/telegram/wording.go:196-197, 445-449`), and `CadenceMenu` (wording.go:1005) and `cadenceMenuRows` (bot.go:3000-3021) each list the two choices.

## Goals / Non-Goals

**Goals:**
- A chat can hold a 15-second window and a 30-second window, and the length is read from the cadence the chat holds rather than from a constant.
- The figure a menu promises and the figure the stream keeps are one fact, so the control cannot advertise a window the delivery does not run.
- A chat that chose nothing behaves exactly as it does today.

**Non-Goals:**
- No per-chat length independent of the cadence, and no bridge-wide window setting: the drain window (`internal/manager/drain.go:74-79`, `PIBOT_DRAIN_WINDOW_SECONDS` in the service unit) is the centre's closing bound and stays separate from a chat's reading pace.
- No change to what a window holds (thinking, tool actions, reports; prose excluded by content kind), to the notification policy, or to the folded shape of a window's copy.
- No new cadence for the agent side: `ShowOnlyReader`'s interim cadence note (`internal/agent/pi/showonly.go:19-22`) is untouched.

## Decisions

**D1. The 15-second window is a third delivery cadence, chosen by the reader on 2026-12-03.**
The delivery submenu becomes three rows: each block as its own message, windows of 15 seconds, windows of 30 seconds. Rejected: (a) a separate "window length" setting next to the cadence - a length with no windowing cadence has no meaning, so the two controls would be one decision split across two state fields and two rows; (b) a bridge-wide length in configuration - the reader asked for the window in the same place the delivery is chosen, and a global figure would change every chat for one reader's preference; (c) replacing 30 seconds with 15 - he asked to add, not to remove.

**D2. The length belongs to the cadence, in `internal/manager`, not to the bridge.**
`Cadence` answers the window it gathers with (15s for the new value, 30s for `windows`, and no window for `eachBlock`), and the bridge asks that question where it already asks the cadence. Rejected: a second constant per cadence inside `internal/ui/telegram` - the menu sentence would spell one figure in `wording.go` while the stream spelled it in `bot.go`, and the two could drift.

**D3. The stored name of the existing window stays `windows`; the new value is `windows15`.**
Existing chat-state documents keep their meaning. Rejected: renaming `windows` to `windows30` - a document holding a name the centre no longer parses reads back as "the chat chose nothing", which would silently move those chats to per-block delivery.

**D4. A cadence that gathers no window keeps the bridge's standing 30 seconds.**
`batchFlushInterval` stays as the standing interval for the live-draft replay (bot.go:941) and for the batch's duplicate-delivery guard (bot.go:1283) for a chat whose cadence gathers nothing, so a chat that never chose behaves as it does today. A chat holding a window answers that question with its own window.

**D5. The submenu lists the windows fastest-first after the per-block row.**
Each block, 15 seconds, 30 seconds - the order a reader scanning for "sooner" reads. `Cadences()` (`chatstate.go:131-133`) is the order a menu lists the cadences in, so it carries the new value in that place and `cadenceMenuRows` and `CadenceMenu` both walk that one list instead of spelling their own.

**D6. The buffer requirement is retired and re-added, not modified.**
`agent-message-streaming` held "Stream buffer message every ~30 seconds". A MODIFIED requirement is written against the heading it replaces, so the only way to stop the spec carrying a requirement titled for one figure - while a chat may now hold 15 seconds - is to retire that requirement and add "Stream buffer message every delivery window" in its place, with a Migration line naming where each of its rules goes. Rejected: keeping the heading (a spec whose requirement names 30 seconds while the same spec says the length is chosen); and re-writing the body inside the MODIFIED (the strict validator refuses a requirement body over 500 characters, and the accumulated `**Update (…)**` paragraphs had reached ~1000 - the facts those paragraphs held now stand in the scenarios, which is what the validator asks for).

## Risks / Trade-offs

- [A 15-second window halves the interval, so a long run leaves twice as many window messages in the chat] → the window stays 15 times `BoundaryFloor` (`internal/ui/telegram/cadence.go:20`), every window message is sent with `disable_notification=true`, and the reader chooses this per chat rather than for the whole bridge.
- [The sentence in the menu and the length in the cadence could name different figures] → the cadence answers its own length and the wording names it; the manager row's test walks every cadence the menu lists and reads its window back.
- [Three rows in the delivery submenu] → 4 rows including the way back, inside the project's 10-row menu budget (`internal/ui/telegram/layout.go:18`), one control per row as every other menu screen does.
- [The draft-replay quiet interval and the batch guard could start disagreeing with the buffer window for one chat] → all four reads of the figure go through one answer for that chat (D2, D4), asked outside the bridge's own locks so the centre is never walked while an accumulator is held.
- [A retirement plus an addition can lose a rule the retired requirement held] → the Migration line names each rule and where it now stands, and the added requirement carries the buffer's content rule, prose rule, cadence rule, delivery channel and prefix as its own scenarios.
