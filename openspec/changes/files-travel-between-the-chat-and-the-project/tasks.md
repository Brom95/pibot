# Tasks

## 1. The transport names its file budgets and gains the send it never made

- [x] 1.1 Declare the file budgets Telegram imposes in the transport package, so the bridge reads them instead of carrying its own numbers.
  Verify: Verify: go test ./internal/telegram -run TestTelegramImposedBudgetsAreDeclaredHere reads the three new budgets back at 50 MiB, 20 MiB and 20 MiB; before the constants exist the same run fails with undefined: DocumentSendMaxBytes.
  Measured 2026-11-19: Red first: with the three budget reads written into internal/telegram/limits_test.go and no constants in the package yet, `go test ./internal/telegram -run TestTelegramImposedBudgetsAreDeclaredHere` printed `internal/telegram/limits_test.go:49:5: undefined: DocumentSendMaxBytes`, the same for FileDownloadMaxBytes and SendViaURLMaxBytes (6 sites), and `FAIL github.com/brom/pibot/internal/telegram [build failed]`. (The run before that one died on a malformed edit of my own, `limits_test.go:70:2: expected operand, found '}'`; the quoted run is the one taken after that slip was mended, and it fails for the reason the Verify line names.) Green after: the same targeted run prints `--- PASS: TestTelegramImposedBudgetsAreDeclaredHere (0.00s)` and `ok github.com/brom/pibot/internal/telegram 0.004s`; both packages the budgets reach are green together - `ok github.com/brom/pibot/internal/telegram 2.513s` and `ok github.com/brom/pibot/internal/ui/telegram 7.762s` - and `go vet ./internal/telegram` prints nothing. What was added: DocumentSendMaxBytes = 50*1024*1024, FileDownloadMaxBytes = 20*1024*1024 and SendViaURLMaxBytes = 20*1024*1024 in internal/telegram/limits.go, each with the API sentence quoted above it, and the guard test's no-copy needles now refuse a written-out `= 50*1024*1024` or `= 20*1024*1024` in internal/ui/telegram/bot.go. The three numbers were read from core.telegram.org/bots/api on 2026-11-19: sendDocument "Bots can currently send files of any type of up to 50 MB in size", the File object "The maximum file size to download is 20 MB", Sending files "20 MB max for other types of content".

- [x] 1.2 Put the document send the transport already writes onto the telegram.Transport seam, so one owner still speaks to the Bot API.
  Verify: Verify: go build ./... and go test ./internal/telegram ./internal/ui/telegram stay green once every fake grows the new method; before the method is on the interface the build names each fake that no longer satisfies telegram.Transport.
  Measured 2026-11-19: Red first, before the seam carried anything: `go test ./internal/ui/telegram -run TestTheTransportSeamCarriesTheDocumentSend` printed `internal/ui/telegram/document_send_seam_test.go:22:15: tr.SendDocumentFromPath undefined (type "github.com/brom/pibot/internal/telegram".Transport has no field or method SendDocumentFromPath)` and `FAIL github.com/brom/pibot/internal/ui/telegram [build failed]`. Red second, with the method on the interface and the stand-ins not yet grown - the failure this Verify line names - printed `internal/ui/telegram/bot_test.go:61:66: cannot use &fakeTransport{} (value of type *fakeTransport) as "github.com/brom/pibot/internal/telegram".Transport value in struct literal: *fakeTransport does not implement ...Transport (missing method SendDocumentFromPath)`, the same at `bot_test.go:126:34` for *failingSendTransport and at agent_question_interface_test.go:67:17, agent_status_decline_test.go:40/63/89, answers_reply_to_the_reader_test.go:49:52, batch_nested_call_test.go:60/124, ending at `too many errors` with `ok github.com/brom/pibot/internal/telegram 2.512s` and `FAIL github.com/brom/pibot/internal/ui/telegram [build failed]`. Green after both stand-ins grew the method: `go build ./...` prints nothing (`build clean`), the new test prints `--- PASS: TestTheTransportSeamCarriesTheDocumentSend (0.00s)`, `go test -count=1 ./internal/telegram ./internal/ui/telegram` prints `ok github.com/brom/pibot/internal/telegram 2.515s` and `ok github.com/brom/pibot/internal/ui/telegram 7.717s`, the whole repository prints 11 lines of `ok` and no FAIL, and `go vet ./internal/telegram ./internal/ui/telegram` prints nothing. What landed: SendDocumentFromPath on telegram.Transport (internal/telegram/client.go, with the note that the size check belongs to the caller), the same method on the two stand-ins, and fakeTransport recording uploads in sentDocuments.

## 2. The chat opens a listing of the project's files

