package telegram

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// Minimal Telegram Bot API types required by the pibot bridge.

type TelegramUser struct {
	ID        int64  `json:"id"`
	IsBot     bool   `json:"is_bot"`
	FirstName string `json:"first_name"`
	Username  string `json:"username"`
}

type TelegramChat struct {
	ID       int64  `json:"id"`
	Type     string `json:"type"`
	Title    string `json:"title"`
	Username string `json:"username"`
}

type TelegramMessageEntity struct {
	Type   string `json:"type"`
	UserID int64  `json:"user_id"`
	Offset int    `json:"offset"`
	Length int    `json:"length"`
}

type TelegramPhotoSize struct {
	FileID       string             `json:"file_id"`
	Width        int64              `json:"width"`
	Height       int64              `json:"height"`
	FileUniqueID string             `json:"file_unique_id"`
	Thumb        *TelegramPhotoSize `json:"thumb"`
}

type TelegramDocument struct {
	FileID   string `json:"file_id"`
	FileName string `json:"file_name"`
	MimeType string `json:"mime_type"`
	FileSize int64  `json:"file_size"`
}

type TelegramMessage struct {
	ID             int64                   `json:"message_id"`
	From           *TelegramUser           `json:"from"`
	Chat           TelegramChat            `json:"chat"`
	Date           int64                   `json:"date"`
	Text           string                  `json:"text"`
	Caption        string                  `json:"caption"`
	Entities       []TelegramMessageEntity `json:"entities"`
	Photo          []TelegramPhotoSize     `json:"photo"`
	Document       *TelegramDocument       `json:"document"`
	ReplyToMessage *TelegramMessage        `json:"reply_to_message"`
}

type TelegramCallbackQuery struct {
	ID      string           `json:"id"`
	From    *TelegramUser    `json:"from"`
	Chat    TelegramChat     `json:"chat"`
	Message *TelegramMessage `json:"message"`
	Data    string           `json:"data"`
}

type TelegramUpdate struct {
	UpdateID      int64                  `json:"update_id"`
	Message       *TelegramMessage       `json:"message"`
	EditedMessage *TelegramMessage       `json:"edited_message"`
	ChannelPost   *TelegramMessage       `json:"channel_post"`
	Callback      *TelegramCallbackQuery `json:"callback_query"`
	// StoppedGeneration carries the Bot API update emitted when the user presses
	// the stop button shown on a streamed rich message draft.
	StoppedGeneration *MessageGenerationStopped `json:"stopped_message_generation"`
}

// MessageGenerationStopped describes the update about a user asking the bot to
// stop the generation of a message. Draft ids are chosen by the bot, so the
// draft id maps the stop request back to the run that owns the draft even when
// the reported chat identity is unusable.
type MessageGenerationStopped struct {
	Chat            TelegramChat `json:"chat"`
	DraftID         int64        `json:"draft_id"`
	MessageThreadID int64        `json:"message_thread_id"`
}

// UnmarshalJSON decodes the update body. The Bot API reference implementations
// disagree on how draft_id is serialized - one emits a JSON number, another the
// same value as a decimal string - so both forms must land on one identifier.
func (m *MessageGenerationStopped) UnmarshalJSON(data []byte) error {
	type shadow struct {
		Chat            TelegramChat `json:"chat"`
		DraftID         any          `json:"draft_id"`
		MessageThreadID any          `json:"message_thread_id"`
	}
	var raw shadow
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	draftID, err := flexibleInt64(raw.DraftID)
	if err != nil {
		return fmt.Errorf("stopped_message_generation: %w", err)
	}
	threadID, err := flexibleInt64(raw.MessageThreadID)
	if err != nil {
		return fmt.Errorf("stopped_message_generation: %w", err)
	}
	m.Chat = raw.Chat
	m.DraftID = draftID
	m.MessageThreadID = threadID
	return nil
}

// flexibleInt64 reads an integer that may arrive as a JSON number, a quoted
// decimal string, or not at all.
func flexibleInt64(v any) (int64, error) {
	switch t := v.(type) {
	case nil:
		return 0, nil
	case float64:
		return int64(t), nil
	case json.Number:
		return strconv.ParseInt(t.String(), 10, 64)
	case string:
		if t == "" {
			return 0, nil
		}
		return strconv.ParseInt(t, 10, 64)
	default:
		return 0, fmt.Errorf("unexpected integer encoding %T", v)
	}
}

