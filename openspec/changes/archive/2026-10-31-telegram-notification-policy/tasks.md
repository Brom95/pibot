# Tasks

## 1. Gate и базовая линия

- [x] 1.1 `go build . && go test ./internal/... -count=1` — зелёная базовая линия до правок; записать её в отчёт.
- [x] 1.2 Убедиться, что существующие охранники run-side политики зелёные именно сейчас: `go test ./internal/bot/ -run 'TestMultipleMidRunAnswers|TestStoppedRunNotifiesOnce' -v` (оба проходят).
- [x] 1.3 Проверить карта уведомляющих мест по дереву (`grep -n 'disable_notification\|false, replyMarkup\|", false)' internal/bot/bot.go`) и сверить с таблицей `proposal.md` — список мест, которые становятся тихими: `Send` (`internal/bot/bot.go:3748`), `SendMarkup` (`internal/bot/bot.go:1023`), `SendRichMenu` (`internal/bot/bot.go:3723`), `SendProjectList` (`internal/bot/bot.go:1069`), `SendDirBrowser` (`internal/bot/bot.go:1092`), `SendSessionList` (`internal/bot/bot.go:1769`, `1786`, `1795`), ветка `ManageProject` (`internal/bot/bot.go:2027`).
- [x] 1.4 Сверить факт API перед правкой: `reference/telegram/core_telegram_org_bots_api_methods_sendrichmessagedraft.md` — у `sendRichMessageDraft` нет параметра уведомления, значит draft-стрим не правится; `disable_notification` = «silent = уведомление без звука», значит цель — одно уведомляющее сообщение на взаимодействие, а не удаление сообщений.

## 2. Красные регресс-тесты (сначала тест, потом правка)

- [x] 2.1 `internal/bot/bot_test.go`: ответ на slash-команду (`/status`, `/info`, `/logs`, `/project …`) отправляется с `disable_notification=true`, текст и MarkdownV2-разметка не изменились.
- [x] 2.2 `internal/bot/bot_test.go`: меню и экраны (`SendStatuslineMenu`/`SendStatuslineElementMenu`/`SendDetailMenu`/`SendDetailLevelMenu`, `SendRichMenu`, `SendProjectList`, `SendDirBrowser`, `SendSessionList`, экран `ManageProject`) отправляются с `disable_notification=true`, а `reply_markup` присылается тот же и в том же виде.
- [x] 2.3 `internal/bot/bot_test.go`: сообщения отказа/пустоты интерфейса («Failed to read directory: …», «Failed to load sessions: …», «No projects yet…», «No sessions in … yet…») отправляются с `disable_notification=true`.
- [x] 2.4 `internal/bot/bot_test.go`: терминальное сообщение run'а по-прежнему уведомляет — финальный ответ (`TestMultipleMidRunAnswers` остаётся зелёным), подтверждение остановки (`TestStoppedRunNotifiesOnce` остаётся зелёным), сообщение об ошибке агента при живом run уведомляет, а при остановленном run — нет (ровно одно уведомляющее сообщение).
- [x] 2.5 `internal/bot/bot_test.go`: смешанное взаимодействие (команда + run) даёт ровно одно уведомляющее сообщение — финальный ответ; все интерфейсые сообщения тихие.
- [x] 2.6 `internal/bot/bot_test.go`: тихая отправка и уведомляющая отправка различимы в логе по `notify=false` / `notify=true` (тест на запись лога fake-логгером или на перехваченный вывод).
- [x] 2.7 Прогнать 2.1–2.6 до правки кода и зафиксировать, какие из них красные и с каким текстом падения (по AGENTS.md: red → green).

## 3. Тихая доставка в хелперах отправки

- [x] 3.1 `Bot::Send` (`internal/bot/bot.go:3744`): `disable_notification=true` + лог-строка с `chat=`, методом и `notify=false`.
- [x] 3.2 `Bot::SendMarkup` (`internal/bot/bot.go:1019`): `disable_notification=true`, `reply_markup` без изменений + лог `notify=false`.
- [x] 3.3 `SendRichMenu` (`internal/bot/bot.go:3708`): `disable_notification=true`, blocks и `reply_markup` без изменений + лог `notify=false`.
- [x] 3.4 Прямые отправки в `SendProjectList` (`1069`), `SendDirBrowser` (`1092`), `SendSessionList` (`1769`, `1786`, `1795`) и в ветке `ManageProject` (`2027`): `disable_notification=true` + лог `notify=false`.
- [x] 3.5 Проверить, что уже тихие пути не стали громкими: `sendAnswerBlocks(notify=false)`, `finalizeDraft(..., disableNotification=true)` (`internal/bot/bot.go:700`, `851`, `3547`), промежуточные buffer/tool/thinking-сообщения и `sendRichMessageDraft` (флаг не добавляется — у метода его нет).

