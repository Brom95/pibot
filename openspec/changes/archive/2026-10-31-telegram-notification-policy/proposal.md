# Proposal

## Why

My Lord пингуется далеко не только финальным ответом. Живая карта дерева (`internal/bot/bot.go`) — отправки, где `disable_notification` жёстко зашит как `false` (то есть «с уведомлением»):

| место | хелпер | что уходит с уведомлением |
|---|---|---|
| `bot.go:3748` | `Bot::Send` | ответ на каждую slash-команду и почти каждое касание кнопки: `HandleUpdate` (13 мест вызова), `HandlePrompt`, `HandleProjectCommand`, `HandleNavAction`, `HandleCallbackQuery`, `SendStatus`, `HandleInfo`, `HandleLogs`, `startSession`, `stopRun` |
| `bot.go:1023` | `Bot::SendMarkup` | субменю статус-строки: `SendStatuslineMenu`, `SendStatuslineElementMenu`, `SendDetailMenu`, `SendDetailLevelMenu` |
| `bot.go:3723` | `SendRichMenu` | rich-экраны: `SendProjectList`, `SendDirBrowser`, вызов из `HandleUpdate` |
| `bot.go:1069`, `1092` | `SendProjectList` / `SendDirBrowser` | «No projects yet…», «Failed to read directory: …» |
| `bot.go:1769`, `1786`, `1795` | `SendSessionList` | «Failed to load sessions: …», «No sessions in … yet…», сам список сессий |
| `bot.go:2027` | ветка `ManageProject` | экран «Manage project …:» |

Run-side уже ведёт себя правильно: промежуточные buffer-сообщения, tool-блоки, thinking и выпущенные mid-run ответы уходят с `disable_notification=true`, и `agent-message-streaming` это закрепляет («Buffer messages arrive silently», «The final answer is the one notifying message», «A stopped run notifies once»). Дыра — вся **интерфейсная** поверхность: команды, меню, экраны, тексты ошибок интерфейса.

Факты authoritative API (`reference/telegram/core_telegram_org_bots_api_methods_sendrichmessagedraft.md`, снимок core.telegram.org):

- `disable_notification` — параметр `sendMessage`/`sendRichMessage` (и других send-методов); формулировка API: *«Sends the message silently. Users will receive a notification with no sound»* — то есть «тихая» доставка не равна «нет уведомления», она равна «уведомление без звука».
- У `sendRichMessageDraft` параметра уведомления **нет вообще** (таблица параметров: `chat_id`, `message_thread_id`, `draft_id`, `rich_message`, `can_stop`, `keep_on_stop`), и draft — не permanente-сообщение: 30-секундный live preview, затем disappearing. Значит draft-стрим сам по себе не источник пингов и менять его не нужно.
- Ответ Telegram на send не содержит поля уведомления — «сколько сообщений реально уведомили» нельзя проверить пост-фактум из ответа API; это надо сделать наблюдаемым в собственных логах.

## What Changes

- Одно правило вместо семнадцати решений по месту: **уведомляет только то сообщение, которым заканчивается run** — финальный ответ, подтверждение остановки остановленного run'а, или сообщение о смерти/ошибке агента, заставшей run в полёте. Всё остальное (`commands`, `menus`, `screens`, списки сессий/проектов/каталогов, тексты ошибок интерфейса) отправляется с `disable_notification=true`.
- **BREAKING** для ожиданий: меню, экраны и ответы на команды приходят без пинга. Само сообщение по-прежнему появляется в чате, inline-клавиатура и разметка не меняются; меняется только режим уведомления.
- Режим доставки каждого сообщения пишется в лог (`notify=true|false`), чтобы живая проверка «ровно одно уведомляющее сообщение на run» стала возможной против настоящего Telegram.
- Не меняется: wire-формат (`sendMessage`/`sendRichMessage`/`sendRichMessageDraft`), состав и порядок промежуточных сообщений, draft-стриминг, header/footer состав, `setMyCommands`/`getMyCommands`, статус-строка. Ни одно существующее требование о уведомляющем финале, одиночном уведомлении остановленного run'а или уведомлении о смерти процесса не правится — они остаются выполненными.

## Capabilities

### New Capabilities

- (none)

### Modified Capabilities

- `telegram-bridge`: добавляется политика «уведомляет только терминальное сообщение run'а», распространяющая тихую доставку на команды/меню/экраны/ошибки интерфейса, и требование логировать режим доставки. Delta-файла для `agent-message-streaming` нет: run-side поведение уже зафиксировано там и остаётся нетронутым.

## Impact

- `internal/bot/bot.go` — хелперы отправки становятся тихими по умолчанию: `Send` (`bot.go:3744`), `SendMarkup` (`bot.go:1019`), `SendRichMenu` (`bot.go:3708`), `SendProjectList` (`bot.go:1054`), `SendDirBrowser` (`bot.go:1083`), `SendSessionList` (`bot.go:1765`), ветка `ManageProject` (`bot.go:2027`). Терминальные сообщения run'а получают явный уведомляющий путь (`SendNotifying` + сохранённые ветки `sendAnswerBlocks(notify=…)` в `Bot::SendAnswer` и `StreamErrorHandler`).
- `internal/bot/bot_test.go` — red-тесты «кто уведомляет» на записывающем fake-транспорте; существующие `TestMultipleMidRunAnswers` и `TestStoppedRunNotifiesOnce` остаются зелёными как guard'ы run-side политики.
- `internal/telegram` не трогается (флаг `disable_notification` уже передаётся во всех трёх методах); wire-тест `internal/telegram/client_test.go` остаётся доказательством формата.
- `./install.sh` + живая проверка в личном чате: ровно одно уведомляющее сообщение на run, меню/команды — без пинга.
