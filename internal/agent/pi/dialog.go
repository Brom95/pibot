package pi

import (
	"context"
	"encoding/json"
	"io"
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
	// A record whose whole job is to make the host show something carries no question, whatever its payload
	// holds. The name is refused before any payload is read so that a show record can never be answered as
	// a question by a second path that reads slots.
	if showOnlyMethods[method] {
		return agent.Dialog{}, false
	}
	dialog := agent.Dialog{ID: id}
	switch method {
	case "select":
		dialog.Kind = agent.DialogChoice
		dialog.Prompt, _ = raw["title"].(string)
		dialog.Options = answerOptions(raw["options"])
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
		// A method name this adapter has never met carries no meaning of its own. What carries meaning is
		// the answer the record asks the reader to supply: a list to choose from, a field to type into, or a
		// yes or no to give. Read those slots and the question travels upward as this project own concept;
		// read none and the record is refused by name, which is the honest answer about a record that states
		// no answer. The measured cost of refusing before reading is the 32 journal lines of 2026-11-01..05.
		if !dialogReadsAnswerSlots(raw, &dialog) {
			return agent.Dialog{}, false
		}
	}
	if millis, ok := raw["timeout"].(float64); ok && millis > 0 {
		dialog.Timeout = time.Duration(millis) * time.Millisecond
	}
	return dialog, true
}

// answerOptions reads a list of choices, and returns nothing when the record carries no list of strings.
// One reader of the list is enough for both carriers, so the order the asking side gave is kept whole: the
// reader answers by position.
func answerOptions(raw any) []string {
	items, ok := raw.([]any)
	if !ok {
		return nil
	}
	options := make([]string, 0, len(items))
	for _, item := range items {
		if text, ok := item.(string); ok {
			options = append(options, text)
		}
	}
	return options
}

// dialogReadsAnswerSlots fills the dialog from the answer slot a record states, and reports false when the
// record states none. The slot is the decision, not the method name: this adapter has no list of names it
// has never met, because a name is not a question and a list of names would re-couple this centre to
// whoever invented the name.
func dialogReadsAnswerSlots(raw map[string]any, dialog *agent.Dialog) bool {
	prompt, _ := raw["title"].(string)
	if prompt == "" {
		prompt, _ = raw["prompt"].(string)
	}
	if options := answerOptions(raw["options"]); len(options) > 0 {
		dialog.Kind = agent.DialogChoice
		dialog.Prompt = prompt
		dialog.Options = options
		return true
	}
	for _, key := range []string{"placeholder", "prefill", "multiline"} {
		if _, stated := raw[key]; !stated {
			continue
		}
		dialog.Kind = agent.DialogText
		dialog.Prompt = prompt
		if text, ok := raw["placeholder"].(string); ok {
			dialog.Placeholder = text
		}
		if dialog.Prompt == "" {
			dialog.Prompt, _ = raw["prefill"].(string)
		}
		return true
	}
	for _, key := range []string{"yes_no", "yesNo", "confirm", "boolean"} {
		if wantsYesNo, ok := raw[key].(bool); ok && wantsYesNo {
			dialog.Kind = agent.DialogYesNo
			dialog.Prompt = prompt
			return true
		}
	}
	return false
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
		// Remembered before the question is handed over, so a cut that arrives while the reader is
		// still reading knows which identity the agent is parked on.
		c.noteDialog(dialog.ID)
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
// It is the one place outside a cut that releases a dialog, and it is a different decision: the
// question this transport cannot carry is released because the reader can never be asked it, while
// a cut releases a question the reader was asked and no longer will be.
func (c *Client) refuseDialog(id string) {
	c.cancelDialog(id)
}

// cancelDialog releases the asking side from a dialog it is blocked on. This is the frame, not a
// decision about why: a question this transport cannot carry is released by `refuseDialog` above,
// and a run the reader stopped is released by the cut. Both write the same one record, because the
// response frame the asking side reads has one shape for a release and no slot for a reason.
//
// A release sent with no `abort` outstanding is not a cut, it is a fake answer — see the third
// measurement in `research.md` of `emergency-stop-for-runs` — so nothing outside a cut calls this.
func (c *Client) cancelDialog(id string) {
	c.sendRecord(map[string]any{"type": "extension_ui_response", "id": id, "cancelled": true})
	// Releasing the asking side is only half of the act. The reader was asked, and the centre still holds
	// the question and its controls - so the release travels there as well, or the chat goes on asking a
	// question no run waits behind, and the next thing the reader types answers it.
	if c.dialogHost != nil {
		c.dialogHost.ReleaseDialog(id)
	}
}

// sendRecord hands one record to the agent and reports whether it went. Two callers write records
// in this file — the reader's answer and the release of a dialog — and both owe the same two rules:
// a client being retired has no process left to read anything, so a retired client answers nothing;
// and one record is one line, which is the shape the protocol speaks in.
func (c *Client) sendRecord(record map[string]any) bool {
	if c.stdin == nil {
		return false
	}
	w, ok := c.stdin.(io.Writer)
	if !ok {
		return false
	}
	if c.isStopped() {
		return false
	}
	data, err := json.Marshal(record)
	if err != nil {
		return false
	}
	_, _ = w.Write(append(data, '\n'))
	return true
}

// noteDialog remembers a question this bridge has handed the reader, and reports nothing back: the
// cut is the only thing that reads the list, and a question nobody parked on costs nothing.
func (c *Client) noteDialog(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, d := range c.dialogs {
		if d.id == id {
			return
		}
	}
	c.dialogs = append(c.dialogs, dialogEntry{id: id, stage: dialogAsked})
}

// forgetDialog drops a question this bridge has answered. Once the answer is out, the asking side
// is no longer parked on the identity, and a later cut that named it would be a second answer.
func (c *Client) forgetDialog(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for i, d := range c.dialogs {
		if d.id == id {
			c.dialogs = append(c.dialogs[:i], c.dialogs[i+1:]...)
			return
		}
	}
}

// OutstandingDialogs counts the questions of the agent's this bridge has put in front of its reader
// and not answered yet. A cut carries the number with its outcome because "the agent was asking you
// something when you stopped it" is a fact the notice owes the reader — and a question his stop
// closed is an answer he no longer owes.
func (c *Client) OutstandingDialogs() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := 0
	for _, d := range c.dialogs {
		if d.stage == dialogAsked {
			n++
		}
	}
	return n
}

