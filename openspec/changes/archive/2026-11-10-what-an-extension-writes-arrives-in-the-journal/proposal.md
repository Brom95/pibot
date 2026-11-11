# What an extension writes arrives in the journal

## Why, measured

The shell pointer (change `the-openspec-skills-call-the-tools-not-the-shell`) is required to leave one journal line
when an agent goes to the shell after being pointed at the tool. It was proved live this evening in the process started
at 20:45:24 (MainPID 2532590): the blocked attempt answered with the refusal text, the repeated command ran and printed
`Change 'the-openspec-skills-call-the-tools-not-the-shell' is valid` - and `journalctl --user -u pibot.service
| grep -i openspec-pointer` returned nothing. The line was written; nowhere read it.

The reason is in the bridge, not in the extension:

| fact | where |
|---|---|
| the agent process is started with its error stream pointed at a memory buffer | `internal/agent/pi/client.go:204-205`: `var stderrBuf bytes.Buffer; cmd.Stderr = &stderrBuf` |
| the buffer is kept on the client | `internal/agent/pi/client.go:212`: `c.stderr = &stderrBuf` |
| nothing reads it | `grep -rn 'c.stderr\|.stderr)` over `internal/agent/pi/*.go` answers exactly those two lines - no read anywhere |

So an extension's only way of speaking (`console.error`, which every extension in this repository uses for its
one-line messages) is discarded. What else is invisible because of it, all of it written in this repository:
`run-guard`'s reader-facing lines ("the run settled with no answer and the guard did not speak"), `repo-index`'s
warm-state lines, `user-ask`'s refusals, and the pointer's two lines. A diagnosis that today says "look in the
journal" is pointing at a place those lines cannot reach.

## What changes

The bridge reads its child's error stream the way it already reads its output stream - line by line, as it arrives - and
writes each line into the daemon's own log with a prefix that says which process spoke. The buffer stays for what it is
useful for (the tail of a dying process belongs in the exit error), but it stops being the only copy.

## Capabilities

- **Modified**: `diagnostic-journal` - one requirement added: what the agent process writes to its error stream
  arrives in the journal, with the process named.
- **New**: none.

## Out of scope

- **A log level or a filter for extensions.** They get one sink, it is stderr, and one line per event is already the
  discipline the `diagnostic-journal` requirement holds. A level system would be a second vocabulary.
- **Where those lines are read from afterwards.** `log-diagnosis` already teaches `journalctl --user -u
  pibot.service`; the change makes that command answer, it does not add a viewer.
