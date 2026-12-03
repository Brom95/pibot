# Why

The ask the bridge hands an agent for a tool call it wrote as text names `searchTools`, `describeTool` and
`ALL_TOOLS` (`internal/agent/pi/protocol.go:741`). Those are script readings of pi and of the workbench extension:
this repository ships neither, owns neither, and has no way to check what they answer. The reader's word of
2026-12-02, asked whether the bridge's sentence should be kept in step with the workbench's own:
"pibot ничего не должен знать о том, что не является частью pibot и принадлежащего ему расширению".

The cost of carrying foreign vocabulary is being paid now. The workbench change
`the-codemode-description-stands-in-the-rules-alone` (2026-12-02) took those calls out of what the machine tells a
run, so this repository's ask names a route the machine no longer names - a sentence about another program's tools
this repository cannot keep true.

## What Changes

- The ask for a nested name the run's script does not declare states what the bridge knows - the shape, and that no
  script of this session declares that inner name - and stops naming the readings that list what a script can call.
  **BREAKING** for the sentence the agent reads: the half naming `searchTools`, `describeTool` and `ALL_TOOLS` is
  retired. How a run finds a tool is stated by that run's own rules text and the tools of its session, not by the
  bridge.
- The test that pinned the sentence to those three names pins it to the boundary instead: no finding call or reading
  of another program stands in the ask, and no call form is invented for a name nothing declares.
- The workbench's cross-check over these two sentences is re-cut over there, by that change, so each side is held to
  what it owns.

## Capabilities

### New Capabilities
None. The boundary stands in the capability that already holds how the bridge answers a written call.

### Modified Capabilities
- `run-interruption`: the ask the bridge composes for a nested name no script of the session declares states that fact and offers no form it cannot vouch for, and names no tool, reading or finding call of another program.

## Impact

- `internal/agent/pi/protocol.go` - the sentence `ClosingAskForUnexecutedCallNamed` composes for an undeclared inner name
- `internal/agent/pi/nested_call_name_test.go` - the case that pinned those three names