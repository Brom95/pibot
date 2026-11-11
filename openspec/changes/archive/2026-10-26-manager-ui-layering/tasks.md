# Tasks

## 1. Universal vocabulary and buses (manager foundation)

- [x] 1.1 Define the universal block vocabulary (`answer`, `thinking`, `tool_call`, `tool_call_assistant`, …) in the manager package and verify `go build ./...`
- [x] 1.2 Define the `Bus` interface (`Publish(topic, e)`, `Subscribe`, `Unsubscribe`) and verify it compiles
- [x] 1.3 Instantiate the two pub/sub hubs (agent bus, output bus) in the manager and verify `go build ./...`

## 2. Pi maps to the universal vocabulary and publishes to the agent bus

- [x] 2.1 Add the pi→universal mapping (internal block → universal type) and verify `go build ./...`
- [x] 2.2 Publish the agent process's lifecycle events (start / tool action / assistant block / end / error) to the agent bus, routed by `runID`, and verify `go build ./...`

## 3. Manager event loop: consume the agent bus, orchestrate, emit the output bus

- [x] 3.1 Implement the manager event loop that consumes the agent bus, manages session/run state, detail policy and the queue, and emits `run_start`/`run_block`/`run_end` on the output bus, and verify `go build ./...`
- [x] 3.2 Ensure no stream callback is invoked while holding a session lock and none runs in the agent process's read-loop goroutine, and verify by `go vet ./...` plus a focused test of the event loop

## 4. Errors as a first-class message type

- [x] 4.1 Make the manager publish an error message type (distinct from run output) on the output bus and verify `go build ./...`
- [x] 4.2 Implement per-layer error handling: manager marks the session idle + idle cleanup + log; UI sends a plain-text message to the user; verify by an integration test that a crash produces a plain-text user message

## 5. UI layer: subscribe to the output bus, accumulate, render, draft

- [x] 5.1 Subscribe the UI to the output bus, map universal blocks into Telegram blocks (thinking → blockquote, tool_call → preformatted, answer → paragraph), accumulate into a draft, assign the draft id and persist it, and verify `go build ./...`
- [x] 5.2 Implement chunking, MarkdownV2 escaping and retry/timeout for sends, and verify by a unit test of the escaping/chunking path

## 6. UI command layer and menus (bot)

- [x] 6.1 Wire Telegram commands/callbacks to manager calls (start, projects, settings) and verify `go build ./...`
- [x] 6.2 Implement the start/projects/settings menus and keyboards, and verify by `go build ./...`

## 7. Composition root

- [x] 7.1 Move wiring into the UI package (instantiate manager + pi, connect pi to the agent bus and the output bus to the UI) and verify `go build ./...`
- [x] 7.2 Reduce `main` to a single `ui.Run()` call and verify the daemon starts and `getMe` smoke-checks

## 8. Integration verification

- [x] 8.1 Run `go build ./...` and `go vet ./...` clean and verify
- [x] 8.2 Confirm the Oct 25 deadlock shape is gone (no callback while holding a session lock, no callback in the read-loop goroutine) via an integration test of a full run and a crash, and verify by a passing test
