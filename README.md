# pibot

pibot is a one-user Telegram bridge for the [pi](https://github.com/badlogic/pi-mono) coding agent.
It runs on your Linux machine as a systemd user service, polls Telegram for your messages, and hands
them to a pi agent process in a project directory of your choosing. The only person it answers is the
one user you fix - see [Who may talk to the bot](#who-may-talk-to-the-bot).

The bot is a plain chat with your agent: text messages steer the run, replies stream back into the
chat, and a menu of commands covers sessions, status, the working directory and logs.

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
| `telegramProjectRoot` | `TELEGRAM_PROJECT_ROOT` | `$HOME` | Root the project browser offers. |
| `harness` | `PIBOT_HARNESS` | `pi` | The agent harness to run - `pi` or `omp`. An explicit `piCliPath` that is not a harness's own command outranks it; an unknown value falls back to `pi`, named in the journal. |
| `piCliPath` | `PI_CLI_PATH` | `pi` | The pi CLI - a command name resolved on PATH, or a path. |
| `piArgs` | `PI_ARGS` (comma-separated) | - | Extra arguments passed to pi. |
| `piProvider` | `PI_PROVIDER` | - | Provider pi runs with. |
| `piModel` | `PI_MODEL` | - | Model pi runs with. |
| `workingDir` | `PI_WORKDIR` | `$HOME` | Where sessions start. |
| `maxSessions` | `PI_MAX_SESSIONS` | `8` | Most agent sessions kept at once. |
| `handoffWindowMs` | `PIBOT_HANDOFF_WINDOW_MS` | centre default | How long an ending act stands against the next order for the same chat. |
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
- **The harness choice.** `harness` (`PIBOT_HARNESS`) names the agent the bot runs - `pi` or `omp` - and the settings menu offers only the harnesses this machine has. What differs under omp: it keeps its own state in `~/.omp` where pi keeps it in `~/.pi`, the model is configured on omp's side, and the agent extension this repository ships stands in the pi agent home (`~/.pi/agent`).
- **The file is private.** It holds the bot token and is written with mode 600; nothing in this
  repository records a real token or user id.
- A leftover `translator` section from old versions is dropped from the file on load and written
  nowhere else.

## Chat commands

- `/start` - the command menu
- `/new` - start a new session
- `/stop` - stop the running generation
- `/status` - service status
- `/compact` - compact the session context
- `/thinking` - the reasoning level of the conversation's model, chosen among the levels the model accepts
- `/dir <path>` - set the working directory
- `/info` - working directory and binary version
- `/logs` - tail of the bot's log
- `/restart`, `/reboot` - rebuild from the project directory and restart the service (the bridge
  drains first: it stops polling and lets the answer being written reach the chat)
- `/reload` - reload the running agent instance's extensions, skills, prompts, themes and context
  files without ending it: the answer in flight is delivered first, and the instance answers the
  command itself - it is the agent's own door, carried in the menu the agent reports, not a bridge
  command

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

Releases follow semantic versioning: `vMAJOR.MINOR.PATCH` tags - MAJOR when a change breaks the
reader's machine or settings, MINOR when a capability is added without breaking either, PATCH for a
fix.

Pushing a tag like `v1.0.0` triggers the release workflow
(`.github/workflows/release.yml`): it builds the `pibot` binary for Linux and Windows on amd64 and
arm64, packs each into a `.tar.gz` (Linux) or `.zip` (Windows), and attaches them to the GitHub
release with generated notes.

The bash installer and the daemon's service-shaped doors (the systemd unit, `/restart`'s rebuild,
the drain timing) are Linux features. A Windows machine installs the bridge the plain way: unpack
`pibot-windows-amd64.exe.zip`, put the settings file at
`%USERPROFILE%\.pi\agent\pibot.json` (or point `PI_CONFIG_FILE` at one), and run `pibot.exe` -
the bridge, the first-contact user lock and the chat commands all work; Ctrl+C stops it. On Windows
set `logFile` (or `PI_LOG_FILE`) to a path of your drive: the default names `/tmp`. The Windows
binary is measured by compilation; no Windows host has run it.
