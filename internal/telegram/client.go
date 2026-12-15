package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const DefaultAPIBase = "https://api.telegram.org"

type Client struct {
	token   string
	apiBase string
	http    *http.Client
}

func New(token string) *Client {
	return &Client{
		token:   token,
		apiBase: DefaultAPIBase,
		http:    &http.Client{Timeout: 90 * time.Second},
	}
}

// NewWithBase returns a client pointed at an arbitrary Bot API base URL,
// primarily for tests.
func NewWithBase(token string, apiBase string) *Client {
	return &Client{
		token:   token,
		apiBase: apiBase,
		http:    &http.Client{Timeout: 90 * time.Second},
	}
}

// Transport is the transport adapter boundary used by the telegram bridge.
// The concrete *Client implements it; future transports (web, console) implement
// the same interface behind the bridge.
type Transport interface {
	DeleteWebhook(ctx context.Context, dropPendingUpdates bool) error
	GetUpdates(ctx context.Context, offset int64, limit int, timeoutSec int, allowedUpdates []string) ([]TelegramUpdate, error)
	SendMessage(ctx context.Context, chatID int64, text string, parseMode string, disableNotification bool, replyTo int64) (any, error)
	SendMessageWithMarkup(ctx context.Context, chatID int64, text string, parseMode string, disableNotification bool, replyMarkup map[string]any) (any, error)
	// SendRichMessage sends a rich message; replyTo names the Telegram message this one answers, and 0 names
	// none. The reply is a sibling of rich_message in Telegram's body, not a key inside it, so it travels as its
	// own argument (answers-reply-to-the-readers-message).
	SendRichMessage(ctx context.Context, chatID int64, richMessage map[string]any, disableNotification bool, replyMarkup map[string]any, replyTo int64) (any, error)
	SendRichMessageDraft(ctx context.Context, chatID int64, draftID int64, richMessage map[string]any, canStop bool) (any, error)
	EditMessageTextRich(ctx context.Context, chatID int64, messageID int64, richMessage map[string]any, replyMarkup map[string]any) error
	EditMessageTextWithMarkup(ctx context.Context, chatID int64, messageID int64, text string, parseMode string, replyMarkup map[string]any) error
	DownloadFile(ctx context.Context, fileID string, destPath string) error
	// SendDocumentFromPath uploads a file the bridge was shown as a document carrying that file's own name.
	// The bridge asks through the seam and never through the concrete client, so one owner still speaks to the
	// Bot API (decision 3 of files-travel-between-the-chat-and-the-project). The size check belongs to the
	// caller, which holds the file against telegram.DocumentSendMaxBytes before attempting the upload; the
	// client itself sends whatever it is given.
	SendDocumentFromPath(ctx context.Context, chatID int64, path string, filename string, mimeType string, caption string) error
	AnswerCallbackQuery(ctx context.Context, callbackID string) error
	SetMyCommands(ctx context.Context, scope CommandScope, commands []Command) error
	SendChatAction(ctx context.Context, chatID int64, action string) error
	// UploadPhoto uploads image bytes as a photo and answers the file_id the upload produced with the
	// message_id that carried it (row 1.3). DeleteMessage removes a message, so an upload made only to
	// earn a file_id can be taken down again (row 1.4).
	UploadPhoto(ctx context.Context, chatID int64, data []byte, filename string, mimeType string, caption string, disableNotification bool) (string, int64, error)
	DeleteMessage(ctx context.Context, chatID int64, messageID int64) error
}

var _ Transport = (*Client)(nil)

func (c *Client) Call(ctx context.Context, method string, body map[string]any, files map[string]map[string]any) (any, error) {
	var result any
	var err error
	for attempt := 0; ; attempt++ {
		result, err = func() (any, error) {
			parsed, callErr := c.callEnvelope(ctx, method, body, files)
			if callErr != nil {
				return nil, callErr
			}
			res, _ := parsed["result"].(any)
			return res, nil
		}()
		if err == nil {
			return result, nil
		}
		// HTTP 429 (Too Many Requests): Telegram tells us how long to wait via
		// Retry-After; honor it instead of the fixed exponential backoff.
		if apiErr, ok := err.(*APIError); ok && apiErr.Code == http.StatusTooManyRequests && attempt < max429Retries {
			wait := retryAfter(apiErr.Description)
			if wait <= 0 {
				wait = time.Duration(1<<uint(attempt)) * time.Second
			}
			if wait > maxRetryAfter {
				wait = maxRetryAfter
			}
			log.Printf("telegram api 429 (method=%s): retry after %v", method, wait)
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(wait):
			}
			continue
		}
		// A failure Telegram produced is repeated only when its code says repeating it
		// can help; see retryableCode. A transport-side failure is always retried.
		if attempt >= maxCallRetries || ctx.Err() != nil || !retryableError(err) {
			return nil, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Duration(1<<uint(attempt)) * time.Second):
		}
	}
}

