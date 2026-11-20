# Design

## Decisions

1. **The listing is rooted at the project directory the chat works in, not at the filesystem.** The bridge already holds a per-chat project (Settings.telegramProjectRoot, and the chat's LastDir), and the existing requirement A directory a reader presses is carried as a key this interface issued already resolves a pressed directory through keys the interface handed out. Rejected: a typed absolute path. A button carries 64 bytes (telegram.CallbackDataMaxBytes), and a typed path would let any path on the machine be named by a callback payload no listing ever offered.

2. **File controls carry an interface-issued key of their own, in the shape of DirKeys.** A path does not fit in 64 bytes, and a key map is what lets the bridge tell a key it issued from a key it did not - which is the whole of the refusal this change asks for. Rejected: hashing the path into callback_data. The bridge could not tell an issued key from a guessed one, so a refusal with its reason becomes unimplementable.

3. **The upload goes through telegram.Transport.** SendDocumentFromPath is already written in internal/telegram; putting it on the Transport seam keeps one owner speaking the Bot API (the note at internal/telegram/limits.go records that rule), and the test fakes grow with the interface. Rejected: the manager, the extension or the agent posting to api.telegram.org with the token from settings - two senders, two rate-limit accounts, and a credential in the agent's environment.

4. **Inbound bytes stay in the temp directory; only a press copies them into the project.** The agent's prompt contract (attachments reach a run as paths) does not change, and no write enters the project unasked. Rejected: writing every received document into the project at once - a reader who sends three PDFs to ask a question about one of them gets three stray files in the repository.

5. **The size budgets are declared in internal/telegram/limits.go, and the send budget is checked before the upload is attempted**, against the file's own size. Rejected: letting Telegram refuse the upload and relaying the API error - the reader would learn the size only after the bytes left the machine, and the journal would carry an API status instead of a file name.

6. **The read cap becomes an error rather than a silent cut.** io.LimitReader stays, because it bounds what one message pulls into memory, and reaching the cap now names itself. Streaming a large body straight to disk is deliberately not done in this change: that belongs with a local Bot API server, where 2000 MB would otherwise be buffered whole.

7. **Two things are named as out of scope so the next change does not re-derive them.** First, an agent-side tool that pushes a file into the chat: no channel runs from the agent's session process to the bridge today - the RPC pipe carries pi's own documented dialog methods and show-only records (internal/agent/pi/dialog.go, internal/agent/pi/showonly.go), and a file is neither. The two candidate shapes are a spool directory the bridge reads, with a receipt back to the tool (the self-restart marker at tools/agent-extensions/workbench.ts:225 is this machine's existing precedent for a marker that outlives its process), and a unix socket the bridge listens on, which answers the tool in the same breath. Second, a local Bot API server: it raises the ceilings to 2000 MB and adds a service to run.

8. **No new access control.** Both directions stay behind the allowlist the bridge already runs before any handler sees the update (internal/ui/telegram/bot.go:1307 for messages and bot.go:2204 for callbacks), so the file paths are resolved only for the one owner this machine answers.
