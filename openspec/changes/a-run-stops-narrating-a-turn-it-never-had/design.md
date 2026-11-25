# Design

## 1. Name the cause with the numbers, then decide what is ours to change

The explore read the session store rather than the story. 110 of 115 marked blocks follow a tool result and 5 follow a
reader's message, and the rate is 6.6 / 4.8 / 4.1 / 1.6 per 1000 thinking blocks across the four fine-tuned
checkpoints against 0.0 across the three other checkpoints this machine has run. The bridge injects nothing the model
mistakes for a system prompt; the model arrives with a remembered one («audit tool», «Explore, general-purpose,
Plan», `/home/alex/projects/webapp`). So the change does not modify injection: it changes what the run is told about
its own history and makes the rate measurable.

Rejected: blaming the harness notices and rewriting them; switching the checkpoint without the reader's word (the
quality cost is his, not this repository's).

## 2. Say it in the standing rules, not in a filter over thinking

The available levers are the text the run is given, or a filter over what the run thinks. A filter would need to
decide which reasoning is about the harness and which about the task — a guess over text the bridge does not own, and
a wrong guess discards real reasoning in a chat where the reader already sees too little of it. The standing rules
already travel as a named, diffable prompt section (`machine_rules`, composed in the extension at
`tools/agent-extensions/workbench.ts:MACHINE_RULES_BLOCKS`), so one sentence there is a policy the run can act on and
a test can read: a tool result is not the reader's turn; a run that finds no prior reasoning of its own names that
once and continues the task.

Rejected: hiding BlockThinking from the chat (the reader chose to see reasoning); banning the phrases (banning words
is not a policy and cannot survive a paraphrase).

## 3. The measurement becomes a standing script

Today's numbers came from a scan written inside this conversation. Rule: a measurement a claim rests on goes where
the next review can re-run it, so the scan moves into `tools/agent-measure/` with its test naming the classifiers
(marker hit, thinking block, per-checkpoint rate, the role the marked block follows), printing the same four answers
for any window it is given.

## 4. The checkpoint choice is written down and left to the reader

The numbers say the cheapest real fix is a different checkpoint (0.0 markers on three checkpoints already installed
on this machine). That is a quality decision about which model answers him, so this change writes the table into the
backlog with its measurements and takes no action on model choice.