# pibot

[![GitHub release](https://img.shields.io/github/v/release/Brom95/pibot.svg)](https://github.com/Brom95/pibot/releases)
[![Go 1.22+](https://img.shields.io/badge/go-1.22%2B-00ADD8.svg)](https://go.dev/dl/)

pibot is a one-user Telegram bridge for the [pi](https://github.com/badlogic/pi-mono) coding agent.
It runs on your Linux machine as a systemd user service, polls Telegram for your messages, and hands
them to a pi agent process in a project directory of your choosing. The only person it answers is the
one user you fix - see [Who may talk to the bot](#who-may-talk-to-the-bot).

The bridge is a door, not an agent: not a fork of pi, not a harness of its own, not a hosted service,
and not a multi-user bot platform. It carries no model, no methodology and no persona - it starts the
agent you already run, carries your messages into it, and carries its answers back to you. Pi stays
the agent; pibot is what reaches it from your phone and what keeps it running as a service on your
machine.

## What you get

- **The single-user lock.** The user is fixed at first contact: the first account that messages the bot
  becomes the only one it answers, written into the settings file and kept across restarts. Every other
  account gets no answer at all. The id can also be fixed before anyone messages the bot.
- **The chat surface.** Replies stream back into the chat, and a growing thought shows in the live draft
  before the block finishes. Rich surfaces reach the wire: native photo blocks for carried image
  addresses, collage and pull-quote grouping, bare links left as they stand, and status cues read as
  custom emoji where the bot's account carries them. A question the run owes you arrives as its own card
  with tap controls: dropped on the way it is carried again until drawn, and a card for a question
  already drawn never stacks a second one.
- **Sessions and projects.** Up to `maxSessions` agent sessions kept at once. The project browser and
  the picker resolve their root from the working directory, a new session starts where you point it, and
  the start screen names the project the chat is bound to. The sessions the chat carries stand as named
  buttons.
- **The agent wiring the bridge ships.** The installer installs the `pibot-integration` extension into
  the pi agent home: the reader-question door (`ask_user_question` - structured questions answered as
  taps), `send_file` (a file the agent sends to your chat under the guards that keep it inside the
  project), the journal reader, and the one host restart a run may reach. `/reload` is the agent's own
  door: it reloads the running instance's loadout without ending it.
- **The service it stands on.** A systemd user service whose restart drains instead of cancelling: it
  gets up to 120 seconds to finish the answer in flight. The boot report names the service version, the
  working directory and the current project. The management submenu carries an Update control that
  checks GitHub for the latest release and installs it when fresher.
- **The harness choice.** The daemon runs over `pi` or `omp` - the settings menu offers only the
  harnesses the machine has.
- **The diagrams the bridge draws itself.** A supported mermaid fence arrives in the chat as a photo the bridge
  paints in pure Go - no browser and no Node.js between the source and the picture. Flowcharts use stepped rows,
  smooth ribbons for arcs and framed subgraphs; the sequence, class, state, er, gantt and pie families paint their
  bodies and links in their own kinds. The renderer needs an available monospace font. An unsupported diagram type,
  a missing font or a rendering failure leaves the fence as text instead of pretending a photo was sent.

## A session under pibot

One command stands the whole stand-up, and the first message you send is what fixes you as its user:

- Your first message fixes you as the bot's user; every other account gets no answer at all.
- You type a task; pi runs in the project directory the chat is bound to, and the reply streams back
  with the growing thought in the live draft.
- When the run owes a decision, the question arrives as its own card; your tap travels back into the
  run that asked.
- `/thinking` typed alone draws the reasoning levels the current model accepts as buttons; a tap puts
  the conversation on the tapped level.
- `/files` lists the project's files; a press on a directory walks into it, and a press on a file sends
  it into the chat - under the guard that keeps sends inside the project.
- `/new` opens a fresh session; `/detach` clears the chat's routing and keeps the instance alive until
  the agent settles.
- `/reboot` cuts the run in flight and restarts the service now - the emergency door. A restart from
  the console drains instead: the answer in flight gets its window.
- The Update control in Management checks GitHub for the latest release and brings the service back up
  on it when it is fresher.

## How it sits beside similar bridges

The ecosystem carries parts of what pibot carries (a reading of December 2026):

| Project | What it carries |
| --- | --- |
| [Untether](https://github.com/littlebearapps/untether) | an MIT-licensed Python daemon that connects Claude Code, Codex, OpenCode, Pi and Antigravity CLI to a Telegram bot: tasks by voice or text, live progress, and permission taps from the phone |
| [TelePi](https://github.com/benedict2310/TelePi) | a Telegram bridge for the Pi agent over its SDK: CLI-to-Telegram handoff and handback, voice and image prompts, session tree navigation, per-chat sessions |
| [CCGram](https://github.com/alexei-led/ccgram) | a Telegram-to-tmux/herdr/agterm bridge for Claude Code, Codex CLI, Gemini CLI, Pi and plain shell: each topic maps to a terminal, with screenshots and keystrokes |
| [Telegram plugin for Claude Code](https://claude.com/marketplace/plugins/telegram) | the official messaging channel for Claude Code, with pairing, allowlists and policy managed from the chat |

No single package found in this reading carries the whole set this one stands as: the single-user lock
fixed at first contact with every other account unanswered, the systemd user service that drains a
restart and updates itself from the repository's own releases, the agent wiring the bridge installs -
the question door, guarded file sends, the journal reader, the reload door - and the harness choice
over `pi` and `omp`. That combination is the bridge.

## Requirements

- Linux with a systemd **user** session (the daemon is installed as `systemctl --user`).
- [Go](https://go.dev/dl/) 1.22 or newer (the installer builds the binary).
- `jq` and `curl` (the installer uses both).
- The [pi](https://github.com/badlogic/pi-mono) coding agent, installed and configured on the same
  machine - pibot starts pi, it does not carry or configure it. See [pi.dev](https://pi.dev/) for
  the install.

## 1. Get a bot token

The bot token comes from BotFather, Telegram's official bot tool. The full walk-through is the
Telegram tutorial [From BotFather to 'Hello World'](https://core.telegram.org/bots/tutorial),
section *Obtain your bot token*; in short:

1. In Telegram, open **@BotFather** and send `/newbot`.
2. Pick a name and a username for your bot.
3. BotFather replies with the token - a string shaped like `123456789:AA...`. Keep it secret:
   anyone holding it can drive your bot.

## 2. Install

```sh
git clone git@github.com:Brom95/pibot.git
cd pibot
./install.sh
```

The installer asks for the bot token on the prompt (paste the BotFather token), then:

- builds the binary into `~/.local/bin/pibot`;
- writes the runtime settings file `~/.pi/agent/pibot.json` (mode 600) with your token;
- writes and starts the systemd user unit `pibot.service`;
- installs the pi agent extension this repository ships - the bridge integration: the
  reader-question door, the journal reader, the one host restart - and the machine-wide agent rules
  they declare - skip this with `--no-agent-extensions`. The workbench is a separate project
  (pi-workbench) with its own installer; pibot's installer does not carry it;
- smoke-checks the token against Telegram's `getMe` and fails loudly if it does not answer.

Right after the install, message the bot yourself: it answers no one until the first contact fixes
you as its user - [Who may talk to the bot](#who-may-talk-to-the-bot).

Re-running the installer updates the binary and the unit and leaves an existing settings file
untouched. Other useful modes:

- `./install.sh -n` - non-interactive: the token comes from `TELEGRAM_BOT_TOKEN` or the existing
  settings file.
- `./install.sh --check` - report only whether the machine matches what the repository declares;
  writes nothing.
- `./install.sh --rehearse` - deploy into a scratch root (`PIBOT_REHEARSE_HOME=...`) to check a
  second machine or a container without touching live systemd or the network.

## Who may talk to the bot

pibot serves a single user, and that user is fixed at **first contact**:

- If no user is fixed yet (`telegramAllowedUserId` is 0 or absent), the first account that messages
  the bot becomes the only allowed user. The id is written into `~/.pi/agent/pibot.json` and kept
  across restarts. Every other account gets no answer at all.
- Because of this, **message the bot yourself immediately after installing**. Whoever reaches the bot
  first owns it.
- To fix the user in advance, set the id before anyone messages the bot: put your numeric Telegram id
  into `telegramAllowedUserId` in `~/.pi/agent/pibot.json` (or export `TELEGRAM_ALLOWED_USER_ID`),
  then restart the service.

Where to find your numeric Telegram id: write to [@userinfobot](https://t.me/userinfobot) - it
replies with your id. Alternatively, message the bot once and read the remembered value back from
`telegramAllowedUserId` in `~/.pi/agent/pibot.json`.

## Settings

The runtime settings live in `~/.pi/agent/pibot.json` (override the location with `PI_CONFIG_FILE`).
The installer creates it once and never rewrites it; every field can also be given as an environment
variable, which the defaults read at start:

| Field | Environment variable | Default | Meaning |
| --- | --- | --- | --- |
| `telegramBotToken` | `TELEGRAM_BOT_TOKEN` | - | The BotFather token. |
| `telegramAllowedUserId` | `TELEGRAM_ALLOWED_USER_ID` | `0` (fixed at first contact) | The single allowed Telegram user id. |
| `harness` | `PIBOT_HARNESS` | `pi` | The agent harness to run - `pi` or `omp`. An explicit `piCliPath` that is not a harness's own command outranks it; an unknown value falls back to `pi`, named in the journal. |
| `piCliPath` | `PI_CLI_PATH` | `pi` | The pi CLI - a command name resolved on PATH, or a path. |
| `piArgs` | `PI_ARGS` (comma-separated) | - | Extra arguments passed to pi. |
| `piProvider` | `PI_PROVIDER` | - | Provider pi runs with. |
| `piModel` | `PI_MODEL` | - | Model pi runs with. |
| `workingDir` | `PI_WORKDIR` | `$HOME` | Where sessions start. |
| `maxSessions` | `PI_MAX_SESSIONS` | `8` | Most agent sessions kept at once. |
| `handoffWindowMs` | `PIBOT_HANDOFF_WINDOW_MS` | the session centre's default | How long an ending act stands against the next order for the same chat. |
| `stateFile` | `PI_STATE_FILE` | `~/.pi/agent/pibot-state.json` | The run ledger. |
| `tempDir` | `PI_TEMP_DIR` | `~/.pi/agent/tmp/pibot` | Attachments and scratch files. |
| `logFile` | `PI_LOG_FILE` | `/tmp/pibot-bot.log` | The bot's own log file. |

Things worth knowing about the settings:

- **`~/.pi/agent/telegram.json` is authoritative for credentials.** If that file exists, its
  `botToken` and `allowedUserId` win over `pibot.json` on every load, so a deployment that keeps
  its token there survives a corrupted `pibot.json`.
- **Stale values repair themselves.** A recorded `piCliPath`, `workingDir`, `maxSessions` or
  `stateFile` that can no longer be used (a path that is gone, a zero count) is replaced with the
  default at load, the repair is named in the journal, and the file is rewritten - so a settings file
  copied from another machine keeps the bot running instead of bricking it.
- **The harness choice.** `harness` (`PIBOT_HARNESS`) names the agent the bot runs - `pi` or `omp` -
  and the settings menu offers only the harnesses this machine has. What differs under omp: it keeps
  its own state in `~/.omp` where pi keeps it in `~/.pi`, the model is configured on omp's side, and
  the agent extension this repository ships stands in the pi agent home (`~/.pi/agent`).
- **The file is private.** It holds the bot token and is written with mode 600; nothing in this
  repository records a real token or user id.
- A leftover `translator` section from old versions is dropped from the file on load and written
  nowhere else.

## Chat commands

The bridge answers these itself:

- `/start` - the command menu
- `/new` - start a new session
- `/stop` - stop the running generation
- `/compact` - compact the session context
- `/thinking` - the reasoning level of the conversation's model, chosen among the levels the model accepts
- `/dir <path>` - set the working directory
- `/files` - list the project's files, with directory controls and sends
- `/logs` - tail of the bot's log
- `/detach` - detach the session from this chat; the instance stays alive until the agent settles
- `/name` - name this session so its button reads as a session
- `/reboot` - cut the run in flight and restart the service now

Any other text travels to the agent as a prompt - the bridge answers none of the rest itself, so a
command it has never heard of arrives as the reader's words. One of them is the agent's own door:
`/reload` reloads the running agent instance's extensions, skills, prompts, themes and context files
without ending it - the answer in flight is delivered first, and the instance answers the command
itself. It is carried in the menu the agent reports, not a bridge command.

## Managing the daemon

```sh
systemctl --user status pibot    # is it up
systemctl --user restart pibot   # start it over
journalctl --user -u pibot -f    # follow the journal
```

The unit drains a restart instead of cancelling it: it gets up to 120 seconds to finish the answer in
flight before systemd stops it, which is why `TimeoutStopSec` in the unit is longer than the drain
window.

## Releases

Releases follow [Semantic Versioning](https://semver.org/): `vMAJOR.MINOR.PATCH` tags - MAJOR when a change breaks the
reader's machine or settings, MINOR when a capability is added without breaking either, PATCH for a
fix. The versions and release notes stand in [CHANGELOG.md](CHANGELOG.md).

Pushing a tag like `v1.0.0` triggers the release workflow
(`.github/workflows/release.yml`): it builds the `pibot` binary for Linux and Windows on amd64 and
arm64, packs each into a `.tar.gz` (Linux) or `.zip` (Windows), and attaches them to the GitHub
release with generated notes.

The bash installer and the daemon's service-shaped doors (the systemd unit, `/reboot`, the drain
timing) are Linux features. A Windows machine installs the bridge the plain way: unpack
`pibot-windows-amd64.exe.zip`, put the settings file at
`%USERPROFILE%\.pi\agent\pibot.json` (or point `PI_CONFIG_FILE` at one), and run `pibot.exe` -
the bridge, the first-contact user lock and the chat commands all work; Ctrl+C stops it. On Windows
set `logFile` (or `PI_LOG_FILE`) to a path of your drive: the default names `/tmp`. The Windows
binary is measured by compilation; no Windows host has run it.

## Layout and development

```text
main.go                      the process: config plus one call into the composition root
internal/app                 the composition root - what the process is made of and what it may do to itself
internal/telegram            the Telegram transport client
internal/ui/telegram         the bridge: screens, controls, command lanes, rich blocks
internal/manager             the session centre - sessions, chats, the drain
internal/agent               the harness adapters - pi and omp
internal/mermaid             the mermaid renderer - parse, layout and paint in pure Go
internal/contract            the doors between the layers
internal/config              the settings file and its environment variables
internal/build               the version stamp the build carries
tools/agent-extensions       the agent extension the installer ships (pibot-integration)
tools/agent-environment      the declared agent environment the installer writes and --check reads
openspec/                    this repository's own OpenSpec root
```

The gates the tree runs:

```bash
go build ./...               # the build
go vet ./...                 # the vet
go test ./...                # the suite - ok for all packages
go test -tags images ./...   # the suite with the picture gates - the mermaid fixtures and probes
npm run typecheck            # tsc over the extension sources
```

The extension's wiring tests run under `node --test` beside the sources in `tools/agent-extensions`.

What the bridge does not carry: no agent of its own, no model, no persona, no multi-user serving and
no hosted piece - the daemon carries the door and the service, and the agent stays the reader's own.
The workbench - the rules catalogue, the planning pipeline and the guards a session is walked
through - stands in its own project, [pi-workbench](https://github.com/Brom95/workbench), with its own
installer.
