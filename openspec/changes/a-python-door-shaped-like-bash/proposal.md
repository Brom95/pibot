# Proposal

## Why

Python reaches this machine through bash here-documents. It is how this repository's own scans were written (item F4
of 2026-11-23 says so of the backlog's scans), and the two python files the tree still carries -
tools/agent-measure/steer-boundary-wait.py and wrapper-call-scan.py - are the residue of that route. The machine's
python otherwise belongs to a third-party extension at /home/brom/.pi-lens/pip-tools.
A here-document through bash costs a run quoting, escaping and a temp file for what the bash door already does for
shell: command in, stdout and stderr back, an exit code, a timeout, truncation to a file.

## What Changes

- A door shaped exactly like the shell door: the script travels as its own value, the answer is stdout, stderr and an
  exit code, a timeout bounds it and an oversized answer lands in a file the answer names.
- One process per call, no kernel a session has to keep.
- The interpreter and the environment are named by the door rather than guessed by the run.

## Capabilities

### New Capabilities

- `machine-script-execution`: running a script the way the shell door runs a command, with the same bounds and the
  same shape of answer.

### Modified Capabilities

None until the door exists.

## Impact

- A new extension unit of its own (it answers without the bridge, so it carries no pibot name).
- tools/agent-measure/ - the two python files and the bash here-documents that fed them become callers of the door.