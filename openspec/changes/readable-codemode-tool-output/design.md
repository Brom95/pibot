# Design

## Decision 1: the parser lives in the presentation layer, the emission stays in the bridge

A codemode result is text with a documented structure. Deciding what its parts are (status, wall time, output items, the console block, the error, the temp file) is presentation work and needs no Telegram vocabulary. Building `details` and `preformatted` dictionaries is transport work. So the parser goes to `internal/ui/telegram` and the mapping to rich blocks stays in `internal/bot` until 4.4 moves the block builders. No new edge in `architecture_test.go`: the bridge already imports the presentation layer.

## Decision 2: keep one block kind, change the shape inside it

The condition is that codemode stays a tool call. `BlockToolCall` stays the only tool block kind and no contract type is added. What changes is which nested blocks the bridge emits for a `codemode` or `bash` action, so draft assembly, the batch cadence, the 30-second buffer and the golden tests of written documents stay untouched.

## Decision 3: parse, do not ask the model

The shape is documented in pi's own codemode doc, so the parsing is deterministic Go over a text result. An unrecognised shape falls back to today's rendering rather than to a guess.

## Decision 4: a failure must read as a failure

A collapsible block hides what is nested, so a completed and a failed step must differ in the summary line. Today both read the same way.

## Open question, settled by task 1 before code

Whether pi reports a tool's result to the daemon at all. `internal/agent/pi/stream.go:205-217` composes a tool action from the tool name and its arguments only, and `tool_execution_start` is the only tool event named in `internal/pi` today. If no result is delivered, this change ships the parser and the summary line for what the daemon already has, and the result-carrying part becomes a separate change.

**Settled 2026-11-10 by task 1, and it lands on the carrying side.** Read out of the bundle the daemon runs
(pi 1.5.0, `docs/json.md`, "Tool execution events"), the table names the result-carrying event and its fields:

```
| `tool_execution_start` | `toolCallId`, `toolName`, `args` | Tool execution started. |
| `tool_execution_end` | `toolCallId`, `toolName`, `result`, `isError`, `durationMs` | Tool execution finished.
  `durationMs` is how long the tool's `execute()` took, measured with a monotonic clock; absent when the tool
  did not run. |
```

followed by "Use `toolCallId` to correlate the lifecycle." So the result does reach the daemon, it carries the
id the pairing needs, and the fallback branch of this decision is not taken. Row 1a decodes that envelope
(`ToolResultFromEvent`) and pairs on `toolCallId` alone (`pairToolResultByID`, `RunStream.ToolFinished`): a
result whose id no open call carries stays unpaired rather than taking a call of the same name, because two
`bash` calls in one run is the ordinary case. `docs/extensions.md:369` adds why the pairing has to be by id:
"Each of these still gets `tool_execution_end` with an error result, so use `tool_execution_end` to observe
every finalized call" - including the calls that never started, which is exactly the unpaired case.
