# Design

## Context

Two recognizers of one fact exist today, and only one of them is used where the reader is hurt. While
streaming, `StreamUpdateHandler` asks `harnessCallIsWhole` and, for prose around the call, calls
`harnessCallStrip` and logs the names (`internal/bot/bot.go:3659-3702`). At finalise,
`StreamFinaliseHandler` asks only `harnessCallIsWhole` (bot.go:3863-3875) and passes everything else to
`sendAnswerBlocks` unchanged. That asymmetry is what the reader keeps seeing: mid-run the markup is hidden, at
the end of the run it is not.

The measured ending, journal 2026-11-10: `04:51:00 bot: harness tool call written inside prose chat 123456789:
tools.ask_user_question`, then `04:51:03 pibot: telegram call ok: method=sendRichMessage status=200
answer=22889 bytes`. The reader's next message quoted the block back at the bridge.

## Decisions

**D1 - one recognizer, used where every answer becomes a message.** `harnessCallStrip` and
`harnessCallNames` stay the only place that reads this markup, and the strip itself sits in
`sendAnswerBlocks` behind `harnessCallStripFromAnswer`: the held release, the partial answer and the final
answer all pass through that one function, so finalise inherits the rule instead of repeating it. AGENTS.md
allows one place to name a fact, and the streaming path already proved the recognizer on live traffic. An
answer the strip leaves without words is not delivered: an empty notifying message is worse than the ending
that names the shape, and that ending keeps its own words.

**D2 - the stripped shape is not the whole-call shape.** A whole-markup answer means the run left no answer:
its ending stays what it is today, including `CallNotExecutedNotice`. An answer of prose plus a request left
an answer, so the ending stays normal and the strip must not empty the notifying message. Where the strip would
leave nothing, finalise falls back to the whole-call handling rather than sending silence.

**D3 - the reader learns that the call never ran.** The existing `CallNotExecutedNotice` says the session
declares no such tool and tells the reader to send his message again; both claims are wrong beside a delivered
answer, because the answer did arrive and asking again reproduces the same ending. This ending gets one new
sentence in `internal/ui/telegram/wording.go`, delivered silently after the answer, naming the tool the markup
carried. The notifying slot stays with the answer, as the one-notification rule requires.

**D4 - the convention belongs to the skill, not to the bridge.** The run that wrote this block is codemode-only:
its harness executes no direct call, so the call became prose. The bridge cannot invent a dialog out of prose
without re-implementing a transport the agent already has, and a repair pass over the markup would parse JSON
the agent may have written badly. The rule belongs to `ask-the-master`, next to the other asking rules the
`agent-questions` spec leaves to prose.

## Risks

- An agent quoting this markup in prose - a report about the defect itself, which is what the reader and I
  both wrote on 2026-11-10 - is stripped by the same rule and can attract the notice it did not mean.
  Accepted: the streaming path has carried that risk since before 2026-11-03, and the journal names every
  stripped call, so the reader can tell a quote from a swallowed request.
- Stripping at finalise could hide markup a diagnostic wanted to see - the journal names every stripped call,
  and the working blocks above the answer still show what the run did.
- The new sentence could arrive on an ending where nothing was asked - it is sent only where the strip found
  markup and read a name out of it.