type TelegramError struct {
	OK          bool            `json:"ok"`
	ErrorCode   int             `json:"error_code"`
	Description string          `json:"description"`
	Result      *map[string]any `json:"result"`
}

// Rich message support (Telegram Bot API rich message formatting options).

// RichText returns the wire representation of rich formatted text. Plain text is
// passed through as a plain string; structured values wrap nested content.
func RichText(text string) any { return text }

// RichTextObject wraps nested rich content into a structured rich text object.
func RichTextObject(t string, text any) map[string]any {
	m := map[string]any{"type": t}
	if text != nil {
		m["text"] = text
	}
	return m
}

// RichBlock constructors return wire representations of rich blocks.

func RichBlockParagraph(text any) map[string]any {
	return map[string]any{"type": "paragraph", "text": text}
}

func RichBlockHeading(size int, text any) map[string]any {
	return map[string]any{"type": "heading", "size": size, "text": text}
}

func RichBlockPreformatted(language string, text any) map[string]any {
	return map[string]any{"type": "pre", "language": language, "text": text}
}

func RichBlockFooter(text any) map[string]any {
	return map[string]any{"type": "footer", "text": text}
}

func RichBlockDivider() map[string]any {
	return map[string]any{"type": "divider"}
}

func RichBlockMathematicalExpression(expression string) map[string]any {
	return map[string]any{"type": "mathematical_expression", "expression": expression}
}

func RichBlockAnchor(name string) map[string]any {
	return map[string]any{"type": "anchor", "name": name}
}

func RichBlockList(items []any) map[string]any {
	return map[string]any{"type": "list", "items": items}
}

func RichBlockBlockQuotation(blocks []any, credit any) map[string]any {
	m := map[string]any{"type": "blockquote", "blocks": blocks}
	if credit != nil {
		m["credit"] = credit
	}
	return m
}

func RichBlockExpandableBlockQuotation(text any, credit any) map[string]any {
	m := map[string]any{"type": "expandable_blockquote", "text": text}
	if credit != nil {
		m["credit"] = credit
	}
	return m
}

func RichBlockPullQuotation(text any, credit any) map[string]any {
	m := map[string]any{"type": "pullquote", "text": text}
	if credit != nil {
		m["credit"] = credit
	}
	return m
}

// RichBlockTable builds a native rich table block (InputRichBlockTable): cells
// is an array of rows, each row an array of RichBlockTableCell entries. A
// cell carrying is_header=true renders as a header cell.
func RichBlockTable(cells [][]any) map[string]any {
	return map[string]any{"type": "table", "cells": cells}
}

// InputRichMessage describes a rich message to be sent.
type InputRichMessageMedia struct {
	ID    string         `json:"id"`
	Media map[string]any `json:"media"`
}

type InputRichMessage struct {
	Blocks              []map[string]any        `json:"blocks,omitempty"`
	Markdown            string                  `json:"markdown,omitempty"`
	HTML                string                  `json:"html,omitempty"`
	Media               []InputRichMessageMedia `json:"media,omitempty"`
	IsRTL               bool                    `json:"is_rtl,omitempty"`
	SkipEntityDetection bool                    `json:"skip_entity_detection,omitempty"`
}

func (m *InputRichMessage) ToMap() map[string]any {
	out := map[string]any{}
	if len(m.Blocks) > 0 {
		out["blocks"] = m.Blocks
	}
	if m.Markdown != "" {
		out["markdown"] = m.Markdown
	}
	if m.HTML != "" {
		out["html"] = m.HTML
	}
	if len(m.Media) > 0 {
		media := make([]map[string]any, 0, len(m.Media))
		for _, mm := range m.Media {
			media = append(media, map[string]any{"id": mm.ID, "media": mm.Media})
		}
		out["media"] = media
	}
	if m.IsRTL {
		out["is_rtl"] = true
	}
	if m.SkipEntityDetection {
		out["skip_entity_detection"] = true
	}
	return out
}

func NewInputRichMessage(blocks ...map[string]any) *InputRichMessage {
	return &InputRichMessage{Blocks: blocks}
}

func NewRichMessage(markdown string) *InputRichMessage {
	return &InputRichMessage{Markdown: markdown}
}

func NewRichMessageHTML(html string) *InputRichMessage {
	return &InputRichMessage{HTML: html}
}