## 4. Уведомляющий путь терминального сообщения

- [x] 4.1 `Bot::SendNotifying(ctx, chatID, text)` — plain-text/MarkdownV2 путь с `disable_notification=false` и логом `notify=true` (тот же текст/форматирование, что у `Send`).
- [x] 4.2 Подтверждение остановки в `stopRun` (`internal/bot/bot.go:2209`) перевести на `SendNotifying` — остановленный run уведомляет ровно один раз, подтверждением.
- [x] 4.3 `StreamErrorHandler` (`internal/bot/bot.go:3464`): сохранить текущий гейт `stopped` (уведомление только когда run не был остановлен пользователем) и перевести отправку на `SendNotifying`, чтобы режим доставки был различим в логе.
- [x] 4.4 `sendAnswerBlocks` / `finalizeDraft` (`internal/bot/bot.go:700`, `3547`): добавить в лог режим доставки (`notify=true|false`) без изменения выбора флага.

## 5. Проверка и деплой

- [x] 5.1 `go test ./... -count=1` — все пакеты зелёные; `TestMultipleMidRunAnswers` и `TestStoppedRunNotifiesOnce` зелёные без правок своих утверждений.
- [x] 5.2 `gofmt -l .` пусто, `go vet ./internal/...` без замечаний.
- [x] 5.3 `openspec validate --change telegram-notification-policy --json` → `ok: true`; при необходимости — правки формулировок по `invalidItemCodes`, переписка delta ↔ артефакты.
- [x] 5.4 `./install.sh` (пересборка + рестарт `pibot.service`), `systemctl --user is-active pibot.service` = `active`. — выполнено: `~/.local/bin/pibot` пересобран и установлен (mtime 15:55:26), сервис `active` с 15:55:26.
  Осторожно на будущее: `install.sh` перезапускает `pibot.service`, а агент этой сессии — дочерний процесс демона (pi ← pibot), поэтому рестарт обрывает текущий агентский run: установку делать последним действием или отдельным вне-деревом процессом.
- [x] 5.5 Живая проверка по journalctl: после команды (`/sessions`, `/status`, тап по меню) — ни одной строки `notify=true`; после одного prompt-run'а — ровно одна строка `notify=true` (финальный ответ) и хотя бы одна `notify=false` (промежуточные/тихие), ноль `telegram request failed`, ноль `can't parse`. — журнал после установки новой сборки: 12 доставок, ровно 1 `notify=true` (`sendRichMessage`, финальный ответ run'а 15:57:42), 11 `notify=false` (`/start` → тихое rich-меню, `/status` → тихий ответ, промежуточные стрим-доставки); реальных `telegram request failed` / `can't parse` нет.
- [x] 5.6 Живое подтверждение My Lord'ом: финальный ответ приходит с уведомлением, меню/экраны/ответы команд — без уведомления, при этом все сообщения видны в чате и клавиатуры работают.

## 6. Закрытие

- [x] 6.1 При архиве: убедиться, что `openspec/specs/telegram-bridge/spec.md` содержит два новых требования («Only the message that ends a run interrupts the user», «Log the notification mode of every sent message») со всеми сценариями, а `openspec/specs/agent-message-streaming/spec.md` не изменён. — проверено после архива: `telegram-bridge/spec.md` содержит оба требования (4 и 2 сценария), sha1 `agent-message-streaming/spec.md` не изменился (`a20b1f7b…`).
- [x] 6.2 `openspec validate --specs` без новых ошибок (считать до и после); `openspec archive telegram-notification-policy` с `--yes` только после зелёной живой проверки 5.5/5.6. — `openspec validate --specs`: до архива 10/10 passed, после архива 10/10 passed, 0 failed.