// APIError describes a non-ok Telegram API response.
type APIError struct {
	Method      string
	Code        int
	Description string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("telegram api error: method=%s ok=false error_code=%d description=%s", e.Method, e.Code, e.Description)
}

// IsMessageNotModified reports whether a transport failure is Telegram's answer that the message
// already sits in exactly the state the request asked for - content and reply markup identical to what
// the message holds. That answer is not something a reader has to be told about: the wanted state is
// already there, and saying the same word again at a chat that already has it is the daemon repeating
// itself. It is deliberately not the same as a message that cannot be found or an edit Telegram refused
// for another reason, both of which still deserve the fallback word.
func IsMessageNotModified(err error) bool {
	apiErr, ok := err.(*APIError)
	if !ok || apiErr.Code != http.StatusBadRequest {
		return false
	}
	return strings.Contains(apiErr.Description, "message is not modified")
}

// max429Retries bounds how many times a 429 is retried before giving up.
const max429Retries = 8

// maxRetryAfter caps a single Retry-After wait so a single bad response cannot
// stall a run indefinitely.
const maxRetryAfter = 30 * time.Minute

var retryAfterRe = regexp.MustCompile(`(?i)retry after (\d+)`)

// retryAfter parses the Retry-After delay Telegram reports in a 429 response
// description. It returns 0 when no delay is present.
func retryAfter(desc string) time.Duration {
	m := retryAfterRe.FindStringSubmatch(desc)
	if m == nil {
		return 0
	}
	secs, err := strconv.Atoi(m[1])
	if err != nil || secs <= 0 {
		return 0
	}
	return time.Duration(secs) * time.Second
}

// telegramErrorCode normalizes the error_code Telegram reports into an int,
// tolerating the JSON number kinds int64 and float64.
func telegramErrorCode(v any) int {
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	default:
		if s, ok := v.(string); ok {
			if i, err := strconv.Atoi(s); err == nil {
				return i
			}
		}
		return 0
	}
}

