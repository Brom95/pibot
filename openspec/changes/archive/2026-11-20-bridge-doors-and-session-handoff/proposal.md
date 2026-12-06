# Proposal

## Why

`tools/agent-extensions/workbench.ts` holds two kinds of work in one file and one installed extension: 3 719 lines and 266 227 bytes at `8c25350`, the commit this change starts from. Eight of the eleven doors it registers ask an OpenSpec project about itself. The other three reach past the run: `restart_own_host` ends the process that answers this chat, `service_journal` reads the journal of the unit that runs the bridge, and every run appends a `pibot:run-ending` entry whose only reader is the Go adapter (`internal/agent/pi/run_ending_statement.go:17`). A fourth extension, `user-ask`, exists only so a question reaches the reader as taps in Telegram.

That mixture costs its name at every change: editing a bridge-facing act means editing the OpenSpec plumbing in the same 266 KB file, and the installer cannot install, check or retire one part without the others - `tools/agent-extensions/install.sh` declares five files under two extension directories and its `--check` answers for all five at once.

The second half is what the reader asked for on 2026-11-20. A run that changed code has no way to have that change read by a context that did not write it. A conversation stays on one pi session record for its whole life: `Manager.GetSession` falls through to `attachPersisted`, which switches the fresh process onto the session the chat was already on (`internal/manager/manager.go:700-765`), and the adapter's own way to ask pi for a fresh session - `Client.NewSession` (`internal/agent/pi/client.go:839`) - has no call site anywhere in `internal/`. So the run that wrote a change is the run that checks it, in the same window, holding its own reasons for why the change is right.

## What Changes

- A new extension `pibot-integration` is installed as its own directory, with its own entry point, its own core modules and its own lines in the installer record. It carries everything whose act belongs to the bridge: the reader-question door `ask_user_question` (moved out of `user-ask`), `restart_own_host`, `service_journal`, the statement a run writes about its own ending, and the new door below.
- **BREAKING for the install layout**: the `user-ask` extension retires. The installer knows `workbench` and `pibot-integration`, and it removes an extension directory it installed itself and no longer declares. The tool name `ask_user_question` does not change, and neither does what the reader taps.
- The workbench keeps what a run asks about its own work and its own surface: the eight OpenSpec doors, the loop that keeps a run at its change, the guards, the standing rules section, the mode notice and the tool catalog. It is the umbrella of the machine-authored surface: it composes what a run is told about the doors that exist, and the wording of a description stays something the self-improvement layer may rewrite wherever it stands (the reader's word of 2026-11-20: every extension stands on its own, and self-improvement may override their self-definition).
- A run can order the bridge: when this session ends, open a fresh session for this conversation and put my command in front of it. The ask is written into the record the agent keeps about its own session, so it outlives the process that wrote it; the bridge ends that conversation's host, raises a fresh process whose session is new, hands the command over as the first prompt with the tag every prompt this bridge writes names itself with, says one line in the chat and writes one line in the journal. One accepted ask ends one host, and the act is bounded so a chain of hand-offs cannot spin.
- `ARCHITECTURE.md` stops naming `workbench.ts` as the writer of the run-ending entry, and names the file that writes it now, with the line read again rather than remembered.

## Capabilities

### New Capabilities

None. The order for a next session lands where the order to end a host already lives, because it is the same act on the same process and the same debts owed to the same conversation afterwards.

### Modified Capabilities

- `agent-host-restart`: new requirements for the order itself - a run names a command for a session that does not exist yet, the order is left where it outlives the process that wrote it, the act opens a session that is not the one that ended, the command arrives named as the bridge's own words, one ask ends one host under a standing window, and the conversation is told what became of the order.
- `agent-tool-review`: each agent extension this repository ships is installed, checked and retired on its own, and the self-improvement extension stays the one place that composes what a session is told about the surface - including the wording it wrote for a door another of this repository's extensions registers.
- `layer-boundaries`: the centre learns whether a run left an order for a next session by asking the agent side's record-reading port, exactly as it learns how a run ended; the entry's shape stays inside the adapter, and the guard that counts production files of the centre naming that shape keeps printing 0.

## Impact

- `tools/agent-extensions/` - `pibot-integration.ts` (new entry point), `pibot-integration.wiring.test.mjs` (new, holding the cases that move out of `workbench.wiring.test.mjs`), `workbench.ts` (the moved doors and hooks leave it), `user-ask.ts` (retired), `install.sh` (two extensions, a retired directory, the record), `installer.test.mjs`, `journal-core.js` and `user-ask-core.js` (installed under the new extension directory).
- `internal/agent/pi/` - the reading of the order out of the agent's own record, the prompt purpose that carries the command, the sentence the new session is greeted with.
- `internal/agent/` - one question on `SessionRecords`, one `PromptPurpose` name.
- `internal/manager/` - the act: end the host, raise a fresh process, rebind the conversation, spend the ask, bound the act, say the report.
- `internal/contract/`, `internal/ui/telegram/` - one report kind and the words the chat reads for it and for a refusal.
- `ARCHITECTURE.md`, the purpose line of the `agent-host-restart` spec, the standing machine rules text (`workbench.ts`, `standingMachineRules`), and `tools/agent-measure/tool-surface.mjs`, which reads the door set of this repository from the extension that declares it.
