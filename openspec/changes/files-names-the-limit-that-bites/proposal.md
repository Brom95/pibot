# Proposal

## Why

The reader's word (item F2 of 2026-11-23): /files does not let anything through. The feature is not missing - it is
guarded by four Go test files today (internal/ui/telegram/file_listing_test.go, file_listing_no_project_test.go,
file_send_test.go, file_send_containment_test.go, measured 2026-11-26) - so what he meets is a limit or an error
path that stays silent, and the repository cannot currently say which.

## What Changes

- The path a file takes out of the bridge is measured: the listing depth, the containment rule, the bridge's own size
  ceiling and Telegram's, and what each of them answers when it refuses.
- A refusal that bites names itself to the reader: which limit, on which file, and what he can do instead.
- Where a file cannot travel as it is, the alternative is chosen from the measurement - split it, archive it, or hand
  its path to a tool instead of into the chat.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `telegram-bridge`: the file listing and file sending requirements gain the refusal a reader can read - which limit
  bit, and what the alternative is.

## Impact

- internal/ui/telegram (the file listing screens, the sending path), internal/telegram (the transport limits).
- The four test files named above: the cases that must fail for the reason the change names.