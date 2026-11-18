# Tasks

## 1. The bridge knows which call made a call

- [x] 1.1 The adapter names the call that made a call
  Verify: a test in internal/agent/pi answers fail 0 after a red run whose finished-call block carried no handle for the call that made it; the fixtures are the nested start and end events copied out of dist/core/nested-tool-calls.js lines 106-163 of the installed pi 1.5.2 bundle, and both the open and the finished block answer with the caller's handle
  Measured 2026-11-18: Red first, and the failure named the missing handle itself: go test ./internal/agent/pi/ -run "Nested|BothArrivals|AnIdWithASlash" answered build failed, first lines 'internal/agent/pi/nested_call_test.go:31:12: action.ParentCallID undefined (type ToolAction has no field or method ParentCallID)', ':50:9: res.ParentCallID undefined (type ToolResult has no field or method ParentCallID)', ':69:63: start[0].Block.ParentCallRef undefined (type *contract.Block has no field or method ParentCallRef)', ten such lines and 'too many errors', then 'FAIL github.com/brom/pibot/internal/agent/pi [build failed]'. Nothing carried the caller, which is the fact the Verify line asks for. Green after: the four tests in internal/agent/pi/nested_call_test.go all pass (--- PASS: TestNestedCallEventNamesTheCallThatMadeIt, TestNestedCallResultNamesTheCallThatMadeIt, TestBothArrivalsOfANestedCallCarryTheCaller, TestAnIdWithASlashInventsNoCaller), and the package answers 163 pass / 0 fail (go test ./internal/agent/pi/ -count=1 -v, counting the '--- PASS' and '--- FAIL' lines); gofmt -l lists nothing for internal/agent/pi and internal/contract. The fixtures are the two envelopes this agent answers for a call made from a script, copied out of dist/core/nested-tool-calls.js of the installed pi 1.5.2 bundle: the start at lines 104-117 (the nested call is built with the id '<callerId>/<n>' and emitted with parentToolCallId: callerId) and the end at lines 155-164 (the same field on tool_execution_end). The file's header comment carries those coordinates, and docs/extensions.md line 2794 states the shape in prose. A third fixture pins the refusal: a start event whose toolCallId is 'call_script/1' and which names no parentToolCallId answers ParentCallID empty and ParentCallRef empty, because decision 2 of design.md reads the caller from the field and never from the spelling of an id. What the code does: contract.Block gains ParentCallRef beside CallRef, documented as a handle only the observing side reads; pi.ToolAction and pi.ToolResult gain ParentCallID; ToolActionFromEvent (stream.go) and ToolResultFromEvent (tool_result.go) read the event field and nothing else; report.go puts the handle on both notices, and on a paired finished call falls back to the caller the open line carried when the end event named none - a fact this side already observed, not a parent inferred. The handle reaches the notice on both arrivals, which is what lets the interface place the finished block where the open one stands.

## 2. A call made by another call sits inside that call's block

- [ ] 2.1 The draft places a call made by another call inside that call's block
  Verify: a new test file internal/ui/telegram/nested_call_block_test.go answers fail 0 after a red run in which the second call's tool block stood at the top of the draft beside the script's own; the feed is the pair of events pi answers for a call made from a script, and the assertions read the block tree of the draft payload, not a rendered string

- [ ] 2.2 A script that reported keeps the calls it made inside its block
  Verify: the same test file answers fail 0 after a red run in which the nested blocks vanished the moment the calling call reported what it returned

- [ ] 2.3 A call whose caller the draft does not show stands as a block of its own
  Verify: the same test file answers fail 0 after a red run in which a nested call arrived with no block for its caller in this draft and was dropped or glued to another call; the test asserts that call keeps its arguments and what it returned, as a block at the top of the message

## 3. One call's block waits for the call to report

- [ ] 3.1 A call placed inside another call opens no message of its own
  Verify: the test answers fail 0 after a red run in which every call a script made closed the live draft and sent a message of its own; the assertion counts the sends the fake transport took while one script ran (zero) and names the draft id that carried the whole tree

- [ ] 3.2 The block of a call that has not reported waits in the live draft
  Verify: a new test file internal/ui/telegram/open_call_boundary_test.go answers fail 0 after a red run in which a block boundary delivered an open call's block and that call's result arrived later as a second block in another message; the test shows the delivered message carrying only finished blocks, the open call standing in the draft that follows, and a draft that holds nothing but an open call keeping its own draft id

- [ ] 3.3 One call is one block, with its arguments and its result in it
  Verify: the same test file answers fail 0 after a red run in which two calls opened at once appeared twice each, once open in one message and once finished in another; the assertion is one block per call holding both its arguments and what it returned, in one delivered message

## 4. The same tree in the batched cadence, and one that still divides

- [ ] 4.1 The interim batch shows the same tree as the live draft
  Verify: a new test file internal/ui/telegram/batch_nested_call_test.go answers fail 0 after a red run in which the batch laid the calls a script made beside the script's entry; the test places the blocks, renders the batch, and reads the nested blocks inside the parent's details block
- [ ] 4.2 A script block that outgrows one message is divided, not refused
  Verify: a measurement rather than a build: over a parent block holding nested call blocks, countRichPayloadBlocks prints the nested children in its count and richPayloadParts prints the parts the payload divides into; the pin goes red when the nested counting is mutated to count only the top level, and the note quotes both numbers and the reverted mutation