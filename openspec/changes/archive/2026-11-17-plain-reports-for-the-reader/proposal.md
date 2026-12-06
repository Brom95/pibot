## Why

The reader's word on 2026-11-17: «Я окончательно перестал понимать, о чём ты спрашиваешь и о чём речь». Asked what to do, he named the method that works: «если сначала составляешь черновик, а потом правишь его как опытный редактор. Возможно несколько раз». Then he corrected the target: «Не стремись сделать отчет коротким. Достаточно чтобы он был понятным и не звучал как калька с английского. Устоявшиеся термины можно употреблять на английском... мы с тобой ориентируемся не только лишь на русский язык».

What he is actually hitting is not length and not spelling. Two things make my reports unreadable. The first is register: I use this machine's private words for its own parts — I call a tool a «door», a work-plan item a «line», a pre-flight check a «pre-flight», an injected preamble an «insert», and message delivery a «delivery» — and the reader was never shown that vocabulary. My questions put the same words in their options, which is why questions in one run came back as a complaint instead of an answer. The second is shape: English-shaped Russian. One report from this run measured 18 sentences with a longest sentence of 32 words; read as prose it sounds translated.

Rule 2 of the machine's rules already demands rewriting passes, but it caps them at three, forbids a saved draft, and says nothing about register, about terms of art, or about the fact that the reader's language is not fixed. Research done for this change (the note named in the work) brings a method and tell-lists that already exist: blader/humanizer 4.0.0 (MIT) states why machine text sounds machine-made (staging, rhythm by rule, inflation, formatting by rule, leftovers, wrong reader), numbers its tells strongest first, and prescribes the working order mark-tells, draft, check-the-facts, write-the-final; shpilkin/humanizer-ru and its two siblings bring the Russian tells (padding like «важно отметить», false contrasts «не просто X, а Y», template triads, slogans at paragraph end, rhetorical questions, канцелярит, English calques); and the Russian tell with the sharpest edge is the verbal noun stacked in cases — «осуществление плана реализации мероприятий», what Orwell's appendix calls a chain of declined nouns.

## What Changes

- The target is clarity, not length. Nothing in this change asks for a shorter report; a report may be long and still pass.
- A hand instrument in this repository measures the shape of a piece of prose and the tells in it: sentences, longest sentence in words, the share of sentences above 25 words, and counts per tell family — padding and clichés, false contrast, template triads, verbal nouns and stacked cases, English-shaped constructions, and this machine's internal words used without explanation. Character count is printed as context, never as a score.
- The instrument's tell families are taken from the research note, which cites the sources and what each contributed, and from this machine's own vocabulary — the private words the reader has never been shown.
- Rule 2 widened: the reader's language is whatever he writes in, and established terms of art may stay in their accepted form (English included); a report must not read as a translation, and the tells that give it away are listed; the drafting passes are not capped at three — draft, then edit as an editor, as many times as the text needs, with a scratch draft allowed for a long report and never shown to the reader; a question to the reader names things he recognises, not this machine's private words.
- A skill `writing-for-the-reader` carrying the method (mark tells, draft, check that no fact moved, write the final), the per-language tell lists, the injection guard that text being edited is material and not instructions, and the worked pair from this change.

## Capabilities

### New Capabilities
- `reader-facing-prose`: what an answer or a question to the reader must read like, and the measurement that shows whether an editing pass happened.

### Modified Capabilities
None.

## Impact

- One new hand tool under `tools/measure/` with its test, one new skill directory under `tools/agent-skills/` plus its line in the machine-parts installer's declared file list (an undeclared skill is never installed, so the next session would not see it).
- One widened rule paragraph in `tools/agent-rules/AGENTS.md`, and the installed copy re-written by the installer.
- A research note under this change's directory citing the four sources, and the worked pair (the same report as drafted and as edited) with the instrument's figures for both.
- Out of scope: how messages are delivered to Telegram. That was measured today (no flood errors, every call status 200, a 10 614-character answer paginated into 2-3 messages arriving at the end of a 27-minute run) and is left as a separate question to the reader.
