# Design

## Context

See proposal.md - Why. Two facts shape the approach beyond what the proposal names.

- The bridge owns the reader's language and the bridge's own sentences. The wording table
  (`internal/ui/telegram/wording.go`) already speaks Russian for every sentence the bridge writes itself
  (`QuestionHeader: "❓ Вопрос:"`), and requirement 88 of `telegram-bridge` gives dialog wording and keys to
  the interface. The centre (`internal/manager`) and the agent adapter (`internal/agent/pi`) hold no language.
- A question's answer is resolved by position, never by its words: `QuestionRows` keys every control by
  token plus index (`internal/ui/telegram/question.go:90`), the centre answers a tap through
  `AnswerDialogIndex`, and `OptionLineFromText` is used only to write the chosen word back on the message
  (`dialogs.go:572`). Translated labels therefore cannot move an answer.
- A question is short. Measured through the installed service on 2026-11-25 (backlog, F5): 644 ms for a
  91-character question, 2 598 ms for a 100-word paragraph, about 26 seconds per 1 000 words. That is why
  streamed tool output was ruled out for translation and why a tool the reader wants translated must be
  named by him.

## Goals / Non-Goals

**Goals:**
- Both halves of a question travel through the translator: the asking side's words toward the reader, the
  reader's answer toward the agent.
- The translator keeps its own settings file, the way the translator keeps its own service unit.
- The reader can name the tools whose output he wants translated, and pays for exactly what he named.

**Non-Goals:**
- No per-chat language, no language detection, no change to the direction question the backlog still holds.
- No tool output translated by default: the list starts empty by the reader's tap of 2026-11-26.
- No change to the ask tool itself, to the questionnaire bounds, or to the centre's question bookkeeping.

## Decisions

**1. The hooks sit in the interface, at the two places a question is already handled.**
`renderQuestion` is the one function every question passes through - the ask, the re-ask of a question a
previous process left open (`reaskOpenQuestion`, dialogs.go:2045), and the redraw - so translating there
covers all three with one hook. `takeTextQuestionAnswer` is the one place a typed answer reaches the centre.
Rejected: translating in `internal/agent/pi/dialog.go`, which would move the reader's language into the agent
adapter and cut across the layer boundaries `layer-boundaries` holds.

**2. The question prompt and each option are asked for in separate calls.**
One call over a numbered block risks the model merging lines, renumbering them or answering the list as
prose, and a question with four options is at most five short calls at about 0.7 s each - the reader is
already being asked to tap something. Rejected: one joined call and a parser for what comes back.

**3. The translation of a question is display text only.**
The source prompt and options the asking side gave stay in the centre, in the answer resolution by index, and
in the shape comparison the redraw makes; what the bridge translates is the copy it puts in the message it
draws. The record of a drawn question keeps the translated text (that is what the reader is reading and what
a cleanup rewrites), and the recommendation is marked by position rather than by comparing the asking side's
string with a translated one.

**4. What the translator is asked about becomes a named thing.**
`internal/translate` grows a small set of sources - the reader's message, the reader's answer to a question,
an answer of the agent's, the output of a named tool - and `skipReason` reads the source. The lone-word rule
is a rule about a message the reader sends unprompted, not about an answer: an answer of one word must reach
the agent. Rejected: a boolean flag on the existing call, which would hide why the length rule stops applying.

**5. The translator's settings move to `~/.pi/agent/pibot-translator.json`, overridable by
`PIBOT_TRANSLATOR_CONFIG`.**
`Config.Translator` stops being part of the bridge's runtime document (its JSON tag goes away), so a save of
the bridge's configuration can no longer write translator settings anywhere but the translator's file - the
shape requirement 73 already holds for one authority, now per file. A loader that finds a `translator`
section in the bridge's runtime file and no translator file moves it out once, writes both files, and logs
the move. Rejected: reading both places forever, which leaves two files claiming the same setting; rejected
again: refusing to start until the reader edits by hand, which would stop a live bridge for a bookkeeping
step the bridge can take itself.

**6. Tool output is translated where a tool-call block becomes reader-visible text.**
One hook at the arrival of a `BlockToolCall` that reports an output (`ResultKnown`), applied to a copy of the
block so the manager's own record is untouched, so the live draft, the buffer copy and the batch safety net
all carry the same translated text. No cache: a call reports its output once. Rejected: translating at the
draft-save point, which would re-translate the whole message on every edit of a draft.

**7. A tool name is never translated, and a translation that fails leaves the tool's report as it was.**
Requirement "Code, commands and tool names survive the round trip untouched" keeps standing: only the
reported output is asked for, and requirement "A translator that is not there changes nothing but a journal
line" applies to questions and tool output exactly as it applies to answers.

## Risks / Trade-offs

- A translated question re-asked by a later run is translated again → temperature 0 makes the answer
  deterministic on this service, so the redraw path sees the same text and Telegram answers
  `message is not modified`; a failure still draws the asking side's words with one journal line.
- A translated option reads slightly differently from the option the agent is told about → the answer the
  agent receives is always its own words (decision 3), so no paraphrase reaches the run.
- Naming a chatty tool costs seconds per call and can slow the live draft → the list is empty by default and
  the reader names tools one at a time; the journal line names the direction, the tool and the bytes.
- Moving the settings out rewrites the reader's `pibot.json` once → the move is logged with both paths, and
  the values themselves are carried unchanged rather than re-defaulted.

## Migration Plan

1. Land the code; the Go suites are the measurement.
2. Deploy and restart `pibot.service`: the first start moves the `translator` section out of
   `~/.pi/agent/pibot.json` into `~/.pi/agent/pibot-translator.json` and logs the move. Roll back by moving
   the section back and restarting; nothing else changed.
3. The translator service unit (`pibot-translator.service`) is untouched - the bridge is only its client.

## Open Questions

- Which tool names the reader will actually put in the list, and whether a translation of one tool's output
  is worth its seconds, is a live-running question and stays his. Nothing here waits on it.
- Whether a question should also be translated when the reader's answer arrives as a tap (no words to
  translate) is answered by the design already: a tap carries a position, and position needs no translation.

