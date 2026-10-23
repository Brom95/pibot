# Обсуждаемые фичи — Telegram bridge / pi ↔ Telegram

Документ разбит на отдельные фичи. Каждая фича — самостоятельный блок обсуждения, фиксирующий направление, принятое/предложенное решение и открытые вопросы.

## Feature 1: Управление проектами через Telegram

Обсуждали: как пользователь через Telegram создаёт и выбирает проекты.

- Точка входа: команда `/project new`.
- Инлайн-кнопки на текущем уровне: директории, «◀ назад», «➕ создать папку», «✅ создать проект».
- Листинг: только директории; один уровень за раз; после `mkdir` — свежий рендер.
- «✅ создать проект» = регистрация cwd; агент создаётся позже (`/new` внутри проекта).

## Feature 2: Управление сессиями через Telegram

Обсуждали: как Telegram вписывается в lifecycle сессий pi.

- «Текущий проект» — центральное состояние бота.
- Список сессий в проекте (sessions dir + бот-JSON).
- Новая сессия = новый процесс; привязка = инстанс с `--session` или running instance.
- Attach/detach: ввод → промпт в сессию, вывод → final handler; `/detach` → список сессий.

## Feature 3: Rich message formatting

Обсуждали: форматирование сообщений агента в Telegram.

- Rich messages: headings, lists, tables, media, block quotes, collapsible, footnotes, formulas.
- Контент: Markdown-style / HTML-style / explicit blocks; entities; `tg://…` медиа; лимиты.

## Feature 4: Streaming rich drafts

Обсуждали: стриминг ответов агента без спама.

- `sendRichMessageDraft` — partial rich message, ephemeral, ~30 s preview, `draft_id`, `can_stop`, `stopped_message_generation`.

## Feature 5: Silent thinking / silent delivery

Обсуждали: отправку размышлений бота без уведомлений.

- `sendRichMessage.disable_notification` — silent send.
- Thinking через details/thinking block; по умолчанию silent.

## Общие решения

- Агент = pi-процесс (registry не нужен).
- Новая сессия = новый процесс; attach = `--session`.

## Открытые вопросы

- Количество агентов в одном проекте.
- Хранение реестра проектов.
- Глубина навигации (решено: 1 уровень).
- Лимит inline-кнопок Telegram.

## Источники

- Telegram Bot API: https://core.telegram.org/bots/api#rich-message-formatting-options
- Сохранено: `reference/telegram/core_telegram_org_bots_api_rich_message_formatting_options.md`
- Спека: `openspec/specs/telegram-bridge/spec.md`
- Change: `openspec/changes/archive/2026-10-22-telegram-markdown-go-bridge/`
