# drop-the-speaking-guidance

## Why

The reader's word of 2026-11-20: the skill that tells the agent how to write for him is no longer wanted, and the extension is to carry nothing about how to speak except that a question goes through the skill that asks it. The extension already composes no guidance about writing to the reader - rows 5.3, 5.4 and 5.5 of enforced-drafts-and-mechanical-tool-choice (archived 2026-11-20) took the language rule, the draft workflow and the proofread tells out, and standing-speech.test.mjs and language-rule.test.mjs guard their absence - so what is left to remove is the skill, the instrument the capability rests on, the capability itself, one reading in the session scanner, and the Russian in the two installers.

Two scope points were put to the reader through the question door on 2026-11-20 and answered by tapping: the cleaning takes the instrument, the shape bound and the language count as well ("Instrument, bound and language count go"), and the installers' Russian is replaced by the same lines in English ("The same lines in English").

Measured before any of it is written down: the skill is 1 file in the repository (tools/agent-skills/writing-for-the-reader/SKILL.md) and 1 installed file, named by 1 line of the 14-line manifest at /home/brom/.pi/agent/skills/.pibot-installed; the instrument is tools/agent-measure/prose-shape.mjs, whose last user is the extension test that bounds the standing rules' sentence shape; the session scanner over this machine's live record prints 'prose language rule: 14 long answers not in English, of 32 long answers read in the session'; grep -cP over the Cyrillic range answers 14 for tools/agent-extensions/install.sh and 8 for tools/agent-skills/install.sh, and the extension installer's summary reads 'agent extensions check: 4 одинаковы, 1 отличаются, 0 отсутствуют - всего объявлений 5'.

## What Changes

- **BREAKING** The writing-for-the-reader skill leaves the repository and this machine: its source directory (1 file) goes, the installed copy under /home/brom/.pi/agent/skills goes, and its line goes in the install manifest.
- **BREAKING** The prose instrument leaves: tools/agent-measure/prose-shape.mjs and its test, and with them tools/agent-extensions/standing-prose.test.mjs, the test that bounded the standing rules by sentences and tell families - the instrument's last user. The absence guards that name prose-shape in the standing text (language-rule.test.mjs) stay: they check that guidance does not come back.
- The session scanner stops counting the language of an answer: the line quoted above and the reading behind it (proseRule, proseLanguageCount) leave, with their tests.
- **BREAKING** The reader-facing-prose capability is retired whole - both its requirements state how a message must read.
- The two installers answer in English: help text, summary lines and error strings, same meaning, --check still answers same, differs, missing per declaration.
- What stays, by the exception the reader named: the ask-the-master skill (source and installed copy), the ask_user_question door and its transport limits, and the tool-catalog line that names 'a question put to the reader instead of written into the answer' as the work that door answers (workbench.ts:2453). The agent-questions requirement 'The tool enforces the transport limits and leaves the asking style to prose' already sends the asking style to the asking skill, so it needs no delta.
- What is deliberately not touched: the one line in this machine's user-level AGENTS.md - I write to you in Russian, you always answer me in English - which the reader asked for on 2026-11-19 and which is not part of the extension. Nor is the language of documentation and code, which is rule 2 of the standing rules and speaks about artefacts.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None.

### Removed Capabilities

- reader-facing-prose: both requirements retired - 'An answer to the reader reads as prose in his own language' and 'An editing pass leaves a measurement behind'.

## Impact

- Code: tools/agent-skills/writing-for-the-reader/ (removed); tools/agent-measure/prose-shape.mjs and prose-shape.test.mjs (removed); tools/agent-extensions/standing-prose.test.mjs (removed); tools/agent-measure/session-scan.mjs and session-scan.test.mjs (the language reading and its tests go); tools/agent-extensions/install.sh and tools/agent-skills/install.sh (text in English).
- Machine state: the installed skill directory /home/brom/.pi/agent/skills and its manifest .pibot-installed; the installed extension copy - measured today, 'install.sh --check' answers 1 отличаются of 5 declarations, because workbench.ts changed at e9ca67c and the copy has not been brought back, and a running process only loads a new copy after a restart.
- Two findings named, not fixed by this change: the skills installer has no --check at all (it answers 'ERROR: Неизвестный аргумент: --check') while the extension installer does; and its manifest is stale by measured count - 14 lines, 7 files present, 7 naming skill files that are no longer installed (machine-rules, answer-shape, how-to-work, plan-before-code, own-the-tool, self-review, plain-russian-prose). This change removes only the line of the skill it withdraws.
- Tests: the measure suite loses prose-shape.test.mjs and the extension suite loses standing-prose.test.mjs; the pass counts before and after are quoted in the closing row, from the same command. Today they answer 64 of 64 and 348 of 348.