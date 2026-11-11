# Foreign chrome and the event trace stop filling the daemon's voice

> WITHDRAWN 2026-11-06, on the Master's answer to the question put through the bridge the same afternoon: «Снять
> изменение целиком». Two of its three premises died on the machine rather than on paper.
>
> - The asker is gone. `~/.pi/agent/settings.json` no longer carries `npm:pi-background-tasks` in `packages` (it holds
>   `npm:pi-unsloth-webtools` and `npm:@juicesharp/rpiv-ask-user-question`), and `~/.pi/agent/npm/node_modules/` has no
>   such directory. Measured 14:33 on the running daemon: **0** `extension_ui_request` lines in the last 30 minutes,
>   against 455 journal lines in the same window; re-measured 15:01 — 0 again, 788 lines of ordinary work in the window. The rows of section 1 measured 45 644 lines and 6 070 652 bytes between
>   04:00 and 07:10 of the same morning; that measurement is kept below at the size it was taken at.
> - The double write this change came to collapse is already collapsed - by `the-journal-keeps-the-signals-not-the-stream`,
>   which closed eleven of its twelve rows the same afternoon. `internal/pi` writes one line per event
>   (`internal/pi/manager.go:1626`), the per-event record sits behind `PIBOT_LOG_AGENT_EVENTS=1`
>   (`internal/pi/journal.go:24`), and `install.sh:152` names the switch for the operator.
> - The `setStatus` half is in the tree and under test: `ShowOnlyReader.Block`
>   (`internal/agent/pi/showonly.go`) keeps one line per restated status and drops a clearing, proven by
>   `TestARestatedStatusIsCarriedOnceToAQuietChat` and `TestAOneWayShowRequestIsCarriedAsAConceptAndNeverAnswered`.
>
> Two obligations stay alive, and they are not this change's to carry. The place that owns the chrome refusal is row 13.7
> of `layered-module-architecture`, and both are written there now:
>
> - The refusal names the method and nothing else - `Session::noteChromeRefusal` (`internal/pi/manager.go:1722`) takes
>   `method` alone. When the record carries provenance, the line should say who reached for terminal chrome.
> - A `notify` repeated verbatim is carried every time: `ShowOnlyReader.Block` dedupes `setStatus` by content and passes
>   every `notify` straight through. The wording that states this as a rule lives in this withdrawn change's own
>   `specs/layer-boundaries/spec.md`, under "A one-way notice repeated verbatim is told once".
>
> The rows in `tasks.md` are left exactly as written, open and unticked: they are the record of what was measured, and
> nothing here was implemented.

## Why

The reader's complaint of 2026-11-06 was the flood itself: the chat had gone silent, and the journal that had to
explain it was full of one-way requests this transport cannot carry. Measured on this machine the same morning.

- A package the reader installed speaks every second. `~/.pi/agent/settings.json` carries
  `"npm:pi-background-tasks@latest"` in `packages`, and its source
  (`~/.pi/agent/npm/node_modules/pi-background-tasks/src/extension.ts`) sets `const STATUS_INTERVAL_MS = 1000;`
  (line 75) and runs `updateUi()` from `setInterval` (lines 720-722). Every tick calls
  `ctx.ui.setWidget('background-tasks', undefined)` (line 516) and `ctx.ui.setStatus('background-tasks', ...)`
  (lines 518, 536) - a terminal widget the RPC transport cannot carry at all.
- The bridge answers it in the only voice it has: a log line per event, twice. `internal/pi/manager.go:1022` logs
  `agent bus event chat=... type="extension_ui_request"` and `internal/pi/manager.go:1598` logs
  `agent event chat=... type="extension_ui_request"` for the same record, and nothing is switched off anywhere.
  Window 04:00-07:10 of 2026-11-06, this daemon's own journal: **45,644 lines and 6,070,652 bytes of
  `extension_ui_request`** - about four lines a second while the chat sat idle, because the tick is one second and
  each request is written twice.
