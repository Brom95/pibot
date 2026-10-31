# Design

## Context

Menus currently use `EditMessageTextWithMarkup` with `InlineKeyboardMarkup`. The streaming messages now use `sendRichMessage` with rich blocks. Telegram API 10.1+ supports rich-text buttons.

## Goals / Non-Goals

**Goals:**
- Render menus with rich-text buttons via the rich-button API.

**Non-Goals:**
- Migrate non-menu message replies (ephemeral, polls) in this change.

## Decisions

- **Use sendRichMessage with buttons**: Build `InputRichMessage` with blocks and rich-button content.
- **Render menu text as paragraph blocks**: Use `richBlocksFromMarkdown` for menu prose.

## Risks / Trade-offs

- **Button compatibility**: Legacy `InlineKeyboardMarkup` is not compatible with `rich_message`; menus must switch fully to rich buttons. (Note: Telegram does not support callback buttons inside rich-message blocks, so inline keyboard `reply_markup` is used instead.)

## Additional Enhancements

1. **Button Styling**: Apply visual styles (`style: "primary"`) to inline keyboard buttons so navigation buttons look consistent and stand out.
2. **Dynamic Button Labels**: Make buttons context-aware — e.g., "New session in *[current project]*" or showing the active project name instead of generic text.
3. **Rich Menu Formatting**: Enhance start menu text with proper rich formatting: H2 headings for sections, bold for commands, and lists for clarity.
4. **Empty-State Messages**: When a project has 0 sessions or 0 projects, show a friendly message with the appropriate action button instead of an empty list.
5. **Menu Text Caching**: Cache parsed rich blocks per chat/project to speed up repeated `editToStartMenu` / `editToProjectList` edits (avoid re-parsing goldmark on every callback).
