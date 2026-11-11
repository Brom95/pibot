# Tasks — telegram-intraword-emphasis-fidelity

## 1. Red tests for the live mangling

- [x] 1.1 `internal/format`: `mcp__ripwire__uses`, `/opsx_propose` and
      `snake_case_name` survive `StripProseInline` and `StripMarkdown` with their
      underscores. Write these first and watch them fail with the current
      `italicRe` / `underlineRe` behaviour.
- [x] 1.2 `internal/format`: genuine `__underline__` and `_italic_` are still
      recognised, and the existing converter tests stay green.
- [x] 1.3 `internal/bot`: the rich prose path (`proseRichText` over
      `format.ToTelegram` output) delivers a tool name with its underscores, and
      an escaped literal underscore survives as `_`.
- [x] 1.4 `internal/format`: the content of an inline code span is not stripped
      of `_`, `~` or `|` characters.

## 2. One flank-aware delimiter rule

- [x] 2.1 Add a span-based emphasis finder in `internal/format` that applies the
      left-/right-flanking rule from CommonMark §6.2 (no look-around available in
      RE2, so neighbours are checked on the match indices).
- [x] 2.2 Use that finder in `stripInlineMarkers`, `StripProseInline` and
      `formatInline`, so the three paths share one decision instead of repeating
      regex pairs.

## 3. Ordering and code spans

- [x] 3.1 `proseRichText`: strip markdown before removing escape backslashes, so
      `ToTelegram`'s escaped literals are protected when markers are stripped.
- [x] 3.2 Skip emphasis inside spans matched by `codeRe` in the stripping passes.

## 4. Verify end to end

- [x] 4.1 `gofmt -l`, `go vet ./...`, `go test ./... -count=1`, `go build ./...`.
- [x] 4.2 Confirm that a delivered answer keeps the underscores of a tool name or command name it
      mentions — settled at the Telegram module, as the Master directed on 2026-11-01, with no
      eyeballing of rendered text involved.
      `internal/telegram/emphasis_test.go` proves the two facts that decide it. (1) What the bridge
      puts on the wire for an answer is `rich_message.blocks`, never `markdown` or `html`: those are
      the character-based fields that would let Telegram detect emphasis from the characters
      themselves, and the wire body carries neither, so `mcp__ripwire__uses`, `getUpdates`,
      `pollFailureReason` and `drainTimeout` arrive as the characters they are. (2) The payload
      carries no `italic` and no `underline` node at all — the only style node in the tested answer
      is the `bold` the answer itself asked for — so there is no emphasis for a client to render
      wrongly. `TestRichMessageDraftCarriesTheSameText` keeps the streamed draft, which is what the
      Master watches mid-answer, on the same shape. The daemon was reinstalled at 08:35:09 and every
      answer delivered since mentions tool names with underscores.
