package pi

import (
	"log"
	"strings"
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
// through unchanged but for the decoration its terminal painted them with, and no sentence is spelled
// here: the interface that shows a report words it.
func (r *ShowOnlyReader) Block(raw map[string]any) *contract.Block {
	method, _ := raw["method"].(string)
	switch method {
	case "notify":
		message := stripTerminalDecoration(textOfRequest(raw, "message"))
		if message == "" {
			return nil
		}
		return &contract.Block{Kind: contract.BlockReport, Report: contract.ReportInfo{Kind: contract.ReportAgentNotice, Detail: message}}
	case "setStatus":
		key, _ := raw["statusKey"].(string)
		if key == "" {
			key = "status"
		}
		text := stripTerminalDecoration(textOfRequest(raw, "statusText"))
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

// textOfRequest reads one text field of a record the asking side sent, answering an empty string for a
// field that is missing or is not text - the reading every one-way record in this reader already does.
func textOfRequest(raw map[string]any, field string) string {
	value, _ := raw[field].(string)
	return value
}

// stripTerminalDecoration takes the terminal's own escape sequences off a text the asking side painted for
// its terminal. An extension colours the status or the notice it hands over with ctx.ui.theme, and pi hands
// that same terminal theme to an RPC session, so the colour arrives as escape sequences: measured 2026-12-03
// over the checkout this bridge runs, dist/modes/interactive/theme/theme.js renders Theme.fg as an escape
// sequence - theme.fg("dim", "LSP Inactive") answers "\u001b[38;5;102mLSP Inactive\u001b[39m". A chat is not a
// terminal, so the words the extension wrote stand exactly as it wrote them and the decoration does not: a
// status line the reader reads as bytes is a status line he cannot read.
func stripTerminalDecoration(text string) string {
	if !strings.ContainsRune(text, 0x1b) {
		return text
	}
	runes := []rune(text)
	kept := make([]rune, 0, len(runes))
	for i := 0; i < len(runes); i++ {
		if runes[i] != 0x1b {
			kept = append(kept, runes[i])
			continue
		}
		// ESC opens a sequence; the loop's own step consumes the rune that closes it.
		i = lastRuneOfEscape(runes, i)
	}
	return string(kept)
}

// lastRuneOfEscape answers the index of the last rune of the escape sequence whose ESC stands at start:
// CSI (ESC [) takes parameter and intermediate bytes and then one final byte in 0x40..0x7E, OSC (ESC ])
// runs to BEL or to ST (ESC backslash), and any other ESC is a two-byte escape on its own.
func lastRuneOfEscape(runes []rune, start int) int {
	i := start + 1
	if i >= len(runes) {
		return i
	}
	switch runes[i] {
	case '[':
		i++
		for i < len(runes) && !isCSRFinal(runes[i]) {
			i++
		}
	case ']':
		i++
		for i < len(runes) && runes[i] != 0x07 && !isStringTerminator(runes, i) {
			i++
		}
		if isStringTerminator(runes, i) {
			i++
		}
	}
	return i
}

// isCSRFinal reports the rune that closes a CSI sequence.
func isCSRFinal(r rune) bool { return r >= 0x40 && r <= 0x7e }

// isStringTerminator reports an ST (ESC backslash) at i, the other way an OSC sequence is closed.
func isStringTerminator(runes []rune, i int) bool {
	return i < len(runes) && runes[i] == 0x1b && i+1 < len(runes) && runes[i+1] == '\\'
}
