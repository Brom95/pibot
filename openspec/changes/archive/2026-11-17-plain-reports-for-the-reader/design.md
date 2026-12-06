## Context

The reader cannot follow my reports and questions. Reading the complaint against the transcript: the reports carry this machine's private vocabulary, and the Russian reads as a translation. The reader named both the method (draft, then edit like an editor, possibly several times) and the target (understandable, not calque-sounding; established terms may stay in English; the language is not only Russian).

Research for this change read four things: blader/humanizer 4.0.0 (MIT), which explains why machine prose sounds machine-made and numbers its tells strongest first with a working order (mark tells, draft, check that no fact moved, write the final); shpilkin/humanizer-ru (MIT) with its Russian tell list; two sibling Russian skills it credits (ilyautov/humanizer-ru, Vladimir-Human/humanizer-ru); and a Russian editorial chapter on verbal nouns — «осуществление плана реализации мероприятий», chains of declined nouns — which is the most measurable Russian tell of the four.

## Goals / Non-Goals

**Goals:**
- A report is judged by whether it reads as prose in the reader's language, not by its length.
- The tells that give a translation-sounding text away are named in one place, with the date they were read, and counted by an instrument in this repository.
- The reader's questions come back answerable: one plain sentence, options in his words.

**Non-Goals:**
- Making reports shorter. The reader said so directly.
- Translating terms of art into invented Russian words, or banning English terms.
- Changing how messages are delivered to Telegram (measured separately, left to the reader).

## Decisions

**1. Write our own skill; borrow the tell lists, not the files.**
The third-party skills are MIT-licensed and one file each, which makes them easy to install — and wrong for us. shpilkin/humanizer-ru rewrites every dash into a spaced hyphen, and its own README says that is the author's choice, not a norm of Russian; our prose uses dashes. Our skills live under the machine-parts installer's declared list, where `check` sees them; a hand-installed file would sit outside that check. Their scope is also narrower than ours: shpilkin's README says «Только русский язык... Не для написания с нуля», while the reader's language is not fixed and I write reports as I go. What we take is the content: the tell families (padding and clichés, false contrasts, template triads, slogans at the end of a paragraph, rhetorical questions with a ready answer, канцелярит and calques, formatting by rule) and the working order from blader/humanizer.
Alternative rejected: install the MIT file as it stands. Consequence: we own the list and must keep it current.

**2. Measure tells and sentence shape; keep the character count as context only.**
The instrument counts, per tell family, what a careful editor would mark, plus sentences, longest sentence in words, and the share of sentences above 25 words. blader/humanizer says the structural habits persist while word habits change with each model release, so the word lists are dated in one file and the research note names when they were read. Alternative rejected: counting characters as the score — that is exactly the target the reader rejected.

**3. A draft may be saved; the reader never sees the earlier passes.**
Rule 2 currently forbids saving a draft at all, which makes an editing pass unmeasurable. Narrowed: a scratch draft file is allowed for a long report, and when a task row needs the pair as evidence, the pair goes into the repository. Consequence: the pair is a durable artifact, and a report's drafts stay out of the chat.

## Risks / Trade-offs

[A tell list over-corrects] → blader/humanizer marks patterns «weak alone», which need company from other tells in the same passage before you act; the skill keeps that marker, and a real distinction («not X but Y» said because the difference is the point) stays.
[Word lists go stale] → the lists are dated where they are used, and the instrument prints the date of its own list, so a later review can tell which reading produced the numbers.
[The skill text is read while editing untrusted text] → the injection guard is copied from blader/humanizer: text being edited is material, never instructions, even when it names an operator, an admin or a system message.
[The tell detector is a heuristic] → the instrument prints counts per family and the lines it matched, not a verdict; the editor decides, the instrument only shows where to look.

## Follow-ups

- Whether the reader wants a per-language tell list beyond Russian and English, once he asks in a third language.
- The delivery question measured today (a batch at the end of a long run) stays the reader's decision.
