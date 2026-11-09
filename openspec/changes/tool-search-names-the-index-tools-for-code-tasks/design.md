# Design

## D1. Only two fields are searchable, so the words go there

The ranker builds one document per tool out of the description and the parameter schema (descriptions and property names, recursively). Everything else the registration carries - `promptGuidelines`, `promptSnippet`, `label` - reaches the model but not the search. That is the whole mechanism this change works by: the routing words that today live mostly in the guidelines have to be said once in the description, or discovery cannot see them.

It also bounds the fix. `b=0.75` punishes a long description, and `covered` (distinct query terms matched) outranks score, so the goal is a description that touches the task's words without turning into a keyword list: a sentence about what the tool answers, one about when grep wins, and a short line of the questions it answers in the agent's own words.

## D2. Cost claims age; kinds of answer do not

The description will say that the index answers connections, bodies and the price of an edit, bounded in tokens, and that this beats grepping and reading whole files for those questions. It will not carry seconds or bytes: those belong to a dated measurement, and `Guidance travels with the tool` already put the cost map in the skill. The proposal quotes the numbers once, with their date, and points at the skill for the live figures.

## D3. The guard test imports the real ranker, not an imitation

A test that reimplements BM25 would drift from pi in a release and then guard a fiction. The test imports `Bm25Ranker` and `createToolSearchDocument` from the installed pi bundle and skips with a named reason when that path is not on the machine. The competing documents - `read`, `edit`, `write`, `bash` - are a fixture taken from the live tool list, with the date of the capture in the fixture's own comment: the point is relative order on the queries, and the built-in descriptions move rarely.
