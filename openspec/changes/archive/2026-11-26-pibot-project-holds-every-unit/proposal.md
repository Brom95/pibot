# pibot-project-holds-every-unit

## Why

The machine's units stand in three sibling repositories under /media/brom/storage/Projects/personal/: pibot (the bridge), pi-workbench and pi-translator (the extensions the bridge's own change separated, each-extension-stands-in-its-own-repository, archived 2026-11-26). The reader's word of 2026-11-26 is that they live under one project root, pibot_project, and that the next session starts there. Every recorded path names the old layout:

- /home/brom/.pi/agent/settings.json names two of them as package paths (.../personal/pi-workbench and .../personal/pi-translator);
- /home/brom/.pi/agent/packages/pibot-agent/.installed-record names the bridge checkout as the source of the installed unit and the skill (/media/.../personal/pibot/tools/agent-extensions/...);
- /home/brom/.config/systemd/user/pibot.service carries PIBOT_RESTART_PROJECT_DIR="/media/brom/storage/Projects/personal/pibot", the directory the bridge rebuilds in (spec telegram-bridge, "rebuild in the project directory the installer recorded").

## What Changes

- The directory /media/brom/storage/Projects/personal/pibot_project is created, and the three repositories move into it. Each keeps its own git history, its own OpenSpec root and its own tests; nothing is merged and no repository is renamed.
- The installers, the installed records, the systemd unit's recorded rebuild directory, the agent-home package list and the bridge's own project settings name the moved paths; the bridge builds from the moved checkout and the service restarts from it.
- The session handoff starts the next session at the new root, and the run standing there reads the sub-project roots an-extension-writes-its-own-openspec-change makes readable.
- AGENTS.md records where the units live now, in the same plain words it uses for the rest.

## Capabilities

### New Capabilities

- project-workspace-layout: the machine's units live under one project root, the installers and the running service name the paths under it, and a session is started there.

### Modified Capabilities

- telegram-bridge: the project directory the installer records for this deployment is the moved bridge checkout, so a rebuild asked through Telegram happens under the new root.

## Impact

- Three git repositories move; no history is rewritten.
- install.sh of pibot, pi-workbench's and pi-translator's install paths, ~/.config/systemd/user/pibot.service, ~/.pi/agent/settings.json, and the installed records under ~/.pi/agent/.
- The running daemon restarts; sessions started before the move keep the paths their own transcripts recorded.
- pibot/AGENTS.md and the session-handoff rows of the change that orders the next session.