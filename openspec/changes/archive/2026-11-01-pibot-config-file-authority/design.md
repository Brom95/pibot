# Design

## Decision 1: the file is remembered, not looked up again at save time

`Save` currently asks the environment where the config file is (`ConfigFile()`), which answers a
different question than "where did *this* Config come from". The environment belongs to whoever is
running the code: a test process has its own, a hand-built `Config` has none, and a `Config` loaded
from the deployment file is the only one that has a real answer.

So a `Config` carries the path it was loaded from (unexported, so it never enters the JSON), and
`Save` writes that path. Nothing else is ever written.

## Decision 2: no file, no save — and the refusal is loud

A `Config` that came from nowhere cannot be saved anywhere. Silently choosing a destination is
exactly what poisoned the Master's daemon twice, so the answer is an error naming the reason, which
the bridge logs. `registerAllowedUserFrom` keeps working: the allowed user is still recorded in
memory for the process that learned it, and the journal says the file was not written because this
configuration has no file of its own.

The alternative — writing to a caller-supplied path — was rejected: it hands every caller the power
to pick the deployment file, which is the power this change removes.

## Decision 3: reconciliation stays, the unconditional rewrite goes

`Load` reconciles credentials and the allowed user from `~/.pi/agent/telegram.json`, and that is
what has kept the bot working through both poisonings. It stays. What goes is the unconditional
`Save` at the end of `Load`: the file is rewritten only when reconciliation or a default actually
changed a value. The existing test `TestLoadPersistsTelegramProjectRoot` keeps its meaning — a value
that was filled in is a value that changed, and a changed value is written.

## Decision 4: an unusable recorded path is not a path

`Load` today distrusts only empty values and the literal `/tmp`. A recorded directory that does not
exist is trusted, which is how a deleted test directory became the daemon's working directory and
state file. The rule becomes: a recorded path that cannot be used falls back to the deployment
default, and the journal says which one was used and why. The state file and the run ledger are
named explicitly because those are the two writes that failed in the incident.

## Limits this change does not remove

`PI_CONFIG_FILE` still says where the runtime file is: whoever can set it can point the daemon at
any file. Out of scope here — this change is about who may write, not about protecting the path.
And a `Config` handed a path by a caller can still be saved to it; what is removed is saving to a
path nobody asked for.
