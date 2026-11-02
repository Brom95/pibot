# Proposal: readable codemode and bash tool output in a chat

## Why

A codemode call is rendered today as one collapsible block carrying the call's argument payload pretty-printed as JSON. For a long script that is the least readable shape the API allows: the JavaScript source fills the block, the script's result is not shown at all, and a failed script looks the same as a completed one. The Master asked for a nicer presentation of run answers and tool output, naming codemode specifically, and asked that it stay a tool call - the payload stays reachable, only the presentation changes.

## What is measured today

- `internal/contract/content.go:15` has one tool block kind: `BlockToolCall`. There is no kind for a tool's result.
- `internal/agent/pi/stream.go:205-217` composes what a tool action is for the stream: the tool name, its arguments as they arrived (`RawToolCallJSON(ev["args"])`) and a short summary of those arguments. The result of the call is not part of it.
- `internal/bot/bot.go:4115-4137` renders the action as a Telegram `details` block: the summary is the one-line header, and the nested block is prose - unless the nested text opens with `{`, in which case it is indented and emitted as a `preformatted` block with language `json`. That is the path a codemode call takes.
- Journal evidence from the running daemon, same shape as the code says: `emit run_block chat=123456789 draft="2" block=&{Kind:tool_call Text:{"code":"// @options: {\"max_output_tokens\": 4500 ..."}`. For a codemode call the payload is the whole script source.
- Not proven yet, and the first task of this change has to settle it: whether pi reports a tool's *result* to the daemon at all, and through which event. The adapter's tool action carries arguments only, so today the chat never sees the script's output. A presentation for output is worth nothing if the output is not delivered.

## What the codemode result looks like on the source side

From `/home/brom/.pi/agent/install/releases/1.5.0/node_modules/@earendil-works/pi-coding-agent/docs/codemode.md:15,18,43` (the format is documented, so parsing it is not guesswork; the path is the managed Pi release and those three lines were re-read against it on 2026-11-02 — the copy of pi this note first cited lived under a Node version that no longer carries it):

- A result starts with `Script completed` or `Script failed`, then the wall time, then the output.
- More than one text item is separated by a `==> text N/M <==` line. `console` lines are collected in one `<console_output>` block, one line per call.
- A failed script keeps its partial output, followed by `Script error:`. Calls made before the failure are not undone.
- `max_output_tokens` limits output: longer output keeps its start and end and the full text goes to a temp file whose path is in the result. A `bash` result resolves to `{ output, truncated, full_output_path?, exit_code, wall_time_seconds }`, and a non-zero exit code is not an error.

## Change

- New in `internal/ui/telegram`: a parser of a codemode or `bash` result that separates status (completed or failed), wall time, the option line `// @options: {...}`, the numbered output items, the `<console_output>` block, the error text and the temp-file path of truncated output. Pure parsing over text: no Telegram shapes, no transport import.
- Changed in `internal/bot`: `toolDetailsBlock` asks that parser when the action names `codemode` or `bash`, and emits a `details` block whose summary carries what the step did (status, wall time, how many tool calls the script made) and whose nested blocks carry the parts: the script as one `preformatted` block, each output item as its own block without the `==> text N/M <==` marker lines, the console block as `preformatted`, and a failure with its own summary prefix and error block. Emission stays in the bridge because it builds Telegram dictionaries - the same reason `richListBlock` stays there (see `tasks.md` of `layered-module-architecture`, note under 4.4).
- The raw payload stays reachable: the script source and the full text are still emitted, and a truncated result names the temp file path instead of silently shortening.

## Impact

- One new file and its tests in `internal/ui/telegram`, one function changed in `internal/bot`. No contract type is added, no wire format changes, the daemon keeps the tool call as a tool call.
- If the first task shows that pi delivers no tool result to the adapter, this change stops at the parser and the summary line, and a separate change is proposed for carrying the result - not implemented here.
- `AGENTS.md` requires reinstalling the daemon afterwards (`./install.sh`) because `internal/bot` is part of the running binary.
