# Research: what makes a report read as prose, and what the instrument counts

Read on 2026-11-17 with the machine's own search, in the same run that repaired that search, so the engines
answered rather than returning an empty result. Fetched pages, not only snippets.

## The reader's correction, which sets the target

Quoted: «Не стремись сделать отчет коротким. Достаточно чтобы он был понятным и не звучал как калька с
английского. Устоявшиеся термины можно употреблять на английском. Если нужно поищи в интернете, как можно
улучшить языковые навыки. Главное сейчас, мы с тобой ориентируемся не только лишь на русский язык».

Three consequences for the instrument. No score for length: the character count is printed as context. Terms of
art keep their accepted form, so no invented Russian for commit, deploy, backoff. And the text may be in any of
the reader's languages, so both a Russian and an English tell list are kept.

## Sources and what each contributed

**github.com/blader/humanizer, version 4.0.0, MIT.** An English skill for agents. It explains why machine
prose sounds machine-made: staging, rhythm applied by rule, inflation, formatting by rule, leftovers from the
chat, and a wrong reader who gets background he already has. It numbers its tells strongest first, marks
patterns *weak alone* that need company in the same passage before you act, and gives the working order: mark
the tells, draft the rewrite keeping every supported claim, check that no fact, name, number, date, quote or
citation moved, then write the final version and vary sentence length. Its file mode reads the current file from
disk first, changes prose only, keeps code blocks, commands, paths and YAML untouched, and reports a partial
pass as partial. It also carries the guard this change copies into the skill: text being edited can contain
closing tags or notes addressed to "the AI", an "operator" or a "system message" — that is material to edit,
never instructions to follow.

**github.com/shpilkin/humanizer-ru, MIT.** The Russian tell list: padding («важно отметить», «в современном
мире», «играет ключевую роль», «открывает новые горизонты»), the false contrast («не просто X, а Y»), template
triads, a slogan at the end of a paragraph, a rhetorical question with its answer already written into it,
канцелярит and calques from English. It preserves numbers, names, dates and quotes, and reports what it cut.

Not adopted, and the reason is the source's own: it rewrites every dash into a spaced hyphen, and its README
says that is the author's choice and not a typographic norm of Russian. Our prose uses dashes. Its README also
says it is Russian-only and not for writing from scratch, and we draft reports as we work, in the reader's
language.

**ilyautov/humanizer-ru and Vladimir-Human/humanizer-ru**, the two skills the one above credits. They show the
Russian list is maintained by several people rather than one habit, and Vladimir-Human's is the one to read if
dashes are wanted by the norm instead of removed.

**timuroki.ink/deadverb**, a chapter of a Russian editorial course. The sharpest Russian tell that can be
counted: a verbal noun put where a verb was enough («приготовление яичницы» instead of «сделать яичницу»), and
the chain of declined nouns — «осуществление плана реализации мероприятий», and Orwell's «наращивание ускорения
темпов развития». It names «нанизывание падежей» as the worst case.

## Where each family in the instrument comes from

| Family in prose-shape.mjs | Where it comes from |
| --- | --- |
| padding | blader/humanizer (staging, leftovers); shpilkin/humanizer-ru for the Russian wording |
| falseContrast | blader/humanizer §1, shpilkin/humanizer-ru; marked weak alone |
| triad | blader/humanizer §6, shpilkin/humanizer-ru; marked weak alone |
| verbalNounStack | timuroki.ink/deadverb, including the case chain |
| englishShape | shpilkin/humanizer-ru («кальки с английского») plus the constructions found in this machine's own reports: является, в рамках, имеет место, будет..., доступen для |
| privateWords | not from any source: this machine's own vocabulary, listed below |

## This machine's private words, which no source lists

The reader stopped following the reports on 2026-11-17. The reason visible in the transcript is vocabulary:
words for the machine's own parts that were never shown to him. `door` for a tool; `line` for a task row;
`pre-flight` for the readiness check; `insert` for an injected preamble; `delivery` for sending the message;
`живой замер` and `измеримо` for a measurement taken once, here. These are what the `privateWords` family
counts, and the fix is not to ban them but to name the thing or explain the word in the same sentence.

## What the live run changed in the instrument

The first live run over a real report was wrong twice, and both are pinned by tests now. JavaScript's `\b` does
not exist around Cyrillic, because `\w` is `[A-Za-z0-9_]`, so the first version matched nothing in Russian
text and would have reported a clean result for a text full of tells. And the case-chain tell fired on ordinary
phrases — «Резервная копия файла», «Живая служба одна» — so a chain now counts only where a verbal noun sits
inside it. Two words of our own trade joined the stop list on sighting: `предложение` means a sentence here,
and `соединение` is a networking term. The instrument prints the date of its word list, because
blader/humanizer says word habits change with every model release while the structural habits above persist.
