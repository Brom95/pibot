# Proposal

## Why

The chat carries text only. A reader away from the machine cannot get a log, a report or a source file out of a project, and a document he sends lands in a temporary directory under a name nobody recognises. Worse, when the download of that document fails, every attachment of the message disappears without a word: Extract returns nil, nil (internal/ui/telegram/bot.go:3982, 3985, 3989, 4003, 4006). The transport half of the job is already written and unused - SendDocumentFromPath (internal/telegram/client.go:496-506) has no caller anywhere in the repository, so the bridge has never sent a file to a chat.

## What Changes

- A chat command opens a listing of the project directory the chat works in; pressing a file entry sends that file to the chat as a document carrying its real name.
- A document the reader sends gains a control that writes the downloaded file into the project directory under the name the sender wrote.
- An attachment that cannot be carried names itself: the reader is told which one and why, the journal records the reason, and the agent is handed no path to a file that is not there. Today three holes hide it - the silent nil, nil above, DownloadFile returning success when getFile gave no path (internal/telegram/client.go:445-447), and the 50 MiB read cap cutting a body without an error (internal/telegram/client.go:458).
- The transport declares its file budgets (send 50 MiB, download 20 MiB, send-by-URL 20 MiB) in internal/telegram/limits.go beside the budgets it already declares, and SendDocumentFromPath joins the telegram.Transport seam so that one owner still speaks to the Bot API.
- Out of scope, named here so the next change does not re-derive them: an agent-side tool that pushes a file into the chat, which needs a channel from the session to the bridge (a spool directory or a unix socket - neither exists today), and a local Bot API server, which would lift the 20 MiB and 50 MiB ceilings to 2000 MiB.

No breaking change: nothing sends a document today, so no reader depends on the absence.

## Capabilities

### New Capabilities

None. The behaviour belongs to the bridge's chat, which the project already specs under telegram-bridge.

### Modified Capabilities

- `telegram-bridge`: six requirements are added, all of them about files crossing between the chat and the project directory - the listing the file command opens, the document a press sends, the refusal against the transport's send budget, the landing of a document the reader sent, what an uncarrable attachment says about itself, and the directory a sent file may never leave. No existing requirement's text moves: the budgets Telegram imposes are already governed by the existing requirement The budgets are declared where the transport lives, so the new numbers land under a rule already written.

## Impact

Code: internal/ui/telegram (the command offer and its handler, a key map in the shape of DirKeys, the controls, and the prompt-side attachment handling), internal/telegram (the Transport seam, limits.go, GetFilePath and DownloadFile), and tests in both packages. The chat-side handler is the only caller SendDocumentFromPath gets; the test fakes grow with the interface.

Settings: none added. The listing is rooted at the project directory the chat already chose (Settings.telegramProjectRoot and the chat's LastDir), and both directions stay behind the single-owner allowlist telegramAllowedUserId (internal/config/config.go:20).

Telegram behaviour this rests on, read from core.telegram.org/bots/api on 2026-11-19: a bot sends a document up to 50 MiB, the File object page states the maximum file size to download is 20 MiB, and send-by-URL takes 20 MiB for non-photo content. A local Bot API server would raise those to 2000 MiB and allow local paths; that is the named out-of-scope option.
