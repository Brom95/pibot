# The handover of 2026-11-14 19:27, and the draft that outlived its run

Captured from this machine's own journal, not from a reproduction. Every line below is a line `journalctl`
printed, copied without retyping; the two commands that produced them are at the bottom, and the unit is the
user unit `pibot.service`, not a system one.

## The window where a run settled, its host died, and a draft stayed live

```
Nov 14 19:27:41 bot: draft replayed chat=123456789 draft_id=232 blocks=4 quiet=30s
Nov 14 19:27:53 pibot: emit run_block chat=123456789 draft="3" kind=thinking len=8649 first="Now write the final report in Russia…
Nov 14 19:27:53 pibot: emit run_block chat=123456789 draft="3" kind=answer len=7373 first="Готово: изменение за…
Nov 14 19:27:53 pibot: agent notice chat=123456789 kind=ends
Nov 14 19:27:53 pibot: emit run_end chat=123456789 draft="3" text="Готово: изменение закрыто и заарх…
Nov 14 19:27:54 pibot: agent notice chat=123456789 kind=settled
Nov 14 19:27:54 pibot: onProcessExit chat=123456789 detached=false status="idle" draft="3"
Nov 14 19:27:54 bot: send chat 123456789 method=sendRichMessage notify=false outcome=taken
Nov 14 19:27:54 bot: draft closed chat 123456789: "232" -> "233" outcome=taken blocks=4 marker=false
Nov 14 19:28:24 bot: draft replayed chat=123456789 draft_id=233 blocks=1 quiet=30s
Nov 14 19:28:55 bot: draft replayed chat=123456789 draft_id=233 blocks=1 quiet=30s
Nov 14 19:29:25 bot: draft replayed chat=123456789 draft_id=233 blocks=1 quiet=30s
Nov 14 19:29:54 [stats] SessionStats chat=123456789: pi rpc timeout: the harness did not answer the read
Nov 14 19:29:55 bot: draft replayed chat=123456789 draft_id=233 blocks=1 quiet=30s
Nov 14 19:31:55 [stats] SessionStats chat=123456789: pi rpc timeout: the harness did not answer the read
Nov 14 19:31:57 bot: send chat 123456789 method=sendRichMessage notify=false outcome=taken
```

## What these lines say, in the order they happened

- **19:27:53** — the run ends: `emit run_end chat=123456789 draft="3"`. Two blocks of that run are in the log: a
  `thinking` block of 8 649 characters and an `answer` block of 7 373 characters.
- **19:27:54** — the answer is delivered (`sendRichMessage … outcome=taken`), and the draft that carried it is
  closed and replaced by a new one: `draft closed chat 123456789: "232" -> "233" outcome=taken blocks=4`. The arrow
  is a *successor* draft: the agent notice `kind=settled` of the same second gets a draft of its own, carrying one
  block.
- **19:27:54** — the host that ran that answer exits in the same second as the settled notice:
  `onProcessExit chat=123456789 detached=false status="idle" draft="3"`. Nothing in this window closes draft 233 or
  gives it an ending at that moment. `status="idle"` is the reason the pi layer does nothing: `onProcessExit`
  (`internal/pi/manager.go:961`) reaches `if status != "running"` at line 1007 and returns with the comment
  "No run in flight for this session: nothing to finalise" — and the session, still holding `draft="3"`, is left in
  the manager's session table.
- **19:28:24, 19:28:55, 19:29:25, 19:29:55** — the successor draft is replayed into the chat four times, `blocks=1`,
  on the 30 s quiet timer, and no replay closes it.
- **19:29:54 and 19:31:55** — `SessionStats chat=123456789: pi rpc timeout: the harness did not answer the read`,
  twice, 2 min 1 s and 4 min 1 s after the process exited. The manager is still reading a session whose process is
  gone, and the read costs two minutes of the loop's time.
- **19:31:57** — the draft is finally delivered, 2 s after that second rpc timeout returned.

The distance from the host's exit to the delivery that closed the chat's view of it is **4 min 3 s**
(19:27:54 → 19:31:57). The draft the reader was looking at during that distance was a live one whose only block
kept being rewritten every 30 s. And the two `pi rpc timeout` lines say the wait was not only the draft's: the dead
session was still being read, and each read held the loop for about two minutes — which is why the replays stop
after 19:29:55 and the delivery lands at 19:31:57 rather than at the next 30 s mark.

