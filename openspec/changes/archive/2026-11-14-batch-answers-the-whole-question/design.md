# Design

## 1. The call's own action is not a placeholder, so it is not thrown away

The schema requires `action`, which means an agent asking for a batch must fill it in whether it means to ask
that question or not. Two readings were possible: the action is noise whenever a list is present, so drop it;
or the action is a question, so answer it.

**Chosen:** answer it. The measured session of 2026-11-13 shows the second reading is what agents do: the
call asked `validate` and `rows`, and the agent then paid two calls for the question the tool had dropped.
A field the schema demands is not noise; it is the agent reaching for the door the tool has.
**Rejected:** dropping it with a sentence. That still costs the agent a call every time the question was real,
and it leaves the answer stating a count that hides a dropped question.

## 2. Duplicates are answered once, and the answer says so

An agent that copies the first element's action into the top-level field is asking one question, not two. The
call compares the action and its arguments in both places and runs the question once.
**Chosen:** compare on action plus the JSON of the arguments, which is what the tool already uses to label a
question (`batchLabel`). The comparison is exact on purpose: `rows change=a` and `rows change=b` are two
questions, and a fuzzy match would quietly drop one of them.

## 3. The cap counts what the call answers

`MAX_BATCH_CALLS` exists to bound one answer's size, so it bounds what the call actually answers - the list
plus the action's question, counted before anything runs. The refusal over the cap names the count it reached,
as it already names the length of the list today.