func TelegramMessageFromMap(m map[string]any) *TelegramMessage {
	msg := &TelegramMessage{}
	if v, ok := m["message_id"].(float64); ok {
		msg.ID = int64(v)
	}
	if v, ok := m["from"].(map[string]any); ok {
		u := &TelegramUser{}
		if id, ok := v["id"].(float64); ok {
			u.ID = int64(id)
		}
		if s, ok := v["is_bot"].(bool); ok {
			u.IsBot = s
		}
		if s, ok := v["first_name"].(string); ok {
			u.FirstName = s
		}
		if s, ok := v["username"].(string); ok {
			u.Username = s
		}
		msg.From = u
	}
	if c, ok := m["chat"].(map[string]any); ok {
		ch := TelegramChat{}
		if id, ok := c["id"].(float64); ok {
			ch.ID = int64(id)
		}
		if t, ok := c["type"].(string); ok {
			ch.Type = t
		}
		if t, ok := c["title"].(string); ok {
			ch.Title = t
		}
		if u, ok := c["username"].(string); ok {
			ch.Username = u
		}
		msg.Chat = ch
	}
	if v, ok := m["date"].(float64); ok {
		msg.Date = int64(v)
	}
	if s, ok := m["text"].(string); ok {
		msg.Text = s
	}
	if s, ok := m["caption"].(string); ok {
		msg.Caption = s
	}
	if arr, ok := m["entities"].([]any); ok {
		for _, item := range arr {
			im, ok := item.(map[string]any)
			if !ok {
				continue
			}
			e := TelegramMessageEntity{}
			if t, ok := im["type"].(string); ok {
				e.Type = t
			}
			if v, ok := im["user_id"].(float64); ok {
				e.UserID = int64(v)
			}
			if v, ok := im["offset"].(float64); ok {
				e.Offset = int(v)
			}
			if v, ok := im["length"].(float64); ok {
				e.Length = int(v)
			}
			msg.Entities = append(msg.Entities, e)
		}
	}
	if arr, ok := m["photo"].([]any); ok {
		for _, item := range arr {
			im, ok := item.(map[string]any)
			if !ok {
				continue
			}
			p := TelegramPhotoSize{}
			if fid, ok := im["file_id"].(string); ok {
				p.FileID = fid
			}
			if w, ok := im["width"].(float64); ok {
				p.Width = int64(w)
			}
			if h, ok := im["height"].(float64); ok {
				p.Height = int64(h)
			}
			if uf, ok := im["file_unique_id"].(string); ok {
				p.FileUniqueID = uf
			}
			msg.Photo = append(msg.Photo, p)
			if p.Thumb != nil {
				// no-op
			}
		}
	}
	if d, ok := m["document"].(map[string]any); ok {
		doc := TelegramDocument{}
		if fid, ok := d["file_id"].(string); ok {
			doc.FileID = fid
		}
		if fn, ok := d["file_name"].(string); ok {
			doc.FileName = fn
		}
		if mt, ok := d["mime_type"].(string); ok {
			doc.MimeType = mt
		}
		if sz, ok := d["file_size"].(float64); ok {
			doc.FileSize = int64(sz)
		}
		msg.Document = &doc
	}
	if rt, ok := m["reply_to_message"].(map[string]any); ok {
		msg.ReplyToMessage = TelegramMessageFromMap(rt)
	}
	return msg
}
func TelegramCallbackQueryFromMap(m map[string]any) *TelegramCallbackQuery {
	cb := &TelegramCallbackQuery{}
	if v, ok := m["id"].(string); ok {
		cb.ID = v
	}
	if v, ok := m["from"].(map[string]any); ok {
		u := &TelegramUser{}
		if id, ok := v["id"].(float64); ok {
			u.ID = int64(id)
		}
		if b, ok := v["is_bot"].(bool); ok {
			u.IsBot = b
		}
		if fn, ok := v["first_name"].(string); ok {
			u.FirstName = fn
		}
		if un, ok := v["username"].(string); ok {
			u.Username = un
		}
		cb.From = u
	}
	if c, ok := m["chat"].(map[string]any); ok {
		ch := TelegramChat{}
		if id, ok := c["id"].(float64); ok {
			ch.ID = int64(id)
		}
		if t, ok := c["type"].(string); ok {
			ch.Type = t
		}
		if t, ok := c["title"].(string); ok {
			ch.Title = t
		}
		if un, ok := c["username"].(string); ok {
			ch.Username = un
		}
		cb.Chat = ch
	}
	if msg, ok := m["message"].(map[string]any); ok {
		cb.Message = TelegramMessageFromMap(msg)
	}
	if d, ok := m["data"].(string); ok {
		cb.Data = d
	}
	return cb
}
