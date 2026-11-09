# Design: user_ask asks the reader a question the wrapper can carry

## D1. The tool is a thin shape over the harness dialog

pi documents ctx.ui.select(title, options) returning the chosen option, confirm for a yes-no, input for
free text (docs/extensions.md:84, :1454). user_ask registers exactly one tool whose schema is the question
and its options, and whose whole job is to call that dialog and return the answer as text. No queue, no
state file, no retry, no session entry. If the harness dialog is unavailable the tool says so rather than
inventing another channel: the bridge is the only way a reader is reached, and a second channel would be a
second thing to keep honest.

## D2. Rules that cannot be enforced in code stay out of code

The asking discipline (one question per call, no made-up refusal option, no numbering of options, the
recommendation written into the option words, no promised deadline) is prose the model reads, and its home
is the ask-the-master skill. The tool enforces only what the transport rejects: an empty question, an option
list of fewer than two, a missing description. Enforcement of a style rule in a tool schema would fight the
model; enforcement of a transport limit is a favour.

## D3. The wrapper learns the waiting state from the harness, not from a guess

The harness fires ui_prompt_start and ui_prompt_end around a blocking prompt, with the kind and the title,
and coalesces nested prompts into one waiting span (docs/extensions.md:699-707). The daemon can then mark a
chat as waiting-for-reader without inferring it from the absence of events, which is what the status line
and the running-state notices need. That is a protocol reading, not a new surface, and it belongs to this
change because it is the ask surface observed from the outside.

## D4. Where the file loads from, decided after measuring

Three documented paths, each with a cost the reader should see before choosing:
- the reader global directory ~/.pi/agent/extensions/ - one copy for every chat, hot-reloadable with
  /reload, nothing at all in this repository, and a file the reader has to notice and keep;
- the project directory .pi/extensions/ - auto-discovered per project, so every project the chats work in
  needs the copy, and it loads only once the project is trusted;
- the launch flag -e, which the daemon owns: the repository keeps the file, the reader settings stay clean,
  the version is pinned to this checkout, and the cost is that pi own docs present -e as the quick-test path
  and not as the supported home for an extension.
Task 1 measures all three against the real launch line (pi --mode rpc) and reports which ones deliver a
dialog the bridge can carry. The choice is the reader tap, and the proposal names the measurement that
showed it, because this rule is the boundary the wrapper change set.

## D5. The one exception is stated, not assumed

pibot-wraps-the-global-pi forbids agent-side code in this repository. This change carries one file anyway,
on the reader own instruction, and the reason is worth keeping in words: the question is the wrapper own
surface, and today that surface is a third-party package. The exception stays exactly one file with one
purpose; any further agent-side code reopens the boundary rather than extending it.
