# Tasks

## 1. The ask the bridge composes

- [x] 1.1 The test that pinned the ask to another program's readings is re-cut to the boundary the reader named.
  Measured 2026-12-02: The re-cut case ran red over the sentence as it stood, at nested_call_name_test.go:40, three times over - the ask quoted as: '... this bridge knows no script that declares one of that inner name; what a script can call is answered from inside the script by searchTools, describeTool or ALL_TOOLS.' The forbidden list covers searchTools, describeTool, ALL_TOOLS and find_tool, and the case also fails if the ask stops stating the shape fact.
- [x] 1.2 The ask for an inner name no script declares keeps to what the bridge knows and names no tool, reading or finding call of another program.
  Measured 2026-12-02: go test ./internal/agent/pi/... answers 'ok github.com/brom/pibot/internal/agent/pi 11.076s' with the re-cut case in it, and go build ./... answers clean, so the files the cascade advisory names - main.go, app.go, client.go, report.go, dialog.go - compile against the changed function. The ask the function composes for tools_doctor now reads: '... the shape is how a codemode script addresses a tool, but this bridge knows no script that declares one of that inner name, and it says nothing about what else a script can call. Or write the final message the reader is waiting for.'