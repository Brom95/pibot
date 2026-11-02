package pi

import (
	"context"
	"encoding/json"
	"time"

	"github.com/brom/pibot/internal/agent"
)

// SetDialogHost attaches the centre that holds a question open until the reader answers it. Left
// unset, this daemon answers nothing: the asking side keeps the fallback it defined, which is the
// honest behaviour and not a bug to paper over.
func (c *Client) SetDialogHost(host agent.DialogHost) { c.dialogHost = host }

// fireAndForgetMethods are the records the asking side emits without waiting for an answer: they carry no
// question to put in front of a reader.
var fireAndForgetMethods = map[string]bool{"notify": true, "setStatus": true}

// dialogFromRequest turns one record the agent emitted into the question it is asking, and reports
// whether this transport can carry it at all. A dialog the asking side renders in its own interface is
// named by the caller rather than answered here, because answering it would mean inventing what the
// reader chose.
func dialogFromRequest(raw map[string]any) (agent.Dialog, bool) {
	id, _ := raw["id"].(string)
	if id == "" {
		return agent.Dialog{}, false
	}
	method, _ := raw["method"].(string)
	dialog := agent.Dialog{ID: id}
	switch method {
	case "select":
		dialog.Kind = agent.DialogChoice
		dialog.Prompt, _ = raw["title"].(string)
		if options, ok := raw["options"].([]any); ok {
			for _, o := range options {
				if text, ok := o.(string); ok {
					dialog.Options = append(dialog.Options, text)
				}
			}
		}
	case "confirm":
		dialog.Kind = agent.DialogYesNo
		dialog.Prompt, _ = raw["title"].(string)
	case "input":
		dialog.Kind = agent.DialogText
		dialog.Prompt, _ = raw["title"].(string)
		dialog.Placeholder, _ = raw["placeholder"].(string)
	default:
		// editor, notify and setStatus either need the asking side own interface or ask for no answer at
		// all, and this transport does not pretend otherwise.
		return agent.Dialog{}, false
	}
	if millis, ok := raw["timeout"].(float64); ok && millis > 0 {
		dialog.Timeout = time.Duration(millis) * time.Millisecond
	}
	return dialog, true
}

// dispatchDialog hands the question to the centre on its own goroutine: the read loop that carries run
// events also carries this record, and a question the reader has not answered yet must not stop a run
// that is already streaming above it.
func (c *Client) dispatchDialog(raw map[string]any) {
	dialog, carried := dialogFromRequest(raw)
	if c.dialogHost == nil {
		return
	}
	if carried {
		go c.answerDialog(dialog)
		return
	}
	method, _ := raw["method"].(string)
	if fireAndForgetMethods[method] {
		// A record that asks for no answer is not a question, and naming it as unanswerable would teach a
		// reader to distrust every notice the daemon makes.
		return
	}
	id, _ := raw["id"].(string)
	if id == "" {
		return
	}
	prompt, _ := raw["title"].(string)
	if prompt == "" {
		prompt, _ = raw["text"].(string)
	}
	// A dialog this transport cannot carry - a method this adapter does not speak, or one whose answer
	// belongs to the asking side own interface - is named to the centre and never answered: an answer here
	// would be invented, and silence would leave the chat with a run that stopped and no word about why.
	c.dialogHost.DeclineUnsupported(context.Background(), agent.Dialog{ID: id, Prompt: prompt, Kind: agent.DialogUnsupported})
}

// answerDialog waits for the reader and writes the answer back on the identity the question arrived on.
// When the asking side set a timeout, that timeout is theirs and is resolved on their side of the
// record: an answer that arrives after it is dropped rather than written, so this daemon never answers
// a question the asking side has already resolved on its own.
func (c *Client) answerDialog(dialog agent.Dialog) {
	ctx := context.Background()
	if dialog.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, dialog.Timeout)
		defer cancel()
	}
	answer := c.dialogHost.AskDialog(ctx, dialog)
	if ctx.Err() != nil {
		return
	}
	record := map[string]any{"type": "extension_ui_response", "id": dialog.ID}
	if answer.Refused {
		record["cancelled"] = true
	} else {
		record["value"] = answer.Value
	}
	data, err := json.Marshal(record)
	if err != nil || c.stdin == nil {
		return
	}
	_, _ = c.stdin.Write(append(data, '\n'))
}
