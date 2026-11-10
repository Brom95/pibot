# Design

## Decision 1: the default is the command name, not a resolved path

`exec.LookPath` at build time or at start would hand the product an absolute path, which is the thing this
change removes. The default is therefore the string `pi`, and the operating system stays the one resolver:
the adapter passes the configured value to `exec` exactly as it does today, so there is no second answer
in the process to the question "which program runs".

`LookPath` still has one job here, and it is a reporting job: at startup the bridge resolves the name once
and writes what it got into the journal, because "the daemon ran pi 1.5.1" is a fact a later reader cannot
reconstruct from a bare name.

## Decision 2: the resolution line belongs to the wiring, not to every run

The adapter starts a process per session, and a line per process would be noise. One line, written where
the agent wiring is assembled, carries the resolved executable; when the name resolves to nothing, the
same line says that and quotes the `PATH` it searched, which is the only way a reader can tell a wrong
`PATH` from a missing install. A failed resolution does not stop the bridge: the drain and the restart
paths must stay able to run even when the agent cannot, and the per-run failure already names the problem
to the chat.

## Decision 3: node is not guessed at

Today a configured `.js` bundle falls back to one absolute node address written in the source when the
environment names none, which is this change's defect in a second place. The fallback goes: a `.js` bundle
is run by the `node` the environment names, and without one the start attempt fails naming node and the
search path. The env var `PI_CLI_PATH` and the runtime file's `piCliPath` keep their meaning untouched —
the `.js` form is still a supported way to aim the bridge at a checkout's own bundle.

## Decision 4: the machine's own file is changed as a deployment step, not by migration code

`~/.pi/agent/pibot.json` carries `"piCliPath": "/home/brom/.local/bin/pi"` — a value the product wrote for
itself when its default was that path. Rewriting it is the deployment's act on this machine and is recorded
in the row's evidence with the value read back. A migration in code would silently overwrite a path an
operator might have chosen himself, which is the opposite of what the substitution rule protects.

## What this does not touch

- The unit file: the service's `PATH` already carries `~/.local/bin`, where the managed launcher lives, so
  a bare `pi` resolves to the launcher that follows `install/current-version`. Measured: that launcher
  carries `1.5.1` today, which is also why `docs` quotes written against 1.5.0 need re-measuring on a run
  that starts after this change.
- The substitution rule's shape: only the default it falls back to changed, so the scenarios of
  `An unusable recorded path does not become the deployment's path` keep their meaning.
