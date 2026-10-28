# Tasks

## 1. Immediate delivery of interim thinking blocks

- [x] 1.1 Update the stream update path so a finalised thinking block is delivered
      as its own rich message via `finalizeDraft` with `disableNotification=true`
      instead of being accumulated into the run draft
- [x] 1.2 Update the interim thinking delivery tests and verify the thinking block
      is sent as its own message when it finalises

## 2. Immediate delivery of interim tool actions

- [x] 2.1 Update the tool action emission path to deliver the tool block as its
      own rich message via `finalizeDraft` with `disableNotification=true`
- [x] 2.2 Flush the pending thinking block as its own message before the tool block
      is delivered

## 3. Tool block shape

- [x] 3.1 Keep the tool block title carrying only the tool name (no arguments)
- [x] 3.2 Render the tool block body as a multiline code block with JSON syntax
      (preformatted block with `language: "json"`) containing the raw tool-call JSON

## 4. Verification

- [x] 4.1 Run the Go test suite for the affected packages and verify green
