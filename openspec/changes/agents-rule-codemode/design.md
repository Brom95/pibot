# Design

## Decision 1: the rule goes into `AGENTS.md`, not into a skill

Skills are loaded on demand for a matching task; a standing working rule must be present in every session of this repo. `AGENTS.md` is the file that is always loaded, so the rule goes there next to the existing standing rules (reinstall after code, test-first bugfix, prefer ripwire, research before implementing).

## Decision 2: the rule states the batch shape, not only the tool name

"Say " + bt + "use codemode"` without saying why produces single-call scripts that gain nothing. The rule names the three cases where batching pays: independent calls in one `Promise.allSettled`, a measurement that feeds the next call in one script, and large output filtered inside the script instead of being pasted into the conversation.

## Decision 3: the rule names the failure modes worth knowing

A script that generates shell text through a heredoc inside a JavaScript string template fails on shell substitution; the fix is to write the payload with a file-writing tool and run it in a separate call. A script killed by the wall-clock or script-size cap loses nothing already committed. These two facts cost a session each time they are rediscovered, so they are written down.
