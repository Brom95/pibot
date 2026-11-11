# Tasks

## 1. Pi session source of truth

- [x] 1.1 Add manager capability to read pi session store directories and verify discovered session files map to expected project directories
  - `PiSessionDirs()` parses `cwd` from each session file's first JSON line; `HasSession(dir)` verifies membership.
- [x] 1.2 Capture current session reference via pi RPC get_state and verify `sessionFile` and `sessionId` are returned
  - `Client.SessionInfo()` + testable `parseSessionInfo()`; `Manager.captureSession()` wires it into Create/GetSession/Reattach.

## 2. Manager overlay and merge

- [x] 2.1 Add manager overlay storage for registered projects and chat bindings
  - `overlay map[int64]*ChatState{Dir,Session}`, `SetRegistered`, `LastDir`, `LastSession`.
- [x] 2.2 Implement startup merge of pi session store with manager overlay
  - `Init()` → `Merge()` unions `PiSessionDirs()` with overlay dirs into `workingDirs`/`ProjectDirs()`.

## 3. Last-session persistence

- [x] 3.1 Persist per-chat last-session reference (`chatId -> sessionPath`) in state file
  - `ChatState.Session` persisted via `persistLocked()` (state file JSON), loaded by `loadOverlayLocked()`.
- [x] 3.2 Replace in-memory-only last-dir handling with persisted session references
  - `LastDir`/`LastSession` read from the persisted overlay instead of a struct field.

## 4. Telegram project flows

- [x] 4.1 Update add/create project flows to operate on merged source-of-truth set
  - `SendProjectList` shows `ProjectDirs()`; `RegisterProject`→`SetRegistered`; `/project default`→`SetRegistered("")`.
- [x] 4.2 Update navigation flows to operate on merged source-of-truth set
  - `Detach` simplified to `pi.Detach`; no more bot-side `projects` map.

## Workflow follow-up

- Archive the change after the project's review requirements are satisfied.
- Verify the archived result.
