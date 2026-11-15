package pi

import (
	"log"
	"strings"

	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/manager"
)

// nameQueuedPrompts writes out what each queue still holds before a shutdown tears the sessions down.
//
// A queue lives in this process' memory, and nothing hands a prompt over after the process is gone. So a message
// the reader sent and never saw answered leaves no trace of having existed: the journal shows it parked and shows
// no handoff, and the only reason in it belongs to a different chat fact - the run the drain cut short. This step
// writes the loss itself, one line per chat, with the texts as the reader sent them.
//
// The queue is read under the session lock, because that is where its safety comes from (internal/manager/queue.go
// says so out loud). A send holds that same lock for as long as the agent takes to answer a prompt, so this reads
// with TryLock rather than waiting: a shutdown must not stall behind a send, and a queue that could not be read is
// still named, because a queue nobody read at shutdown lost whatever it held too.
//
// CloseAll holds the manager lock and calls this before it ends any session, so no session is torn down before its
// queue was written out.
func (m *Manager) nameQueuedPrompts() {
	for _, pool := range []map[contract.ConversationID]*Session{m.sessions, m.detached} {
		for _, s := range pool {
			chatID := chatIDNumber(s.ConvID)
			if !s.mu.TryLock() {
				log.Printf("pibot: shutdown chat %d: a send is in flight and its queue cannot be read, so whatever that queue holds is lost with this process", chatID)
				continue
			}
			waiting := s.queue.Pending()
			s.mu.Unlock()
			if len(waiting) == 0 {
				continue
			}
			texts := make([]string, 0, len(waiting))
			for _, p := range waiting {
				texts = append(texts, firstLineOf(p.Text, 80))
			}
			log.Printf("pibot: shutdown chat %d: the queue holds %d prompt(s) that live only in this process and are lost with it: %s",
				chatID, len(waiting), strings.Join(texts, " | "))
		}
	}
}

// firstLineOf reduces a prompt to one line of at most max runes, so a message the reader sent as several
// paragraphs does not bury the rest of the journal. Both places in this package that write a reader prompt into a
// log line - a prompt the agent handled itself, and a prompt a shutdown drops - go through here.
func firstLineOf(text string, max int) string {
	if cut := strings.IndexAny(text, "\r\n"); cut >= 0 {
		text = text[:cut]
	}
	return manager.TruncateContent(text, max, "…")
}
