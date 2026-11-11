# Proposal

## Why

The Telegram bridge currently exposes agent session and project management only through text commands (`/start`, `/new`, `/project`, `/dir`). There is no first-class start screen: a user cannot launch an agent session with a single inline action, cannot conveniently add a new project by browsing the filesystem, and has no one-tap path to the last working session.

## What Changes

- Add a start-screen inline keyboard to the Telegram bot with launch buttons:
  - "New session" - start a new agent session in the current project.
  - "Projects" - open the project selector.
  - "Last working session" - start/attach in the last used project directory.
- Add an "Add project" action to the project selector that allows browsing the filesystem and selecting an existing folder or creating a new project folder.
- Make the project browser root configurable via settings (default `$HOME`), set to `/media/brom/storage/Projects` for this deployment.

## Capabilities

### New Capabilities

### Modified Capabilities

- `telegram-bridge`: start-screen session launch, add-project flow, and configurable project root requirements are added or changed.

## Impact

- `internal/bot/bot.go`: start-screen keyboard rendering, add-project callback handling, launch actions.
- `internal/config/config.go`: new project-root setting.
- `internal/pi/manager.go`: last-working-session resolution (if needed).
