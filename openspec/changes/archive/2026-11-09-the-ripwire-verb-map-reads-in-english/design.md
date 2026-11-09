# Design

## D1. Translation, not rewrite

Every sentence in the translated file has a sentence in the original behind it. Numbers, dates, builds (`0.6.10 built_from=fc0e35967`), flags (`--top-k=2`), verb names and the lists of verbs that refuse a knob are copied as-is - they are the content, and a translation that "improves" them destroys the record. Where the Russian carries a qualifier a careless translation would drop (a bound, a one-machine caveat, `upper bound` on a measured size), the English keeps it.

## D2. A stale number is refreshed in place, with its history

The declaration cost moves because of the discovery change, so the line states both: the 2026-11-08 figure and the 2026-11-10 one, each with what changed between them. The map's own first line promises that a number carries the date it was taken on, and a superseded figure without the newer one beside it is how the file starts lying.

## D3. What proves the translation lost nothing

Three checks, all mechanical: no Cyrillic left in the file; the same count of dated measurement lines before and after; and the two measurement tables' numeric rows agreeing cell by cell when the row labels are ignored. `python3 tools/measure/test_knowledge_hygiene.py` is the gate that already reads this file from the other side.