## The restart the same chat asked six minutes later

```
Nov 14 19:34:00 pibot: telegram update id=988563012 kind=message chat=123456789 text="/restart"
Nov 14 19:34:00 pibot: restart held: its answer is delivered and its run recorded first
Nov 14 19:34:00 pibot: restart pending, it will be issued when the run in flight settles
Nov 14 19:34:11 pibot: telegram update id=988563013 kind=message chat=123456789 text="/reboot"
Nov 14 19:34:11 pibot: reboot request collapsed, one restart is already underway
Nov 14 19:35:03 pibot: shutdown signal received, draining the run in progress
Nov 14 19:35:03 pibot: drain requested, the poll loop will stop fetching new updates
Nov 14 19:35:03 pibot: drain: waiting up to 2m0s for 1 run(s) in flight
Nov 14 19:35:18 pibot: drain: 1 run(s) still unsettled after the grace, asking the agent adapter to end their turns
Nov 14 19:35:23 systemd[1387]: Stopping pibot.service - pi Telegram bot bridge...
Nov 14 19:35:23 pibot: second signal, exiting without waiting for the drain
Nov 14 19:35:23 pibot: drain: could not ask the agent to end chat 123456789's turn: context canceled
Nov 14 19:35:23 pibot: drain: giving up on chat 123456789 after 19.782836025s: the run outlived the delivery window
Nov 14 19:35:23 pibot: drain: finished, the answer being written was delivered
Nov 14 19:35:23 systemd[1387]: Started pibot.service - pi Telegram bot bridge.
Nov 14 19:35:24 pibot[3636889]: pibot: restartable, rebuild happens in /media/brom/storage/Projects/personal/pibot
Nov 14 19:35:26 pibot[3636889]: pibot: reboot announced to chat=123456789 at the wake-up of its session: owed=false
```

- `/restart` at **19:34:00** is held, and the journal says what it is waiting for: "the run in flight settles". A
  run that settled seven minutes earlier never settles again, so the hold has no end.
- `/reboot` at **19:34:11** is answered by the refusal the emergency control was supposed to make impossible:
  `reboot request collapsed, one restart is already underway` (`internal/bot/restart.go:55`, the wording the chat
  read was «Перезапуск уже идёт — второй раз я его не начинаю»). No cut, no give-up, no door call follows that line.
- The process goes down only after a **signal that did not come from either request**: `shutdown signal received`
  at 19:35:03, then the drain's own 15 s grace, then a second signal at 19:35:23 ("exiting without waiting for the
  drain"), then systemd starting the new unit in the same second.
- Measured distances: `/restart` → the new process calling itself restartable = **84 s** (19:34:00 → 19:35:24);
  `/reboot` → the same line = **73 s** (19:34:11 → 19:35:24). Neither of them is what brought the new process up,
  and the emergency control's own contribution to those 73 s is one journal line refusing to act.
- One more thing the drain found: `could not ask the agent to end chat 123456789's turn: context canceled`, with the
  run already unsettled for 19.78 s. The run the drain was waiting for belonged to a pi process that had been dead
  since 19:27:54 — the same dead session as the `pi rpc timeout` lines above.

## What section 5 of this change takes from this window

Nothing here is a state the bridge reaches *because* the host ended. Three things are missing from the log at the
moment of `onProcessExit`: the close of the draft that was open for that chat, an ending for the successor draft
that the settled notice had opened, and the removal of the session whose process had just died. The two Go rows of
this capability are written against those three absences, and the state they name as never reached is the one this
window does not contain.

## The commands that produced these lines

```
journalctl --no-pager --since '2026-11-14 19:27:40' --until '2026-11-14 19:32:30' -g '123456789'
journalctl --no-pager --since '2026-11-14 19:33:55' --until '2026-11-14 19:36:00' -g 'pibot' \
  | grep -Ei "restart|reboot|drain|deactivat|main process|stopping|started|/stop"
```

The first command is unfiltered apart from the chat id, so a reader can see what the bridge did *not* log as well
as what it did. `journalctl -u pibot-daemon.service` finds nothing: the unit is the user unit `pibot.service`
(`_SYSTEMD_USER_UNIT`), and a system-unit filter silently returns an empty window.
