# Tasks

## 1. The translator keeps its own settings file

- [x] 1.1 Where does the bridge read translator settings from? The settings move to a file of their own (pibot-translator.json in the pi agent home, named by PIBOT_TRANSLATOR_CONFIG where a test has to point at one), and the bridge's runtime document stops carrying a translator section. The config case that names an endpoint only in that file is what shows a loader that never looked there.
  Verify: go test ./internal/config/ -run Translator - it fails first with the fixture's endpoint missing from the loaded Config, then passes with the settings read from the translator's own file.
  Measured 2026-11-26: Red first (2026-11-26, before the loader existed): go test ./internal/config/ -run Translator printed translator_config_test.go:49 "the translator file said enabled true and the bridge read nothing" and translator_config_test.go:69 "the bridge kept no translator settings to write anywhere"; -run Budget printed "maxBytesPerCall: 0, want the design default 3000" for the fixture whose budgets were written in the bridge's file. Green after: go test ./internal/config/ prints "ok github.com/brom/pibot/internal/config 0.007s", with TranslatorConfigFile and translatorConfigFileFor naming pibot-translator.json beside the bridge's runtime file (PIBOT_TRANSLATOR_CONFIG overrides it), Config.Translator carrying no json tag so Save cannot write translator settings into pibot.json, and SaveTranslator writing to the file those settings were read from.

- [x] 1.2 What happens to a reader whose settings still sit inside the bridge's file? A loader that finds a translator section there and no translator file moves the values out once, writes both files, and names the move in the log. The case is the one whose first file ends without the section and whose second file carries it whole.
  Verify: go test ./internal/config/ -run Translator - the move case ends with no translator section in the bridge's file, the same values in the translator file, and one logged line naming both paths.
  Measured 2026-11-26: Red first: go test ./internal/config/ -run Translator printed translator_config_test.go:129 "the settings in the bridge file were not carried to the bridge: {Enabled:false Endpoint: ModelName: ReaderLanguage: TimeoutMs:0 MaxBytesPerCall:0 AnswerBudgetMs:0}" - the legacy section was ignored outright. Green: the same package prints "ok github.com/brom/pibot/internal/config 0.007s". The case seeded with the section this machine recorded on 2026-11-25 ends with the endpoint, model, language and timeoutMs 15000 in pibot-translator.json beside the bridge's file, no translator key left in the bridge's document, one log line naming both paths, and a second Load that moves nothing and logs nothing.

- [x] 1.3 Does the bridge see what its own file said? The app wiring carries the translator settings, the tool list included, into the bridge's own Settings. The app case that names tools in the settings and reads them on the other side is what shows the wiring stopped halfway.
  Verify: go test ./internal/app/ -run Translator - fails first because the bridge Settings carries no tool list, then passes with the list carried.
  Measured 2026-11-26: Red first: go test ./internal/app/ -run Translator refused to build - "internal/app/settings_translator_test.go:58:3: unknown field Tools in struct literal of type config.TranslatorConfig" and ":60:29: settings.Translator.Tools undefined (type \"github.com/brom/pibot/internal/ui/telegram\".TranslatorSettings has no field or method Tools)". Green after: the same command prints "ok github.com/brom/pibot/internal/app 0.002s" and go test ./... prints no FAIL - the names travel from TranslatorConfig.Tools through translatorSettingsForConfig into bridge.TranslatorSettings.Tools, which the bridge reads at bot.go:translationClient.

## 2. A question reaches the reader in his language

- [ ] 2.1 Who translates the question the agent asks? renderQuestion - the one function the ask, the re-ask and the redraw all draw through - asks the translator for the question and for each option before anything is drawn, and keeps every control keyed by token and position. The drawn message holding the translated words while a tap still resolves by position is what a missing hook loses.
  Verify: go test ./internal/ui/telegram/ -run QuestionTranslation - fails first with the asking side's English prompt standing in the drawn question message, then passes with the prompt and every option line translated and the same callback payloads.

- [ ] 2.2 What does a bridge with no translator do to a question? It draws the asking side's words unchanged and makes no call, exactly as it does today. The case is a bridge built with no endpoint, where the service is asked nothing and the message reads as it was asked.
  Verify: go test ./internal/ui/telegram/ -run QuestionTranslation - the no-endpoint case asserts zero translation calls and the asking side's own words in the drawn message.

- [ ] 2.3 Which words name a question the reader answered by typing? The echo the chat gets after an answer names the question in the words the reader was shown, not in the asking side's English. The case reads the notice the chat was sent and refuses the source prompt inside it.
  Verify: go test ./internal/ui/telegram/ -run QuestionTranslation - fails first with the English source prompt in the notice line, then passes with the prompt the reader was shown.

## 3. The reader's answer reaches the agent in English

- [ ] 3.1 What language does a typed answer reach the centre in? takeTextQuestionAnswer asks the translator for the reader's words before handing them to the centre, while the chat keeps the words he wrote. The case is a Russian answer to an open question with the centre holding its translation.
  Verify: go test ./internal/ui/telegram/ -run QuestionAnswer - fails first with the centre holding the untranslated Russian words, then passes with the translated value and the reader's own words still posted to the chat.

- [ ] 3.2 Does the translator still call a one-word answer something it is not for? What it is asked about becomes a named thing - the reader's message, an answer to a question, an answer of the agent's, the output of a named tool - and the lone-word rule stops applying to an answer. The translate-package case is a one-word answer that today is skipped.
  Verify: go test ./internal/translate/ -run Source - fails first with the reason naming a lone word for an answer source, then passes with the answer asked for and the skip still holding for an unprompted lone word.

## 4. The reader names the tools whose output is translated

- [ ] 4.1 Where does a reader say which tool outputs he wants translated? The translator's settings carry a list of tool names, the list travels to the bridge, and the client answers whether a name is covered. The case is a settings document naming one tool and a client that says yes to that name and no to another.
  Verify: go test ./internal/translate/ -run NamedTool and go test ./internal/config/ -run Translator - both fail first for the missing list, then pass with the name carried from the settings to the client.

- [ ] 4.2 Where does a named tool's output become reader-visible text? The hook sits where a tool-call block that reports an output is turned into the draft's block, works on a copy of the block, and leaves every tool the reader did not name alone. The case posts a run reporting a named tool's output beside an unnamed one.
  Verify: go test ./internal/ui/telegram/ -run ToolOutputTranslation - fails first with the named tool's English output reaching the chat and a call made for the unnamed one, then passes with the named output translated, the tool name unchanged and no call for the other.

## 5. The record of the decision

- [ ] 5.1 What does the next reader know about this decision? The backlog records the reader's tap of 2026-11-26 - questions and their answers translated, the tool list starting empty - the settings file the running bridge moves on its next start, and the measurement that keeps tool output off translation by default. That is a document, not a test.
  Verify: not a test: grep -n over BACKLOG.md prints the line naming the reader's tap and the line naming pibot-translator.json.

## Workflow follow-up

- Archive the change on the reader's named word; the delta rewrites five requirements of `telegram-bridge`.
- Deploy: restart `pibot.service`, read the journal line that names the moved settings file, and leave the
  tool list empty until the reader names a tool.
