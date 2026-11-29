package pi

import (
	"log"
	"sync"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// ShowOnlyReader decides which one-way records the asking side emits are something a reader is carried
// a news about, and remembers what it already carried: a status the asking side restates every turn is
// one line, not a stack of identical messages, and clearing a status is not news at all. The other half
// of the decision is what no interface is messaged about - a widget block, a terminal window title and an
// editor buffer are terminal chrome, and RPC cannot give them any other form (docs/rpc-extension-ui.md:
// custom() returns undefined, onTerminalInput() is a no-op, footer, header and autocomplete providers are
// unavailable). Refusing to turn them into chat messages is that limit named, not a gap papered over.
//
// Cadence lives here for now rather than in the interface that shows the report. It is named as an
// interim placement: rows 4.4 and 5.x move the "when does a reader see this" decision onto the interface
// that owns its reader, which is where the layer rule wants it.
type ShowOnlyReader struct {
	mu sync.Mutex
	// publish is the centre's door for a status an extension published. It is nil when nothing stands behind this
	// reader, and a published status with nothing to hold it is dropped rather than messaged (decision 5 of
	// the-status-an-extension-publishes-reaches-the-one-live-line).
	publish func(key, text string) error
}

// NewShowOnlyReader returns a reader with no door behind it: it names what a record carries and shows nothing.
func NewShowOnlyReader() *ShowOnlyReader { return &ShowOnlyReader{} }

// NewShowOnlyReaderWithPublisher returns a reader that hands a published status to the centre's door instead of
// turning it into something a reader is messaged about.
func NewShowOnlyReaderWithPublisher(publisher agent.StatusPublisher) *ShowOnlyReader {
	if publisher == nil {
		return &ShowOnlyReader{}
	}
	return &ShowOnlyReader{publish: publisher.PublishStatus}
}

// Block names the concept a one-way record carries, or returns nil when no reader is carried a news
// about it. The asking side own values - the text of a notify, the key and text of a status - are passed
// through unchanged, and no sentence is spelled here: the interface that shows a report words it.
func (r *ShowOnlyReader) Block(raw map[string]any) *contract.Block {
	method, _ := raw["method"].(string)
	switch method {
	case "notify":
		message, _ := raw["message"].(string)
		if message == "" {
			return nil
		}
		return &contract.Block{Kind: contract.BlockReport, Report: contract.ReportInfo{Kind: contract.ReportAgentNotice, Detail: message}}
	case "setStatus":
		key, _ := raw["statusKey"].(string)
		if key == "" {
			key = "status"
		}
		text, _ := raw["statusText"].(string)
		// A published status is held by the centre and drawn in the status line, so it never becomes a block here.
		// A restatement replaces the held part and an empty text clears it - the centre decides that, not this reader,
		// which is why the reader no longer remembers what it already showed.
		r.mu.Lock()
		defer r.mu.Unlock()
		if r.publish == nil {
			return nil
		}
		if err := r.publish(key, text); err != nil {
			log.Printf("pibot: a published status was refused by the centre: %v", err)
			return nil
		}
		return nil
	}
	return nil
}

// isShowOnlyMethod reports that the asking side emitted a record it waits nothing on.
func isShowOnlyMethod(method string) bool { return showOnlyMethods[method] }

// handShowOnly passes a one-way record into the pipeline that carries run content, so something
// downstream can decide whether a reader is told about it. No frame is written back: answering a method
// that waits for no answer would invent a reply to a question nobody asked, and the asking side would
// read it as an answer its reader gave.
func (c *Client) handShowOnly(raw map[string]any) {
	c.mu.Lock()
	listeners := make([]func(map[string]any), len(c.listeners))
	copy(listeners, c.listeners)
	c.mu.Unlock()
	for _, l := range listeners {
		l(raw)
	}
}
