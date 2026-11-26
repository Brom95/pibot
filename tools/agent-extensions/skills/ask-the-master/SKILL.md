---
name: ask-the-master
description: Ask the Master a question through the Telegram dialog bridge, in whichever project the daemon is working in. Use whenever a decision, a choice between options, or a confirmation is needed from the Master before work continues - never ask inline in prose and never call a question tool without this skill loaded.
license: MIT
compatibility: Requires the pibot daemon with the Telegram dialog bridge (the daemon renders one dialog per question and answers taps by position). Installed machine-wide by pibot's installer, so a session of any project the daemon runs has it.
metadata:
  author: brom
  version: "1.1.0"
---

# Ask the Master

Ask through the bridge, not through prose. When something has to come from the Master, load this skill
first, then ask with one question call. The daemon renders that call as its own message in the chat with one
control per option, holds the question open in the centre, and resumes the run with the option the centre
stores. Improvised inline questions are not answered by anything.

## Which calling form reaches the bridge

A question becomes a dialog only when the tool is **called**. A run whose harness declares no direct tool
calls - some harnesses run only through codemode - calls the question tool from inside the script, as
`tools.ask_user_question({...})`; a run given the tool directly calls it directly. Writing the call as markup
in the answer text calls nothing: no dialog opens, the bridge strips the block out of the delivered answer and
adds a silent line saying the request was never executed (measured 2026-11-10: the reader received a
22889-byte answer ending in the block itself).

## Rules for the question itself

1. **Ask only what you will act on.** The answer must change what happens next. A question asked to look
   diligent is a question that costs the Master a tap for nothing.
2. **One question per call.** The bridge carries one dialog at a time per question, and while exactly one
   text question is open the next message the Master sends answers it. Ask the follow-up after the answer
   arrives, never beside it.
3. **Never offer "neither" or "none of the above" as an option.** The daemon already gives a refusal
   control of its own. A made-up "nothing" option competes with that control and hides the refusal path:
   a reader who taps it answers a question the daemon never asked.
4. **Keep labels short and put the weight in the description.** An option is an object with both fields, written
   as typed: `options: [{ label: "Archive it", description: "the change is filed and stops being worked" }]` - never a
   bare string, and never `text` in place of `label`, which is what two refused calls cost a run before this line
   existed. Labels are capped by the asking tool (60 characters). The daemon repeats every option as a numbered line
   in the message body in full and unchanged, so a clipped label never costs an answer - the tap is resolved by
   position.
5. **Do not number your own options.** The daemon numbers the body lines itself and a tap means a
   position. Double numbering is cosmetic, but a reader who counts lines can count the wrong one.
6. **A suggested option must be written into the option text.** The asking-side transport carries no
   recommendation field for select, confirm or input, so a recommendation the daemon
   was told about never arrives as a mark - write it in the words of the option if the Master should see it.
7. **Option text is text.** Markup characters and control characters inside an option stay plain text and
   never become part of a callback key. Do not build meaning out of markup; build it out of words.
8. **Do not promise a deadline.** A live question stays open until it is answered, refused, or the run of
   the process that asked it ends. Ask when you can wait, and never ask on the last step of work you cannot
   resume.
9. **Call the question, do not write it.** Markup is not a call: the calling form of this run is the one
   section above names, and a question that arrives as text never reaches the reader.
10. **One sentence, one thought - in the question and in every option.** The reader reads a question once, in
    Telegram, without re-reading it. Three thoughts in one sentence is a question he does not answer, he
    answers the loudest one - or writes back that he did not understand it, which costs both. So: the question
    says one thing and ends with a mark of interrogation; each sentence carries one verb and no subordinate
    clause; the option's description is two short sentences at most, each starting with what happens if he taps
    it. Draft it, read it out loud, cut every word the ear stumbles on, and only then call. Measured
    2026-11-12: the reader's answer to a question phrased in one long sentence was
    "I just did not understand your question" - and the run lost its turn to the wording, not to the work.

## After the answer

Read the answer as the option the centre stored, not as the label that was displayed. When a proof of the
round trip matters, measure it in the daemon journal - the message id of the question, the callback payload
of the tap, the refusal reason a closed question carried - and quote what was measured. If the Master
answered by sending a message instead of tapping, say which question took the message rather than assuming
it was the one you meant.

## Where this skill ends

It ends when the question has an answer, a refusal, or a stated absence of the daemon - one of those three,
named in the run's own words. After that the run is plain work again: nothing in this file applies to a
session that is not asking. A question drafted and never sent is not a held turn; say in the report that the
question was not asked, and keep working.
