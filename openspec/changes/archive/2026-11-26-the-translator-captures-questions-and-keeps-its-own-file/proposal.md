# Proposal

## Why

The bridge translates exactly two things: the reader's message on its way in (bot.go:4158) and the final
answer on its way out (bot.go:1164). The question flow reaches neither hook. `renderQuestion` posts the asking
side's own words straight to the chat (dialogs.go:39-75) and `takeTextQuestionAnswer` hands the reader's typed
answer to the centre before any translation is attempted (dialogs.go:530). Measured in this machine's journal
over the window `--since 14 days ago` (`service_journal` count): 184 lines of the shape
"question chat=123456789 token=N is drawn on message M", and the only translator directions this bridge ever
names are `reader->agent` and `answer->reader` (bot.go:1116-1121) - a question has no direction of its own, so
no question has ever been translated in either direction. The reader's word of 2026-11-26: the translator
"does not capture questions", and the tools whose output it should translate are to be named in settings.

The settings themselves are in the wrong place too. The translator section sits inside the bridge's runtime
file (config.go:35-62), while this repository's architecture word of 2026-11-25 (ARCHITECTURE.md:177) says a
service like the translator stands on its own. A translator that is a separate service on this machine
(`pibot-translator.service`, installed by `tools/translator/install.sh`) should keep its own settings file.

## What Changes

- A question the agent asks reaches the reader translated: its prompt and every option line he is shown are
  asked for in his language before the question is drawn; controls stay keyed by position, so the choice the
  asking side named is what the centre records.
- The reader's answer reaches the agent translated: a message the bridge takes as the answer to an open
  question is handed to the centre in English, and the "a lone word is not prose" rule no longer skips it -
  an answer of one word is still an answer the agent has to read.
- **BREAKING** The translator keeps its own settings file (`~/.pi/agent/pibot-translator.json`, overridable
  through `PIBOT_TRANSLATOR_CONFIG`). A `translator` section left in `pibot.json` moves out to it once and the
  move is named in the journal; the bridge's runtime file no longer carries translator settings.
- New setting: a list of tool names. The output of a tool the reader named reaches the chat translated; the
  output of every tool he did not name travels unchanged, and an empty list - the state this machine starts in
  by the reader's tap of 2026-11-26 - means no tool output is translated.

## Capabilities

### New Capabilities
None. Every requirement of this change belongs to the capability the bridge already owns.

### Modified Capabilities
- `telegram-bridge`: adds the two question directions, the translator's own settings file, and the named-tool
  output rule; modifies "The translator is applied to prose and questions only", "The reader's prose reaches
  the agent in English" and "The runtime configuration file has one authority".

## Impact

- `internal/config/config.go` (a second settings file, its own save path, the one-time move),
  `internal/translate/translate.go` (what the translator is asked about, the tool-name list),
  `internal/ui/telegram/bot.go` and `internal/ui/telegram/dialogs.go` (the question hooks, the tool-output
  hook), `internal/app/app.go` (the wiring).
- Tests: `internal/config/translator_config_test.go`, `internal/config/translator_budget_test.go`,
  `internal/translate/*_test.go`, `internal/app/settings_translator_test.go`,
  `internal/ui/telegram/translator_wiring_test.go` and a new `internal/ui/telegram/translator_question_test.go`.
- Deployment: the running bridge reads its current `pibot.json` (recorded 2026-11-25 with a `translator`
  section) and moves that section on the first start after this change; nothing else about the service changes.
- Out of scope: the direction question the backlog still holds (answer in English vs. one-direction switch),
  and any per-chat language choice.
