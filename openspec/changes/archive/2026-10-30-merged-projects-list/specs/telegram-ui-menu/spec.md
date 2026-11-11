# Capability: merged-projects-list

## Overview

The Telegram bot's projects browser must render a **merged list** of projects:
projects that have sessions (sessions-derived) unioned with the manager's meta
projects that have no sessions.

## Rules

1. `Manager.MergedProjectDirs()` returns a deduplicated, lexicographically
   sorted list of project directories combining sessions-derived projects and
   meta projects.
2. `Bot.SendProjectList` SHALL use `MergedProjectDirs()` to build the project
   browser keyboard.
3. The projects browser root path parameter is retained only for "Add project"
   (new project creation browsing) and projects pagination re-render.
4. Projects without sessions remain visible in the browser via the meta list.

## Modified capabilities

- `telegram-ui-menu`: the projects browser list SHALL be the merged view.
