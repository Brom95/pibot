package pi

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/brom/pibot/internal/agent"
)

// SetDialogHost attaches the centre that holds a question open until the reader answers it. Left
// unset, this daemon answers nothing: the asking side keeps the fallback it defined, which is the
// honest behaviour and not a bug to paper over.
func (c *Client) SetDialogHost(host agent.DialogHost) { c.dialogHost = host }

// showOnlyMethods are the records the asking side emits without ever waiting for an answer: they ask a
// host to show something, and no question is put in front of a reader. Answering one would be a reply to
// nothing, and naming one in a chat would teach a reader to distrust every notice the daemon makes.
var showOnlyMethods = map[string]bool{
	"notify": true, "setStatus": true, "setWidget": true, "setTitle": true, "set_editor_text": true,
}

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
	case "editor":
		// The asking side wants a piece of text it will then work on, and it waits for one. Its own words are
		// carried unchanged: the title it wrote, and the text it offered to start from, which the reader is
		// told about but never asked to repeat.
		dialog.Kind = agent.DialogText
		dialog.Prompt, _ = raw["title"].(string)
		if dialog.Prompt == "" {
			dialog.Prompt, _ = raw["prefill"].(string)
		}
	default:
		// A method this adapter does not speak is not a question it can carry: it either needs the asking
		// side own interface or asks for no answer at all, and this transport does not pretend otherwise.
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
	method, _ := raw["method"].(string)
	if showOnlyMethods[method] {
		// A record that asks the host to show something carries no question, so nothing is answered - and
		// it is still handed to the pipeline that carries run content, because a plugin that says something to its
		// reader is not a plugin whose reader is told nothing. This happens before the question host is consulted
		// on purpose: showing something is not asking a question, and a daemon with no question host still has an
		// agent that says things to its reader.
		c.handShowOnly(raw)
		return
	}
	if c.dialogHost == nil {
		return
	}
	if carried {
		go c.answerDialog(dialog)
		return
	}
	id, _ := raw["id"].(string)
	if id == "" {
		return
	}
	// A method this adapter does not speak may or may not be something the asking side waits on, and the
	// record alone cannot say which. The daemon does the one thing that is true either way: it names the
	// method where the daemon own log can show it, tells the chat that this question cannot be answered
	// from the chat, and releases the asking side with a refusal instead of leaving it waiting. Refusing is
	// not answering: no value is ever invented for a question this transport cannot carry.
	prompt, _ := raw["title"].(string)
	log.Printf("pibot: agent asked with a method this bridge does not speak: method=%q", method)
	c.dialogHost.DeclineUnsupported(context.Background(), agent.Dialog{ID: id, Prompt: prompt, Kind: agent.DialogUnsupported})
	c.refuseDialog(id)
}

// refuseDialog releases the asking side with a refusal, on the identity the question arrived on.
func (c *Client) refuseDialog(id string) {
	if c.stdin == nil {
		return
	}
	data, err := json.Marshal(map[string]any{"type": "extension_ui_response", "id": id, "cancelled": true})
	if err != nil {
		return
	}
	_, _ = c.stdin.Write(append(data, '\n'))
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
	if answer.Refused {
		// The centre named what ended the question. The reason stays in the daemon log - the response frame the
		// asking side reads has one shape for a refusal and no slot for a reason - but a daemon that knows
		// why should be able to say so to itself.
		log.Printf("pibot: question id=%q was refused: %s", dialog.ID, answer.Reason)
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
