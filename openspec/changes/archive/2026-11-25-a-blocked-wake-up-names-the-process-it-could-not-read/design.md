# Design

## 1. Diagnose the raise, do not widen the bound

Measured on this machine the same afternoon, with `PIBOT_RAISE_PROBE=1 go test ./internal/agent/pi -run
TestRaiseStateReadTimings -v -count=1`: a raise with no session of its own answers its first usable state
read at +450 ms, a raise over a session directory holding the largest session record on this machine at
+1.214 s, and a raise over /media/brom/storage/Projects/personal/pibot - the directory whose real raise
failed an hour earlier - at +1.009 s. The bound is 15 s. Widening it would buy nothing against those
numbers; what is missing is any statement of what the failed process was doing.

Rejected: raising `quickReadWait`; adding a third attempt with nothing new to report; making the probe ask
something heavier than a state read.

## 2. Three shapes have to be told apart in the failure itself

The three things that all arrive today as «context deadline exceeded» are: the process is alive and said
nothing on the channel; the process is alive and said something that was not the reply asked for; the
process went away. The bridge already knows all three - it holds the `exec.Cmd`, it counts the frames it
reads, and it runs `onExit` when the process goes - it just never puts them in the failure. A small reading
over the client (alive or gone, lines read, what the last line was) is enough, and the raise quotes it per
attempt.

## 3. The lines travel where the failure already travels

The existing requirement binds the failure text, the journal line and the report built from the failure to
carry the attempt readings. The new lines join them in the same place, so the conversation that receives a
blocked wake-up reads the diagnosis rather than a code word, and no one has to open the journal to learn
what the bridge saw.