// markDialogsCut marks every question still parked as released by a cut and returns the identities,
// oldest first. Marking them here rather than at the write keeps a reader who taps between the two
// frames from writing an answer to a question the cut is releasing under their hand.
func (c *Client) markDialogsCut() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	var ids []string
	for i, d := range c.dialogs {
		if d.stage != dialogAsked {
			continue
		}
		c.dialogs[i].stage = dialogCut
		ids = append(ids, d.id)
	}
	return ids
}

// unmarkDialogsCut puts the questions back as the asking side left them, because the cut that would
// have released them never left this client.
func (c *Client) unmarkDialogsCut(ids []string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, id := range ids {
		for i, d := range c.dialogs {
			if d.id == id && d.stage == dialogCut {
				c.dialogs[i].stage = dialogAsked
				break
			}
		}
	}
}

// dialogIsCut reports whether a cut has already released this question, which is how a reader's late
// tap is told where it landed instead of answering a question the agent has stopped waiting on.
func (c *Client) dialogIsCut(id string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, d := range c.dialogs {
		if d.id == id {
			return d.stage == dialogCut
		}
	}
	return false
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
	if c.dialogIsCut(dialog.ID) {
		// A cut already released this question, and the agent stopped waiting on it. Writing the
		// reader's late tap now would be a second answer to one question, so the tap is dropped and
		// the daemon says so to itself — and the released question leaves the adapter's memory here,
		// which is where it ends: nobody will ask about it again.
		log.Printf("pibot: question id=%q was released by a cut before the reader answered it; the answer is not written", dialog.ID)
		c.forgetDialog(dialog.ID)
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
	if !c.sendRecord(record) {
		// The client was retired while the reader was reading. The question died with the process,
		// and an answer written to nothing would only make it look as if the agent had been told.
		return
	}
	c.forgetDialog(dialog.ID)
}
