# Background-work visibility

## Why

The agent starts work that outlives the message that launched it: a rebuild put in the background, a delegate sent to inspect a second tree, a research pass fetching documents. Today the reader sees the launch and then nothing, until some later answer happens to mention the result. From the chat there is no way to tell whether anything is still running, no way to learn that a run ended without producing anything, and no way to ask the daemon what it knows about those units of work without asking the agent to remember.

The Master asked for this on 2026-11-03 and named the shape: an element in the existing footer that appears only when something is actually running - background tasks or sub-agents - plus a command the reader can call to get a report. Then he named the second half, which is the part that was missing from my first reading of the feature: when a run ends and its report never arrives, the centre says that the run ended and that no report came, and where the centre never saw an end it says that too, instead of letting silence look like completion. Measured on 2026-11-03: a delegate the agent started was killed by its own timeout (exit code 143) and its output file held nothing but the timeout line, and the only reason the reader learned anything was that the harness happened to deliver the failure notification. A run the agent started on my own behalf ended with no answer written, and nothing in the chat said so.

## What changes

- The chat footer grows one conditional element: present while the daemon knows of unfinished background units of work for that chat, absent when it knows of none, carrying how many are unfinished and a short name for each.
- A command reports what the daemon knows about those units: what was launched, when, whether a later run arrived carrying its result, and what the daemon cannot see at all.
- A run that ends without delivering an answer is named as such by the centre: the reader is told the run ended and that no answer came, and is not handed a partial artifact as though it were a report. A run whose end the centre never witnessed is named as unwitnessed, not as completed.
- The agent side recognizes the launches its own program produces; the core carries a generalized concept - a unit of background work with a handle, the short name the launching side chose, and what the daemon has seen of its end. Neither the core nor the interface module names the agent program or the transport.
- This adds what the daemon can say on its own. An agent that names its own background work in its answer stays the better source.

## Impact

- Affected specs: new capability `background-work-visibility`. The footer itself is specified by `message-footer-statusline` and `statusline-element-placement` and is not redefined here: the new element is one more element those rules already place and hide. The run lifecycle the centre already reports (`run_start`, `run_end`, `run_error`, `run_superseded`) is where the closing word belongs, and is not redefined here either.
- Affected code: the agent adapter (recognizing a launch), the centre (the concept, its lifetime, and the word for a run that produced nothing), the interface module (the element and the report rendering), the bridge (the command and its menu entry).
- Stated rather than hidden: a background unit that finishes without waking the agent leaves the daemon no evidence of its end. The daemon then says it does not know, and never guesses.
