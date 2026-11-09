# Design

## What the reader taps

pi's RPC carries four dialogs: `select`, `confirm`, `input`, `editor`. The bridge renders `select` as one button per
option (position is what resolves a tap) and `confirm` as yes/no. So the tool shapes each question into dialogs that
already have a form here:

- **one choice**: `ui.select(title, labels + the typed-answer entry)`. The title carries the header, the question, and
  one line per option - `label - description` - plus the preview block, so the reader reads the whole sentence of a
  choice and taps its short label. This is the third party's shape turned inside out: it put the long line in the
  button, we put it in the text the button points at.
- **several choices**: one `ui.confirm` per option, in the order the agent gave. Yes is chosen, no is declined; the
  answer the agent gets names both sets. It costs more taps than a checkbox row and it is a tap each.
- **typed answer**: `ui.input`, reached only from the entry the reader tapped. A question is never *asked* as a text
  question - that is the shape that cost the reader his taps today.

## Bounds

The header stays within 16 characters, a label within 60, a description within 200, the preview within 1200, one to
four questions, two to four options. The label bound exists so a control is readable whole; the full words live in the
title. The core refuses a malformed questionnaire **before** any dialog, naming the field and the position - a refusal
costs the agent one call, a malformed question costs the reader one.

## Answers

The tool answers the agent in lines, one per question: which question, which header, and what the reader did -
tapped, chose (for several), typed, or refused. A refusal ends the questionnaire: the rest is not asked, and the line
says so, because "Отмена" is one act of the reader, not a per-question skip. The text is the agent's input and is
English by the project's rule; the reader's own wording stays in the bridge's wording table, unchanged.

## The name and the duplicate

The tool keeps the name `ask_user_question`. Keeping it is the point: the skill and the habits of every session speak
that name. Two registrations of one name are not resolved - the third-party package leaves `settings.json` first, and
the previous file is kept under `~/.pi/backups`, since it is the reader's file, not the repository's.
