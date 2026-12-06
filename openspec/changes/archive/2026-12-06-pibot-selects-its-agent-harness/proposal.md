# Proposal

## Why

The reader wants pibot to run over a second agent harness: oh-my-pi (`omp`), a fork of pi whose
binary speaks the same RPC protocol over stdio. Measured live on this machine with omp 19.4.5:
`omp --mode rpc` answers `get_state` and `get_session_stats` in the same frames pi answers them
in, so the adapter can drive it unchanged. Today the only way to point the daemon at another
harness is a bare `piCliPath`; the choice deserves a name in the settings and a word in the README.

## What Changes

- A new runtime settings field `harness` (environment variable `PIBOT_HARNESS`, values `pi`
  (default) and `omp`) names which agent harness the daemon starts, by its command name on PATH,
  in RPC mode. An explicitly configured `piCliPath` or `PI_CLI_PATH` keeps its precedence over
  the selection.
- A harness value the system does not know is not started: the daemon falls back to the default
  harness and the journal names the substitution.
- The README's settings table carries the new field, and the settings notes say what differs when
  the harness is omp: its own state directory (`~/.omp`), a model the reader has configured on
  omp's side, and that the agent extensions this repository ships stand in the pi agent home.
- An env-gated live check reads the main statuses (`get_state`, `get_session_stats`) through the
  adapter's own client against the harness CLI it names, so "the statuses read" is a measurement
  and not an assumption.

## Capabilities

### New Capabilities

None - the work belongs to the existing capability `telegram-bridge`.

### Modified Capabilities

- `telegram-bridge`: a new requirement that the reader selects the agent harness in the runtime
  configuration, and the existing requirement about the deployment's default CLI path reworded so
  the default follows the selection instead of naming pi alone.

## Impact

- `internal/config`: the `Config` field, its deployment default, and the loader's repair of an
  unknown value; the tests beside them.
- `internal/agent/pi`: one env-gated live test; no change to the protocol or the launcher - omp
  is started exactly the way pi is (`--mode rpc`, a command name resolved on PATH).
- `README.md`: the settings table row and the notes about running omp.
