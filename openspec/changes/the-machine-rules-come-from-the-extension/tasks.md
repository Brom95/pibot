# Tasks: the machine rules come from the extension

## 1. The standing text the extension composes

- [ ] 1.1 The standing machine rules are composed by the extension and delivered as one named part of the run's prompt, with a size bound a test prints: the text lives as data in the extension's source, and nothing installs a copy first
  Verify: node --test tools/agent-extensions/ answers fail 1 while the extension composes no standing text, the failure printing the measured size of that text as 0 against the bound of 9000 characters; the same directory answers fail 0 once the section carries the six rule heads and sits inside the bound

- [ ] 1.2 The surface prose leaves the standing text and the way assertion moves onto the composed text: the mode, the tool names and the counts are the run-start message's job, and the standing text keeps the policy sentence that asking comes before the shell
  Verify: node --test tools/agent-extensions/ answers fail 1 while the way assertion still reads the installed-file source and the standing text carries the deferral and installed-copies paragraphs; fail 0 with the assertion reading the composed text, holding no door name of this repository and one sentence naming searchTools beside a shell, and the standing text measured 2185 characters shorter than the file it replaces

- [ ] 1.3 The standing text is edited as prose, and the edit is guarded by the instrument this repository already owns: the sentence shape of the composed text is printed by a test and the share of long sentences is bounded
  Verify: node --test tools/agent-extensions/ answers fail 1 printing the shape of the standing text as the 76 sentences, 46 of them over 25 words (61 percent) and the longest 71 words that today's file carries; fail 0 once the share sits under 40 percent, with each measurement a rule rests on either kept in the text or named by a test that prints it

## 2. The file stops being installed, and the machine is read without it

- [ ] 2.1 The environment installer stops writing and owning a rules file: the rules part leaves its table, and the drift probes that guarded that part move to a part the installer still owns
  Verify: node --test tools/agent-environment/installer.test.mjs answers fail 1 while the parts table still carries the file|AGENTS.md entry, the failure naming that entry; fail 0 once it is gone, and bash tools/agent-environment/test/drift.sh passes with installed, differs, missing and foreign-file-left-alone probed on an owned part; ./install.sh --check then prints no AGENTS.md line

- [ ] 2.2 The machine copy is deleted and a pi process started after the deletion is read showing both halves: it carries the standing section and still answers the counts door about its own surface
  Verify: with /home/brom/.pi/agent/AGENTS.md removed, ./install.sh --check answers that nothing is missing; a fresh pi process whose session header is later than that removal carries the standing section in its own system message, quoted from the run's JSONL, and answers agent_surface counts with 11 doors registered by this extension, 0 of them declared, 11 hidden

- [ ] 2.3 The repository copy of the rules is withdrawn so one source remains: the text lives in the extension's source, the installer marker line goes with the file, and the checks that read the file read the composed text
  Verify: grep -rn over tools/ for agent-rules/AGENTS.md answers 0; node --test tools/agent-extensions/ and node --test tools/agent-environment/ both answer fail 0; the commit names the deleted tools/agent-rules/AGENTS.md

## Workflow follow-up
- Archive only on the reader's named word.
