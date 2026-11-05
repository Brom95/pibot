---
name: ask-the-master
description: Ask the Master a question through the Telegram dialog bridge. Use whenever a decision, a choice between options, or a confirmation is needed from the Master before work continues - never ask inline in prose and never call a question tool without this skill loaded.
license: MIT
compatibility: Requires the pibot daemon with the Telegram dialog bridge (the daemon renders one dialog per question and answers taps by position).
metadata:
  author: brom
  version: "1.0.0"
---

# Ask the Master

Ask through the bridge, not through prose. When something has to come from the Master, load this skill
first, then ask with one question call. The daemon renders that call as its own message in the chat with one
control per option, holds the question open in the centre, and resumes the run with the option the centre
stores. Improvised inline questions are not answered by anything.

## Rules for the question itself

1. **Ask only what you will act on.** The answer must change what happens next. A question asked to look
   diligent is a question that costs the Master a tap for nothing.
2. **One question per call.** The bridge carries one dialog at a time per question, and while exactly one
   text question is open the next message the Master sends answers it. Ask the follow-up after the answer
   arrives, never beside it.
3. **Never offer "neither" or "none of the above" as an option.** The daemon already gives a refusal
   control of its own. A made-up "nothing" option competes with that control and hides the refusal path:
   a reader who taps it answers a question the daemon never asked.
4. **Keep labels short and put the weight in the description.** Labels are capped by the asking tool
   (60 characters). The daemon repeats every option as a numbered line in the message body in full and
   unchanged, so a clipped label never costs an answer - the tap is resolved by position.
5. **Do not number your own options.** The daemon numbers the body lines itself and a tap means a
   position. Double numbering is cosmetic, but a reader who counts lines can count the wrong one.
6. **A suggested option must be written into the option text.** The asking-side transport carries no
   recommendation field for select, confirm or input (rpc-mode.js:84-86), so a recommendation the daemon
   was told about never arrives as a mark - write it in the words of the option if the Master should see it.
7. **Option text is text.** Markup characters and control characters inside an option stay plain text and
   never become part of a callback key. Do not build meaning out of markup; build it out of words.
8. **Do not promise a deadline.** A live question stays open until it is answered, refused, or the run of
   the process that asked it ends. Ask when you can wait, and never ask on the last step of work you cannot
   resume.
9. **Ask the question in English.** The Master's decision of 2026-11-05, carried by the loaded
   `~/.pi/agent/APPEND_SYSTEM.md` (section `BridgeQuestions`, and `OutputLanguage` before it), fixes the
   language of every bridge question, its option labels and its descriptions to ASD-STE100 English. The
   language the Master writes his message in never decides it. See also `AGENTS.md`, "Deciding what is a core
   concept and what is private", which records the same decision.

## After the answer

Read the answer as the option the centre stored, not as the label that was displayed. When a proof of the
round trip matters, measure it in the daemon journal - the message id of the question, the callback payload
of the tap, the refusal reason a closed question carried - and quote what was measured. If the Master
answered by sending a message instead of tapping, say which question took the message rather than assuming
it was the one you meant.