func (c *Client) callEnvelope(ctx context.Context, method string, body map[string]any, files map[string]map[string]any) (map[string]any, error) {
	var payload io.Reader
	// posted is the body this call hands the API, kept aside so the record of a call that worked can name
	// what went out and not only that something went out (row 6.19 of
	// openspec/changes/the-bridge-says-everything-in-english-and-says-less-on-a-restart).
	var posted []byte
	contentType := "application/json"
	if len(files) > 0 {
		var buf bytes.Buffer
		b := &multipartWriter{boundary: "pibotBoundary1234"}
		keys := make([]string, 0, len(body)+len(files))
		for k := range body {
			keys = append(keys, k)
		}
		for k := range files {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		first := true
		for _, k := range keys {
			if f, ok := files[k]; ok {
				if !first {
					fmt.Fprint(&buf, "\r\n")
				}
				first = false
				fmt.Fprintf(&buf, "--%s\r\nContent-Disposition: form-data; name=%q; filename=%q\r\nContent-Type: %s\r\n\r\n", b.boundary, k, f["filename"], f["contentType"])
				fdata, ok := f["data"].([]byte)
				if !ok {
					fdata = []byte(fmt.Sprintf("%v", f["data"]))
				}
				buf.Write(fdata)
			} else {
				if !first {
					fmt.Fprint(&buf, "\r\n")
				}
				first = false
				// The part carries no CRLF of its own: the CRLF that separates it from the next boundary is
				// written before that boundary. A part that ended in a CRLF of its own left one more CRLF in
				// the next part's value - a chat_id read as an empty field or as digits with a tail - and left
				// a stray CRLF at the end of every uploaded file body.
				fmt.Fprintf(&buf, "--%s\r\nContent-Disposition: form-data; name=%q\r\n\r\n%s", b.boundary, k, toStringMapValue(body, k))
			}
		}
		fmt.Fprintf(&buf, "\r\n--%s--\r\n", b.boundary)
		payload = &buf
		posted = buf.Bytes()
		contentType = "multipart/form-data; boundary=" + b.boundary
	} else {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		payload = bytes.NewReader(data)
		posted = data
	}
	url := fmt.Sprintf("%s/bot%s/%s", c.apiBase, c.token, method)
	req, err := http.NewRequestWithContext(ctx, "POST", url, payload)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", contentType)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	respData, err := io.ReadAll(io.LimitReader(resp.Body, 20*1024*1024))
	if err != nil {
		return nil, err
	}
	var parsed map[string]any
	if err := json.Unmarshal(respData, &parsed); err != nil {
		return nil, err
	}
	if ok, _ := parsed["ok"].(bool); !ok {
		apiErr := &APIError{
			Method:      method,
			Code:        telegramErrorCode(parsed["error_code"]),
			Description: fmt.Sprintf("%v", parsed["description"]),
		}
		log.Printf("pibot: telegram call failed: method=%s status=%d answer=%d bytes ok=%v error_code=%v description=%v", method, resp.StatusCode, len(respData), ok, parsed["error_code"], parsed["description"])
		return nil, apiErr
	}
	log.Printf("pibot: telegram call ok: method=%s status=%d answer=%d bytes sent=%d sha=%s", method, resp.StatusCode, len(respData), len(posted), postedSha(posted))
	return parsed, nil
}

// toStringMapValue writes one body field as the text the multipart call posts it under. A field the writer
// cannot name leaves the call without it, so every type the Bot API takes arrives here: the chat id is an
// int64, and a chat id that leaves the field empty is a chat Telegram answers "chat not found" to. Numbers
// are written as plain digits - %v over a large float64 would name it in scientific notation, which the API
// does not read as an id - and any other value goes as its JSON, the shape the API parses structured
// fields in.
func toStringMapValue(body map[string]any, key string) string {
	v, ok := body[key]
	if !ok {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	if m, ok := v.(map[string]any); ok {
		if s, ok := m["file_id"].(string); ok {
			return s
		}
	}
	switch t := v.(type) {
	case int:
		return strconv.Itoa(t)
	case int64:
		return strconv.FormatInt(t, 10)
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(t)
	}
	if data, err := json.Marshal(v); err == nil {
		return string(data)
	}
	return ""
}

func (c *Client) GetMe(ctx context.Context) (any, error) {
	return c.Call(ctx, "getMe", map[string]any{}, nil)
}

func (c *Client) DeleteWebhook(ctx context.Context, dropPendingUpdates bool) error {
	_, err := c.Call(ctx, "deleteWebhook", map[string]any{"drop_pending_updates": dropPendingUpdates}, nil)
	return err
}

// Command describes a single bot command shown in the Telegram menu.
type Command struct {
	Command     string
	Description string
}

// SetMyCommands registers the bot's command list with Telegram via the
// setMyCommands API so the menu button shows the working command list. It
// returns an error when the registration fails.
// SetMyCommands registers a command list in one scope. The scope is a required argument rather than a
// defaulting one: the default scope is the last thing a chat reads, so a caller that meant a wider scope and
// said nothing would register a menu the reader never sees and be told it succeeded.
func (c *Client) SetMyCommands(ctx context.Context, scope CommandScope, commands []Command) error {
	if refusal := scopeRefusal(scope); refusal != "" {
		return errors.New(refusal)
	}
	list := make([]map[string]any, 0, len(commands))
	for _, cmd := range commands {
		// BotCommand names the command "command"; a payload that uses another
		// key is rejected outright ("can't parse BotCommand: Can't find field
		// \"command\"") and the whole menu registration is discarded.
		list = append(list, map[string]any{"command": cmd.Command, "description": cmd.Description})
	}
	body := map[string]any{"commands": list, "scope": map[string]any{"type": string(scope)}}
	_, err := c.Call(ctx, "setMyCommands", body, nil)
	return err
}

func (c *Client) SendChatAction(ctx context.Context, chatID int64, action string) error {
	_, err := c.Call(ctx, "sendChatAction", map[string]any{"chat_id": chatID, "action": action}, nil)
	return err
}

func (c *Client) SendMessage(ctx context.Context, chatID int64, text string, parseMode string, disableNotification bool, replyTo int64) (any, error) {
	body := map[string]any{"chat_id": chatID, "text": text}
	if replyTo != 0 {
		body["reply_parameters"] = map[string]any{"message_id": replyTo}
	}
	if parseMode != "" {
		body["parse_mode"] = parseMode
	}
	if disableNotification {
		body["disable_notification"] = true
	}
	return c.Call(ctx, "sendMessage", body, nil)
}

// SendRichMessage sends a rich formatted message via the sendRichMessage.Method.
// The richMessage argument is the bare InputRichMessage content (blocks).
func (c *Client) SendRichMessage(ctx context.Context, chatID int64, richMessage map[string]any, disableNotification bool, replyMarkup map[string]any, replyTo int64) (any, error) {
	body := map[string]any{"chat_id": chatID, "rich_message": richMessage}
	if replyTo != 0 {
		// Telegram reads the reply as its own parameter, alongside rich_message
		// (reference/telegram/core_telegram_org_bots_api_methods_sendrichmessage.md).
		body["reply_parameters"] = map[string]any{"message_id": replyTo}
	}
	if disableNotification {
		body["disable_notification"] = true
	}
	if replyMarkup != nil {
		body["reply_markup"] = replyMarkup
	}
	return c.Call(ctx, "sendRichMessage", body, nil)
}

// SendRichMessageDraft streams a partial rich message via the sendRichMessageDraft method.
// The richMessage argument is the bare InputRichMessage content (blocks).
func (c *Client) SendRichMessageDraft(ctx context.Context, chatID int64, draftID int64, richMessage map[string]any, canStop bool) (any, error) {
	body := map[string]any{"chat_id": chatID, "draft_id": draftID, "rich_message": richMessage}
	if canStop {
		body["can_stop"] = true
	}
	return c.Call(ctx, "sendRichMessageDraft", body, nil)
}

// SendMessageWithMarkup sends a text message with inline reply markup.
func (c *Client) SendMessageWithMarkup(ctx context.Context, chatID int64, text string, parseMode string, disableNotification bool, replyMarkup map[string]any) (any, error) {
	body := map[string]any{"chat_id": chatID, "text": text}
	if parseMode != "" {
		body["parse_mode"] = parseMode
	}
	if disableNotification {
		body["disable_notification"] = true
	}
	if replyMarkup != nil {
		body["reply_markup"] = replyMarkup
	}
	return c.Call(ctx, "sendMessage", body, nil)
}

// EditMessageTextWithMarkup edits a message text with optional inline markup.
func (c *Client) EditMessageTextWithMarkup(ctx context.Context, chatID int64, messageID int64, text string, parseMode string, replyMarkup map[string]any) error {
	body := map[string]any{"chat_id": chatID, "message_id": messageID, "text": text}
	if parseMode != "" {
		body["parse_mode"] = parseMode
	}
	if replyMarkup != nil {
		body["reply_markup"] = replyMarkup
	}
	_, err := c.Call(ctx, "editMessageText", body, nil)
	return err
}

// AnswerCallbackQuery acknowledges an inline keyboard callback query.
func (c *Client) AnswerCallbackQuery(ctx context.Context, callbackID string) error {
	body := map[string]any{"callback_query_id": callbackID}
	_, err := c.Call(ctx, "answerCallbackQuery", body, nil)
	return err
}

func (c *Client) EditMessageText(ctx context.Context, chatID int64, messageID int64, text string, parseMode string) error {
	body := map[string]any{"chat_id": chatID, "message_id": messageID, "text": text}
	if parseMode != "" {
		body["parse_mode"] = parseMode
	}
	_, err := c.Call(ctx, "editMessageText", body, nil)
	return err
}

// EditMessageTextRich edits a message with rich content via the editMessageText method using rich_message.
func (c *Client) EditMessageTextRich(ctx context.Context, chatID int64, messageID int64, richMessage map[string]any, replyMarkup map[string]any) error {
	body := map[string]any{"chat_id": chatID, "message_id": messageID, "rich_message": richMessage}
	if replyMarkup != nil {
		body["reply_markup"] = replyMarkup
	}
	_, err := c.Call(ctx, "editMessageText", body, nil)
	return err
}

func (c *Client) GetFile(ctx context.Context, fileID string) (any, error) {
	return c.Call(ctx, "getFile", map[string]any{"file_id": fileID}, nil)
}

// GetFilePath asks which file the Bot API would serve for a fileID. An answer that carries no path is an error,
// not an empty success (row 5.2 of files-travel-between-the-chat-and-the-project): a caller that reads it as
// success is handed a destination it was never written to, and passes that path on as though a file stood there.
// The error belongs here rather than at each call site, so every caller is told the same fact in the same words.
func (c *Client) GetFilePath(ctx context.Context, fileID string) (string, string, error) {
	res, err := c.GetFile(ctx, fileID)
	if err != nil {
		return "", "", err
	}
	resMap, ok := res.(map[string]any)
	if !ok {
		return "", "", fmt.Errorf("telegram getFile answered no file path for file_id %q: the result is not an object", fileID)
	}
	path, _ := resMap["file_path"].(string)
	if path == "" {
		return "", "", fmt.Errorf("telegram getFile answered no file path for file_id %q", fileID)
	}
	mimeType := ""
	if m, ok := resMap["mime_type"].(string); ok {
		mimeType = m
	}
	return path, mimeType, nil
}

// downloadReadMargin is the slack the bridge puts over Telegram's own download budget before it stops reading a
// file body. Telegram states the budget (FileDownloadMaxBytes, 20 MB) and refuses a larger file at getFile, so a
// body past it is not a reader who sent something big: it is a server whose own budget differs, or a body that
// ran past its announced length. The margin is ours, which is why it sits here rather than in limits.go, and it is
// stated rather than measured. It replaces the 50 MiB the transport used to read without saying, which wrote the
// first 50 MiB of a longer body as a whole document (row 5.3 of files-travel-between-the-chat-and-the-project).
const downloadReadMargin = 4 * 1024 * 1024

func downloadReadLimit() int64 {
	return int64(FileDownloadMaxBytes) + downloadReadMargin
}

// DownloadFile brings the bytes of one fileID to destPath. It refuses rather than truncates: a body over the read
// limit, a read that stopped before its end, and a status that says no are each an error naming the file, and
// nothing is written to destPath for any of them. The status is answered before the body is read, so the body of a
// refusal is never mistaken for a short file. The file travels through the Bot API's file endpoint -
// /file/bot<token>/<file_path> - whose /file/ segment is part of the door: a download that skips it asks for a
// method that does not exist and is answered 404, which is how every photo and document was lost on 2026-12-14.
func (c *Client) DownloadFile(ctx context.Context, fileID string, destPath string) error {
	path, _, err := c.GetFilePath(ctx, fileID)
	if err != nil {
		return err
	}
	url := fmt.Sprintf("%s/file/bot%s/%s", c.apiBase, c.token, path)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("telegram file download for file_id %q: %w", fileID, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("telegram file download for file_id %q failed: status %d", fileID, resp.StatusCode)
	}
	// One byte past the limit is read on purpose: a body exactly at the limit and a body past it are different
	// facts, and reading only to the limit could not tell them apart.
	data, err := io.ReadAll(io.LimitReader(resp.Body, downloadReadLimit()+1))
	if err != nil {
		return fmt.Errorf("telegram file download for file_id %q stopped partway through the body: %w", fileID, err)
	}
	if int64(len(data)) > downloadReadLimit() {
		return fmt.Errorf("telegram file download for file_id %q gave a body longer than the read limit of %d bytes: what was read is not the whole file and is not written", fileID, downloadReadLimit())
	}
	if err := os.WriteFile(destPath, data, 0600); err != nil {
		return err
	}
	return nil
}

func (c *Client) SendPhotoByFileID(ctx context.Context, chatID int64, fileID string, caption string) error {
	body := map[string]any{"chat_id": chatID, "caption": caption, "photo": fileID}
	_, err := c.Call(ctx, "sendPhoto", body, nil)
	return err
}

func (c *Client) SendDocumentByFileID(ctx context.Context, chatID int64, fileID string, caption string) error {
	body := map[string]any{"chat_id": chatID, "caption": caption, "document": fileID}
	_, err := c.Call(ctx, "sendDocument", body, nil)
	return err
}

func (c *Client) SendPhotoFromPath(ctx context.Context, chatID int64, path string, filename string, mimeType string, caption string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	files := map[string]map[string]any{
		"photo": {"filename": filename, "contentType": mimeType, "data": data},
	}
	body := map[string]any{"chat_id": chatID, "caption": caption}
	_, err = c.Call(ctx, "sendPhoto", body, files)
	return err
}

// UploadPhoto uploads image bytes to Telegram as a photo and answers the file_id
// the upload produced with the message_id of the message that carried it. The
// upload posts the photo, so the caller handles the side effect (row 1.4); the
// file_id rides in a photo block's media (row 1.3).
func (c *Client) UploadPhoto(ctx context.Context, chatID int64, data []byte, filename string, mimeType string, caption string, disableNotification bool) (string, int64, error) {
	files := map[string]map[string]any{
		"photo": {"filename": filename, "contentType": mimeType, "data": data},
	}
	body := map[string]any{"chat_id": chatID, "caption": caption, "disable_notification": disableNotification}
	result, err := c.Call(ctx, "sendPhoto", body, files)
	if err != nil {
		return "", 0, err
	}
	msg, ok := result.(map[string]any)
	if !ok {
		return "", 0, fmt.Errorf("telegram sendPhoto answered an unexpected shape for the upload: %v", result)
	}
	photos, ok := msg["photo"].([]any)
	if !ok || len(photos) == 0 {
		return "", 0, fmt.Errorf("telegram sendPhoto answered no photo for the upload")
	}
	photo, ok := photos[0].(map[string]any)
	if !ok {
		return "", 0, fmt.Errorf("telegram sendPhoto answered an unexpected photo shape")
	}
	fileID, _ := photo["file_id"].(string)
	if fileID == "" {
		return "", 0, fmt.Errorf("telegram sendPhoto answered no file_id for the upload")
	}
	var messageID int64
	if mid, ok := msg["message_id"].(float64); ok {
		messageID = int64(mid)
	}
	return fileID, messageID, nil
}

// DeleteMessage removes a message the bridge sent, so an upload made only to earn
// a file_id can be taken down again (row 1.4).
func (c *Client) DeleteMessage(ctx context.Context, chatID int64, messageID int64) error {
	_, err := c.Call(ctx, "deleteMessage", map[string]any{"chat_id": chatID, "message_id": messageID}, nil)
	return err
}

func (c *Client) SendDocumentFromPath(ctx context.Context, chatID int64, path string, filename string, mimeType string, caption string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	files := map[string]map[string]any{
		"document": {"filename": filename, "contentType": mimeType, "data": data},
	}
	body := map[string]any{"chat_id": chatID, "caption": caption}
	_, err = c.Call(ctx, "sendDocument", body, files)
	return err
}

func (c *Client) GetUpdates(ctx context.Context, offset int64, limit int, timeoutSec int, allowedUpdates []string) ([]TelegramUpdate, error) {
	body := map[string]any{"offset": offset, "limit": limit, "timeout": timeoutSec}
	if len(allowedUpdates) > 0 {
		body["allowed_updates"] = allowedUpdates
	}
	parsed, err := c.callEnvelope(ctx, "getUpdates", body, nil)
	if err != nil {
		return nil, err
	}
	if okBool, _ := parsed["ok"].(bool); !okBool {
		return nil, fmt.Errorf("telegram api error: %v", parsed)
	}
	result, ok := parsed["result"].([]any)
	if !ok {
		return nil, fmt.Errorf("telegram api error: unexpected getUpdates response shape: %v", parsed)
	}
	var updates []TelegramUpdate
	for _, item := range result {
		u, ok := item.(map[string]any)
		if !ok {
			continue
		}
		upd := TelegramUpdate{}
		if v, ok := u["update_id"].(float64); ok {
			upd.UpdateID = int64(v)
		}
		if m, ok := u["message"].(map[string]any); ok {
			upd.Message = TelegramMessageFromMap(m)
		}
		if m, ok := u["edited_message"].(map[string]any); ok {
			upd.EditedMessage = TelegramMessageFromMap(m)
		}
		if m, ok := u["channel_post"].(map[string]any); ok {
			upd.ChannelPost = TelegramMessageFromMap(m)
		}
		if cb, ok := u["callback_query"].(map[string]any); ok {
			upd.Callback = TelegramCallbackQueryFromMap(cb)
		}
		updates = append(updates, upd)
	}
	return updates, nil
}

// multipartWriter is the buffer callEnvelope writes a multipart body into. The writing itself stands in
// callEnvelope, which owns the part layout; the helper methods that once stood beside this struct were
// dead code no caller reached and are gone with it.
type multipartWriter struct {
	boundary string
}
