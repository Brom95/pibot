# The silence of 2 min 45 s, and the two doors that could have closed it

Measured from this machine's journal, chat 123456789, the act of 20:41:38-20:44:52. The bounding lines are the
journal's own, taken by the command printed at the bottom; nothing here was retyped from memory.

## The last line before the silence and the first line after it

Nov 14 20:42:04 linux pibot[3683609]: 2026/11/14 20:42:04 pibot: emit run_end chat=123456789 draft="1" text="Акт принят: процесс этого хоста завершится на границе этого ответа — первым уйдёт то, что ты читаешь.\n\n## Где работа стоит\n\nТвой перезапуск моста подтянул Go-правки (`0340a55`): `/reboot` больше не схлопывается в держаную заявку, а черновик чата без открытого рана больше не живёт 4 мин 3 с. Строки 5.1–5.4 и 6.1–6.4 закрыты мерками, `openspec validate` — valid.\n\nИз живых проверок самого инструмента я закрыл 4.4 (`dacd7e7`): текст ответа, ушедшего до границы, процитирован из записи сессии, а порядок доказан строкой `self-restart: the run settled with the ask armed: pi is asked to shut down now, and the reader's answer went out before it` (19:27:53) — ответ ушёл раньше запроса на завершение.\n\nЕщё я поправил Verify-строку 4.2 (`becd255`): она требовала `onProcessExit … draft=\"\"`, а правка 5.2 как раз снимает эту отметку в ту же секунду и пишет об этом отдельную строку журнала. Старое требование описывало состояние, которое само изменение убрало.\n\nОткрыты две строки — 4.2 и 4.3.\n\n## Что снимет следующий процесс\n\nЗначения до границы, снятые сейчас: мост `MainPID=3683609` (`systemctl --user show pibot -p MainPID`), pi-хост `pid=3683633` (обход `/proc` от shell вверх, родитель — тот же 3683609). Свежему процессу нужно прочитать их заново теми же командами (мост обязан остаться тем же числом, pi — отличаться), позвонить в `restart_own_host` ещё раз и получить отказ с названным возрастом окна — маркер лежит в `~/.cache/pibot/self-restart/74f158241a1ea1ac.json`, окно следующее после `17:51:38Z`; затем выписать строки `self-restart:` (принятие и конец), `onProcessExit` плюс новую строку правки 5.2, и отсутствие `Agent process exited unexpectedly` и `Stopped pibot.service`. Ими закрываются 4.2 и 4.3, после чего изменение можно архивировать — но только на твоё слово.\n\nGo-код моста по-прежнему перезагружается твоей командой: этот акт меня читает заново, а не пересобирает мост. И предложение про четыре пункта из разбора инструментов висит открытым — скажешь слово, открою под них изменение." stop="stop" kind="" trace=""
Nov 14 20:42:05 linux pibot[3683609]: 2026/11/14 20:42:05 pibot: onProcessExit chat=123456789 detached=false status="idle" draft="1"
Nov 14 20:42:05 linux pibot[3683609]: 2026/11/14 20:42:05 pibot: chat=123456789 exited its process while idle with draft "1" still on it: the draft mark comes off, its ending is published, and the dead session is let go so nothing reads it again
Nov 14 20:42:05 linux pibot[3683609]: 2026/11/14 20:42:05 pibot: emit run_end chat=123456789 draft="1" text="" stop="" kind="" trace=""
   …… nothing between these two for this chat ……
Nov 14 20:42:05 linux pibot[3683609]: 2026/11/14 20:42:05 pibot: emit run_end chat=123456789 draft="1" text="" stop="" kind="" trace=""
Nov 14 20:44:50 linux pibot[3683609]: 2026/11/14 20:44:50 pibot: telegram update id=988563023 kind=message chat=123456789 text="с моей точки зрения ты просто завис"
Nov 14 20:44:50 linux pibot[3683609]: 2026/11/14 20:44:50 pibot: startLocked chat=123456789 dir="/media/brom/storage/Projects/personal/pibot"
Nov 14 20:44:52 linux pibot[3683609]: 2026/11/14 20:44:52 pibot: emit run_start chat=123456789 draft="2" text="" trace="988563023"

The distance is **2 min 45 s**: the last line for this chat is the empty ending the pi layer published when its
host died (`emit run_end chat=123456789 draft="1" text="" stop="" kind="" trace=""` at 20:42:05, one line after
`onProcessExit … status="idle" draft="1"` and after the row 5.2 line that says the draft mark came off and the
dead session was let go), and the first line after it is the reader's own message arriving at 20:44:50
(`telegram update id=988563023 kind=message chat=123456789 text="с моей точки зрения ты просто завис"`).

That message is the reader telling me what he saw. The act was complete: the host ended, the bridge was untouched
(`pibot[3683609]` in every line of the window), the fresh host answered two seconds after his message
(`startLocked` at 20:44:50, `emit run_start … draft="2"` at 20:44:52). Everything the machine needed to know was
written to the journal, and the conversation held nothing at all.

## What the two doors are, and why neither of them is invented here

1. **The pass that ends a conversation's draft.** Row 5.3 gave it the rule for a chat with no open run: the draft
   gets its ending once, through the delivery door every other closed draft goes out by. It already knows the
   difference between a run that is working and a chat with nothing behind it, and it runs every 30 s. The
   wake-up line belongs next to that decision, because it is the same fact - this conversation has no live run.
2. **The wake-up notice the restart ledger already owes.** The bridge writes
   `reboot announced to chat=123456789 at the wake-up of its session: owed=false` when the reader's own restart
   replaces the process, and the ledger carries a `ResumeOwed` mark for a conversation whose run was cut. The
   door that says "a new process of this conversation has started" exists; the self-restart act simply never
   asks it for anything, because the host ended cleanly and idle.

Between them the marker the extension writes outside the process (`~/.cache/pibot/self-restart/
74f158241a1ea1ac.json`, holding `at`, `windowMs` and the reader's ask in `note`) is the only artefact both sides
can read: the asking process writes it before it dies, and the bridge can tell a self-restart exit from an
ordinary death by it. It is also where the text of the wake-up prompt comes from - the ask is already in it.

## The command

```
journalctl --no-pager --since '2026-11-14 20:42:03' --until '2026-11-14 20:44:55' -g '123456789'
```