- The same two lines run under the streaming path, where the rate is not one a second but every delta. The same
  window: **419,703 lines and 53,302,286 bytes of `message_update`**, out of 476,605 lines and 62,509,356 bytes the
  journal held in those three hours. The longest single line measured in that window was 30,186 bytes.
  `journalctl --user -u pibot.service --disk-usage` answers **3.8G**.
- What the bridge does with the chrome requests is already right, and this change does not touch the decision.
  `internal/agent/pi/showonly.go` refuses to turn a widget, a window title or an editor buffer into chat text
  (its comment names why: RPC gives them no other form), and `Session.noteChromeRefusal`
  (`internal/pi/manager.go:1693-1704`) already counts refusals and reports the first one and every Nth after it.
  The 2026-11-06 journal shows exactly that: 19 lines saying `the agent asked for terminal chrome this transport
  cannot carry: method=setWidget refusals=...`. What is missing is the same discipline on the two unconditional
  event lines above: the decision is deduped, the shouting is not.

The silence this caused is a diagnosis, not this change's promise. A reader who asks "why did the chat stop" and a
supporter who runs `journalctl` on a daemon writing 20 MB an hour are both looking for a signal in a stream whose
content is 85 percent repeated deltas. `reader-text-steers-the-run` and `emergency-stop-for-runs` own the stall and
the stop; this change owns the voice the daemon drowns itself in.

## What changes

- The daemon's own record of what the agent said is counted, not transcribed. Per chat and per interval, one line
  naming what arrived and how much of it: event kinds, their counts, and the number of one-way chrome requests
  refused. The per-event line stays available behind a named switch, so the next bug hunt can still turn the
  transcript on; the default state of a running daemon is quiet.
- One record, one line. A record the read loop hands to the session is written once, not once by the bus and again
  by the session.
- The refusal notice keeps its deduped shape and gains the thing it lacks: it says what the reader can do. The
  notice names the method, the count, and that the request came from an extension in his agent environment rather
  than from this project - the sentence the 2026-11-06 journal never said, while `bg`, `tasks`, `jobs`, `logs` and
  `kill` in the command menu came from the same package (`command-menu-carries-this-project`).
- Repeated one-way text is decided the same way chrome is. A `setStatus` whose text did not change is already
  dropped (`showonly.go`); a `notify` repeated verbatim within the interval is counted and said once, and the
  counter is visible in the summary line.
- What the reader may actually want from that package - the state of his background tasks - is named as content the
  transport carries, and that work is not invented here: `background-work-visibility` owns it, and this change says
  what the quiet bridge does while waiting (nothing reaches the chat, and the summary line says so).
- The reader decides about his own agent environment. `~/.pi/agent/settings.json` is his file, and dropping or
  keeping `npm:pi-background-tasks@latest` is his act, asked through the question bridge with the measurement in
  front of him. This change's deliverable is quiet regardless of what he answers: the quiet must come from the
  bridge not shouting about a thing it already refuses, not from silencing a package behind his back.

## Impact

`internal/pi/manager.go` (the two event lines, the refusal notice wording), `internal/agent/pi/showonly.go` (repeat
`notify` collapsing), a small interval summary in the same place, and the tests those lines have. Nothing in the
extension tree, nothing in the transport, no reader-visible message added: the change makes the chat and the journal
quieter, and the only new text is the summary line and the widened refusal notice.

## Relationships

- `layered-module-architecture` owns `One-way extension requests reach the chat as concepts`
  (`specs/layer-boundaries/spec.md`), which already promises that «a status restated every turn does not arrive as a
  stack of identical messages». This change adds the two requirements that extend it to the daemon's own record, and
  says so in that change's file so a later pass does not re-add the per-event shouting.
- `command-menu-carries-this-project` is the other half of the same capture: the package that fills the journal also
  fills the `/` menu with `bg`, `tasks`, `jobs`, `logs` and `kill`.
- `background-work-visibility` owns showing background work to the reader in a form the transport carries. Until it
  lands, this change's quiet is the whole behaviour: chrome refused, counted, named.
- `reader-text-steers-the-run` and `emergency-stop-for-runs` read this journal to work on the stall and the stop.
  A quieter journal is what makes those two diagnosable; neither waits on this change, and neither fixes it.