- [x] 2.1 Answer the bridge's own file command with a listing of the chat's project directory, every entry carried by a key this interface issued.
  Verify: Verify: a listing test over a fixture directory of two files with known sizes and one subdirectory asserts the keyboard names all three entries, gives the two sizes, and carries keys that resolve back; run go test ./internal/ui/telegram and read it fail first with the command name falling through to the prompt path.
  Measured 2026-11-19: Red, before the listing existed, the test naming the entry point failed to build: vet: internal/ui/telegram/file_listing_test.go:121:21: b.fileKeys undefined (type *Bot has no field or method fileKeys) and the same at 136:16, then FAIL github.com/brom/pibot/internal/ui/telegram [build failed]. (The run before that one failed on a helper my own test file had not defined yet, vet: file_listing_test.go:103:11: undefined: callbackKey.) Green: TestFileListingNamesEveryEntryAndCarriesItsSize, TestFileListingKeysResolveBack and TestFileListingKeysFitTheTransport each printed PASS, go test -count=1 ./internal/ui/telegram is ok, and go test -count=1 ./... twice over printed 11 ok and no FAIL line. What each failure would catch: the first test fails if the listing drops an entry, leaves a file's size out, or hands the callback_data to an entry the file-key mapping never named; the second fails if the mapping invents a path for a key it never handed out, which is how a crafted callback payload would otherwise reach any file on the machine; the third fails if a file control's callback_data grows past the 64 bytes the transport states (telegram.CallbackDataMaxBytes). What this row touched: the command-name guard internal/telegram/commands_test.go now names /files with the reason it is offered; the two menu-composition tests (bridge_menu_test.go, menu_refusal_test.go) count the contextual set as 14 commands rather than 13, and the screen inventory maps SendFileListing to the identity "file-listing" the centre's ScreenIDs now names; the declared session set in internal/telegram/commands.go carries /files, and the bridge dispatches it as its own command rather than handing it to a run. What waits on the next row: the listing is answered, but a press on a file control is not yet answered (row 3.1), and a chat working in no project still gets a transport failure rather than the fact (row 2.3).

- [ ] 2.2 Continue a listing that one message cannot carry into a further listing, so no entry of the directory is dropped.
  Verify: Verify: a fixture directory holding more entries than one keyboard carries is answered by listings whose entries together cover every entry it holds; read it fail first at the count of entries the first listing dropped.

- [ ] 2.3 Answer a chat that works in no project with that fact instead of a listing, and offer it no controls.
  Verify: Verify: the file command sent by a chat with no recorded project answers that there is no project directory to list and carries no buttons; read it fail first where the empty directory string is listed as a root.

## 3. A press brings the file to the reader

- [ ] 3.1 Send the file a file control names as a document carrying that file's own name, and record the send in the journal.
  Verify: Verify: driving the callback that the control arrives as leaves one sendDocument on the fake transport with the file's own name as its filename, and a journal line naming the file and its size; read it fail first with the press refused as a key never issued.

- [ ] 3.2 Refuse a file above the transport's send budget before any upload is attempted, naming the file's size and the budget.
  Verify: Verify: a fixture file one byte over the budget leaves no send at all on the fake transport, and the reader's answer carries both numbers with the journal recording the refusal; read it fail first where the transport records an attempted send.

- [ ] 3.3 Hold a send inside the project directory the chat works in, so a linked entry pointing out of it and a key replayed in another chat are both refused.
  Verify: Verify: a symlink pointing outside the fixture root is not offered as sendable and the journal names it, and a key issued while listing one chat's directory is refused when a second chat presses it; read both fail first, the entry offered and the foreign key resolving.

## 4. A document the reader sent lands in the project under its own name

- [ ] 4.1 Keep the name the sender wrote when the bridge downloads a document, instead of naming the downloaded file after its fileID.
  Verify: Verify: a document message carrying FileName keeps that name at the end of the temporary path it is downloaded to; read it fail first where the path is built from the fileID and the mime type with an underscore between them (bot.go:3997-4001).

- [ ] 4.2 Offer the reader a control under his own document that writes the downloaded bytes into the chat's project directory under the sender's name.
  Verify: Verify: pressing that control leaves the bytes in the project directory under the sender's name and tells the chat which directory took them; a second press with a file of that name standing refuses and names the taken name; a press whose download failed refuses with that reason. Read all three fail first, where a document message carries no control at all.

- [ ] 4.3 Take the sender's name as one file name, and refuse a name that resolves to nothing usable.
  Verify: Verify: the names a/b.txt, .., . and the empty string land as b.txt or are refused with their reason, and never as a path joined into the project directory; read it fail first where a/b.txt is joined as written.

## 5. An attachment the transport cannot carry names itself

- [ ] 5.1 Name a lost attachment to the reader and to the journal, and still hand the agent the attachments of that message that did download.
  Verify: Verify: a fake transport failing one fileID and succeeding on another leaves the agent prompt holding the one that downloaded while the chat names the lost attachment and its reason; read it fail first on the silent return nil, nil at bot.go:4005-4006 that drops both.

- [ ] 5.2 Treat a download the transport answers with no path as a lost attachment, not as a success that hands the agent a path to no file.
  Verify: Verify: an empty file path from getFile is reported to the reader as a lost attachment and reaches the agent as nothing; read it fail first where DownloadFile returns nil at client.go:445-447 and the agent is handed the path anyway.

- [ ] 5.3 Turn the bridge's own read cap into a named incompleteness instead of a file that silently stops short.
  Verify: Verify: a body longer than the read cap is named as incomplete to the reader and to the journal, and is not offered to the agent as a whole file; read it fail first where the truncated bytes are written as though they were the whole document (client.go:458-467).

## 6. Integration check before the archive

- [ ] 6.1 Check the change as a whole: strict validation of its artifacts and the repository's own suite.
  Verify: Verify: openspec validate --strict on this change answers valid, and go test ./... prints its package counts; the evidence quotes both numbers taken from those runs.

## Workflow follow-up

- Archive the change on the reader's named word; the archive writes these six requirements into openspec/specs/telegram-bridge/spec.md.
- The agent-side half (a tool that pushes a file into the chat) and the local Bot API server are separate changes, named in design.md decision 7.
