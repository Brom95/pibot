# Tasks

## 1. The bridge's promises stop naming a translator

Goal: the bridge's own specification describes a system with no translation in it, so a later run is not told to keep a service this machine has removed.

- [ ] 1.1 Remove the six translation requirements from the bridge's specification and rewrite the configuration-authority requirement without the sentences that treat a translator's settings as a configuration of their own. Verify: openspec validate of this change with --strict --json answers valid with 0 failed, and the delta read back names six REMOVED requirements and one MODIFIED requirement whose paragraph carries no translator sentence.

## 2. The bridge stops translating

Goal: what the reader sends and what the agent answers travel between them exactly as written, and nothing in the bridge waits on a translation service.

- [ ] 2.1 Take the translator section out of the runtime configuration and out of its reading: a stale file that still carries one has the section taken out once, nothing is written to any other file, and the journal names the file and the removal. Verify: go test ./internal/config/... answers 0 failures with the translator settings and budget tests gone, and a configuration written with a leftover translator section ends up without it and with no second file created.
- [ ] 2.2 Remove the translation of reader prose into English and of the agent answer into the reader language, so the agent session is handed the reader words as sent and the chat is posted the text the agent wrote. Verify: go test ./internal/agent/... ./internal/app/... answers 0 failures, and the tests standing in for a reader message show the prompt reaching the agent byte for byte and the posted answer identical to the agent own text.
- [ ] 2.3 Remove the translation of questions the bridge puts to the reader and the settings surface that configured translator budgets, translator languages and the tools whose output a translator was asked for. Verify: go test ./internal/manager/... ./internal/contract/... answers 0 failures, and the settings menus the bridge draws carry no translator budget and no translator language.
- [ ] 2.4 Check that no reader-language behaviour that never named a translator was taken with it, and that no call to a translation service remains anywhere in the bridge. Verify: a grep for translat over the Go files of the bridge checkout answers no match outside journal wording, and the bridge test suite answers 0 failures.

## 3. The machine has no translation to run

Goal: no service, no unit file, no installed package and no translator checkout remain on the running side of this machine.

- [x] 3.1 Stop and remove the translation service and its unit file, remove the installed package copy, and take the translator checkout out of the project root keeping it restorable. Verify: systemctl --user status translator.service answers that the unit could not be found, ls of /home/brom/.pi/agent/packages names no pi-translator, and ls of the project root names AGENTS.md, pibot and pi-workbench only.
  Measured 2026-11-28. `systemctl --user status translator.service` answers: Unit translator.service could not be found. `ls /home/brom/.pi/agent/packages` answers: pibot-agent, pi-workbench - no pi-translator. `ls /media/brom/storage/Projects/personal/pibot_project` answers: AGENTS.md, pibot, pi-workbench. The unit was disabled and its file /home/brom/.config/systemd/user/translator.service removed; the installed package copy /home/brom/.pi/agent/packages/pi-translator (44K) was removed; the translator checkout (464K, git history at f3fd7f9) was moved to /home/brom/archive/pi-translator-2026-11-28 so it can be restored or deleted.

## 4. The rules text names the roots that remain

Goal: the project rules file and the bridge rules file describe the stores and the behaviour that exist, so a run is not told the bridge reads a translator settings or calls a translation service.

- [x] 4.1 Update the project rules file so the OpenSpec roots it names are pibot and pi-workbench, with no translator store among them. Verify: the file read back names both roots, names no translator, and its other two rules stand unchanged.
  Measured 2026-11-28: Measured 2026-11-28. The project rules file /media/brom/storage/Projects/personal/pibot_project/AGENTS.md reads now: "its roots are pibot (the bridge - the layer rules, the drain order, the agent surface install) and pi-workbench, and a run names the store whose code a fact describes (the translator root left the project on 2026-11-28 on the reader's word)" - both roots named, no translator among them, and its other two rules stand unchanged.
- [ ] 4.2 Update the bridge rules file so no sentence assigns reading a translator settings, calling a translation service, or drawing a translated chat to the bridge. Verify: pibot/AGENTS.md read back names no translator, and every other layer rule in it stands unchanged.